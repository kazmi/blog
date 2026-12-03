from aws_cdk import Stack
from aws_cdk import aws_certificatemanager as acm
from aws_cdk import aws_route53 as route53
from constructs import Construct


class PanelCertStack(Stack):
    """The certificate for the panel. CloudFront only accepts certificates from us-east-1."""

    def __init__(
        self, scope: Construct, construct_id: str, domain_name: str, **kwargs
    ) -> None:
        super().__init__(scope, construct_id, **kwargs)

        zone = route53.HostedZone.from_lookup(self, "Zone", domain_name=domain_name)

        self.certificate = acm.Certificate(
            self,
            "PanelCertificate",
            domain_name=f"panel.{domain_name}",
            validation=acm.CertificateValidation.from_dns(zone),
        )
