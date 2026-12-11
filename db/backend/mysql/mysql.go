// Package mysql provides the MySQL backend.
package mysql

import (
	"context"
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
	"github.com/tavocg/sifeucr/db/backend"
	"github.com/tavocg/sifeucr/db/backend/mysql/gen"
)

type MySQL struct {
	db *sql.DB
	*gen.Queries
}

var _ backend.Backend = (*MySQL)(nil)

func NewMySQL(ctx context.Context, connString string) (*MySQL, error) {
	db, err := sql.Open("mysql", connString)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &MySQL{db: db, Queries: gen.New(db)}, nil
}

func (b *MySQL) Close() error {
	return b.db.Close()
}

func (b *MySQL) Tx(ctx context.Context, fn func(backend.Querier) error) error {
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
