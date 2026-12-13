import json

from aws_cdk import CfnOutput, Duration, RemovalPolicy, Stack
from aws_cdk import aws_certificatemanager as acm
from aws_cdk import aws_cloudfront as cloudfront
from aws_cdk import aws_cloudfront_origins as origins
from aws_cdk import aws_ec2 as ec2
from aws_cdk import aws_ecr as ecr
from aws_cdk import aws_ecs as ecs
from aws_cdk import aws_elasticloadbalancingv2 as elbv2
from aws_cdk import aws_iam as iam
from aws_cdk import aws_logs as logs
from aws_cdk import aws_rds as rds
from aws_cdk import aws_route53 as route53
from aws_cdk import aws_route53_targets as targets
from aws_cdk import aws_s3 as s3
from aws_cdk import aws_secretsmanager as secretsmanager
from constructs import Construct

# Traces-only config for the ADOT collector sidecar: OTLP in, X-Ray out.
COLLECTOR_CONFIG = """\
receivers:
    otlp:
        protocols:
            http:
                endpoint: 127.0.0.1:4318
exporters:
    awsxray:
service:
    pipelines:
        traces:
            receivers: [otlp]
            exporters: [awsxray]
"""


class AppStack(Stack):
    def __init__(
        self,
        scope: Construct,
        construct_id: str,
        deploy_role: iam.IRole,
        domain_name: str,
        panel_certificate: acm.ICertificate,
        **kwargs,
    ) -> None:
        super().__init__(scope, construct_id, **kwargs)

        DB_SECRET_FIELDS = {
            "DB_HOST": "host",
            "DB_PORT": "port",
            "DB_USER": "username",
            "DB_PASSWORD": "password",
            "DB_NAME": "dbname",
        }

        api_repo = ecr.Repository.from_repository_name(self, "ApiRepo", "blog-api")

        self.vpc = ec2.Vpc(
            self,
            "Vpc",
            max_azs=2,
            nat_gateways=0,
            subnet_configuration=[
                ec2.SubnetConfiguration(
                    name="public",
                    subnet_type=ec2.SubnetType.PUBLIC,
                    cidr_mask=24,
                ),
                ec2.SubnetConfiguration(
                    name="db",
                    subnet_type=ec2.SubnetType.PRIVATE_ISOLATED,
                    cidr_mask=24,
                ),
            ],
        )

        self.db = rds.DatabaseInstance(
            self,
            "Db",
            engine=rds.DatabaseInstanceEngine.postgres(
                version=rds.PostgresEngineVersion.VER_18
            ),
            instance_type=ec2.InstanceType.of(
                ec2.InstanceClass.BURSTABLE4_GRAVITON, ec2.InstanceSize.MICRO
            ),
            credentials=rds.Credentials.from_generated_secret("blog_admin"),
            database_name="blog",
            vpc=self.vpc,
            vpc_subnets=ec2.SubnetSelection(
                subnet_type=ec2.SubnetType.PRIVATE_ISOLATED
            ),
            publicly_accessible=False,
            multi_az=False,
            allocated_storage=20,
            storage_type=rds.StorageType.GP3,
            storage_encrypted=True,
            deletion_protection=False,
            removal_policy=RemovalPolicy.DESTROY,
        )

        task_sg = ec2.SecurityGroup(
            self,
            "MigrateTaskSg",
            vpc=self.vpc,
            description="Migration task",
        )
        self.db.connections.allow_default_port_from(task_sg, "Migration task")

        self.cluster = ecs.Cluster(self, "Cluster", vpc=self.vpc)

        log_group = logs.LogGroup(
            self,
            "MigrateLogs",
            retention=logs.RetentionDays.ONE_WEEK,
            removal_policy=RemovalPolicy.DESTROY,
        )

        self.migrate_task = ecs.FargateTaskDefinition(
            self,
            "MigrateTask",
            cpu=256,
            memory_limit_mib=512,
            runtime_platform=ecs.RuntimePlatform(
                cpu_architecture=ecs.CpuArchitecture.ARM64,
                operating_system_family=ecs.OperatingSystemFamily.LINUX,
            ),
        )

        self.migrate_task.add_container(
            "migrate",
            image=ecs.ContainerImage.from_registry(
                "public.ecr.aws/docker/library/busybox"
            ),
            entry_point=["/migrate"],
            secrets={
                env_name: ecs.Secret.from_secrets_manager(self.db.secret, field)
                for env_name, field in DB_SECRET_FIELDS.items()
            },
            logging=ecs.LogDrivers.aws_logs(
                stream_prefix="migrate", log_group=log_group
            ),
        )

        api_repo.grant_pull(self.migrate_task.obtain_execution_role())

        seed_user_secret = secretsmanager.Secret(
            self,
            "SeedUserSecret",
            generate_secret_string=secretsmanager.SecretStringGenerator(
                secret_string_template=json.dumps(
                    {"email": f"demo@{domain_name}", "display_name": "Demo User"}
                ),
                generate_string_key="password",
                password_length=24,
                exclude_punctuation=True,
            ),
            removal_policy=RemovalPolicy.DESTROY,
        )

        self.seed_task = ecs.FargateTaskDefinition(
            self,
            "SeedTask",
            cpu=256,
            memory_limit_mib=512,
            runtime_platform=ecs.RuntimePlatform(
                cpu_architecture=ecs.CpuArchitecture.ARM64,
                operating_system_family=ecs.OperatingSystemFamily.LINUX,
            ),
        )

        self.seed_task.add_container(
            "seed",
            image=ecs.ContainerImage.from_registry(
                "public.ecr.aws/docker/library/busybox"
            ),
            entry_point=["/seed"],
            secrets={
                **{
                    env_name: ecs.Secret.from_secrets_manager(self.db.secret, field)
                    for env_name, field in DB_SECRET_FIELDS.items()
                },
                "SEED_EMAIL": ecs.Secret.from_secrets_manager(
                    seed_user_secret, "email"
                ),
                "SEED_DISPLAY_NAME": ecs.Secret.from_secrets_manager(
                    seed_user_secret, "display_name"
                ),
                "SEED_PASSWORD": ecs.Secret.from_secrets_manager(
                    seed_user_secret, "password"
                ),
            },
            logging=ecs.LogDrivers.aws_logs(stream_prefix="seed", log_group=log_group),
        )

        api_repo.grant_pull(self.seed_task.obtain_execution_role())

        jwt_secret = secretsmanager.Secret(
            self,
            "JwtSecret",
            generate_secret_string=secretsmanager.SecretStringGenerator(
                password_length=48, exclude_punctuation=True
            ),
            removal_policy=RemovalPolicy.DESTROY,
        )

        turnstile_secret = secretsmanager.Secret.from_secret_name_v2(
            self, "TurnstileSecret", "blog/turnstile"
        )

        api_log_group = logs.LogGroup(
            self,
            "ApiLogs",
            retention=logs.RetentionDays.ONE_WEEK,
            removal_policy=RemovalPolicy.DESTROY,
        )

        self.api_task = ecs.FargateTaskDefinition(
            self,
            "ApiTask",
            cpu=256,
            memory_limit_mib=512,
            runtime_platform=ecs.RuntimePlatform(
                cpu_architecture=ecs.CpuArchitecture.ARM64,
                operating_system_family=ecs.OperatingSystemFamily.LINUX,
            ),
        )

        api_container = self.api_task.add_container(
            "api",
            image=ecs.ContainerImage.from_registry(
                "public.ecr.aws/docker/library/busybox"
            ),
            port_mappings=[ecs.PortMapping(container_port=4000)],
            # APP_ENV is overridden to "production" by the deploy workflow.
            environment={
                "PORT": "4000",
                "APP_ENV": "development",
                "TRUST_PROXY": "true",
                "CORS_ALLOWED_ORIGINS": f"https://panel.{domain_name}",
                "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": "http://127.0.0.1:4318/v1/traces",
            },
            secrets={
                **{
                    env_name: ecs.Secret.from_secrets_manager(self.db.secret, field)
                    for env_name, field in DB_SECRET_FIELDS.items()
                },
                "JWT_SECRET": ecs.Secret.from_secrets_manager(jwt_secret),
                "TURNSTILE_SECRET_KEY": ecs.Secret.from_secrets_manager(
                    turnstile_secret
                ),
            },
            logging=ecs.LogDrivers.aws_logs(
                stream_prefix="api", log_group=api_log_group
            ),
        )

        collector = self.api_task.add_container(
            "collector",
            image=ecs.ContainerImage.from_registry(
                "public.ecr.aws/aws-observability/aws-otel-collector:v0.51.0"
            ),
            essential=False,
            environment={
                "AOT_CONFIG_CONTENT": COLLECTOR_CONFIG,
                "AWS_REGION": self.region,
            },
            logging=ecs.LogDrivers.aws_logs(
                stream_prefix="collector", log_group=api_log_group
            ),
        )
        api_container.add_container_dependencies(
            ecs.ContainerDependency(
                container=collector,
                condition=ecs.ContainerDependencyCondition.START,
            )
        )

        self.api_task.add_to_task_role_policy(
            iam.PolicyStatement(
                actions=[
                    "xray:PutTraceSegments",
                    "xray:PutTelemetryRecords",
                    "xray:GetSamplingRules",
                    "xray:GetSamplingTargets",
                    "xray:GetSamplingStatisticSummaries",
                ],
                resources=["*"],
            )
        )

        api_repo.grant_pull(self.api_task.obtain_execution_role())

        alb_sg = ec2.SecurityGroup(
            self, "AlbSg", vpc=self.vpc, description="Load balancer"
        )
        alb_sg.add_ingress_rule(ec2.Peer.any_ipv4(), ec2.Port.tcp(80), "HTTP")
        alb_sg.add_ingress_rule(ec2.Peer.any_ipv4(), ec2.Port.tcp(443), "HTTPS")

        service_sg = ec2.SecurityGroup(
            self, "ApiServiceSg", vpc=self.vpc, description="API service"
        )
        service_sg.add_ingress_rule(
            alb_sg, ec2.Port.tcp(4000), "From the load balancer"
        )
        self.db.connections.allow_default_port_from(service_sg, "API service")

        self.alb = elbv2.ApplicationLoadBalancer(
            self,
            "Alb",
            vpc=self.vpc,
            internet_facing=True,
            security_group=alb_sg,
            vpc_subnets=ec2.SubnetSelection(subnet_type=ec2.SubnetType.PUBLIC),
        )

        zone = route53.HostedZone.from_lookup(self, "Zone", domain_name=domain_name)
        api_domain = f"api.{domain_name}"

        certificate = acm.Certificate(
            self,
            "ApiCertificate",
            domain_name=api_domain,
            validation=acm.CertificateValidation.from_dns(zone),
        )

        self.api_service = ecs.FargateService(
            self,
            "ApiService",
            cluster=self.cluster,
            task_definition=self.api_task,
            desired_count=0,  # the first deploy raises it
            security_groups=[service_sg],
            vpc_subnets=ec2.SubnetSelection(subnet_type=ec2.SubnetType.PUBLIC),
            assign_public_ip=True,
            circuit_breaker=ecs.DeploymentCircuitBreaker(rollback=True),
            min_healthy_percent=100,
            max_healthy_percent=200,
            health_check_grace_period=Duration.seconds(30),
        )

        http_listener = self.alb.add_listener(
            "Https", port=443, certificates=[certificate], open=False
        )
        http_listener.add_targets(
            "Api",
            port=4000,
            protocol=elbv2.ApplicationProtocol.HTTP,
            targets=[self.api_service],
            health_check=elbv2.HealthCheck(
                path="/readyz",
                healthy_http_codes="200",
                interval=Duration.seconds(15),
            ),
            deregistration_delay=Duration.seconds(10),
        )

        self.alb.add_listener(
            "Http",
            port=80,
            open=False,
            default_action=elbv2.ListenerAction.redirect(
                protocol="HTTPS", port="443", permanent=True
            ),
        )

        route53.ARecord(
            self,
            "ApiRecord",
            zone=zone,
            record_name="api",
            target=route53.RecordTarget.from_alias(
                targets.LoadBalancerTarget(self.alb)
            ),
        )

        panel_bucket = s3.Bucket(
            self,
            "PanelBucket",
            block_public_access=s3.BlockPublicAccess.BLOCK_ALL,
            enforce_ssl=True,
            removal_policy=RemovalPolicy.DESTROY,
            auto_delete_objects=True,
        )

        panel_distribution = cloudfront.Distribution(
            self,
            "PanelDistribution",
            domain_names=[f"panel.{domain_name}"],
            certificate=panel_certificate,
            default_root_object="index.html",
            default_behavior=cloudfront.BehaviorOptions(
                origin=origins.S3BucketOrigin.with_origin_access_control(panel_bucket),
                viewer_protocol_policy=cloudfront.ViewerProtocolPolicy.REDIRECT_TO_HTTPS,
            ),
            error_responses=[
                cloudfront.ErrorResponse(
                    http_status=status,
                    response_http_status=200,
                    response_page_path="/index.html",
                    ttl=Duration.seconds(0),
                )
                for status in (403, 404)
            ],
        )

        route53.ARecord(
            self,
            "PanelRecord",
            zone=zone,
            record_name="panel",
            target=route53.RecordTarget.from_alias(
                targets.CloudFrontTarget(panel_distribution)
            ),
        )

        iam.Policy(
            self,
            "DeployPanel",
            roles=[deploy_role],
            statements=[
                iam.PolicyStatement(
                    actions=["s3:ListBucket"],
                    resources=[panel_bucket.bucket_arn],
                ),
                iam.PolicyStatement(
                    actions=["s3:PutObject", "s3:DeleteObject"],
                    resources=[panel_bucket.arn_for_objects("*")],
                ),
                iam.PolicyStatement(
                    actions=["cloudfront:CreateInvalidation"],
                    resources=[
                        (
                            f"arn:aws:cloudfront::{self.account}"
                            f":distribution/{panel_distribution.distribution_id}"
                        )
                    ],
                ),
            ],
        )

        iam.Policy(
            self,
            "DeployRunMigration",
            roles=[deploy_role],
            statements=[
                iam.PolicyStatement(
                    actions=[
                        "ecs:DescribeTaskDefinition",
                        "ecs:RegisterTaskDefinition",
                    ],
                    resources=["*"],
                ),
                iam.PolicyStatement(
                    actions=["ecs:RunTask"],
                    resources=[
                        (
                            f"arn:aws:ecs:{self.region}:{self.account}"
                            f":task-definition/{self.migrate_task.family}:*"
                        ),
                        (
                            f"arn:aws:ecs:{self.region}:{self.account}"
                            f":task-definition/{self.seed_task.family}:*"
                        ),
                    ],
                    conditions={"ArnEquals": {"ecs:cluster": self.cluster.cluster_arn}},
                ),
                iam.PolicyStatement(
                    actions=["ecs:DescribeTasks"],
                    resources=[
                        (
                            f"arn:aws:ecs:{self.region}:{self.account}"
                            f":task/{self.cluster.cluster_name}/*"
                        ),
                    ],
                ),
                iam.PolicyStatement(
                    actions=["iam:PassRole"],
                    resources=[
                        self.migrate_task.obtain_execution_role().role_arn,
                        self.migrate_task.task_role.role_arn,
                    ],
                    conditions={
                        "StringEquals": {
                            "iam:PassedToService": "ecs-tasks.amazonaws.com"
                        }
                    },
                ),
                iam.PolicyStatement(
                    actions=["cloudformation:DescribeStacks"],
                    resources=[self.stack_id],
                ),
            ],
        )

        iam.Policy(
            self,
            "DeployApiService",
            roles=[deploy_role],
            statements=[
                iam.PolicyStatement(
                    actions=["ecs:UpdateService", "ecs:DescribeServices"],
                    resources=[self.api_service.service_arn],
                ),
                iam.PolicyStatement(
                    actions=["iam:PassRole"],
                    resources=[
                        self.api_task.obtain_execution_role().role_arn,
                        self.api_task.task_role.role_arn,
                        self.seed_task.obtain_execution_role().role_arn,
                        self.seed_task.task_role.role_arn,
                    ],
                    conditions={
                        "StringEquals": {
                            "iam:PassedToService": "ecs-tasks.amazonaws.com"
                        }
                    },
                ),
            ],
        )

        CfnOutput(self, "ClusterName", value=self.cluster.cluster_name)
        CfnOutput(self, "MigrateTaskFamily", value=self.migrate_task.family)
        CfnOutput(self, "SeedTaskFamily", value=self.seed_task.family)
        CfnOutput(self, "TaskSecurityGroupId", value=task_sg.security_group_id)
        CfnOutput(
            self,
            "PublicSubnetIds",
            value=",".join(subnet.subnet_id for subnet in self.vpc.public_subnets),
        )
        CfnOutput(self, "ServiceName", value=self.api_service.service_name)
        CfnOutput(self, "ApiTaskFamily", value=self.api_task.family)
        CfnOutput(self, "AlbUrl", value=f"http://{self.alb.load_balancer_dns_name}")
        CfnOutput(self, "ApiUrl", value=f"https://{api_domain}")
        CfnOutput(self, "PanelBucketName", value=panel_bucket.bucket_name)
        CfnOutput(self, "PanelDistributionId", value=panel_distribution.distribution_id)
        CfnOutput(self, "PanelUrl", value=f"https://panel.{domain_name}")
