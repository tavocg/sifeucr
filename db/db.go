package db

import (
	"context"
	"errors"
	"strings"

	"github.com/tavocg/sifeucr/db/backend"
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
	store.backend = b
	return nil
}

// open accepts PostgreSQL URLs, MySQL driver DSNs prefixed with "mysql:",
// and SQLite filenames, file: URIs or :memory:.
func open(ctx context.Context, connStr string) (backend.Backend, error) {
	var b backend.Backend
	var err error
	scheme, rest, _ := strings.Cut(connStr, ":")
	switch {
	case strings.TrimSpace(connStr) == "":
		return nil, errors.New("empty database connection string")
	case strings.HasPrefix(connStr, "postgres://"), strings.HasPrefix(connStr, "postgresql://"):
		b, err = postgres.NewPostgres(ctx, connStr)
	case strings.HasPrefix(connStr, "mysql:"):
		if rest == "" || strings.HasPrefix(rest, "//") {
			return nil, errors.New("expected mysql: followed by a MySQL driver DSN")
		}
		b, err = mysql.NewMySQL(ctx, rest)
	case scheme != "file" && strings.HasPrefix(rest, "//"):
		return nil, errors.New("unsupported database URL scheme")
	default:
		b, err = sqlite.NewSQLite(ctx, connStr)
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
	return err
}
