#!/usr/bin/env python3
import os

import aws_cdk as cdk

from stacks.app_stack import AppStack
from stacks.registry_stack import RegistryStack

app = cdk.App()
RegistryStack(
    app,
    "BlogRegistry",
    # Deploy to the account and region of the current AWS CLI session.
    env=cdk.Environment(
        account=os.getenv("CDK_DEFAULT_ACCOUNT"), region=os.getenv("CDK_DEFAULT_REGION")
    ),
)
AppStack(
    app,
    "BlogApp",
    env=cdk.Environment(
        account=os.getenv("CDK_DEFAULT_ACCOUNT"), region=os.getenv("CDK_DEFAULT_REGION")
    ),
)

app.synth()
