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

## Highlights

- **Authentication:** short-lived JWT access tokens kept in memory, and rotating, single-use refresh tokens in an httpOnly cookie. Expired tokens are refreshed and the request retried without the user noticing.
- **Typed:** Go structs and an OpenAPI spec on the server. On the client, Zod checks every API response at runtime.
- **Standard error responses:** every API error is an [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) problem details object (`application/problem+json`). Validation errors carry a JSON Pointer to each field (`#/title`).
- **Testing:** Go tests against a real Postgres database, and Vitest + Testing Library for the panel, with coverage.
- **Deployment:** GitHub Actions deploys to AWS with OpenID Connect, so no AWS keys are stored in the repo.
- **Observability:** traces and metrics through OpenTelemetry.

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

