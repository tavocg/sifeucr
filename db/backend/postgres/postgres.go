/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package postgres provides the PostgreSQL backend.
package postgres

import (
	"context"
	"embed"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tavocg/sifeucr/db/backend"
	"github.com/tavocg/sifeucr/db/backend/migration"
	"github.com/tavocg/sifeucr/db/backend/postgres/gen"
)

type Postgres struct {
	pool *pgxpool.Pool
	*gen.Queries
}

var _ backend.Backend = (*Postgres)(nil)

//go:embed migrations/*.up.sql
var migrations embed.FS

func (b *Postgres) Migrate(ctx context.Context) error {
	return pgx.BeginFunc(ctx, b.pool, func(tx pgx.Tx) error {
		return migration.Run(ctx, migrations,
			func(ctx context.Context, query string) error {
				_, err := tx.Exec(ctx, query)
				return err
			},
			b.WithTx(tx),
		)
	})
}

func NewPostgres(ctx context.Context, connString string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Postgres{pool: pool, Queries: gen.New(pool)}, nil
}

func (b *Postgres) Close() error {
	b.pool.Close()
	return nil
}

func (b *Postgres) Tx(ctx context.Context, fn func(backend.Querier) error) error {
	return pgx.BeginFunc(ctx, b.pool, func(tx pgx.Tx) error {
		return fn(b.WithTx(tx))
	})
}
