package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"

	"finalstack/internal/config"
	"finalstack/internal/module"
)

func init() {
	module.Register("database", func() module.Module {
		return &Database{}
	})
}

type Database struct {
	cfg *config.Config
	db  *sql.DB
}

func (d *Database) Name() string                 { return "database" }
func (d *Database) Init(_ context.Context) error { return nil }
func (d *Database) SetConfig(cfg *config.Config) { d.cfg = cfg }

func (d *Database) Start(ctx context.Context) error {
	dsn := d.cfg.DatabaseURL
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	d.db = db
	return d.db.PingContext(ctx)
}

func (d *Database) Stop(_ context.Context) error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

func (d *Database) Health(ctx context.Context) error {
	return d.db.PingContext(ctx)
}

func (d *Database) DB() *sql.DB {
	return d.db
}
