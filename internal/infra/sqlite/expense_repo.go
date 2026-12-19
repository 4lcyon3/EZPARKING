package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/expense"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

type ExpenseRepo struct{ db *sql.DB }

func NewExpenseRepo(db *sql.DB) *ExpenseRepo { return &ExpenseRepo{db: db} }

var _ ports.ExpenseRepository = (*ExpenseRepo)(nil)

func (r *ExpenseRepo) Insert(ctx context.Context, e *expense.Expense) error {
	id, err := sqlcgen.New(dbtx(ctx, r.db)).InsertExpense(ctx, sqlcgen.InsertExpenseParams{
		Concepto:      e.Concept,
		CategoryID:    sql.NullInt64{Int64: e.CategoryID, Valid: e.CategoryID != 0},
		MontoMinor:    int64(e.AmountMinor),
		CurrencyCode:  string(e.Currency),
		HoraUtc:       formatTime(e.At),
		Observaciones: nullString(e.Notes),
		Operador:      nullString(e.Operator),
	})
	if err != nil {
		return mapConstraintError(err)
	}
	e.ID = id
	return nil
}

const expenseColumns = `e.id, e.concepto, e.category_id, c.nombre, e.monto_minor,
	e.currency_code, e.hora_utc, e.observaciones, e.operador, e.anulado, e.motivo_anulacion`

const expenseJoin = ` FROM expenses e LEFT JOIN expense_categories c ON c.id = e.category_id`

func (r *ExpenseRepo) Get(ctx context.Context, id int64) (*expense.Expense, error) {
	row := dbtx(ctx, r.db).QueryRowContext(ctx,
		"SELECT "+expenseColumns+expenseJoin+" WHERE e.id = ?", id)
	e, err := scanExpense(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrExpenseNotFound
	}
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *ExpenseRepo) Void(ctx context.Context, id int64, reason string, at time.Time) error {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).VoidExpense(ctx, sqlcgen.VoidExpenseParams{
		MotivoAnulacion: sql.NullString{String: reason, Valid: reason != ""},
		AnuladoUtc:      sql.NullString{String: formatTime(at), Valid: true},
		ID:              id,
	})
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		if _, e := r.Get(ctx, id); e != nil {
			return e
		}
		return domain.ErrExpenseAlreadyVoided
	}
	return nil
}

func (r *ExpenseRepo) Categories(ctx context.Context) ([]expense.Category, error) {
	rows, err := sqlcgen.New(dbtx(ctx, r.db)).ListExpenseCategories(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]expense.Category, 0, len(rows))
	for _, c := range rows {
		out = append(out, expense.Category{ID: c.ID, Name: c.Nombre, Active: c.Activo != 0})
	}
	return out, nil
}

// List concatena solo fragmentos fijos de SQL; todo valor del usuario viaja
// como parámetro. El total y la suma comparten el mismo WHERE para que la
// cifra mostrada corresponda exactamente a las filas listadas.
func (r *ExpenseRepo) List(ctx context.Context, f expense.Filter) (expense.Page, error) {
	var cond []string
	var args []any

	if q := strings.TrimSpace(f.Query); q != "" {
		cond = append(cond, "(e.concepto LIKE ? OR e.observaciones LIKE ?)")
		args = append(args, "%"+q+"%", "%"+q+"%")
	}
	if f.CategoryID != 0 {
		cond = append(cond, "e.category_id = ?")
		args = append(args, f.CategoryID)
	}
	if f.From != nil {
		cond = append(cond, "e.hora_utc >= ?")
		args = append(args, formatTime(*f.From))
	}
	if f.To != nil {
		cond = append(cond, "e.hora_utc < ?")
		args = append(args, formatTime(*f.To))
	}
	if !f.IncludeVoided {
		cond = append(cond, "e.anulado = 0")
	}

	where := ""
	if len(cond) > 0 {
		where = " WHERE " + strings.Join(cond, " AND ")
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	db := dbtx(ctx, r.db)

	var total int
	var sum int64
	err := db.QueryRowContext(ctx,
		"SELECT COUNT(*), COALESCE(SUM(CASE WHEN e.anulado = 0 THEN e.monto_minor ELSE 0 END),0)"+
			expenseJoin+where, args...).Scan(&total, &sum)
	if err != nil {
		return expense.Page{}, err
	}

	rows, err := db.QueryContext(ctx,
		"SELECT "+expenseColumns+expenseJoin+where+" ORDER BY e.hora_utc DESC, e.id DESC LIMIT ? OFFSET ?",
		append(args, limit, offset)...)
	if err != nil {
		return expense.Page{}, err
	}
	defer rows.Close()

	page := expense.Page{Total: total, SumMinor: money.Amount(sum), Items: make([]expense.Expense, 0, limit)}
	for rows.Next() {
		e, err := scanExpense(rows)
		if err != nil {
			return expense.Page{}, err
		}
		page.Items = append(page.Items, *e)
	}
	return page, rows.Err()
}

func scanExpense(sc interface{ Scan(...any) error }) (*expense.Expense, error) {
	var (
		id, monto, anulado        int64
		concepto, currency, hora  string
		categoryID                sql.NullInt64
		categoryName, notes, oper sql.NullString
		voidReason                sql.NullString
	)
	if err := sc.Scan(&id, &concepto, &categoryID, &categoryName, &monto,
		&currency, &hora, &notes, &oper, &anulado, &voidReason); err != nil {
		return nil, err
	}
	at, err := parseTime(hora)
	if err != nil {
		return nil, err
	}
	return &expense.Expense{
		ID: id, Concept: concepto, CategoryID: categoryID.Int64, CategoryName: categoryName.String,
		AmountMinor: money.Amount(monto), Currency: money.CurrencyCode(currency), At: at,
		Notes: notes.String, Operator: oper.String,
		Voided: anulado != 0, VoidReason: voidReason.String,
	}, nil
}
