-- name: GetSchemaVersion :one
SELECT version FROM `schema` WHERE id = 1;
