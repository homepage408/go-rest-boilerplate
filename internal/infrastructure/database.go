package infrastructure

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/homepage408/go-rest-boilerplate/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitDB(ctx context.Context, cfg config.PostgresConfig) (*pgxpool.Pool, error) {
    // Build connection string in libpq format (host, port, user, password, dbname)
    // Empty parts are omitted – pgx will use defaults.
    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName)
    // Trim possible extra spaces if any value is empty
    dsn = strings.TrimSpace(dsn)
    // Parse the DSN
    config, err := pgxpool.ParseConfig(dsn)
    if err != nil {
        return nil, fmt.Errorf("unable to parse database config: %w", err)
    }


	// Optimize connection pool settings
	config.MaxConns = 25
	config.MinConns = 5
	config.MaxConnLifetime = 1 * time.Hour
	config.MaxConnIdleTime = 30 * time.Minute
	config.HealthCheckPeriod = 1 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Test the connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}
