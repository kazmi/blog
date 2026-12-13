import aws_cdk as core
import pytest
import yaml
from aws_cdk.assertions import Match, Template

from stacks.app_stack import AppStack
from stacks.panel_cert_stack import PanelCertStack
from stacks.registry_stack import RegistryStack


@pytest.fixture(scope="module")
def template() -> Template:
    app = core.App()
    env = core.Environment(account="123456789012", region="eu-west-1")
    cert_env = core.Environment(account="123456789012", region="us-east-1")
    registry = RegistryStack(app, "registry", env=env)
    panel_cert = PanelCertStack(
        app,
        "panel-cert",
        env=cert_env,
        domain_name="example.com",
        cross_region_references=True,
    )
    stack = AppStack(
        app,
        "app",
        env=env,
        deploy_role=registry.deploy_role,
        domain_name="example.com",
        panel_certificate=panel_cert.certificate,
        cross_region_references=True,
    )
    return Template.from_stack(stack)


def test_vpc_has_no_nat_gateway(template):
    template.resource_count_is("AWS::EC2::VPC", 1)
    template.resource_count_is("AWS::EC2::NatGateway", 0)


def test_only_public_subnets_route_to_internet(template):
    template.resource_count_is("AWS::EC2::Subnet", 4)
    template.resource_count_is("AWS::EC2::InternetGateway", 1)

    default_routes = template.find_resources(
        "AWS::EC2::Route",
        {"Properties": {"DestinationCidrBlock": "0.0.0.0/0"}},
    )

    assert len(default_routes) == 2


def test_database_instance(template):
    template.resource_count_is("AWS::RDS::DBInstance", 1)
    template.has_resource_properties(
        "AWS::RDS::DBInstance",
        {
            "Engine": "postgres",
            "DBInstanceClass": "db.t4g.micro",
            "DBName": "blog",
            "PubliclyAccessible": False,
            "MultiAZ": False,
            "DeletionProtection": False,
            "StorageEncrypted": True,
        },
    )


def test_database_is_in_isolated_subnets(template):
    isolated = template.find_resources(
        "AWS::EC2::Subnet", {"Properties": {"MapPublicIpOnLaunch": False}}
    )
    groups = template.find_resources("AWS::RDS::DBSubnetGroup")
    assert len(groups) == 1

    (group,) = groups.values()
    in_group = {ref["Ref"] for ref in group["Properties"]["SubnetIds"]}
    assert in_group == set(isolated)


def test_database_is_deleted_with_the_stack(template):
    template.has_resource("AWS::RDS::DBInstance", {"DeletionPolicy": "Delete"})


def test_database_secret(template):
    template.resource_count_is("AWS::SecretsManager::Secret", 3)
    template.has_resource_properties(
        "AWS::SecretsManager::Secret",
        {
            "GenerateSecretString": {
                "SecretStringTemplate": Match.string_like_regexp("blog_admin"),
            }
        },
    )


def test_jwt_secret_is_generated(template):
    template.has_resource_properties(
        "AWS::SecretsManager::Secret",
        {
            "GenerateSecretString": {
                "PasswordLength": 48,
                "ExcludePunctuation": True,
            }
        },
    )


def test_secrets_are_deleted_with_the_stack(template):
    secrets = template.find_resources("AWS::SecretsManager::Secret")
    for logical_id, secret in secrets.items():
        assert secret.get("DeletionPolicy") != "Retain", logical_id


def test_database_security_group_has_no_ingress(template):
    template.resource_count_is("AWS::EC2::SecurityGroup", 4)
    template.resource_count_is("AWS::EC2::SecurityGroupIngress", 3)
    template.has_resource_properties(
        "AWS::EC2::SecurityGroup",
        {
            "GroupDescription": "Security group for Db database",
            "SecurityGroupIngress": Match.absent(),
        },
    )


def test_ecs_cluster(template):
    template.resource_count_is("AWS::ECS::Cluster", 1)


def test_two_task_definitions(template):
    template.resource_count_is("AWS::ECS::TaskDefinition", 3)


def test_migration_task_is_small_fargate_on_arm(template):
    template.has_resource_properties(
        "AWS::ECS::TaskDefinition",
        {
            "RequiresCompatibilities": ["FARGATE"],
            "Cpu": "256",
            "Memory": "512",
            "RuntimePlatform": {
                "CpuArchitecture": "ARM64",
                "OperatingSystemFamily": "LINUX",
            },
        },
    )


def test_migration_container_runs_migrate(template):
    template.has_resource_properties(
        "AWS::ECS::TaskDefinition",
        {
            "ContainerDefinitions": Match.array_with(
                [
                    Match.object_like(
                        {
                            "Name": "migrate",
                            "EntryPoint": ["/migrate"],
                        }
                    )
                ]
            )
        },
    )


def seed_container(template):
    for task in template.find_resources("AWS::ECS::TaskDefinition").values():
        for container in task["Properties"]["ContainerDefinitions"]:
            if container["Name"] == "seed":
                return container
    raise AssertionError("no seed container found")


def test_seed_container_runs_seed(template):
    assert seed_container(template)["EntryPoint"] == ["/seed"]


def test_seed_credentials_come_from_a_secret(template):
    names = {s["Name"] for s in seed_container(template)["Secrets"]}
    assert {"SEED_EMAIL", "SEED_DISPLAY_NAME", "SEED_PASSWORD"} <= names
    env_names = {e["Name"] for e in seed_container(template).get("Environment", [])}
    assert not env_names & {"SEED_EMAIL", "SEED_DISPLAY_NAME", "SEED_PASSWORD"}


def test_seed_password_is_generated(template):
    template.has_resource_properties(
        "AWS::SecretsManager::Secret",
        {
            "GenerateSecretString": Match.object_like(
                {"GenerateStringKey": "password", "PasswordLength": 24}
            )
        },
    )


def test_execution_role_can_pull_from_the_api_repo(template):
    template.has_resource_properties(
        "AWS::IAM::Policy",
        {
            "PolicyDocument": {
                "Statement": Match.array_with(
                    [
                        Match.object_like(
                            {
                                "Effect": "Allow",
                                "Action": Match.array_with(["ecr:BatchGetImage"]),
                            }
                        )
                    ]
                )
            }
        },
    )


def test_deploy_role_can_run_the_migration_task(template):
    template.has_resource_properties(
        "AWS::IAM::Policy",
        {
            "PolicyDocument": {
                "Statement": Match.array_with(
                    [
                        Match.object_like({"Action": "ecs:RunTask"}),
                        Match.object_like(
                            {
                                "Action": "iam:PassRole",
                                "Condition": {
                                    "StringEquals": {
                                        "iam:PassedToService": "ecs-tasks.amazonaws.com"
                                    }
                                },
                            }
                        ),
                    ]
                )
            }
        },
    )


def test_deploy_role_describes_tasks_only_on_the_cluster(template):
    template.has_resource_properties(
        "AWS::IAM::Policy",
        {
            "PolicyDocument": {
                "Statement": Match.array_with(
                    [
                        Match.object_like(
                            {
                                "Action": "ecs:DescribeTasks",
                                "Resource": Match.not_("*"),
                            }
                        )
                    ]
                )
            }
        },
    )


def test_migration_container_gets_db_settings_from_the_secret(template):
    def from_secret(env_name, field):
        return Match.object_like(
            {
                "Name": env_name,
                "ValueFrom": {"Fn::Join": ["", [Match.any_value(), f":{field}::"]]},
            }
        )

    template.has_resource_properties(
        "AWS::ECS::TaskDefinition",
        {
            "ContainerDefinitions": Match.array_with(
                [
                    Match.object_like(
                        {
                            "Secrets": Match.array_with(
                                [
                                    from_secret("DB_HOST", "host"),
                                    from_secret("DB_PORT", "port"),
                                    from_secret("DB_USER", "username"),
                                    from_secret("DB_PASSWORD", "password"),
                                    from_secret("DB_NAME", "dbname"),
                                ]
                            )
                        }
                    )
                ]
            ),
        },
    )


def test_migration_task_security_group_has_no_ingress(template):
    template.has_resource_properties(
        "AWS::EC2::SecurityGroup",
        {
            "GroupDescription": "Migration task",
            "SecurityGroupIngress": Match.absent(),
        },
    )


def test_database_accepts_postgres_only_from_the_migration_task(template):
    task_sgs = template.find_resources(
        "AWS::EC2::SecurityGroup",
        {"Properties": {"GroupDescription": "Migration task"}},
    )
    (task_sg_id,) = task_sgs  # exactly one

    template.has_resource_properties(
        "AWS::EC2::SecurityGroupIngress",
        {
            "IpProtocol": "tcp",
            "SourceSecurityGroupId": {"Fn::GetAtt": [task_sg_id, "GroupId"]},
            "FromPort": {"Fn::GetAtt": [Match.any_value(), "Endpoint.Port"]},
            "ToPort": {"Fn::GetAtt": [Match.any_value(), "Endpoint.Port"]},
        },
    )


def test_migration_logs_go_to_a_short_lived_log_group(template):
    template.has_resource_properties(
        "AWS::Logs::LogGroup",
        {"RetentionInDays": 7},
    )
    template.has_resource(
        "AWS::Logs::LogGroup",
        {"DeletionPolicy": "Delete"},
    )
    template.has_resource_properties(
        "AWS::ECS::TaskDefinition",
        {
            "ContainerDefinitions": Match.array_with(
                [
                    Match.object_like(
                        {
                            "LogConfiguration": Match.object_like(
                                {"LogDriver": "awslogs"}
                            )
                        }
                    )
                ]
            )
        },
    )


def test_api_container_listens_on_4000_and_reads_jwt_secret_from_a_secret(template):
    template.has_resource_properties(
        "AWS::ECS::TaskDefinition",
        {
            "ContainerDefinitions": Match.array_with(
                [
                    Match.object_like(
                        {
                            "Name": "api",
                            "PortMappings": [
                                Match.object_like({"ContainerPort": 4000})
                            ],
                            "Secrets": Match.array_with(
                                [Match.object_like({"Name": "JWT_SECRET"})]
                            ),
                        }
                    )
                ]
            )
        },
    )


def api_container(template):
    for task in template.find_resources("AWS::ECS::TaskDefinition").values():
        for container in task["Properties"]["ContainerDefinitions"]:
            if container["Name"] == "api":
                return container
    raise AssertionError("no api container found")


def collector_container(template):
    for task in template.find_resources("AWS::ECS::TaskDefinition").values():
        for container in task["Properties"]["ContainerDefinitions"]:
            if container["Name"] == "collector":
                return container
    raise AssertionError("no collector container found")


def test_api_container_receives_secrets_through_ecs_secrets(template):
    names = {s["Name"] for s in api_container(template)["Secrets"]}
    assert names == {
        "JWT_SECRET",
        "TURNSTILE_SECRET_KEY",
        "DB_HOST",
        "DB_PORT",
        "DB_USER",
        "DB_PASSWORD",
        "DB_NAME",
    }


def test_api_container_environment_holds_no_secrets(template):
    container = api_container(template)
    secret_names = {s["Name"] for s in container["Secrets"]}
    env_names = {e["Name"] for e in container.get("Environment", [])}
    assert not (env_names & secret_names)


def test_api_sends_traces_to_the_collector(template):
    env = {e["Name"]: e["Value"] for e in api_container(template)["Environment"]}
    assert (
        env["OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"] == "http://127.0.0.1:4318/v1/traces"
    )
    # Traces only: the base endpoint would also switch on metrics export.
    assert "OTEL_EXPORTER_OTLP_ENDPOINT" not in env


def test_api_trusts_the_load_balancer_forwarded_ip(template):
    env = {e["Name"]: e["Value"] for e in api_container(template)["Environment"]}
    assert env["TRUST_PROXY"] == "true"


def test_api_allows_the_panel_origin(template):
    env = {e["Name"]: e["Value"] for e in api_container(template)["Environment"]}
    assert env["CORS_ALLOWED_ORIGINS"] == "https://panel.example.com"


def test_collector_exports_traces_to_xray(template):
    env = {e["Name"]: e["Value"] for e in collector_container(template)["Environment"]}
    config = yaml.safe_load(env["AOT_CONFIG_CONTENT"])
    assert config["service"]["pipelines"]["traces"] == {
        "receivers": ["otlp"],
        "exporters": ["awsxray"],
    }
    assert (
        config["receivers"]["otlp"]["protocols"]["http"]["endpoint"] == "127.0.0.1:4318"
    )


def test_collector_failure_does_not_stop_the_api(template):
    assert collector_container(template)["Essential"] is False


def test_api_starts_after_the_collector(template):
    assert api_container(template)["DependsOn"] == [
        {"Condition": "START", "ContainerName": "collector"}
    ]


def test_task_role_can_send_traces_to_xray(template):
    template.has_resource_properties(
        "AWS::IAM::Policy",
        {
            "PolicyDocument": {
                "Statement": Match.array_with(
                    [
                        Match.object_like(
                            {
                                "Action": Match.array_with(
                                    [
                                        "xray:PutTraceSegments",
                                        "xray:PutTelemetryRecords",
                                    ]
                                ),
                                "Effect": "Allow",
                            }
                        )
                    ]
                )
            }
        },
    )


def test_secrets_are_readable_only_by_name(template):
    for policy in template.find_resources("AWS::IAM::Policy").values():
        for statement in policy["Properties"]["PolicyDocument"]["Statement"]:
            actions = statement["Action"]
            actions = actions if isinstance(actions, list) else [actions]
            if "secretsmanager:GetSecretValue" in actions:
                assert statement["Resource"] != "*"


def test_service_rolls_back_a_failed_deployment(template):
    template.has_resource_properties(
        "AWS::ECS::Service",
        {
            "DeploymentConfiguration": Match.object_like(
                {"DeploymentCircuitBreaker": {"Enable": True, "Rollback": True}}
            ),
        },
    )


def test_target_group_checks_readyz(template):
    template.has_resource_properties(
        "AWS::ElasticLoadBalancingV2::TargetGroup",
        {"HealthCheckPath": "/readyz", "Port": 4000},
    )


def test_https_listener_uses_the_certificate(template):
    template.has_resource_properties(
        "AWS::ElasticLoadBalancingV2::Listener",
        {"Port": 443, "Protocol": "HTTPS", "Certificates": Match.any_value()},
    )


def test_http_listener_redirects_to_https(template):
    template.has_resource_properties(
        "AWS::ElasticLoadBalancingV2::Listener",
        {
            "Port": 80,
            "DefaultActions": [
                Match.object_like(
                    {
                        "Type": "redirect",
                        "RedirectConfig": Match.object_like(
                            {
                                "Protocol": "HTTPS",
                                "Port": "443",
                                "StatusCode": "HTTP_301",
                            }
                        ),
                    }
                )
            ],
        },
    )


def test_certificate_is_for_the_api_domain_and_validated_by_dns(template):
    template.has_resource_properties(
        "AWS::CertificateManager::Certificate",
        {"DomainName": "api.example.com", "ValidationMethod": "DNS"},
    )


def test_api_domain_points_at_the_load_balancer(template):
    template.has_resource_properties(
        "AWS::Route53::RecordSet",
        {"Name": "api.example.com.", "Type": "A", "AliasTarget": Match.object_like({})},
    )


def test_outputs(template):
    template.has_output("ClusterName", {})
    template.has_output("MigrateTaskFamily", {})
    template.has_output("TaskSecurityGroupId", {})
    template.has_output("PublicSubnetIds", {})


def test_panel_bucket_is_private_and_deleted_with_the_stack(template):
    template.has_resource_properties(
        "AWS::S3::Bucket",
        {
            "PublicAccessBlockConfiguration": {
                "BlockPublicAcls": True,
                "BlockPublicPolicy": True,
                "IgnorePublicAcls": True,
                "RestrictPublicBuckets": True,
            }
        },
    )
    template.resource_count_is("Custom::S3AutoDeleteObjects", 1)


def test_panel_distribution_serves_the_panel_domain(template):
    template.has_resource_properties(
        "AWS::CloudFront::Distribution",
        {
            "DistributionConfig": {
                "Aliases": ["panel.example.com"],
                "DefaultRootObject": "index.html",
            }
        },
    )


@pytest.mark.parametrize("status", [403, 404])
def test_panel_distribution_serves_index_html_for_missing_files(template, status):
    template.has_resource_properties(
        "AWS::CloudFront::Distribution",
        {
            "DistributionConfig": {
                "CustomErrorResponses": Match.array_with(
                    [
                        Match.object_like(
                            {
                                "ErrorCode": status,
                                "ResponseCode": 200,
                                "ResponsePagePath": "/index.html",
                            }
                        )
                    ]
                )
            }
        },
    )


def test_panel_record_points_at_the_distribution(template):
    template.has_resource_properties(
        "AWS::Route53::RecordSet", {"Name": "panel.example.com.", "Type": "A"}
    )


def test_deploy_role_can_invalidate_the_panel_distribution(template):
    template.has_resource_properties(
        "AWS::IAM::Policy",
        {
            "PolicyDocument": {
                "Statement": Match.array_with(
                    [Match.object_like({"Action": "cloudfront:CreateInvalidation"})]
                )
            }
        },
    )
