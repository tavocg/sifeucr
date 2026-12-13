-- name: GetSchemaVersion :one
SELECT version FROM schema WHERE id = 1;

/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 *
 * Kept after the queries: sqlc v1.31.1 drops the last token of a SQLite query
 * preceded by a comment.
 */
