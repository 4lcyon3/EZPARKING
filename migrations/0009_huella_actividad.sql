-- +goose Up
-- La señal de actividad pasa a ser una huella del estado de los datos: un
-- respaldo no debe provocarse a sí mismo, y un cambio sin auditar tampoco
-- debe quedarse sin copia.
ALTER TABLE maintenance_settings ADD COLUMN last_activity TEXT NOT NULL DEFAULT '';
ALTER TABLE maintenance_settings DROP COLUMN last_audit_count;

-- +goose Down
ALTER TABLE maintenance_settings ADD COLUMN last_audit_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE maintenance_settings DROP COLUMN last_activity;