package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/kazmi/blog/api/internal/auth"
	"github.com/kazmi/blog/api/internal/data"
	"github.com/kazmi/blog/api/internal/telemetry"
	"github.com/kazmi/blog/api/internal/turnstile"
	otelruntime "go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
)

type application struct {
	config        config
	logger        *slog.Logger
	db            *pgxpool.Pool
	accessTokens  *auth.AccessTokenMaker
	refreshTokens *auth.RefreshTokenMaker
	hasher        *auth.Hasher
	models        data.Models
	metrics       *metrics
	tracer        trace.Tracer
	captcha       captcha
}

func main() {
	_ = godotenv.Load()

	logger := slog.New(telemetry.NewTraceHandler(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := loadConfig()
	if err != nil {
		logger.Error("config error", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := openDB(ctx, cfg)
	if err != nil {
		logger.Error("database error", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	logger.Info("database connection pool established")

	accessTokens, err := auth.NewAccessTokenMaker(cfg.jwt.secret, accessTokenTTL)
	if err != nil {
		logger.Error("create token maker", "error", err)
		os.Exit(1)
	}

	hasher, err := auth.NewHasher(auth.DefaultCost)
	if err != nil {
		logger.Error("create hasher", "error", err)
		os.Exit(1)
	}

	refreshTokens, err := auth.NewRefreshTokenMaker(refreshTokenTTL)
	if err != nil {
		logger.Error("create refresh token maker", "error", err)
		os.Exit(1)
	}

	mp, err := telemetry.NewMeterProvider(ctx)
	if err != nil {
		logger.Error("create meter provider", "err", err)
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mp.Shutdown(shutdownCtx); err != nil {
			logger.Error("telemetry shutdown", "err", err)
		}
	}()

	tp, err := telemetry.NewTraceProvider(ctx)
	if err != nil {
		logger.Error("create tracer provider", "err", err)
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			logger.Error("tracer shutdown", "err", err)
		}
	}()

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	meter := mp.Meter("github.com/kazmi/blog/api")

	m, err := newMetrics(meter)
	if err != nil {
		logger.Error("create metrics", "err", err)
		os.Exit(1)
	}
	if err := registerPoolMetrics(meter, db); err != nil {
		logger.Error("register pool metrics", "err", err)
		os.Exit(1)
	}
	if err := otelruntime.Start(otelruntime.WithMeterProvider(mp)); err != nil {
		logger.Error("start runtime metrics", "err", err)
		os.Exit(1)
	}

	app := &application{
		config:        cfg,
		logger:        logger,
		db:            db,
		accessTokens:  accessTokens,
		refreshTokens: refreshTokens,
		hasher:        hasher,
		models:        data.NewModels(db),
		metrics:       m,
		tracer:        tp.Tracer("github.com/kazmi/blog/api"),
		captcha:       turnstile.New(cfg.turnstile.secret),
	}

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

func openDB(ctx context.Context, cfg config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.db.dsn)
	if err != nil {
		return nil, err
	}

	poolCfg.ConnConfig.Tracer = otelpgx.NewTracer(otelpgx.WithQuerySpanNamePrefix())

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
