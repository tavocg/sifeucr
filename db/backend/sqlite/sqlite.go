// Package sqlite provides initializer for sqlite backend
package sqlite

import (
	"context"
	"database/sql"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
	"github.com/tavocg/sifeucr/db/backend"
	"github.com/tavocg/sifeucr/db/backend/sqlite/gen"
)

type SQLite struct {
	db *sql.DB
	*gen.Queries
}

var _ backend.Backend = (*SQLite)(nil)

func NewSQLite(ctx context.Context, connString string) (*SQLite, error) {
	db, err := sql.Open("sqlite3", connString)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return &SQLite{Queries: gen.New(db), db: db}, nil
}

func (b *SQLite) Close() error {
	return b.db.Close()
}

func (b *SQLite) Tx(ctx context.Context, fn func(backend.Querier) error) error {
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(b.WithTx(tx)); err != nil {
		return err
	}

	return tx.Commit()
}
