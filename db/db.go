/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package db abstracts complex database operations into a simple public API
package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/tavocg/sifeucr/db/backend"
	"github.com/tavocg/sifeucr/db/backend/glue"
	"github.com/tavocg/sifeucr/db/backend/mysql"
	"github.com/tavocg/sifeucr/db/backend/postgres"
	"github.com/tavocg/sifeucr/db/backend/sqlite"
)

var store struct {
	backend backend.Backend
}

func Init(ctx context.Context, connStr string) error {
	if store.backend != nil {
		return errors.New("db already initialized")
	}

	b, err := open(ctx, connStr)
	if err != nil {
		return err
	}

	if err := b.Migrate(ctx); err != nil {
		return errors.Join(fmt.Errorf("migrate database: %w", err), b.Close())
	}

	store.backend = b
	slog.DebugContext(ctx, "database initialized")
	return nil
}

// Migrate opens a connection, runs its migrations and closes it. Unlike Init,
// it does not keep the connection around.
func Migrate(ctx context.Context, connStr string) error {
	b, err := open(ctx, connStr)
	if err != nil {
		return err
	}
	if err := b.Migrate(ctx); err != nil {
		return errors.Join(fmt.Errorf("migrate database: %w", err), b.Close())
	}
	if err := b.Close(); err != nil {
		return err
	}
	slog.InfoContext(ctx, "database migrated")
	return nil
}

func open(ctx context.Context, connStr string) (backend.Backend, error) {
	var b backend.Backend
	var err error

	switch driver, dsn, parseErr := glue.Parse(connStr); driver {
	case glue.SQLite:
		b, err = sqlite.NewSQLite(ctx, dsn)
	case glue.Postgres:
		b, err = postgres.NewPostgres(ctx, dsn)
	case glue.MySQL:
		b, err = mysql.NewMySQL(ctx, dsn)
	default:
		return nil, parseErr
	}

	if err != nil {
		return nil, err
	}

	return b, nil
}

func Close() error {
	if store.backend == nil {
		return nil
	}

	err := store.backend.Close()
	store.backend = nil
	slog.Debug("database closed")
	return err
}
