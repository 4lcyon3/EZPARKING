-- +goose Up
-- +goose StatementBegin
CREATE TRIGGER tg_no_borrar_estancias BEFORE DELETE ON stays
BEGIN SELECT RAISE(ABORT,'Las estancias no se eliminan: forman parte del historial'); END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER IF EXISTS tg_no_borrar_estancias;