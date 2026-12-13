# Infrastructure

AWS infrastructure for the blog, written with the [AWS CDK](https://docs.aws.amazon.com/cdk/) in Python.

## Requirements

- Python 3 (the CDK app and its tests)
- Node.js, for the CDK CLI: `npm install -g aws-cdk`
- An AWS account with IAM Identity Center (SSO) set up. Sign in with `aws sso login`

The region comes from your AWS profile (`~/.aws/config`). This project is deployed to `eu-west-1`.

## Commands

Run all commands from the `infra/` directory.

```sh
# One-time setup: create the virtual environment and install dependencies
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt -r requirements-dev.txt

# One-time per account and region: create the CDK bootstrap resources
cdk bootstrap

# Run the tests
pytest

# Lint and format
ruff check .
ruff format .

# Print the CloudFormation template
cdk synth

# Show what a deploy would change
cdk diff

# Create or update a stack
cdk deploy BlogRegistry

# Delete a stack
cdk destroy BlogApp
```

`cdk bootstrap` creates a small S3 bucket and some IAM roles that CDK needs to deploy. It costs almost nothing, and you leave it in place. `BlogPanelCert` is in `us-east-1`, so bootstrap that region too, once: `cdk bootstrap aws://<account-id>/us-east-1`.

## Stacks

| Stack           | Contents                                                                           | Lifetime                              |
|-----------------|------------------------------------------------------------------------------------|---------------------------------------|
| `BlogRegistry`  | ECR repository for the API image, GitHub deploy role                               | Kept. The repository survives destroy |
| `BlogPanelCert` | Certificate for `panel.<domain>`, in `us-east-1`                                   | Kept. Deploy it before `BlogApp`      |
| `BlogApp`       | Network, database, one-off tasks, API service, load balancer, HTTPS, panel hosting | Deployed and destroyed as needed      |

The registry is a separate stack so that destroying the app doesn't delete the images the pipeline has pushed. Always name the stack you want to destroy. `cdk destroy --all` would also remove `BlogRegistry` from CloudFormation, and because the repository is retained, deploying the stack again would then fail with "already exists".

### BlogRegistry

An ECR repository named `blog-api`:

- scans images on push;
- keeps the 10 most recent images and expires the rest;
- has a retain policy, so `cdk destroy` leaves the repository and its images in place.

It also holds the GitHub OIDC provider and an IAM role that the `API Deploy` workflow assumes, so the workflow needs no stored access keys. The role trusts only the `main` branch of this repository and can pull and push the `blog-api` repository.

`cdk deploy` prints the repository URI as `RepoUri` and the role's ARN as `DeployRoleArn`.

### BlogPanelCert

An ACM certificate for `panel.<domain>`, validated through the Route 53 zone. CloudFront only accepts certificates from `us-east-1`, so it can't live in `BlogApp`, which is in `eu-west-1`. Both stacks set `cross_region_references`, and CDK passes the certificate to `BlogApp`. Deploy this stack first.

### BlogApp

The stack is disposable: deploy it for a demo, then destroy it. Everything in it is removed on destroy, including the database (no snapshot is kept) and its secrets. The domain and its hosted zone live outside the stack (see [Domain and HTTPS](#domain-and-https)).

- **Network:** a VPC across two availability zones, each with a public subnet (route to the internet gateway) and an isolated subnet (no route out). There is no NAT gateway. Two zones are the minimum that RDS subnet groups and load balancers accept.
- **Database:** PostgreSQL 18 on a `db.t4g.micro`, single-AZ, 20 GB gp3, encrypted, in the isolated subnets and not publicly accessible. The `blog_admin` credentials are generated into a Secrets Manager secret.
- **Cluster and one-off tasks:** an ECS cluster and two Fargate task definitions (ARM64, 0.25 vCPU, 512 MB). `MigrateTask` runs `/migrate` and `SeedTask` runs `/seed`, both from the API image. The `DB_*` variables come from the database secret. `SeedTask` also reads `SEED_EMAIL`, `SEED_DISPLAY_NAME` and `SEED_PASSWORD` from a generated `SeedUserSecret`. Their output goes to a log group that keeps 7 days.
- **API service:** a Fargate task definition (`ApiTask`, same size) and a service that runs `/api` on port 4000. `JWT_SECRET` comes from a generated `JwtSecret`. `TURNSTILE_SECRET_KEY` comes from `blog/turnstile`, which is created outside the stack (see Deploying), so `cdk destroy` keeps it. `CORS_ALLOWED_ORIGINS` is `https://panel.<domain>`, the origin the panel is served from. The service uses a deployment circuit breaker that rolls back a failed deployment.
- **Load balancer:** an internet-facing ALB. The HTTPS listener (443) uses an ACM certificate and forwards to the service. The HTTP listener (80) redirects to HTTPS. The target group checks `/readyz`.
- **DNS:** an alias record `api.<domain>` points at the ALB.
- **Security groups:** the one-off tasks' group has no inbound rules. The ALB accepts 80 and 443 from anywhere. The service accepts port 4000 only from the ALB. The database accepts its port only from the task and service groups.
- **Panel hosting:** a private S3 bucket behind a CloudFront distribution at `panel.<domain>`, using the certificate from `BlogPanelCert`. CloudFront reads the bucket through origin access control, redirects HTTP to HTTPS, and serves `index.html` when a path isn't a file (such as `/login`), so page reloads work. An alias record `panel.<domain>` points at the distribution. The bucket and its files are removed on destroy, and it starts empty until the panel is uploaded.
- **Deploy permissions:** the GitHub deploy role can register task definitions, run the one-off tasks, update the API service, read the stack outputs, upload to the panel bucket and invalidate the distribution.

The task definitions hold a placeholder image. The stack doesn't know which API image to run, because that changes with every commit. The `API Deploy` workflow registers a revision with the real image and updates the service. The one-off tasks run in the public subnets with a public IP, because the isolated subnets have no route to ECR, Secrets Manager or CloudWatch. For production you would use private subnets with a NAT gateway or VPC endpoints.

`cdk deploy` prints these outputs, which the workflows read: `ClusterName`, `MigrateTaskFamily`, `SeedTaskFamily`, `TaskSecurityGroupId`, `PublicSubnetIds`, `ServiceName`, `ApiTaskFamily`, `AlbUrl`, `ApiUrl`, `PanelBucketName`, `PanelDistributionId` and `PanelUrl`.

### Domain and HTTPS

The API is served at `https://api.<domain>`. The domain comes from the CDK context value `domain_name` (default `mydemo.blog`). Override it with `cdk deploy BlogApp -c domain_name=example.com`.

The domain and its Route 53 public hosted zone are created by hand and are not part of any stack, so `cdk destroy` leaves them in place. One-time setup:

1. Register the domain with any registrar.
2. Create a public hosted zone for it in Route 53.
3. At the registrar, set the domain's nameservers to the four Route 53 ones.

The stack looks the zone up, so the stack needs an account and region (`env`). It then creates the certificate, validates it through the zone and adds the `api` alias record. Alias records follow the load balancer, so the name keeps working after a destroy and redeploy.

The panel is served at `https://panel.<domain>`, the same way. The panel and the API must stay on the same site (`<domain>`), or the browser drops the `SameSite=Strict` refresh cookie. The API allows the panel's origin through `CORS_ALLOWED_ORIGINS`.

### Deploying

1. Create the Turnstile keys, once per account. Add a Cloudflare Turnstile widget for `panel.<domain>`. Store its secret key as plain text in Secrets Manager as `blog/turnstile`, in the stack's region, and set its site key as the repository variable `TURNSTILE_SITE_KEY`. API tasks don't start without the secret, and the Panel Deploy workflow fails without the site key.
2. `cdk deploy BlogPanelCert BlogApp`. A new CloudFront distribution takes several minutes to create.
3. Run the `API Deploy` workflow. A CDK deploy leaves the service with no tasks (desired count 0) and the placeholder image, and the workflow puts the real image and `APP_ENV=production` in place.
4. Run the `Seed` workflow with an image tag that contains `/seed`, to create the demo user. Read its password in Secrets Manager (`SeedUserSecret`).
5. Run the `Panel Deploy` workflow. It builds the panel, uploads it to the bucket and clears the CDN cache. Then open `https://panel.<domain>` and sign in.

Set the repository variable `DEPLOY_ENABLED` to `false` before `cdk destroy BlogApp`, so a push to `main` doesn't try to deploy the API or the panel into a missing stack.

## Project structure

```
infra/
├── app.py                 # CDK app entry point: creates the stacks
├── cdk.json               # tells the CDK CLI how to run the app
├── stacks/
│   ├── app_stack.py       # BlogApp: network, database, tasks, API service, ALB, DNS, panel hosting
│   ├── panel_cert_stack.py # BlogPanelCert: the panel's certificate, in us-east-1
│   └── registry_stack.py  # BlogRegistry: the ECR repository and deploy role
├── tests/
│   └── unit/              # stack tests (pytest and CDK assertions)
├── ruff.toml              # linter and formatter settings
├── requirements.txt       # CDK library
└── requirements-dev.txt   # test and lint dependencies
```
