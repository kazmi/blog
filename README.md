# Blog

A full-stack blog project, built as a demonstration of my current skills.

## What's in the repo

| Folder                      | What it is                                | Stack                                                                                                |
| --------------------------- | ----------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| [`api/`](api/README.md)     | REST API                                  | Go, chi, Postgres (pgx), golang-migrate, JWT auth, OpenTelemetry                                     |
| [`panel/`](panel/README.md) | Admin site for writing and managing posts | React, TypeScript, Vite, TanStack Router, Query and Table, Tailwind, shadcn/ui, React Hook Form, Zod |
| [`infra/`](infra/README.md) | AWS infrastructure as code                | AWS CDK (Python): ECS Fargate, RDS Postgres, ECR, S3 + CloudFront, Route 53, Secrets Manager         |
| `observability/`            | Local traces and metrics                  | Grafana with the OpenTelemetry LGTM stack                                                            |
| `.github/workflows/`        | CI/CD                                     | GitHub Actions: lint, test and deploy for each part                                                  |

## Architecture

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="infra/architecture-dark.svg">
  <img alt="AWS architecture: the browser loads the panel from CloudFront and S3, and calls the API through a load balancer to ECS Fargate and RDS Postgres. GitHub Actions deploys through an OIDC role." src="infra/architecture-light.svg">
</picture>

- The panel is a static Vite build in a private S3 bucket, served by CloudFront.
- The API runs on ECS Fargate (ARM64) behind a load balancer. Postgres sits in isolated subnets that only the API and migration tasks can reach.
- To keep costs low, there is no NAT gateway. Tasks run in public subnets, and their security group only accepts traffic from the load balancer.
- GitHub Actions deploys through an OIDC role that only `main` can assume.

See [infra/README.md](infra/README.md) for each stack in detail.

## Highlights

- **Authentication:** short-lived JWT access tokens kept in memory, and rotating, single-use refresh tokens in an httpOnly cookie. Expired tokens are refreshed and the request retried without the user noticing.
- **Typed:** Go structs and an OpenAPI spec on the server. On the client, Zod checks every API response at runtime.
- **Standard error responses:** every API error is an [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) problem details object (`application/problem+json`). Validation errors carry a JSON Pointer to each field (`#/title`).
- **Testing:** Go tests against a real Postgres database, and Vitest + Testing Library for the panel, with coverage.
- **Deployment:** GitHub Actions deploys to AWS with OpenID Connect, so no AWS keys are stored in the repo.
- **Observability:** traces and metrics through OpenTelemetry.

| Traces                                                                                             | Metrics                                                                                   |
| -------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| <img src="observability/trace.png" alt="A trace of one API request in Grafana Tempo" height="190"> | <img src="observability/metrics.png" alt="API metrics dashboard in Grafana" height="190"> |

## Running locally

```sh
cp .env.example .env
docker compose up -d postgres otel
```

Then start the [API](api/README.md) and the [panel](panel/README.md) by following their READMEs.

## Roadmap

Planned work and progress are tracked on the [project board](https://github.com/users/kazmi/projects/8). Coming up:

- Caching with Redis
- Background jobs with RabbitMQ and AWS Lambda

