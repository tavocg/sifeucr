/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package sqlite provides initializer for sqlite backend
package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"net/url"

	"github.com/ncruces/go-sqlite3"
	driver "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
	"github.com/tavocg/sifeucr/db/backend"
	"github.com/tavocg/sifeucr/db/backend/migration"
	"github.com/tavocg/sifeucr/db/backend/sqlite/gen"
)

type SQLite struct {
	db *sql.DB
	*gen.Queries
}

var _ backend.Backend = (*SQLite)(nil)

//go:embed migrations/*.up.sql
var migrations embed.FS

func (b *SQLite) Migrate(ctx context.Context) error {
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := migration.Run(ctx, migrations,
		func(ctx context.Context, query string) error {
			_, err := tx.ExecContext(ctx, query)
			return err
		},
		b.WithTx(tx),
	); err != nil {
		return err
	}
	return tx.Commit()
}

func initConn(c *sqlite3.Conn) error {
	return c.Exec(`PRAGMA foreign_keys = ON`)
}

func NewSQLite(ctx context.Context, connString string) (*SQLite, error) {
	db, err := driver.Open(connString, initConn)
	if err != nil {
		return nil, err
	}

	// Keep the migrated in-memory database on the same connection for all queries.
	uri, _ := url.Parse(connString)
	if connString == ":memory:" || (uri != nil && uri.Scheme == "file" &&
		(uri.Opaque == ":memory:" || uri.Query().Get("mode") == "memory")) {
		db.SetMaxOpenConns(1)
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
