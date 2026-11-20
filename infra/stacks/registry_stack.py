from aws_cdk import (
    CfnOutput,
    RemovalPolicy,
    Stack,
)
from aws_cdk import aws_ecr as ecr
from aws_cdk import aws_iam as iam
from constructs import Construct

GITHUB_OIDC_HOST = "token.actions.githubusercontent.com"
GITHUB_REPO = "kazmi@948668/blog@1452590639"


class RegistryStack(Stack):
    def __init__(self, scope: Construct, construct_id: str, **kwargs) -> None:
        super().__init__(scope, construct_id, **kwargs)

        self.repo = ecr.Repository(
            self,
            "ApiRepo",
            repository_name="blog-api",
            image_scan_on_push=True,
            removal_policy=RemovalPolicy.RETAIN,
            lifecycle_rules=[ecr.LifecycleRule(max_image_count=10)],
        )

        github_provider = iam.OpenIdConnectProvider(
            self,
            "GithubOidcProvider",
            url=f"https://{GITHUB_OIDC_HOST}",
            client_ids=["sts.amazonaws.com"],
        )

        self.deploy_role = iam.Role(
            self,
            "GithubDeployRole",
            assumed_by=iam.OpenIdConnectPrincipal(
                github_provider,
                conditions={
                    "StringEquals": {
                        f"{GITHUB_OIDC_HOST}:aud": "sts.amazonaws.com",
                        f"{GITHUB_OIDC_HOST}:sub": f"repo:{GITHUB_REPO}:ref:refs/heads/main",
                    }
                },
            ),
        )

        self.repo.grant_pull_push(self.deploy_role)

        CfnOutput(self, "RepoUri", value=self.repo.repository_uri)
        CfnOutput(self, "DeployRoleArn", value=self.deploy_role.role_arn)
