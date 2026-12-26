package database

import (
 "context"
 "fmt"
 "time"

 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/yourusername/smart-commerce-logistics/internal/platform/config"
)

func NewPool(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
 pc, err := pgxpool.ParseConfig(cfg.DatabaseURL); if err != nil { return nil, fmt.Errorf("parse DATABASE_URL: %w", err) }
 pc.MaxConns, pc.MinConns = cfg.DBMaxConns, cfg.DBMinConns
 pc.MaxConnLifetime, pc.MaxConnIdleTime = time.Hour, 30*time.Minute
 ctx, cancel := context.WithTimeout(ctx, 5*time.Second); defer cancel()
 pool, err := pgxpool.NewWithConfig(ctx, pc); if err != nil { return nil, fmt.Errorf("create postgres pool: %w", err) }
 if err := pool.Ping(ctx); err != nil { pool.Close(); return nil, fmt.Errorf("ping postgres: %w", err) }
 return pool, nil
}
