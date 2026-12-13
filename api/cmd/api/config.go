package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/kazmi/blog/api/internal/auth"
	"github.com/kazmi/blog/api/internal/dbconfig"
)

type config struct {
	port       int
	env        string
	db         dbConfig
	jwt        jwtConfig
	limiter    limiterConfig
	cors       corsConfig
	trustProxy bool
	turnstile  turnstileConfig
}

type dbConfig struct {
	dsn string
}

type jwtConfig struct {
	secret string
}

type turnstileConfig struct {
	secret string
}

type limiterConfig struct {
	rps     float64
	burst   int
	enabled bool
}

type corsConfig struct {
	trustedOrigins []string
}

func loadConfig() (config, error) {
	cfg := config{port: 4000, env: "development", limiter: limiterConfig{2, 4, true}}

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
	dsn, err := dbconfig.DSN()
	if err != nil {
		return config{}, err
	}
	cfg.db.dsn = dsn
	cfg.jwt.secret = os.Getenv("JWT_SECRET")
	if len(cfg.jwt.secret) < auth.MinSecretBytes {
		return config{}, fmt.Errorf("JWT_SECRET is required and must be at least %d bytes", auth.MinSecretBytes)
	}
	if v := os.Getenv("LIMITER_ENABLED"); v != "" {
		e, err := strconv.ParseBool(v)
		if err != nil {
			return config{}, fmt.Errorf("invalid LIMITER_ENABLED %q: must be true or false", v)
		}
		cfg.limiter.enabled = e
	}
	if v := os.Getenv("LIMITER_RPS"); v != "" {
		rps, err := strconv.ParseFloat(v, 64)
		if err != nil || rps <= 0 {
			return config{}, fmt.Errorf("invalid LIMITER_RPS %q: must be a positive number", v)
		}
		cfg.limiter.rps = rps
	}
	if v := os.Getenv("LIMITER_BURST"); v != "" {
		b, err := strconv.Atoi(v)
		if err != nil || b < 1 {
			return config{}, fmt.Errorf("invalid LIMITER_BURST %q: must be a positive number", v)
		}
		cfg.limiter.burst = b
	}
	if v := os.Getenv("TRUST_PROXY"); v != "" {
		t, err := strconv.ParseBool(v)
		if err != nil {
			return config{}, fmt.Errorf("invalid TRUST_PROXY %q: must be true or false", v)
		}
		cfg.trustProxy = t
	}
	if v := os.Getenv("CORS_ALLOWED_ORIGINS"); v != "" {
		cfg.cors.trustedOrigins = strings.FieldsFunc(v, func(r rune) bool {
			return r == ','
		})
	}
	cfg.turnstile.secret = os.Getenv("TURNSTILE_SECRET_KEY")
	if cfg.turnstile.secret == "" {
		return config{}, fmt.Errorf("TURNSTILE_SECRET_KEY is required")
	}

	return cfg, nil
}
