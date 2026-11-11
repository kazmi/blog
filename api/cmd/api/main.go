package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/joho/godotenv"
)

type application struct {
	config config
	logger *slog.Logger
}

func main() {
	_ = godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := loadConfig()
	if err != nil {
		logger.Error("config error", "err", err)
		os.Exit(1)
	}

	app := &application{
		config: cfg,
		logger: logger,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ln, err := net.Listen("tcp", net.JoinHostPort("", strconv.Itoa(cfg.port)))
	if err != nil {
		logger.Error("listen error", "err", err)
		os.Exit(1)
	}

	if err := app.serve(ctx, ln, app.routes()); err != nil {
		logger.Error("server error", "err", err)
		os.Exit(1)
	}
}
