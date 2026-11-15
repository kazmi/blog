package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/kazmi/blog/api/internal/auth"
)

type config struct {
	port int
	env  string
	db   dbConfig
	jwt  jwtConfig
}

type dbConfig struct {
	dsn string
}

type jwtConfig struct {
	secret string
}

func loadConfig() (config, error) {
	cfg := config{port: 4000, env: "development"}

	if v := os.Getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return config{}, fmt.Errorf("invalid PORT %q: must be 1-65535", v)
		}
		cfg.port = p
	}
	if v := os.Getenv("APP_ENV"); v != "" {
		cfg.env = v
	}
	cfg.db.dsn = os.Getenv("DATABASE_URL")
	if cfg.db.dsn == "" {
		return config{}, errors.New("DATABASE_URL is required")
	}
	cfg.jwt.secret = os.Getenv("JWT_SECRET")
	if len(cfg.jwt.secret) < auth.MinSecretBytes {
		return config{}, fmt.Errorf("JWT_SECRET is required and must be at least %d bytes", auth.MinSecretBytes)
	}

	return cfg, nil
}
