/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package backend abstracts database backends
package backend

import (
	"context"
)

//go:generate go tool sqlc generate

type Backend interface {
	Close() error
	Migrate(ctx context.Context) error
	Tx(ctx context.Context, fn func(Querier) error) error
	Querier
}

type Querier interface {
	GetSchemaVersion(ctx context.Context) (int64, error)
}
