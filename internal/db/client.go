package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"cbt_apep/internal/config"
	"cbt_apep/internal/logger"

	_ "github.com/go-sql-driver/mysql"
)

type Client struct {
	sqlDB   *sql.DB
	enabled bool
}

type QueryExecutor interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
}

func New(cfg *config.Config, log *logger.Logger) (*Client, error) {
	client := &Client{}
	if cfg.DB.Host == "" || cfg.DB.Name == "" || cfg.DB.User == "" {
		log.Info("database disabled due to incomplete configuration")
		return client, nil
	}

	db, err := sql.Open("mysql", cfg.DB.DSN())
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(cfg.DB.MaxOpenConns)
	db.SetMaxIdleConns(cfg.DB.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.DB.ConnMaxLifetime)

	client.sqlDB = db
	client.enabled = true

	if cfg.DB.PingOnStartup {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			return nil, fmt.Errorf("ping db: %w", err)
		}
		log.Info("database ping successful")
	} else {
		log.Info("database configured; startup ping disabled")
	}

	return client, nil
}

func (c *Client) Enabled() bool {
	return c != nil && c.enabled && c.sqlDB != nil
}

func (c *Client) SQL() *sql.DB {
	if c == nil {
		return nil
	}
	return c.sqlDB
}

func (c *Client) Ping(ctx context.Context) error {
	if !c.Enabled() {
		return nil
	}
	return c.sqlDB.PingContext(ctx)
}

func (c *Client) Close() error {
	if !c.Enabled() {
		return nil
	}
	return c.sqlDB.Close()
}

func (c *Client) WithTransaction(ctx context.Context, fn func(tx *sql.Tx) error) error {
	if !c.Enabled() {
		return fn(nil)
	}

	tx, err := c.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}