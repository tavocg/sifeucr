# Database backend

## Schema version tracking

The schema version is stored as an integer. The bootstrap migration sets it to
`0`. `schema.version` will be set to `1` once the schema is stable enough for a
release. Further changes require a schema version update. For example:

```sql
INSERT INTO schema (id, version)
VALUES (1, 2)
ON CONFLICT (id) DO
UPDATE SET version = 2
WHERE schema.version < 2;
```

Database migrations are run by the application inside a transaction with
deferred rollback. MySQL implicitly commits DDL, so migrations are also written
to be idempotent and to bump `schema.version` monotonically:

```sql
INSERT INTO `schema` (id, version)
VALUES (1, 2)
ON DUPLICATE KEY UPDATE version = GREATEST(version, 2);
```

Migration files live in `sqlite/migrations`, `postgres/migrations` and
`mysql/migrations`. They are embedded into each backend and applied by
`migration.Run` in filename order; sqlc reads them as the schema source for the
generated queries in each `gen` package.
