/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

CREATE TABLE IF NOT EXISTS `schema` (
  id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
  version BIGINT NOT NULL CHECK (version >= 0)
) ENGINE=InnoDB;

INSERT INTO `schema` (id, version)
VALUES (1, 0)
ON DUPLICATE KEY UPDATE version = GREATEST(version, 0);
