CREATE TABLE IF NOT EXISTS schema (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  version BIGINT NOT NULL CHECK (version >= 0)
);

INSERT INTO schema (id, version)
VALUES (1, 0)
ON CONFLICT (id) DO NOTHING;
