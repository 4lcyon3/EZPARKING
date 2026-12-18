package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/withdrawal"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

type WithdrawalRepo struct{ db *sql.DB }

func NewWithdrawalRepo(db *sql.DB) *WithdrawalRepo { return &WithdrawalRepo{db: db} }

var _ ports.WithdrawalRepository = (*WithdrawalRepo)(nil)

func (r *WithdrawalRepo) Insert(ctx context.Context, w *withdrawal.Withdrawal) error {
	id, err := sqlcgen.New(dbtx(ctx, r.db)).InsertWithdrawal(ctx, sqlcgen.InsertWithdrawalParams{
		StayID:               w.StayID,
		Motivo:               string(w.Reason),
		Descripcion:          nullString(w.Description),
		HoraUtc:              formatTime(w.At),
		PerdidaEstimadaMinor: int64(w.EstimatedLossMinor),
		Operador:             nullString(w.Operator),
	})
	if err != nil {
		return mapConstraintError(err)
	}
	w.ID = id
	return nil
}

func (r *WithdrawalRepo) GetActiveByStay(ctx context.Context, stayID int64) (*withdrawal.Withdrawal, error) {
	row, err := sqlcgen.New(dbtx(ctx, r.db)).GetActiveWithdrawalByStay(ctx, stayID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	at, err := parseTime(row.HoraUtc)
	if err != nil {
		return nil, err
	}
	return &withdrawal.Withdrawal{
		ID: row.ID, StayID: row.StayID, Reason: withdrawal.Reason(row.Motivo),
		Description: row.Descripcion.String, At: at,
		EstimatedLossMinor: money.Amount(row.PerdidaEstimadaMinor),
		Operator:           row.Operador.String,
	}, nil
}

func (r *WithdrawalRepo) Revert(ctx context.Context, id int64, reason string, at time.Time) error {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).RevertWithdrawal(ctx, sqlcgen.RevertWithdrawalParams{
		MotivoReversion: sql.NullString{String: reason, Valid: reason != ""},
		RevertidoUtc:    sql.NullString{String: formatTime(at), Valid: true},
		ID:              id,
	})
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		return domain.ErrWithdrawalNotFound
	}
	return nil
}
