CREATE TABLE IF NOT EXISTS `schema` (
  id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
  version BIGINT NOT NULL CHECK (version >= 0)
) ENGINE=InnoDB;

INSERT INTO `schema` (id, version)
VALUES (1, 0)
ON DUPLICATE KEY UPDATE version = GREATEST(version, 0);
