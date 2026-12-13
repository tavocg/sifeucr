/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package migration applies embedded SQL migration files to a database.
package migration

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/tavocg/sifeucr/db/backend"
)

// Run applies every *.up.sql file under "migrations" in filename order, then
// reads the resulting schema version through q. exec and q must be bound to
// the same transaction so the version check observes the migrations just
// applied.
//
// Migration files are expected to be idempotent and to bump schema.version
// themselves. Re-running Run is therefore safe, including on backends whose
// DDL cannot be rolled back.
func Run(ctx context.Context, files embed.FS, exec func(context.Context, string) error, q backend.Querier) error {
	entries, err := files.ReadDir("migrations")
	if err != nil {
		return err
	}
	slices.SortFunc(entries, func(a, b fs.DirEntry) int {
		return strings.Compare(a.Name(), b.Name())
	})

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}
		query, err := files.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		if err := exec(ctx, string(query)); err != nil {
			return fmt.Errorf("apply migration %s: %w", entry.Name(), err)
		}
	}

	if _, err := q.GetSchemaVersion(ctx); err != nil {
		return fmt.Errorf("read schema version after migrations: %w", err)
	}
	return nil
}
