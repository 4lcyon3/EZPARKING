-- +goose Up
-- La confirmación manual del papel se retira: una pregunta que se responde en
-- automático no produce un dato fiable. El entorno de impresión verificable
-- (impresoras detectadas, predeterminada, sin conexión) queda en el asiento de
-- auditoría de cada impresión, que ya es inmutable.
DROP TRIGGER IF EXISTS tg_ticket_results_sin_delete;
DROP TRIGGER IF EXISTS tg_ticket_results_sin_update;
DROP TABLE IF EXISTS ticket_print_results;

-- +goose Down
CREATE TABLE ticket_print_results(
  id INTEGER PRIMARY KEY,
  print_id INTEGER NOT NULL REFERENCES ticket_prints(id),
  estado TEXT NOT NULL CHECK(estado IN('CONFIRMADA','FALLO','SIN_CONFIRMAR')),
  impresora TEXT,
  detalle TEXT,
  operador TEXT,
  registrado_utc TEXT NOT NULL);

CREATE INDEX ix_ticket_results_print ON ticket_print_results(print_id, id DESC);

-- +goose StatementBegin
CREATE TRIGGER tg_ticket_results_sin_update BEFORE UPDATE ON ticket_print_results
BEGIN SELECT RAISE(ABORT,'El resultado de una impresión no se modifica'); END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER tg_ticket_results_sin_delete BEFORE DELETE ON ticket_print_results
BEGIN SELECT RAISE(ABORT,'El resultado de una impresión no se elimina'); END;
-- +goose StatementEnd