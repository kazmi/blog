#!/usr/bin/env python3
import os

import aws_cdk as cdk

from stacks.app_stack import AppStack
from stacks.panel_cert_stack import PanelCertStack
from stacks.registry_stack import RegistryStack

app = cdk.App()

env = cdk.Environment(
    account=os.getenv("CDK_DEFAULT_ACCOUNT"), region=os.getenv("CDK_DEFAULT_REGION")
)

domain_name = app.node.try_get_context("domain_name") or "mydemo.blog"

registry = RegistryStack(app, "BlogRegistry", env=env)

cert_env = cdk.Environment(account=os.getenv("CDK_DEFAULT_ACCOUNT"), region="us-east-1")

panel_cert = PanelCertStack(
    app,
    "BlogPanelCert",
    env=cert_env,
    domain_name=domain_name,
    cross_region_references=True,
)

AppStack(
    app,
    "BlogApp",
    env=env,
    deploy_role=registry.deploy_role,
    domain_name=domain_name,
    panel_certificate=panel_cert.certificate,
    cross_region_references=True,
)

app.synth()
