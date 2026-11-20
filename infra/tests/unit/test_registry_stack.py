import aws_cdk as core
import pytest
from aws_cdk.assertions import Match, Template

from stacks.registry_stack import RegistryStack

OIDC_HOST = "token.actions.githubusercontent.com"


@pytest.fixture(scope="module")
def template() -> Template:
    app = core.App()
    stack = RegistryStack(app, "registry")
    return Template.from_stack(stack)


def test_ecr_repository(template):
    template.has_resource_properties(
        "AWS::ECR::Repository",
        {
            "RepositoryName": "blog-api",
            "ImageScanningConfiguration": {"ScanOnPush": True},
        },
    )
    template.has_resource("AWS::ECR::Repository", {"DeletionPolicy": "Retain"})


def test_deploy_role_trusts_only_main_branch(template):
    template.has_resource_properties(
        "AWS::IAM::Role",
        {
            "AssumeRolePolicyDocument": {
                "Statement": [
                    {
                        "Effect": "Allow",
                        "Action": "sts:AssumeRoleWithWebIdentity",
                        "Principal": {"Federated": Match.any_value()},
                        "Condition": {
                            "StringEquals": {
                                f"{OIDC_HOST}:aud": "sts.amazonaws.com",
                                f"{OIDC_HOST}:sub": "repo:kazmi@948668/blog@1452590639:ref:refs/heads/main",
                            }
                        },
                    }
                ],
            }
        },
    )


def test_deploy_role_can_push_to_ecr(template):
    template.has_resource_properties(
        "AWS::IAM::Policy",
        {
            "PolicyDocument": {
                "Statement": Match.array_with(
                    [
                        Match.object_like(
                            {"Action": Match.array_with(["ecr:PutImage"])}
                        ),
                        Match.object_like(
                            {"Action": "ecr:GetAuthorizationToken", "Resource": "*"}
                        ),
                    ]
                )
            }
        },
    )


def test_outputs(template):
    template.has_output("RepoUri", {})
    template.has_output("DeployRoleArn", {})
