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

`cdk bootstrap` creates a small S3 bucket and some IAM roles that CDK needs to deploy. It costs almost nothing, and you leave it in place.

## Stacks

| Stack          | Contents                                                       | Lifetime                              |
|----------------|----------------------------------------------------------------|---------------------------------------|
| `BlogRegistry` | ECR repository for the API image, GitHub deploy role           | Kept. The repository survives destroy |
| `BlogApp`      | Network, database and the migration task (no API service yet)  | Deployed and destroyed as needed      |

The registry is a separate stack so that destroying the app doesn't delete the images the pipeline has pushed. Always name the stack you want to destroy. `cdk destroy --all` would also remove `BlogRegistry` from CloudFormation, and because the repository is retained, deploying the stack again would then fail with "already exists".

### BlogRegistry

An ECR repository named `blog-api`:

- scans images on push;
- keeps the 10 most recent images and expires the rest;
- has a retain policy, so `cdk destroy` leaves the repository and its images in place.

It also holds the GitHub OIDC provider and an IAM role that the `API Deploy` workflow assumes, so the workflow needs no stored access keys. The role trusts only the `main` branch of this repository and can pull and push the `blog-api` repository.

`cdk deploy` prints the repository URI as `RepoUri` and the role's ARN as `DeployRoleArn`.

### BlogApp

The stack is disposable: deploy it for a demo, then destroy it. Everything in it is removed on destroy, including the database (no snapshot is kept) and its secret.

- **Network:** a VPC across two availability zones, each with a public subnet (route to the internet gateway) and an isolated subnet (no route out). There is no NAT gateway. Two zones are the minimum that RDS subnet groups and load balancers accept.
- **Database:** PostgreSQL 18 on a `db.t4g.micro`, single-AZ, 20 GB gp3, encrypted, in the isolated subnets and not publicly accessible. The `blog_admin` credentials are generated into a Secrets Manager secret.
- **Migration task:** an ECS cluster and a Fargate task definition (ARM64, 0.25 vCPU, 512 MB) that runs `/migrate` from the API image. The `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD` and `DB_NAME` variables come from the database secret, and the output goes to a log group that keeps 7 days.
- **Security groups:** the task's group has no inbound rules, and the database accepts connections on its port only from that group.

The task definition holds a placeholder image. The stack doesn't know which API image to run, because that changes with every commit. To migrate, register a new revision of the task definition with the image tag from ECR, then start a task from it. A task started this way runs in the public subnets with a public IP, because the isolated subnets have no route to ECR, Secrets Manager or CloudWatch. For production you would use private subnets with a NAT gateway or VPC endpoints.

`cdk deploy` prints the values needed to start the task: `ClusterName`, `MigrateTaskFamily`, `TaskSecurityGroupId` and `PublicSubnetIds`.

## Project structure

```
infra/
├── app.py                 # CDK app entry point: creates the stacks
├── cdk.json               # tells the CDK CLI how to run the app
├── stacks/
│   ├── app_stack.py       # BlogApp: network, database, migration task
│   └── registry_stack.py  # BlogRegistry: the ECR repository and deploy role
├── tests/
│   └── unit/              # stack tests (pytest and CDK assertions)
├── ruff.toml              # linter and formatter settings
├── requirements.txt       # CDK library
└── requirements-dev.txt   # test and lint dependencies
```
