package sqlite

import (
	"context"
	"database/sql"

	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/payment"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

type PenaltyRepo struct{ db *sql.DB }

func NewPenaltyRepo(db *sql.DB) *PenaltyRepo { return &PenaltyRepo{db: db} }

var _ ports.PenaltyRepository = (*PenaltyRepo)(nil)

func (r *PenaltyRepo) List(ctx context.Context) ([]payment.Penalty, error) {
	rows, err := sqlcgen.New(dbtx(ctx, r.db)).ListPenalties(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]payment.Penalty, 0, len(rows))
	for _, p := range rows {
		out = append(out, payment.Penalty{
			ID: p.ID, Name: p.Nombre, Description: p.Descripcion.String,
			AmountMinor: money.Amount(p.MontoMinor), Active: p.Activo != 0,
		})
	}
	return out, nil
}

type PaymentMethodRepo struct{ db *sql.DB }

func NewPaymentMethodRepo(db *sql.DB) *PaymentMethodRepo { return &PaymentMethodRepo{db: db} }

var _ ports.PaymentMethodRepository = (*PaymentMethodRepo)(nil)

func (r *PaymentMethodRepo) List(ctx context.Context) ([]payment.Method, error) {
	rows, err := sqlcgen.New(dbtx(ctx, r.db)).ListPaymentMethods(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]payment.Method, 0, len(rows))
	for _, m := range rows {
		out = append(out, payment.Method{ID: m.ID, Name: m.Nombre, IconKey: m.IconoKey, Active: m.Activo != 0})
	}
	return out, nil
}
