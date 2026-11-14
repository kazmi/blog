# API

Backend REST API for the blog, written in Go.

## Requirements

- Go 1.27 or later

## Commands

Run all commands from the `api/` directory.

```sh
# Start the server (default port 4000)
go run ./cmd/api

# Start on another port
PORT=8080 go run ./cmd/api

# Run the tests
go test ./...

# Run the tests with coverage
go test -cover ./...

# Format, vet and tidy dependencies
gofmt -l .
go vet ./...
go mod tidy
```

## Endpoints

| Method | Path       | Description                                                     |
|--------|------------|-----------------------------------------------------------------|
| GET    | `/healthz` | Liveness check. Returns 200 while the process is running        |
| GET    | `/readyz`  | Readiness check. Returns 200 if the database responds, else 503 |

Try them:

```sh
curl -i localhost:4000/healthz
curl -i localhost:4000/readyz
```

`/healthz` never touches the database, so a database outage doesn't make the API look dead. `/readyz` pings the database with a 2-second timeout.

## Error responses

Errors follow [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) (problem details) and are sent with `Content-Type: application/problem+json`. Successful responses are plain JSON with no envelope.

| Member     | Description                                                       |
|------------|-------------------------------------------------------------------|
| `type`     | Identifies the kind of problem. Currently always `about:blank`    |
| `title`    | The standard HTTP status phrase                                   |
| `status`   | The HTTP status code                                              |
| `detail`   | An explanation specific to this request                           |
| `instance` | The request path                                                  |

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

## Configuration

The API is configured with environment variables.

| Variable       | Default       | Description                                          |
|----------------|---------------|------------------------------------------------------|
| `PORT`         | `4000`        | API server port (1-65535)                            |
| `APP_ENV`      | `development` | Environment (`development`/`production`)             |
| `DATABASE_URL` | none          | Postgres connection string. **Required**             |

`DATABASE_URL` looks like `postgresql://user:password@host:5432/dbname`. The API exits at startup if it is missing or if the database can't be reached within 5 seconds. When using the Compose database, the user, password and database name must match the root `.env`.

For local development, copy the example file and edit it:

```sh
cp .env.example .env
```

On startup the API loads `.env` if it exists. Variables already set in the environment take precedence over the file. In production there is no `.env` file, and the variables come from the environment.
## Project structure

```
api/
├── bin/                           # compiled binaries (build output, git-ignored)
├── cmd/
│   └── api/                       # application entrypoint, routes and handlers
├── internal/                      # reusable packages (empty for now)
├── migrations/                    # SQL migration files (empty for now)
├── remote/                        # production server config and setup scripts (empty for now)
├── go.mod                         # module: github.com/kazmi/blog/api
├── go.sum
├── .env.example                   # template for local environment variables
├── .gitignore
└── README.md
```

### Directory purposes

- **`bin/`** holds compiled binaries, for example from `go build -o bin/api ./cmd/api`. It is build output and is git-ignored.
- **`cmd/api/`** contains the application-specific code for the API: loading configuration, running the server, reading and writing HTTP requests, routing and, later, authentication.
- **`internal/`** contains ancillary packages used by the API: database access, data validation, sending emails and so on. Basically, any code that isn't application-specific and can potentially be reused lives here. The code in `cmd/api` imports packages from `internal`, never the other way around. Go also forbids importing `internal` packages from outside this module.
- **`migrations/`** contains the SQL migration files for the database.
- **`remote/`** contains configuration files and setup scripts for the production server.
