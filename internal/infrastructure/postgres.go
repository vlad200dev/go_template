package infrastructure

import (
	"context"
	"fmt"
	"simple_project/internal/configs"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresConnection(config *configs.AppProps) (*pgxpool.Pool, error) {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		config.DBUser,
		config.DBPassword,
		config.DBHost,
		config.DBPort,
		config.DBName,
	)

	cfg, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, err
	}

	cfg.MaxConns = int32(config.ConnectionPoolSize)
	cfg.MinConns = int32(config.IdleConnetions)
	cfg.MaxConnLifetime = time.Duration(config.MaxConnectionLifetime) * time.Minute
	cfg.MaxConnIdleTime = time.Duration(config.MaxIdleTime) * time.Minute
	cfg.HealthCheckPeriod = time.Duration(config.HealthCheckPeriod) * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return pool, nil
}
