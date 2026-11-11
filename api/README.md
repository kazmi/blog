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
go run ./cmd/api -port 8080

# Show all flags
go run ./cmd/api -help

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

| Method | Path       | Description  |
|--------|------------|--------------|
| GET    | `/healthz` | Health check |

Try it:

```sh
curl -i localhost:4000/healthz
```

## Flags

| Flag    | Default       | Description                            |
|---------|---------------|----------------------------------------|
| `-port` | `4000`        | API server port                        |
| `-env`  | `development` | Environment (`development`/`production`) |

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
├── .gitignore
└── README.md
```

### Directory purposes

- **`bin/`** holds compiled binaries, for example from `go build -o bin/api ./cmd/api`. It is build output and is git-ignored.
- **`cmd/api/`** contains the application-specific code for the API: running the server, reading and writing HTTP requests, routing and, later, authentication.
- **`internal/`** contains ancillary packages used by the API: database access, data validation, sending emails and so on. Basically, any code that isn't application-specific and can potentially be reused lives here. The code in `cmd/api` imports packages from `internal`, never the other way around. Go also forbids importing `internal` packages from outside this module.
- **`migrations/`** contains the SQL migration files for the database.
- **`remote/`** contains configuration files and setup scripts for the production server.
