-- Consultas de ezparking. Fuente unica para sqlc.
-- Regla de formato: cada SELECT en UNA sola linea. sqlc expande el asterisco
-- y, con clausulas partidas en varias lineas, puede concatenar tokens.

-- name: InsertStay :execlastid
INSERT INTO stays (ticket_code, vehicle_type_id, placa_norm, descripcion, entrada_utc, tariff_version_id, cantidad_contratada, cobertura_hasta_utc, tariff_snapshot_json, ocupacion, financiero, incidencia, operador) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?);

-- name: GetStayByID :one
SELECT * FROM stays WHERE id = ?;

-- name: GetActiveStayByPlate :one
SELECT * FROM stays WHERE placa_norm = ? AND ocupacion = 'DENTRO' LIMIT 1;

-- name: CountStaysInside :one
SELECT COUNT(*) FROM stays WHERE ocupacion = 'DENTRO';

-- name: NextTicketNumber :one
SELECT CAST(COALESCE(MAX(id), 0) + 1 AS INTEGER) FROM stays;

-- name: UpdateStayDetails :execrows
UPDATE stays SET placa_norm = ?, descripcion = ?, vehicle_type_id = ?, tariff_version_id = ?, cantidad_contratada = ?, cobertura_hasta_utc = ?, tariff_snapshot_json = ? WHERE id = ? AND financiero = 'PENDIENTE';

-- name: MarkStayPaid :execrows
UPDATE stays SET financiero = 'PAGADO' WHERE id = ? AND financiero = 'PENDIENTE';

-- name: MarkStayPaidAndOut :execrows
UPDATE stays SET financiero = 'PAGADO', ocupacion = 'SALIDO', salida_fisica_utc = ?, salida_modo = 'AUTOMATICA' WHERE id = ? AND financiero = 'PENDIENTE';

-- name: MarkStayOut :execrows
UPDATE stays SET ocupacion = 'SALIDO', salida_fisica_utc = ?, salida_modo = 'MANUAL' WHERE id = ? AND ocupacion = 'DENTRO';

-- name: MarkStayReopened :execrows
UPDATE stays SET financiero = 'PENDIENTE', ocupacion = 'DENTRO', salida_fisica_utc = NULL, salida_modo = NULL WHERE id = ?;

-- name: InsertPayment :execlastid
INSERT INTO payments (stay_id, tipo, idempotency_key, hora_corte_utc, currency_code, tarifa_minor, penalidades_minor, total_minor, method_id, referencia, desglose_json, operador) VALUES (?,'COBRO',?,?,?,?,?,?,?,?,?,?);

-- name: InsertPaymentPenalty :exec
INSERT INTO payment_penalties (payment_id, penalty_id, nombre_snapshot, monto_minor) VALUES (?,?,?,?);

-- name: InsertReversal :execlastid
INSERT INTO payments (stay_id, tipo, anula_payment_id, idempotency_key, hora_corte_utc, currency_code, tarifa_minor, penalidades_minor, total_minor, desglose_json, motivo_anulacion, operador) VALUES (?,'ANULACION',?,?,?,?,?,?,?,'{}',?,?);

-- name: MarkPaymentVoided :execrows
UPDATE payments SET anulado = 1 WHERE id = ? AND anulado = 0;

-- name: GetActiveChargeByStay :one
SELECT * FROM payments WHERE stay_id = ? AND tipo = 'COBRO' AND anulado = 0 LIMIT 1;

-- name: GetPaymentByID :one
SELECT * FROM payments WHERE id = ?;

-- name: CountPaymentsByIdempotencyKey :one
SELECT COUNT(*) FROM payments WHERE idempotency_key = ?;

-- name: ListPaymentPenalties :many
SELECT * FROM payment_penalties WHERE payment_id = ? ORDER BY id;

-- name: GetTariffVersion :one
SELECT * FROM tariff_scheme_versions WHERE id = ?;

-- name: LatestTariffVersion :one
SELECT * FROM tariff_scheme_versions WHERE scheme_id = ? ORDER BY version DESC LIMIT 1;

-- name: ListTariffTiersByVersion :many
SELECT * FROM tariff_tiers WHERE version_id = ? ORDER BY orden;

-- name: ListTariffSchemes :many
SELECT * FROM tariff_schemes WHERE activo = 1 ORDER BY nombre_libre;

-- name: GetTariffScheme :one
SELECT * FROM tariff_schemes WHERE id = ?;

-- name: ListVehicleTypes :many
SELECT * FROM vehicle_types ORDER BY nombre;

-- name: GetVehicleType :one
SELECT * FROM vehicle_types WHERE id = ?;

-- name: GetInstallationProfile :one
SELECT * FROM installation_profile WHERE id = 1;

-- name: ListPenalties :many
SELECT * FROM penalties WHERE activo = 1 ORDER BY nombre;

-- name: ListPaymentMethods :many
SELECT * FROM payment_methods WHERE activo = 1 ORDER BY id;

-- name: InsertWithdrawal :execlastid
INSERT INTO withdrawals (stay_id, motivo, descripcion, hora_utc, perdida_estimada_minor, operador) VALUES (?,?,?,?,?,?);

-- name: GetActiveWithdrawalByStay :one
SELECT * FROM withdrawals WHERE stay_id = ? AND revertido = 0 LIMIT 1;

-- name: RevertWithdrawal :execrows
UPDATE withdrawals SET revertido = 1, motivo_reversion = ?, revertido_utc = ? WHERE id = ? AND revertido = 0;

-- name: UpsertBlacklist :execlastid
INSERT INTO blacklist (placa_norm, motivo, creado_utc, activo) VALUES (?,?,?,1) ON CONFLICT(placa_norm) DO UPDATE SET motivo = excluded.motivo, activo = 1, creado_utc = excluded.creado_utc;

-- name: DeactivateBlacklist :execrows
UPDATE blacklist SET activo = 0 WHERE placa_norm = ? AND activo = 1;

-- name: ReactivateBlacklist :execrows
UPDATE blacklist SET activo = 1, motivo = ?, creado_utc = ? WHERE placa_norm = ? AND activo = 0;

-- name: GetBlacklistByPlate :one
SELECT * FROM blacklist WHERE placa_norm = ? LIMIT 1;

-- name: CountBlacklist :one
SELECT COUNT(*) FROM blacklist WHERE activo = ? AND (placa_norm LIKE ? OR motivo LIKE ?);

-- name: ListBlacklist :many
SELECT * FROM blacklist WHERE activo = ? AND (placa_norm LIKE ? OR motivo LIKE ?) ORDER BY creado_utc DESC LIMIT ? OFFSET ?;

-- name: InsertExpense :execlastid
INSERT INTO expenses (concepto, category_id, monto_minor, currency_code, hora_utc, observaciones, operador) VALUES (?,?,?,?,?,?,?);

-- name: VoidExpense :execrows
UPDATE expenses SET anulado = 1, motivo_anulacion = ?, anulado_utc = ? WHERE id = ? AND anulado = 0;

-- name: ListExpenseCategories :many
SELECT * FROM expense_categories WHERE activo = 1 ORDER BY nombre;

-- name: ListAllTariffSchemes :many
SELECT * FROM tariff_schemes ORDER BY nombre_libre;

-- name: InsertTariffScheme :execlastid
INSERT INTO tariff_schemes (nombre_libre, vehicle_type_id, unidad_contratacion, permite_cantidad, activo, creado_utc) VALUES (?,?,?,?,1,?);

-- name: UpdateTariffScheme :execrows
UPDATE tariff_schemes SET nombre_libre = ?, vehicle_type_id = ?, unidad_contratacion = ?, permite_cantidad = ? WHERE id = ?;

-- name: SetTariffSchemeActive :execrows
UPDATE tariff_schemes SET activo = ? WHERE id = ?;

-- name: NextTariffVersionNumber :one
SELECT CAST(COALESCE(MAX(version), 0) + 1 AS INTEGER) FROM tariff_scheme_versions WHERE scheme_id = ?;

-- name: InsertTariffVersion :execlastid
INSERT INTO tariff_scheme_versions (scheme_id, version, publicado_utc) VALUES (?,?,?);

-- name: InsertTariffTier :exec
INSERT INTO tariff_tiers (version_id, orden, kind, limite_modo, limite_minutos, limite_hora_local, forzar_dia_siguiente, repetir, unidad_minutos, precio_minor, politica_fraccion) VALUES (?,?,?,?,?,?,?,?,?,?,?);