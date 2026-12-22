-- +goose Up
-- Mismo ciclo de vida que las tarifas: activo → inactivo → archivado.
-- Un registro con historial se archiva; solo se borra el que nunca se usó.
ALTER TABLE vehicle_types ADD COLUMN archivado INTEGER NOT NULL DEFAULT 0 CHECK(archivado IN(0,1));
ALTER TABLE payment_methods ADD COLUMN archivado INTEGER NOT NULL DEFAULT 0 CHECK(archivado IN(0,1));
ALTER TABLE penalties ADD COLUMN archivado INTEGER NOT NULL DEFAULT 0 CHECK(archivado IN(0,1));
ALTER TABLE expense_categories ADD COLUMN archivado INTEGER NOT NULL DEFAULT 0 CHECK(archivado IN(0,1));

-- +goose Down
ALTER TABLE expense_categories DROP COLUMN archivado;
ALTER TABLE penalties DROP COLUMN archivado;
ALTER TABLE payment_methods DROP COLUMN archivado;
ALTER TABLE vehicle_types DROP COLUMN archivado;