-- +goose Up
-- Datos del negocio para reportes y comprobantes. La divisa NO se toca aquí:
-- el trigger tg_divisa_bloqueada la protege en cuanto existe un movimiento.
ALTER TABLE installation_profile ADD COLUMN nombre_negocio TEXT NOT NULL DEFAULT '';
ALTER TABLE installation_profile ADD COLUMN documento TEXT;
ALTER TABLE installation_profile ADD COLUMN direccion TEXT;
ALTER TABLE installation_profile ADD COLUMN telefono TEXT;
ALTER TABLE installation_profile ADD COLUMN actualizado_utc TEXT;

-- Horario del establecimiento por día de semana (0=domingo .. 6=sábado,
-- la misma convención que time.Weekday en Go). abierto_24h ignora las horas.
CREATE TABLE business_hours(
  dia_semana INTEGER PRIMARY KEY CHECK(dia_semana BETWEEN 0 AND 6),
  apertura_local TEXT NOT NULL,
  cierre_local TEXT NOT NULL,
  cerrado INTEGER NOT NULL DEFAULT 0 CHECK(cerrado IN(0,1)),
  abierto_24h INTEGER NOT NULL DEFAULT 0 CHECK(abierto_24h IN(0,1)));

INSERT OR IGNORE INTO business_hours(dia_semana, apertura_local, cierre_local, cerrado, abierto_24h) VALUES
  (0,'00:00','23:59',0,1),(1,'00:00','23:59',0,1),(2,'00:00','23:59',0,1),
  (3,'00:00','23:59',0,1),(4,'00:00','23:59',0,1),(5,'00:00','23:59',0,1),
  (6,'00:00','23:59',0,1);

-- Reglas de notificación. El catálogo de eventos vive en el dominio: aquí solo
-- se persiste la decisión del administrador sobre cada uno.
CREATE TABLE notification_rules(
  evento TEXT PRIMARY KEY,
  activo INTEGER NOT NULL DEFAULT 1 CHECK(activo IN(0,1)),
  umbral_minutos INTEGER CHECK(umbral_minutos IS NULL OR umbral_minutos >= 0),
  actualizado_utc TEXT NOT NULL);

-- +goose Down
DROP TABLE IF EXISTS notification_rules;
DROP TABLE IF EXISTS business_hours;
ALTER TABLE installation_profile DROP COLUMN actualizado_utc;
ALTER TABLE installation_profile DROP COLUMN telefono;
ALTER TABLE installation_profile DROP COLUMN direccion;
ALTER TABLE installation_profile DROP COLUMN documento;
ALTER TABLE installation_profile DROP COLUMN nombre_negocio;