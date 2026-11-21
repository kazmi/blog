import aws_cdk as core
import pytest
from aws_cdk.assertions import Match, Template

from stacks.app_stack import AppStack


@pytest.fixture(scope="module")
def template() -> Template:
    app = core.App()
    stack = AppStack(app, "app")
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
    template.resource_count_is("AWS::SecretsManager::Secret", 1)
    template.has_resource_properties(
        "AWS::SecretsManager::Secret",
        {
            "GenerateSecretString": {
                "SecretStringTemplate": Match.string_like_regexp("blog_admin"),
            }
        },
    )


def test_secrets_are_deleted_with_the_stack(template):
    secrets = template.find_resources("AWS::SecretsManager::Secret")
    for logical_id, secret in secrets.items():
        assert secret.get("DeletionPolicy") != "Retain", logical_id


def test_database_security_group_has_no_ingress(template):
    template.resource_count_is("AWS::EC2::SecurityGroup", 1)
    template.has_resource_properties(
        "AWS::EC2::SecurityGroup",
        {"SecurityGroupIngress": Match.absent()},
    )
    template.resource_count_is("AWS::EC2::SecurityGroupIngress", 0)
