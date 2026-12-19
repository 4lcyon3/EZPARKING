package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/report"
)

type ReportRepo struct{ db *sql.DB }

func NewReportRepo(db *sql.DB) *ReportRepo { return &ReportRepo{db: db} }

var _ ports.ReportRepository = (*ReportRepo)(nil)

func (r *ReportRepo) Balance(ctx context.Context, from, to time.Time) (report.Balance, error) {
	var b report.Balance
	q := dbtx(ctx, r.db)
	f, t := formatTime(from), formatTime(to)

	if err := q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(total_minor),0), COUNT(*) FROM payments
		 WHERE tipo='COBRO' AND anulado=0 AND hora_corte_utc >= ? AND hora_corte_utc < ?`,
		f, t).Scan(&b.GrossMinor, &b.ChargesCount); err != nil {
		return b, err
	}
	if err := q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(-total_minor),0), COUNT(*) FROM payments
		 WHERE tipo='ANULACION' AND hora_corte_utc >= ? AND hora_corte_utc < ?`,
		f, t).Scan(&b.ReversalsMinor, &b.ReversalsCount); err != nil {
		return b, err
	}
	if err := q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(pp.monto_minor),0)
		 FROM payment_penalties pp JOIN payments p ON p.id = pp.payment_id
		 WHERE p.tipo='COBRO' AND p.anulado=0 AND p.hora_corte_utc >= ? AND p.hora_corte_utc < ?`,
		f, t).Scan(&b.PenaltiesMinor); err != nil {
		return b, err
	}
	err := q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(monto_minor),0), COUNT(*) FROM expenses
		 WHERE anulado=0 AND hora_utc >= ? AND hora_utc < ?`,
		f, t).Scan(&b.ExpensesMinor, &b.ExpensesCount)
	return b, err
}

// REGLA DEL UNION: las dos ramas deben devolver las mismas columnas con los
// mismos tipos y SIN NULL. Una anulación no tiene method_id y un egreso no
// tiene categoría obligatoria; si cualquiera llegara como NULL, el Scan a
// int64 fallaría solo cuando ese tipo de fila apareciera en el resultado.
// Por eso todo campo opcional se normaliza con COALESCE en el origen.
const chargeSelect = `
SELECT p.hora_corte_utc AS at, p.tipo AS kind, s.ticket_code AS reference,
       COALESCE(s.placa_norm, '—') || ' · ' || COALESCE(pm.nombre, '') AS detail,
       p.total_minor AS amount, p.currency_code AS currency,
       COALESCE(p.operador, '') AS operator, p.anulado AS voided,
       COALESCE(p.method_id, 0) AS method_id, 0 AS category_id
FROM payments p
JOIN stays s ON s.id = p.stay_id
LEFT JOIN payment_methods pm ON pm.id = p.method_id`

const expenseSelect = `
SELECT e.hora_utc AS at, 'EGRESO' AS kind, e.concepto AS reference,
       COALESCE(c.nombre, '') AS detail,
       -e.monto_minor AS amount, e.currency_code AS currency,
       COALESCE(e.operador, '') AS operator, e.anulado AS voided,
       0 AS method_id, COALESCE(e.category_id, 0) AS category_id
FROM expenses e
LEFT JOIN expense_categories c ON c.id = e.category_id`

// buildQuery concatena únicamente fragmentos fijos de SQL. Todos los valores,
// incluido el tipo de movimiento, viajan como parámetros.
func (r *ReportRepo) buildQuery(f report.Filter) (string, []any) {
	var body string
	var bodyArgs []any

	switch f.Kind {
	case report.KindCharge, report.KindReversal:
		body = chargeSelect + " WHERE p.tipo = ?"
		bodyArgs = append(bodyArgs, string(f.Kind))
	case report.KindExpense:
		body = expenseSelect
	default:
		body = chargeSelect + " UNION ALL " + expenseSelect
	}

	var cond []string
	var args []any

	cond = append(cond, "at >= ? AND at < ?")
	args = append(args, formatTime(f.From), formatTime(f.To))

	if !f.IncludeVoided {
		cond = append(cond, "voided = 0")
	}
	if f.MethodID != 0 {
		cond = append(cond, "method_id = ?")
		args = append(args, f.MethodID)
	}
	if f.CategoryID != 0 {
		cond = append(cond, "category_id = ?")
		args = append(args, f.CategoryID)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		cond = append(cond, "(reference LIKE ? OR detail LIKE ?)")
		args = append(args, "%"+q+"%", "%"+q+"%")
	}

	query := "SELECT * FROM (" + body + ") WHERE " + strings.Join(cond, " AND ")
	return query, append(bodyArgs, args...)
}

func (r *ReportRepo) Movements(ctx context.Context, f report.Filter) (report.Page, error) {
	query, args := r.buildQuery(f)
	db := dbtx(ctx, r.db)

	var total int
	if err := db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM ("+query+")", args...).Scan(&total); err != nil {
		return report.Page{}, err
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 1000 {
		limit = 1000
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	rows, err := db.QueryContext(ctx, query+" ORDER BY at DESC LIMIT ? OFFSET ?",
		append(args, limit, offset)...)
	if err != nil {
		return report.Page{}, err
	}
	defer rows.Close()

	page := report.Page{Total: total, Items: make([]report.Movement, 0, limit)}
	for rows.Next() {
		m, err := scanMovement(rows)
		if err != nil {
			return report.Page{}, err
		}
		page.Items = append(page.Items, m)
	}
	return page, rows.Err()
}

func (r *ReportRepo) AllMovements(ctx context.Context, f report.Filter) ([]report.Movement, error) {
	query, args := r.buildQuery(f)
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, query+" ORDER BY at ASC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]report.Movement, 0, 256)
	for rows.Next() {
		m, err := scanMovement(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func scanMovement(sc interface{ Scan(...any) error }) (report.Movement, error) {
	var (
		atRaw, kind, reference, detail, currency, operator string
		amount, voided, methodID, categoryID               int64
	)
	if err := sc.Scan(&atRaw, &kind, &reference, &detail, &amount,
		&currency, &operator, &voided, &methodID, &categoryID); err != nil {
		return report.Movement{}, err
	}
	at, err := parseTime(atRaw)
	if err != nil {
		return report.Movement{}, err
	}
	return report.Movement{
		At: at, Kind: report.Kind(kind), Reference: reference, Detail: detail,
		AmountMinor: amount, Currency: currency, Operator: operator, Voided: voided != 0,
	}, nil
}
