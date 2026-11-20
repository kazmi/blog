import aws_cdk as core
from aws_cdk import assertions

from stacks.registry_stack import RegistryStack


def test_ecr_repository():
    app = core.App()
    stack = RegistryStack(app, "registry")
    template = assertions.Template.from_stack(stack)

    template.has_resource_properties(
        "AWS::ECR::Repository",
        {
            "RepositoryName": "blog-api",
            "ImageScanningConfiguration": {"ScanOnPush": True},
        },
    )
    template.has_resource("AWS::ECR::Repository", {"DeletionPolicy": "Retain"})
