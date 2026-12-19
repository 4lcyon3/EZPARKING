-- +goose Up
ALTER TABLE expenses ADD COLUMN anulado INTEGER NOT NULL DEFAULT 0 CHECK(anulado IN(0,1));
ALTER TABLE expenses ADD COLUMN motivo_anulacion TEXT;
ALTER TABLE expenses ADD COLUMN anulado_utc TEXT;

-- La vista debe excluir los egresos anulados: si no, el neto seguiría
-- restando un gasto que ya se corrigió.
DROP VIEW IF EXISTS v_movimientos;
CREATE VIEW v_movimientos AS
  SELECT hora_corte_utc AS hora,
         CASE tipo WHEN 'COBRO' THEN 'INGRESO' ELSE 'ANULACION' END AS clase,
         total_minor AS monto, currency_code FROM payments
  UNION ALL
  SELECT hora_utc, 'EGRESO', -monto_minor, currency_code FROM expenses WHERE anulado = 0;

-- Categorías iniciales editables desde Configuración (Fase 7).
INSERT OR IGNORE INTO expense_categories(id,nombre,activo) VALUES
  (1,'Servicios',1),(2,'Mantenimiento',1),(3,'Personal',1),(4,'Insumos',1),(5,'Otros',1);

-- +goose Down
DROP VIEW IF EXISTS v_movimientos;
ALTER TABLE expenses DROP COLUMN anulado_utc;
ALTER TABLE expenses DROP COLUMN motivo_anulacion;
ALTER TABLE expenses DROP COLUMN anulado;
CREATE VIEW v_movimientos AS
  SELECT hora_corte_utc AS hora,
         CASE tipo WHEN 'COBRO' THEN 'INGRESO' ELSE 'ANULACION' END AS clase,
         total_minor AS monto, currency_code FROM payments
  UNION ALL
  SELECT hora_utc, 'EGRESO', -monto_minor, currency_code FROM expenses;