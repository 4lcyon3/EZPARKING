-- +goose Up
-- Registro append-only de impresiones de ticket. El contador no se guarda como
-- columna mutable: se deriva de las filas, así nunca puede desincronizarse del
-- historial. La reimpresión exige motivo por restricción de la propia base.
CREATE TABLE ticket_prints(
  id INTEGER PRIMARY KEY,
  stay_id INTEGER NOT NULL REFERENCES stays(id),
  numero INTEGER NOT NULL CHECK(numero>0),
  formato TEXT NOT NULL CHECK(formato IN('T58','T80','A4')),
  motivo TEXT,
  operador TEXT,
  impreso_utc TEXT NOT NULL,
  UNIQUE(stay_id,numero),
  CHECK(numero=1 OR (motivo IS NOT NULL AND length(trim(motivo))>=4)));

CREATE INDEX ix_ticket_prints_stay ON ticket_prints(stay_id);

-- +goose StatementBegin
CREATE TRIGGER tg_ticket_prints_sin_update BEFORE UPDATE ON ticket_prints
BEGIN SELECT RAISE(ABORT,'Las impresiones de ticket no se modifican'); END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER tg_ticket_prints_sin_delete BEFORE DELETE ON ticket_prints
BEGIN SELECT RAISE(ABORT,'Las impresiones de ticket no se eliminan'); END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER IF EXISTS tg_ticket_prints_sin_delete;
DROP TRIGGER IF EXISTS tg_ticket_prints_sin_update;
DROP TABLE IF EXISTS ticket_prints;