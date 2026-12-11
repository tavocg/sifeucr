/*
 * Schema version tracking
 *
 * We will store the schema version as an integer, here, we set to `0`.
 * schema.version will be set to `1` once the schema is stable enough for a
 * release. Further changes will require a schema.version update. For example:
 *
 * ```sql
 * INSERT INTO schema (id, version)
 * VALUES (1, 2)
 * ON CONFLICT (id) DO
 * UPDATE SET version = 2
 * WHERE schema.version < 2;
 * ```
 *
 * Database migrations are run by the application inside a transaction with
 * deferred rollback. MySQL implicitly commits DDL, so migrations are also
 * written to be idempotent and to bump schema.version monotonically.
 */

CREATE TABLE IF NOT EXISTS schema (
  id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
  version INTEGER NOT NULL CHECK (version >= 0)
) STRICT;

INSERT INTO schema (id, version)
VALUES (1, 0)
ON CONFLICT (id) DO NOTHING;
