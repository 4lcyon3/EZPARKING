-- +goose Up
-- Un retiro no se borra: se marca como revertido y se conserva su historial.
-- La reconstrucción de la tabla sustituye el UNIQUE por un índice parcial, para
-- poder volver a retirar un vehículo cuya salida se revirtió por error.
CREATE TABLE withdrawals_new(
  id INTEGER PRIMARY KEY,
  stay_id INTEGER NOT NULL REFERENCES stays(id),
  motivo TEXT NOT NULL CHECK(motivo IN('FUGA','AUTORIZADO','OTRO')),
  descripcion TEXT,
  hora_utc TEXT NOT NULL,
  perdida_estimada_minor INTEGER NOT NULL DEFAULT 0 CHECK(perdida_estimada_minor>=0),
  operador TEXT,
  revertido INTEGER NOT NULL DEFAULT 0 CHECK(revertido IN(0,1)),
  motivo_reversion TEXT,
  revertido_utc TEXT);

INSERT INTO withdrawals_new(id,stay_id,motivo,descripcion,hora_utc,perdida_estimada_minor,operador)
  SELECT id,stay_id,motivo,descripcion,hora_utc,perdida_estimada_minor,operador FROM withdrawals;

DROP TABLE withdrawals;
ALTER TABLE withdrawals_new RENAME TO withdrawals;

CREATE UNIQUE INDEX ux_retiro_activo_por_estancia ON withdrawals(stay_id) WHERE revertido = 0;
CREATE INDEX ix_withdrawals_hora ON withdrawals(hora_utc);

-- +goose StatementBegin
CREATE TRIGGER tg_no_borrar_retiros BEFORE DELETE ON withdrawals
BEGIN SELECT RAISE(ABORT,'Los retiros no se eliminan'); END;
-- +goose StatementEnd

-- +goose Down
DROP INDEX IF EXISTS ix_withdrawals_hora;
DROP INDEX IF EXISTS ux_retiro_activo_por_estancia;
CREATE TABLE withdrawals_old(
  id INTEGER PRIMARY KEY,
  stay_id INTEGER NOT NULL UNIQUE REFERENCES stays(id),
  motivo TEXT NOT NULL CHECK(motivo IN('FUGA','AUTORIZADO','OTRO')),
  descripcion TEXT,
  hora_utc TEXT NOT NULL,
  perdida_estimada_minor INTEGER NOT NULL DEFAULT 0 CHECK(perdida_estimada_minor>=0),
  operador TEXT);
INSERT INTO withdrawals_old SELECT id,stay_id,motivo,descripcion,hora_utc,perdida_estimada_minor,operador
  FROM withdrawals WHERE revertido = 0;
DROP TABLE withdrawals;
ALTER TABLE withdrawals_old RENAME TO withdrawals;
-- +goose StatementBegin
CREATE TRIGGER tg_no_borrar_retiros BEFORE DELETE ON withdrawals
BEGIN SELECT RAISE(ABORT,'Los retiros no se eliminan'); END;
-- +goose StatementEnd