// Package database owns the PostgreSQL connection pool (pgx).
//
// No ORM. Repositories use the pool directly with hand-written SQL. New()
// verifies connectivity with a ping so startup fails fast on a bad DSN.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/rundock-dev/go-template/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// New creates and verifies a pgx connection pool.
func New(ctx context.Context, cfg config.DatabaseConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("parse database dsn: %w", err)
	}

	// Only override pgx's ParseConfig defaults when a value is actually set. A
	// zero value must not clobber the default — in particular MaxConnLifetime=0
	// would make pgx treat every connection as expired the moment it is created,
	// which surfaces as "too many failed attempts acquiring connection".
	if cfg.MaxConns > 0 {
		poolCfg.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns > 0 {
		poolCfg.MinConns = cfg.MinConns
	}
	if cfg.MaxConnLifetime > 0 {
		poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	}
	if cfg.ConnectTimeout > 0 {
		poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	pingTimeout := cfg.ConnectTimeout
	if pingTimeout <= 0 {
		pingTimeout = 5 * time.Second
	}
	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}
