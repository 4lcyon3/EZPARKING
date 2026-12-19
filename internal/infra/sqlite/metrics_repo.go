package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/metrics"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// MetricsRepo usa SQL agregado escrito a mano: las expresiones SUM/CASE/JOIN
// devolverían tipos ambiguos desde el generador, y aquí preferimos control
// explícito sobre cada columna que se escanea.
type MetricsRepo struct{ db *sql.DB }

func NewMetricsRepo(db *sql.DB) *MetricsRepo { return &MetricsRepo{db: db} }

var _ ports.MetricsRepository = (*MetricsRepo)(nil)

func (r *MetricsRepo) InsideNow(ctx context.Context) (int, error) {
	var n int
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		"SELECT COUNT(*) FROM stays WHERE ocupacion = 'DENTRO'").Scan(&n)
	return n, err
}

// ExitedBetween cuenta salidas CON pago. Las fugas y retiros se cuentan aparte
// en TheftsBetween: si ambos indicadores incluyeran las mismas filas, el panel
// mostraría el mismo vehículo dos veces y el total de salidas no cuadraría.
func (r *MetricsRepo) ExitedBetween(ctx context.Context, from, to time.Time) (int, error) {
	var n int
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		`SELECT COUNT(*) FROM stays
		 WHERE salida_fisica_utc >= ? AND salida_fisica_utc < ? AND financiero = 'PAGADO'`,
		formatTime(from), formatTime(to)).Scan(&n)
	return n, err
}

func (r *MetricsRepo) TheftsBetween(ctx context.Context, from, to time.Time) (int, error) {
	var n int
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		`SELECT COUNT(*) FROM withdrawals
		 WHERE motivo = 'FUGA' AND revertido = 0 AND hora_utc >= ? AND hora_utc < ?`,
		formatTime(from), formatTime(to)).Scan(&n)
	return n, err
}

func (r *MetricsRepo) MoneyBetween(ctx context.Context, from, to time.Time) (metrics.MoneyTotals, error) {
	var t metrics.MoneyTotals
	q := dbtx(ctx, r.db)

	err := q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(total_minor),0), COUNT(*) FROM payments
		 WHERE tipo='COBRO' AND anulado=0 AND hora_corte_utc >= ? AND hora_corte_utc < ?`,
		formatTime(from), formatTime(to)).Scan(&t.GrossMinor, &t.ChargesCount)
	if err != nil {
		return t, err
	}
	err = q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(-total_minor),0) FROM payments
		 WHERE tipo='ANULACION' AND hora_corte_utc >= ? AND hora_corte_utc < ?`,
		formatTime(from), formatTime(to)).Scan(&t.ReversalsMinor)
	if err != nil {
		return t, err
	}
	err = q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(pp.monto_minor),0)
		 FROM payment_penalties pp JOIN payments p ON p.id = pp.payment_id
		 WHERE p.tipo='COBRO' AND p.anulado=0 AND p.hora_corte_utc >= ? AND p.hora_corte_utc < ?`,
		formatTime(from), formatTime(to)).Scan(&t.PenaltiesMinor)
	return t, err
}

// PaymentsBetween trae solo los asientos que cuentan para el neto:
// cobros activos (positivos) y anulaciones (negativas).
func (r *MetricsRepo) PaymentsBetween(ctx context.Context, from, to time.Time) ([]ports.PaymentSample, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx,
		`SELECT hora_corte_utc, tipo, total_minor FROM payments
		 WHERE ((tipo='COBRO' AND anulado=0) OR tipo='ANULACION')
		   AND hora_corte_utc >= ? AND hora_corte_utc < ?
		 ORDER BY hora_corte_utc`,
		formatTime(from), formatTime(to))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ports.PaymentSample, 0, 32)
	for rows.Next() {
		var atRaw, kind string
		var total int64
		if err := rows.Scan(&atRaw, &kind, &total); err != nil {
			return nil, err
		}
		at, err := parseTime(atRaw)
		if err != nil {
			return nil, err
		}
		out = append(out, ports.PaymentSample{At: at, Kind: kind, TotalMinor: total})
	}
	return out, rows.Err()
}
