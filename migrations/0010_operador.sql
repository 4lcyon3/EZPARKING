-- +goose Up
-- Nombre de quien opera el turno. Hasta ahora la auditoría registraba siempre
-- "operador1" o "admin": sin un nombre real, el registro no sirve para saber
-- quién hizo qué.
CREATE TABLE operator_settings(
  id INTEGER PRIMARY KEY CHECK(id = 1),
  name TEXT NOT NULL DEFAULT '',
  updated_utc TEXT);

INSERT OR IGNORE INTO operator_settings(id) VALUES(1);

-- +goose Down
DROP TABLE IF EXISTS operator_settings;