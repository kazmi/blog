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

| Stack          | Contents                                  | Lifetime                              |
|----------------|-------------------------------------------|---------------------------------------|
| `BlogRegistry` | ECR repository for the API image          | Kept. The repository survives destroy |
| `BlogApp`      | Database and ECS service (not added yet)  | Deployed and destroyed as needed      |

The registry is a separate stack so that destroying the app doesn't delete the images the pipeline has pushed. Always name the stack you want to destroy. `cdk destroy --all` would also remove `BlogRegistry` from CloudFormation, and because the repository is retained, deploying the stack again would then fail with "already exists".

### BlogRegistry

An ECR repository named `blog-api`:

- scans images on push;
- keeps the 10 most recent images and expires the rest;
- has a retain policy, so `cdk destroy` leaves the repository and its images in place.

`cdk deploy` prints the repository URI as the `RepoUri` output.

## Project structure

```
infra/
├── app.py                 # CDK app entry point: creates the stacks
├── cdk.json               # tells the CDK CLI how to run the app
├── stacks/
│   └── registry_stack.py  # BlogRegistry: the ECR repository
├── tests/
│   └── unit/              # stack tests (pytest and CDK assertions)
├── ruff.toml              # linter and formatter settings
├── requirements.txt       # CDK library
└── requirements-dev.txt   # test and lint dependencies
```
