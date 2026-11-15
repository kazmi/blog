package main

import (
	"io"
	"log/slog"
)

func newTestApp() *application {
	return &application{
		config: config{env: "test"},
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}
