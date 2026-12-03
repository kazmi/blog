import aws_cdk as core
from aws_cdk.assertions import Template

from stacks.panel_cert_stack import PanelCertStack


def test_certificate_is_for_the_panel_domain():
    app = core.App()
    env = core.Environment(account="123456789012", region="us-east-1")
    stack = PanelCertStack(app, "panel-cert", env=env, domain_name="example.com")

    template = Template.from_stack(stack)

    template.has_resource_properties(
        "AWS::CertificateManager::Certificate",
        {"DomainName": "panel.example.com", "ValidationMethod": "DNS"},
    )
