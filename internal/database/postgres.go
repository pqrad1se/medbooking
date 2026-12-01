package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pqrad1se/medbooking/internal/config"
)

const maxAttempts = 10

func Connect(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}
	poolCfg.MaxConns = cfg.DBMaxConns
	poolCfg.MinConns = min(2, cfg.DBMaxConns)
	poolCfg.MaxConnLifetime = 30 * time.Minute
	poolCfg.MaxConnIdleTime = 5 * time.Minute

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
		if err == nil {
			pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			err = pool.Ping(pingCtx)
			cancel()
			if err == nil {
				slog.Info("connected to postgres", "host", cfg.DBHost, "port", cfg.DBPort, "max_conns", cfg.DBMaxConns)
				return pool, nil
			}
			pool.Close()
		}

		lastErr = err
		wait := time.Duration(attempt) * time.Second
		slog.Warn("postgres is not available", "attempt", fmt.Sprintf("%d/%d", attempt, maxAttempts), "err", err, "retry_in", wait)

		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return nil, fmt.Errorf("database is unavailable after %d attempts: %w", maxAttempts, lastErr)
}
