package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	goose "github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Database struct {
	Pool   *pgxpool.Pool
	Config *DatabaseConfig
}

type DatabaseConfig struct {
	URL string
}

func New(cfg *DatabaseConfig) (*Database, error) {
	if cfg == nil {
		return nil, fmt.Errorf("failed to initialize a database package: config is missing")
	}

	url := cfg.URL
	if url == "" {
		return nil, fmt.Errorf("failed to initialize a database package: config is missing url")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize a connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping to connection pool failed: %w", err)
	}

	return &Database{
		Pool:   pool,
		Config: cfg,
	}, nil
}

func (db *Database) Close() {
	db.Pool.Close()
}

func (db *Database) RunMigrations() error {
	sql, err := sql.Open("pgx", db.Config.URL)
	if err != nil {
		return err
	}
	defer func() {
		if err := sql.Close(); err != nil {
			log.Fatalf("failed to run migrations: %v", err)
		}
	}()

	goose.SetBaseFS(migrations)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	if err := goose.Up(sql, "migrations"); err != nil {
		return err
	}

	return nil
}
