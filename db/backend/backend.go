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
