-include .env
export

.PHONY: build run test lint migrate-up migrate-down seed

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/api ./cmd/api

run:
	go run ./cmd/api

test:
	go test -race ./...

lint:
	golangci-lint run

migrate-up:
	migrate -path=./migrations -database="$(DATABASE_URL)" up

migrate-down:
	migrate -path=./migrations -database="$(DATABASE_URL)" down 1

seed:
	go run ./cmd/seed