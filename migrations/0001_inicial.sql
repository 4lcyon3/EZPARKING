-- +goose Up
CREATE TABLE vehicle_types(
  id INTEGER PRIMARY KEY, nombre TEXT NOT NULL UNIQUE, icono_key TEXT NOT NULL,
  requiere_placa INTEGER NOT NULL DEFAULT 1 CHECK(requiere_placa IN(0,1)),
  activo INTEGER NOT NULL DEFAULT 1 CHECK(activo IN(0,1)),
  creado_utc TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now')));

CREATE TABLE tariff_schemes(
  id INTEGER PRIMARY KEY, nombre_libre TEXT NOT NULL,
  vehicle_type_id INTEGER REFERENCES vehicle_types(id),
  unidad_contratacion TEXT NOT NULL CHECK(unidad_contratacion IN('HORA','DIA','NOCHE','BLOQUE')),
  permite_cantidad INTEGER NOT NULL DEFAULT 0 CHECK(permite_cantidad IN(0,1)),
  activo INTEGER NOT NULL DEFAULT 1,
  creado_utc TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now')));

CREATE TABLE tariff_scheme_versions(
  id INTEGER PRIMARY KEY, scheme_id INTEGER NOT NULL REFERENCES tariff_schemes(id),
  version INTEGER NOT NULL CHECK(version>0), publicado_utc TEXT NOT NULL, UNIQUE(scheme_id,version));

CREATE TABLE tariff_tiers(
  id INTEGER PRIMARY KEY, version_id INTEGER NOT NULL REFERENCES tariff_scheme_versions(id),
  orden INTEGER NOT NULL CHECK(orden>0), kind TEXT NOT NULL CHECK(kind IN('BLOQUE','RECURRENTE')),
  limite_modo TEXT CHECK(limite_modo IN('DURACION','HORA_FIJA')),
  limite_minutos INTEGER CHECK(limite_minutos>0), limite_hora_local TEXT,
  forzar_dia_siguiente INTEGER NOT NULL DEFAULT 0, repetir INTEGER NOT NULL DEFAULT 0,
  unidad_minutos INTEGER CHECK(unidad_minutos>0),
  precio_minor INTEGER NOT NULL CHECK(precio_minor>=0),
  politica_fraccion TEXT NOT NULL DEFAULT 'INICIADA_COMPLETA'
    CHECK(politica_fraccion IN('INICIADA_COMPLETA','PROPORCIONAL')),
  UNIQUE(version_id,orden),
  CHECK((kind='BLOQUE' AND limite_modo IS NOT NULL) OR (kind='RECURRENTE' AND unidad_minutos IS NOT NULL)));

CREATE TABLE stays(
  id INTEGER PRIMARY KEY, ticket_code TEXT NOT NULL UNIQUE,
  vehicle_type_id INTEGER NOT NULL REFERENCES vehicle_types(id),
  placa_norm TEXT, descripcion TEXT, entrada_utc TEXT NOT NULL,
  tariff_version_id INTEGER NOT NULL REFERENCES tariff_scheme_versions(id),
  cantidad_contratada INTEGER NOT NULL DEFAULT 1 CHECK(cantidad_contratada>0),
  cobertura_hasta_utc TEXT NOT NULL, tariff_snapshot_json TEXT NOT NULL,
  ocupacion TEXT NOT NULL DEFAULT 'DENTRO' CHECK(ocupacion IN('DENTRO','SALIDO')),
  financiero TEXT NOT NULL DEFAULT 'PENDIENTE' CHECK(financiero IN('PENDIENTE','PAGADO','ANULADO')),
  incidencia TEXT NOT NULL DEFAULT 'NINGUNA'
    CHECK(incidencia IN('NINGUNA','FUERA_HORARIO','PERIODO_VENCIDO','FUGA','RETIRO_AUTORIZADO','OTRO')),
  salida_fisica_utc TEXT, salida_modo TEXT CHECK(salida_modo IN('AUTOMATICA','MANUAL')),
  operador TEXT);

CREATE UNIQUE INDEX ux_placa_activa ON stays(placa_norm)
  WHERE ocupacion='DENTRO' AND placa_norm IS NOT NULL;
CREATE INDEX ix_stays_entrada ON stays(entrada_utc);
CREATE INDEX ix_stays_ocupacion ON stays(ocupacion, entrada_utc);

CREATE TABLE payment_methods(
  id INTEGER PRIMARY KEY, nombre TEXT NOT NULL UNIQUE,
  icono_key TEXT NOT NULL DEFAULT 'cash', activo INTEGER NOT NULL DEFAULT 1);

CREATE TABLE penalties(
  id INTEGER PRIMARY KEY, nombre TEXT NOT NULL UNIQUE, descripcion TEXT,
  monto_minor INTEGER NOT NULL CHECK(monto_minor>=0), activo INTEGER NOT NULL DEFAULT 1);

CREATE TABLE payments(
  id INTEGER PRIMARY KEY, stay_id INTEGER NOT NULL REFERENCES stays(id),
  tipo TEXT NOT NULL CHECK(tipo IN('COBRO','ANULACION')),
  anula_payment_id INTEGER REFERENCES payments(id),
  idempotency_key TEXT NOT NULL UNIQUE,
  anulado INTEGER NOT NULL DEFAULT 0 CHECK(anulado IN(0,1)),
  hora_corte_utc TEXT NOT NULL, currency_code TEXT NOT NULL CHECK(length(currency_code)=3),
  tarifa_minor INTEGER NOT NULL, penalidades_minor INTEGER NOT NULL, total_minor INTEGER NOT NULL,
  method_id INTEGER REFERENCES payment_methods(id), referencia TEXT,
  desglose_json TEXT NOT NULL, motivo_anulacion TEXT, operador TEXT,
  CHECK(total_minor = tarifa_minor + penalidades_minor),
  CHECK((tipo='COBRO' AND total_minor>=0 AND anula_payment_id IS NULL)
     OR (tipo='ANULACION' AND total_minor<=0 AND anula_payment_id IS NOT NULL AND motivo_anulacion IS NOT NULL)));

CREATE UNIQUE INDEX ux_cobro_activo_por_estancia ON payments(stay_id) WHERE tipo='COBRO' AND anulado=0;
CREATE UNIQUE INDEX ux_una_anulacion_por_cobro ON payments(anula_payment_id) WHERE tipo='ANULACION';
CREATE INDEX ix_payments_hora ON payments(hora_corte_utc);

CREATE TABLE payment_penalties(
  id INTEGER PRIMARY KEY, payment_id INTEGER NOT NULL REFERENCES payments(id),
  penalty_id INTEGER NOT NULL REFERENCES penalties(id),
  nombre_snapshot TEXT NOT NULL, monto_minor INTEGER NOT NULL CHECK(monto_minor>=0));

CREATE TABLE withdrawals(
  id INTEGER PRIMARY KEY, stay_id INTEGER NOT NULL UNIQUE REFERENCES stays(id),
  motivo TEXT NOT NULL CHECK(motivo IN('FUGA','AUTORIZADO','OTRO')),
  descripcion TEXT, hora_utc TEXT NOT NULL,
  perdida_estimada_minor INTEGER NOT NULL DEFAULT 0 CHECK(perdida_estimada_minor>=0), operador TEXT);

CREATE TABLE incidents(
  id INTEGER PRIMARY KEY, stay_id INTEGER NOT NULL REFERENCES stays(id),
  tipo TEXT NOT NULL, motivo TEXT, detectado_utc TEXT NOT NULL, resuelto_utc TEXT);
CREATE INDEX ix_incidents_stay ON incidents(stay_id);

CREATE TABLE blacklist(
  id INTEGER PRIMARY KEY, placa_norm TEXT NOT NULL UNIQUE, motivo TEXT NOT NULL,
  creado_utc TEXT NOT NULL, activo INTEGER NOT NULL DEFAULT 1);

CREATE TABLE expense_categories(
  id INTEGER PRIMARY KEY, nombre TEXT NOT NULL UNIQUE, activo INTEGER NOT NULL DEFAULT 1);

CREATE TABLE expenses(
  id INTEGER PRIMARY KEY, concepto TEXT NOT NULL,
  category_id INTEGER REFERENCES expense_categories(id),
  monto_minor INTEGER NOT NULL CHECK(monto_minor>0),
  currency_code TEXT NOT NULL CHECK(length(currency_code)=3),
  hora_utc TEXT NOT NULL, observaciones TEXT, operador TEXT);
CREATE INDEX ix_expenses_hora ON expenses(hora_utc);

CREATE TABLE settings(
  clave TEXT PRIMARY KEY, valor_json TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1, actualizado_utc TEXT NOT NULL);

CREATE TABLE installation_profile(
  id INTEGER PRIMARY KEY CHECK(id=1),
  currency_code TEXT NOT NULL CHECK(length(currency_code)=3),
  minor_digits INTEGER NOT NULL CHECK(minor_digits IN(0,2,3)),
  pais TEXT, timezone TEXT NOT NULL, idioma TEXT NOT NULL,
  onboarding_completado INTEGER NOT NULL DEFAULT 0, creado_utc TEXT NOT NULL);

CREATE TABLE audit_log(
  id INTEGER PRIMARY KEY, hora_utc TEXT NOT NULL, operador TEXT, tipo_op TEXT NOT NULL,
  entidad TEXT, entidad_id INTEGER, antes_json TEXT, despues_json TEXT, descripcion TEXT);
CREATE INDEX ix_audit_hora ON audit_log(hora_utc);

CREATE VIEW v_movimientos AS
  SELECT hora_corte_utc AS hora,
         CASE tipo WHEN 'COBRO' THEN 'INGRESO' ELSE 'ANULACION' END AS clase,
         total_minor AS monto, currency_code FROM payments
  UNION ALL
  SELECT hora_utc, 'EGRESO', -monto_minor, currency_code FROM expenses;

-- +goose StatementBegin
CREATE TRIGGER tg_no_borrar_pagos BEFORE DELETE ON payments
BEGIN SELECT RAISE(ABORT,'Los registros financieros no se eliminan'); END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER tg_no_borrar_egresos BEFORE DELETE ON expenses
BEGIN SELECT RAISE(ABORT,'Los registros financieros no se eliminan'); END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER tg_no_borrar_retiros BEFORE DELETE ON withdrawals
BEGIN SELECT RAISE(ABORT,'Los retiros no se eliminan'); END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER tg_audit_sin_update BEFORE UPDATE ON audit_log
BEGIN SELECT RAISE(ABORT,'Auditoria inmutable'); END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER tg_audit_sin_delete BEFORE DELETE ON audit_log
BEGIN SELECT RAISE(ABORT,'Auditoria inmutable'); END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER tg_divisa_bloqueada BEFORE UPDATE OF currency_code ON installation_profile
  WHEN (SELECT COUNT(*) FROM payments)>0
BEGIN SELECT RAISE(ABORT,'Divisa bloqueada: existen movimientos financieros'); END;
-- +goose StatementEnd

-- +goose Down
DROP VIEW IF EXISTS v_movimientos;
DROP TABLE IF EXISTS audit_log, settings, installation_profile, expenses, expense_categories,
  blacklist, incidents, withdrawals, payment_penalties, payments, penalties, payment_methods,
  stays, tariff_tiers, tariff_scheme_versions, tariff_schemes, vehicle_types;