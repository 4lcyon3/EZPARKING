-- +goose Up
-- El sistema no puede saber si el papel salió: el PDF se entrega al visor del
-- sistema y no hay retorno del spooler. Lo que sí queda registrado es la
-- confirmación del operador, que es el dato útil para saber si una térmica
-- responde. Tabla aparte porque ticket_prints es inmutable por trigger.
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

-- +goose Down
DROP TRIGGER IF EXISTS tg_ticket_results_sin_delete;
DROP TRIGGER IF EXISTS tg_ticket_results_sin_update;
DROP TABLE IF EXISTS ticket_print_results;