/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package glue identifies the database backend for a connection string.
package glue

import (
	"errors"
	"strings"
)

// Driver identifies a supported database backend.
type Driver uint8

const (
	Unknown Driver = iota
	SQLite
	Postgres
	MySQL
)

// Parse returns the driver and the connection string its constructor expects.
func Parse(connStr string) (Driver, string, error) {
	_, rest, _ := strings.Cut(connStr, ":")
	switch {
	case strings.TrimSpace(connStr) == "":
		return Unknown, "", errors.New("empty database connection string")
	case strings.HasPrefix(connStr, "postgres://"), strings.HasPrefix(connStr, "postgresql://"):
		return Postgres, connStr, nil
	case strings.HasPrefix(connStr, "mysql://"):
		return MySQL, connStr, nil
	case strings.HasPrefix(connStr, "mysql:"):
		if rest == "" {
			return Unknown, "", errors.New("expected mysql: followed by a MySQL driver DSN")
		}
		return MySQL, rest, nil
	case strings.HasPrefix(connStr, "file:"):
		return SQLite, connStr, nil
	case strings.HasPrefix(rest, "//"):
		return Unknown, "", errors.New("unsupported database URL scheme")
	case IsMySQLDSN(connStr):
		return MySQL, connStr, nil
	default:
		return SQLite, connStr, nil
	}
}

// IsMySQLDSN reports whether s resembles a native MySQL DSN with an explicit
// user or transport. A bare /dbname is ambiguous and returns false.
func IsMySQLDSN(s string) bool {
	// The last slash separates the database name. Earlier slashes may
	// belong to the password or to a Unix socket address.
	slash := strings.LastIndexByte(s, '/')
	if slash <= 0 {
		return false
	}
	endpoint := s[:slash]
	if at := strings.LastIndexByte(endpoint, '@'); at >= 0 {
		user, _, _ := strings.Cut(endpoint[:at], ":")
		if strings.ContainsAny(user, `/\`) {
			return false
		}
		endpoint = endpoint[at+1:]
		if endpoint == "" {
			return true
		}
	}
	network, address, hasAddress := strings.Cut(endpoint, "(")
	if hasAddress && !strings.HasSuffix(address, ")") {
		return false
	}
	switch network {
	case "tcp", "tcp4", "tcp6", "unix":
		return true
	}
	return false
}
