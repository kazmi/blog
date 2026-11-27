#!/usr/bin/env python3
import os

import aws_cdk as cdk

from stacks.app_stack import AppStack
from stacks.registry_stack import RegistryStack

app = cdk.App()

env = cdk.Environment(
    account=os.getenv("CDK_DEFAULT_ACCOUNT"), region=os.getenv("CDK_DEFAULT_REGION")
)

domain_name = app.node.try_get_context("domain_name") or "mydemo.blog"

registry = RegistryStack(app, "BlogRegistry", env=env)
AppStack(
    app, "BlogApp", env=env, deploy_role=registry.deploy_role, domain_name=domain_name
)

app.synth()
