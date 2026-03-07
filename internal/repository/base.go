package repository

import (
	"context"
	"database/sql"

	"cbt_apep/internal/db"
)

type Base struct {
	client *db.Client
}

func NewBase(client *db.Client) *Base {
	return &Base{client: client}
}

func (b *Base) Executor(tx *sql.Tx) db.QueryExecutor {
	if tx != nil {
		return tx
	}
	if b == nil || b.client == nil {
		return nil
	}
	return b.client.SQL()
}

func (b *Base) WithTransaction(ctx context.Context, fn func(tx *sql.Tx) error) error {
	if b == nil || b.client == nil {
		return fn(nil)
	}
	return b.client.WithTransaction(ctx, fn)
}

func (b *Base) Enabled() bool {
	return b != nil && b.client != nil && b.client.Enabled()
}