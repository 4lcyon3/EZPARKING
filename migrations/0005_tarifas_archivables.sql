-- +goose Up
-- Archivado es el tercer estado: la tarifa sale de la lista de gestión pero
-- sus versiones siguen existiendo para los reportes y cobros históricos.
ALTER TABLE tariff_schemes ADD COLUMN archivado INTEGER NOT NULL DEFAULT 0 CHECK(archivado IN(0,1));

-- +goose Down
ALTER TABLE tariff_schemes DROP COLUMN archivado;