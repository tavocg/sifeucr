/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package mysql provides the MySQL backend.
package mysql

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"net"
	"net/url"
	"strings"

	driver "github.com/go-sql-driver/mysql"
	"github.com/tavocg/sifeucr/db/backend"
	"github.com/tavocg/sifeucr/db/backend/migration"
	"github.com/tavocg/sifeucr/db/backend/mysql/gen"
)

type MySQL struct {
	db  *sql.DB
	cfg *driver.Config
	*gen.Queries
}

var _ backend.Backend = (*MySQL)(nil)

//go:embed migrations/*.up.sql
var migrations embed.FS

func (b *MySQL) Migrate(ctx context.Context) error {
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

func NewMySQL(ctx context.Context, connString string) (*MySQL, error) {
	cfg, err := parseConfig(connString)
	if err != nil {
		return nil, err
	}
	// Migration files contain several statements that are sent in one call.
	cfg.MultiStatements = true
	connector, err := driver.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &MySQL{db: db, cfg: cfg, Queries: gen.New(db)}, nil
}

func parseConfig(connString string) (*driver.Config, error) {
	if !strings.HasPrefix(connString, "mysql://") {
		return driver.ParseDSN(connString)
	}

	u, err := url.Parse(connString)
	if err != nil || u.Fragment != "" {
		return nil, errors.New("invalid MySQL URL")
	}
	params, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, errors.New("invalid MySQL URL parameters")
	}
	host := u.Hostname()
	if host == "" {
		host = "127.0.0.1"
	}
	port := u.Port()
	if port == "" {
		port = "3306"
	}
	// Let the driver interpret its own options, including TLS and timeouts.
	dsn := "tcp(" + net.JoinHostPort(host, port) + ")/" + url.PathEscape(strings.TrimPrefix(u.Path, "/"))
	if len(params) > 0 {
		dsn += "?" + params.Encode()
	}
	cfg, err := driver.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}
	cfg.User = u.User.Username()
	cfg.Passwd, _ = u.User.Password()
	return cfg, nil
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
