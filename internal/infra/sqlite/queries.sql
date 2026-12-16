-- name: InsertStay :execlastid
INSERT INTO stays (
  ticket_code, vehicle_type_id, placa_norm, descripcion, entrada_utc,
  tariff_version_id, cantidad_contratada, cobertura_hasta_utc, tariff_snapshot_json,
  ocupacion, financiero, incidencia, operador
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetStayByID :one
SELECT * FROM stays WHERE id = ?;

-- name: GetActiveStayByPlate :one
SELECT * FROM stays WHERE placa_norm = ? AND ocupacion = 'DENTRO' LIMIT 1;

-- name: CountStaysInside :one
SELECT COUNT(*) FROM stays WHERE ocupacion = 'DENTRO';

-- name: MarkStayPaid :execrows
UPDATE stays SET financiero = 'PAGADO' WHERE id = ? AND financiero = 'PENDIENTE';

-- name: MarkStayPaidAndOut :execrows
UPDATE stays SET financiero = 'PAGADO', ocupacion = 'SALIDO',
  salida_fisica_utc = ?, salida_modo = 'AUTOMATICA'
WHERE id = ? AND financiero = 'PENDIENTE';

-- name: MarkStayOut :execrows
UPDATE stays SET ocupacion = 'SALIDO', salida_fisica_utc = ?, salida_modo = 'MANUAL'
WHERE id = ? AND ocupacion = 'DENTRO';

-- name: MarkStayReopened :execrows
UPDATE stays SET financiero = 'PENDIENTE', ocupacion = 'DENTRO',
  salida_fisica_utc = NULL, salida_modo = NULL
WHERE id = ?;

-- name: InsertPayment :execlastid
INSERT INTO payments (
  stay_id, tipo, idempotency_key, hora_corte_utc, currency_code,
  tarifa_minor, penalidades_minor, total_minor, method_id, referencia, desglose_json, operador
) VALUES (?, 'COBRO', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: InsertPaymentPenalty :exec
INSERT INTO payment_penalties (payment_id, penalty_id, nombre_snapshot, monto_minor)
VALUES (?, ?, ?, ?);

-- name: InsertReversal :execlastid
INSERT INTO payments (
  stay_id, tipo, anula_payment_id, idempotency_key, hora_corte_utc, currency_code,
  tarifa_minor, penalidades_minor, total_minor, desglose_json, motivo_anulacion, operador
) VALUES (?, 'ANULACION', ?, ?, ?, ?, ?, ?, ?, '{}', ?, ?);

-- name: MarkPaymentVoided :execrows
UPDATE payments SET anulado = 1 WHERE id = ? AND anulado = 0;

-- name: GetActiveChargeByStay :one
SELECT * FROM payments WHERE stay_id = ? AND tipo = 'COBRO' AND anulado = 0 LIMIT 1;

-- name: CountPaymentsByIdempotencyKey :one
SELECT COUNT(*) FROM payments WHERE idempotency_key = ?;

-- name: GetTariffVersion :one
SELECT * FROM tariff_scheme_versions WHERE id = ?;

-- name: ListTariffTiersByVersion :many
SELECT * FROM tariff_tiers WHERE version_id = ? ORDER BY orden;

-- name: GetPaymentByID :one
SELECT * FROM payments WHERE id = ?;

-- name: ListPaymentPenalties :many
SELECT * FROM payment_penalties WHERE payment_id = ? ORDER BY id;

-- name: ListVehicleTypes :many
SELECT * FROM vehicle_types ORDER BY nombre;

-- name: GetVehicleType :one
SELECT * FROM vehicle_types WHERE id = ?;

-- name: ListTariffSchemes :many
SELECT * FROM tariff_schemes WHERE activo = 1 ORDER BY nombre_libre;

-- name: GetTariffScheme :one
SELECT * FROM tariff_schemes WHERE id = ?;

-- name: LatestTariffVersion :one
SELECT * FROM tariff_scheme_versions WHERE scheme_id = ? ORDER BY version DESC LIMIT 1;

-- name: GetInstallationProfile :one
SELECT * FROM installation_profile WHERE id = 1;

-- name: NextTicketNumber :one
SELECT CAST(COALESCE(MAX(id), 0) + 1 AS INTEGER) FROM stays;

-- name: UpdateStayDetails :execrows
UPDATE stays SET placa_norm = ?, descripcion = ?, vehicle_type_id = ?, tariff_version_id = ?,
  cantidad_contratada = ?, cobertura_hasta_utc = ?, tariff_snapshot_json = ?
WHERE id = ? AND financiero = 'PENDIENTE';