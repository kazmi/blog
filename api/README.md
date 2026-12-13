# API

Backend REST API for the blog, written in Go.

## Requirements

- Go 1.27 or later
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI, to create and undo migrations (`brew install golang-migrate`)

## Commands

Run all commands from the `api/` directory.

```sh
# Start the server (default port 4000)
make run

# Start on another port
PORT=8080 make run

# Build the binary to bin/api
make build

# Run the tests (with the race detector)
make test

# Run the linter
make lint

# Run the tests with coverage
go test -cover ./...

# Format, vet and tidy dependencies
gofmt -l .
go vet ./...
go mod tidy
```

The `Makefile` also has `migrate-up`, `migrate-down` and `seed`; see [Migrations](#migrations), [Seeding](#seeding) and [Testing](#testing).

## Endpoints

| Method | Path               | Description                                                              |
|--------|--------------------|--------------------------------------------------------------------------|
| GET    | `/healthz`         | Liveness check. Returns 200 while the process is running                 |
| GET    | `/readyz`          | Readiness check. Returns 200 if the database responds, else 503          |
| POST   | `/v1/auth/login`   | Exchange an email and password for an access token and a refresh cookie  |
| POST   | `/v1/auth/refresh` | Exchange the refresh cookie for a new access token and a new cookie      |
| POST   | `/v1/auth/logout`  | Revoke the refresh token and clear the cookie                            |
| GET    | `/v1/me`           | Return the current user. Needs `Authorization: Bearer <token>`           |

Try them:

```sh
curl -i localhost:4000/healthz
curl -i localhost:4000/readyz
```

`/healthz` never touches the database, so a database outage doesn't make the API look dead. `/readyz` pings the database with a 2-second timeout.

## API documentation

[`openapi.yml`](openapi.yml) is the API's contract, written in OpenAPI 3.0. It describes each endpoint's request, responses and errors. The panel generates its TypeScript types from it (see the [panel README](../panel/README.md#api-types)).

Edit `openapi.yml` when an endpoint, a field or an error changes. Then run `npm run gen:api` in `panel/` to update the panel's types.

## Authentication

Login returns a short-lived access token (15 minutes) in the JSON body and sets a refresh token (7 days) in an `HttpOnly`, `SameSite=Strict` cookie scoped to `/v1/auth`. The cookie is `Secure` when `APP_ENV` is `production`. Send the access token as `Authorization: Bearer <token>`.

Call `POST /v1/auth/refresh` before the access token expires. Each refresh token works once: the response contains a new access token and a new cookie, and the old token is revoked. An unknown, expired or reused token returns 401.

`POST /v1/auth/logout` revokes the refresh token and clears the cookie. It returns 204 even if the token is missing or already invalid. An access token issued before logout still works until it expires (at most 15 minutes), because access tokens are stateless.

Only a SHA-256 hash of each refresh token is stored. Two tabs that refresh at the same moment with the same cookie race, and the second request gets a 401.

Login also requires a Cloudflare Turnstile token in `turnstile_token`, which the API verifies before checking the password. In production the token comes from the widget on the panel's login page, so password login works only through the panel. Locally, `TURNSTILE_SECRET_KEY` is Cloudflare's always-pass test secret, which accepts any token, such as the test widget's `XXXX.DUMMY.TOKEN.XXXX`.

```sh
# -c saves the refresh cookie, -b sends it back
curl -i -c jar.txt -X POST localhost:4000/v1/auth/login \
  -d '{"email":"you@example.com","password":"...","turnstile_token":"XXXX.DUMMY.TOKEN.XXXX"}'
curl -i -b jar.txt -c jar.txt -X POST localhost:4000/v1/auth/refresh
curl -i -b jar.txt -c jar.txt -X POST localhost:4000/v1/auth/logout
```

## Error responses

Errors follow [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) (problem details) and are sent with `Content-Type: application/problem+json`. Successful responses are plain JSON with no envelope.

| Member     | Description                                                       |
|------------|-------------------------------------------------------------------|
| `type`     | Identifies the kind of problem. `about:blank` unless stated below |
| `title`    | The standard HTTP status phrase                                   |
| `status`   | The HTTP status code                                              |
| `detail`   | An explanation specific to this request                           |
| `instance` | The request path                                                  |
| `errors`   | Field-level problems, only for validation errors (see below)      |

Unknown routes return 404:

```sh
curl -i localhost:4000/nope
```

```json
{
  "type": "about:blank",
  "title": "Not Found",
  "status": 404,
  "detail": "The requested resource could not be found.",
  "instance": "/nope"
}
```

A wrong method returns 405 with an `Allow` header listing the supported methods:

```sh
curl -i -X DELETE localhost:4000/healthz
```

```json
{
  "type": "about:blank",
  "title": "Method Not Allowed",
  "status": 405,
  "detail": "DELETE is not supported on /healthz",
  "instance": "/healthz"
}
```

A request body that can't be read returns 400, and `detail` describes the problem. For example, a body with an unknown field:

```json
{
  "type": "about:blank",
  "title": "Bad Request",
  "status": 400,
  "detail": "body contains unknown key \"nope\"",
  "instance": "/v1/example"
}
```

Request bodies must be a single JSON value of at most 1 MB. Empty, malformed, mistyped, oversized and multi-value bodies, and unknown fields, are all rejected with 400.

Server errors return 500 with a generic `detail`. The underlying error is written to the log and is never included in the response.

`/readyz` returns 503 when the database can't be reached. The `detail` is generic here too, because connection errors can contain host and database names.

```json
{
  "type": "about:blank",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "The service is not ready to handle requests.",
  "instance": "/readyz"
}
```

### Validation errors

A request body that is valid JSON but contains invalid values returns 422. The `errors` member lists each problem with a `pointer` to the field in the request body (a JSON Pointer in URI fragment form, such as `#/email`) and a `detail` message.

```sh
curl -i -X POST localhost:4000/v1/auth/login -d '{"email":"","password":""}'
```

```json
{
  "type": "https://github.com/kazmi/blog/blob/main/api/README.md#validation-errors",
  "title": "Unprocessable Entity",
  "status": 422,
  "detail": "Validation errors",
  "instance": "/v1/auth/login",
  "errors": [
    { "pointer": "#/email", "detail": "must be provided" },
    { "pointer": "#/password", "detail": "must be provided" },
    { "pointer": "#/turnstile_token", "detail": "must be provided" }
  ]
}
```

## Configuration

The API is configured with environment variables.

| Variable               | Default       | Description                                                                                       |
|------------------------|---------------|---------------------------------------------------------------------------------------------------|
| `PORT`                 | `4000`        | API server port (1-65535)                                                                         |
| `APP_ENV`              | `development` | Environment (`development`/`production`)                                                          |
| `DATABASE_URL`         | none          | Postgres connection string. Takes precedence over the `DB_*` parts                                |
| `DB_HOST`              | none          | Database host. Required if `DATABASE_URL` is not set                                              |
| `DB_PORT`              | `5432`        | Database port                                                                                     |
| `DB_USER`              | none          | Database user. Required if `DATABASE_URL` is not set                                              |
| `DB_PASSWORD`          | none          | Database password. Required if `DATABASE_URL` is not set                                          |
| `DB_NAME`              | none          | Database name. Required if `DATABASE_URL` is not set                                              |
| `DB_SSLMODE`           | `require`     | Postgres `sslmode`, for example `disable` for a local database                                    |
| `JWT_SECRET`           | none          | Token signing secret, 32+ bytes. **Required**                                                     |
| `TURNSTILE_SECRET_KEY` | none          | Cloudflare Turnstile secret key, used to verify login tokens. **Required**                        |
| `CORS_ALLOWED_ORIGINS` | none          | Browser origins allowed to call the API, comma-separated. See [CORS](#cross-origin-requests-cors) |

The database is configured with either `DATABASE_URL` or the `DB_*` parts. `DATABASE_URL` looks like `postgresql://user:password@host:5432/dbname`. The parts form exists for platforms that inject credentials as separate variables, such as ECS with Secrets Manager. Special characters in the password are escaped for you. The API exits at startup if neither form is complete, or if the database can't be reached within 5 seconds. When using the Compose database, the user, password and database name must match the root `.env`.

`JWT_SECRET` is the key that signs access tokens. Generate one with `openssl rand -base64 48`. The API exits at startup if it is missing or shorter than 32 bytes. Use a different secret in each environment, because anyone who has it can create valid tokens.

`TURNSTILE_SECRET_KEY` is the secret key of the Cloudflare Turnstile widget. The API exits at startup if it is missing. For local development and tests, use Cloudflare's test secret `1x0000000000000000000000000000000AA` (always passes) or `2x0000000000000000000000000000000AA` (always fails).

### Cross-origin requests (CORS)

The panel is served from its own origin (`https://panel.mydemo.blog`), so a browser only lets it call the API if the API allows that origin. Set `CORS_ALLOWED_ORIGINS` to the allowed origins, separated by commas, for example `https://panel.mydemo.blog`. An origin is the scheme and host with no path or trailing slash, and it must match exactly. Spaces around the commas are not trimmed.

For a request from an allowed origin, the API adds `Access-Control-Allow-Origin`, `Access-Control-Allow-Credentials` (so the refresh cookie is stored and sent) and `Access-Control-Expose-Headers: X-Trace-ID`. It also answers the browser's preflight (`OPTIONS`) request itself, with a 204 and the allowed methods and headers (`Authorization`, `Content-Type`, `traceparent` and `tracestate`). The CORS middleware runs before the rate limiter and authentication, so a preflight needs no token and isn't rate limited, and error responses such as 401 and 429 carry the CORS headers too.

Requests from any other origin, and requests with no `Origin` header, get no CORS headers. With the variable unset, no origin is allowed. You don't need it for local development, because the panel's dev server proxies `/v1` to the API, so both share one origin.

For local development, copy the example file and edit it:

```sh
cp .env.example .env
```

On startup the API loads `.env` if it exists. Variables already set in the environment take precedence over the file. In production there is no `.env` file, and the variables come from the environment.

## Metrics

The API pushes metrics over OTLP/HTTP to an OpenTelemetry Collector.

| Metric                         | Description                                                      |
|--------------------------------|------------------------------------------------------------------|
| `http.server.request.duration` | Request duration in seconds, as a histogram. Its count is the request rate |
| `http.server.active_requests`  | Requests in flight                                               |
| `db.client.connection.count`   | Pool connections by state (`used` or `idle`)                     |
| `db.client.connection.max`     | Maximum pool size                                                |
| `db.client.connection.waits`   | Acquires that had to wait for a connection                       |
| `db.client.connection.wait.duration` | Time spent waiting for a connection, in seconds            |
| `auth.login.attempts`          | Login attempts, labelled `outcome` (`success` or `failure`)      |

Go runtime metrics (goroutines, memory and GC settings) are exported too.

Durations are labelled by `http.request.method`, `http.route` (the route pattern, or `unmatched` for 404 and 405) and `http.response.status_code`. Keep labels to a small fixed set: never use a user, email, ID, IP or raw URL. `/healthz` and `/readyz` aren't recorded. Requests rejected by the rate limiter are recorded as 429s.

Export is configured with the standard `OTEL_*` variables, which the SDK reads itself:

| Variable                      | Description                                                                  |
|-------------------------------|------------------------------------------------------------------------------|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Collector address, such as `http://localhost:4318`. Metrics and traces aren't exported if unset |
| `OTEL_SERVICE_NAME`           | Defaults to `blog-api`                                                       |
| `OTEL_RESOURCE_ATTRIBUTES`    | For example `deployment.environment.name=production,service.version=<sha>`   |
| `OTEL_METRIC_EXPORT_INTERVAL` | In milliseconds, default `60000`                                             |

An unreachable collector only logs errors in the background. Pending metrics are flushed on shutdown.

To try it locally, start the `otel` service (a collector, Prometheus and Grafana), set `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318` in `.env`, and start the API:

```sh
# From the repository root
docker compose up -d otel

# From api/
make run
```

Open Grafana at `http://localhost:3000`. The *Blog API* dashboard (`observability/grafana/dashboards/api-http.json`) shows the request rate, error rate, and p50 and p95 latency per route, and the connection pool usage. To write your own queries, use Explore with the Prometheus data source. Dots in metric names become underscores:

```
# Rate
sum by (http_route) (rate(http_server_request_duration_seconds_count[1m]))

# Errors (share of 5xx)
sum(rate(http_server_request_duration_seconds_count{http_response_status_code=~"5.."}[1m]))
/ sum(rate(http_server_request_duration_seconds_count[1m]))

# Duration (p95)
histogram_quantile(0.95, sum by (le, http_route) (rate(http_server_request_duration_seconds_bucket[1m])))
```

## Tracing

The API sends traces over OTLP/HTTP to the same collector as the metrics, using the same `OTEL_EXPORTER_OTLP_ENDPOINT`. With no endpoint set, spans are created but not exported, and no collector is needed.

Every request creates a server span named from the method and the route pattern, for example `GET /v1/me`. Requests that match no route are named `GET unmatched`. A span records the method, route, path (without the query string) and status code. Responses with a 5xx status mark the span as an error, and a recovered panic is recorded on it as an `exception` event with its stack trace. `/healthz` and `/readyz` create no spans. No span contains a request body, an `Authorization` header or a cookie.

Each database query is a child span (for example `query SELECT`) with the SQL text in `db.query.text`. Parameter values are never recorded. The password check in login has its own `bcrypt compare` span.

The API reads the `traceparent` header, so a caller's trace continues through the API.

### Finding a request

Each response carries an `X-Trace-ID` header, and every log line written while handling a request has `trace_id` and `span_id` fields. Quote the header when reporting a problem, then:

- In Grafana (`http://localhost:3000`), open Explore, choose **Tempo**, open the **Trace ID** tab and paste the ID.
- To find the log lines, search the output for the same ID.

### Sampling

Every request is sampled by default. To sample a fraction instead, set `OTEL_TRACES_SAMPLER` and `OTEL_TRACES_SAMPLER_ARG`:

```
OTEL_TRACES_SAMPLER=parentbased_traceidratio
OTEL_TRACES_SAMPLER_ARG=0.1
```

`OTEL_BSP_SCHEDULE_DELAY` sets how often finished spans are sent, in milliseconds (default `5000`).

## Migrations

The database schema is managed with [golang-migrate](https://github.com/golang-migrate/migrate). Migrations are numbered pairs of SQL files in `migrations/`, such as `000001_create_users_table.up.sql` and `000001_create_users_table.down.sql`.

The `down` files are for local development, to undo and redo a migration while you work on it. Once a migration has been merged, don't edit it. Fix mistakes with a new migration. A `down` migration that drops a table also deletes its data, so don't rely on it in production.

Apply all pending migrations to the Compose database:

```sh
# From the repository root: start Postgres
docker compose up -d postgres

# From api/
make migrate-up
```

`make migrate-up` runs `cmd/migrate`, the same command the Docker image ships as `/migrate`. It embeds the SQL files and applies all pending migrations to the database from `DATABASE_URL` or the `DB_*` parts, read from `.env` or the environment. It logs `migrations applied` or `migrations: no change`, and exits with a non-zero status on failure. The golang-migrate CLI isn't needed for this, which is also why a deployed environment can migrate without it.

The CLI is still used for `make migrate-down` and `migrate create`. It only understands `DATABASE_URL`, so keep that set in `.env` for `migrate-down`.

Undo the most recent migration:

```sh
make migrate-down
```

This runs `down 1`, so only one migration is undone. To start again from a clean local database, run `docker compose down -v` from the repository root, which deletes the Postgres volume, then apply the migrations again.

Create a new migration:

```sh
migrate create -seq -ext=.sql -dir=./migrations create_posts_table
```

This creates an empty `up` and `down` file with the next sequence number.

## Seeding

The API has a single author, and no registration endpoint. The `seed` command creates that account. Run it once after applying the migrations:

```sh
make seed
```

It reads these variables, from `.env` or the environment:

| Variable            | Description                                                |
|---------------------|------------------------------------------------------------|
| `DATABASE_URL`      | Postgres connection string, or the `DB_*` parts            |
| `SEED_EMAIL`        | The author's email address, a plain address with no name   |
| `SEED_PASSWORD`     | The author's password, at most 72 bytes (the bcrypt limit) |
| `SEED_DISPLAY_NAME` | The name shown on posts                                    |

`.env.example` contains placeholder values. Replace them with your own before running the command.

The password is stored as a bcrypt hash, and the command never prints it. Emails are unique regardless of case. If a user with that email already exists, the command fails with an error and changes nothing.

## Testing

```sh
make test
```

This runs `go test -race ./...`. Most tests need nothing else. The integration tests, which cover the `users` model and the seed command, run against a real Postgres and need `TEST_DATABASE_URL`:

```sh
# From the repository root: start Postgres
docker compose up -d postgres

# From api/: the Makefile loads .env, which sets TEST_DATABASE_URL
make test
```

Each integration test creates its own throwaway database (`test_<random>`) on the server that `TEST_DATABASE_URL` points to, applies the migrations to it, and drops it when the test finishes. Your development database is never touched, and tests don't depend on each other. The user in the URL needs permission to create databases, which the Compose user has.

If `TEST_DATABASE_URL` is not set, the integration tests are skipped. Running `go test` directly does not read `.env`, so the integration tests are skipped unless you export the variable yourself:

```sh
set -a; source .env; set +a
go test ./...
```

Skipped tests still report as passing. To see which ones were skipped, run `go test -v ./...` and look for `SKIP`.

In CI, the workflow starts a Postgres service container and sets `TEST_DATABASE_URL`. If the variable is missing there, the integration tests fail and don't skip.

## Project structure

```
api/
├── bin/                           # compiled binaries (build output, git-ignored)
├── cmd/
│   ├── api/                       # application entrypoint, routes and handlers
│   ├── migrate/                   # command that applies the migrations
│   └── seed/                      # command that creates the author account
├── internal/
│   ├── auth/                      # password hashing and JWT tokens
│   ├── data/                      # database models (users)
│   ├── dbconfig/                  # builds the database connection string from the environment
│   ├── telemetry/                 # OpenTelemetry setup for metrics export
│   └── testdb/                    # throwaway Postgres databases for tests
├── migrations/                    # SQL migration files (up/down pairs), embedded by migrations.go
├── remote/                        # production server config and setup scripts (empty for now)
├── openapi.yml                    # OpenAPI spec: the API's contract and the source of its docs
├── go.mod                         # module: github.com/kazmi/blog/api
├── go.sum
├── Makefile                       # build, run, test, lint and migration commands
├── .env.example                   # template for local environment variables
├── .gitignore
└── README.md
```

### Directory purposes

- **`bin/`** holds compiled binaries, for example from `go build -o bin/api ./cmd/api`. It is build output and is git-ignored.
- **`cmd/api/`** contains the application-specific code for the API: loading configuration, running the server, reading and writing HTTP requests, routing and, later, authentication.
- **`cmd/migrate/`** is a separate command that applies the migrations. See [Migrations](#migrations).
- **`cmd/seed/`** is a separate command that creates the author account. See [Seeding](#seeding).
- **`internal/`** contains ancillary packages used by the API: database access, data validation, sending emails and so on. Basically, any code that isn't application-specific and can potentially be reused lives here. Currently: `auth` (password hashing and JWT tokens), `data` (database models), `dbconfig` (the database connection string, shared by all three commands), `telemetry` (OpenTelemetry setup and the trace-aware log handler, see [Metrics](#metrics) and [Tracing](#tracing)) and `testdb` (the test database helper). The commands in `cmd/` import packages from `internal`, never the other way around. Go also forbids importing `internal` packages from outside this module.
- **`migrations/`** contains the SQL migration files for the database. See [Migrations](#migrations).
- **`remote/`** contains configuration files and setup scripts for the production server.
