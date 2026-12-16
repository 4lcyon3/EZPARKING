package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/payment"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

type PaymentRepo struct{ db *sql.DB }

func NewPaymentRepo(db *sql.DB) *PaymentRepo { return &PaymentRepo{db: db} }

var _ ports.PaymentRepository = (*PaymentRepo)(nil)

func (r *PaymentRepo) InsertCharge(ctx context.Context, c *payment.Charge) (int64, error) {
	var penalties money.Amount
	for _, p := range c.Penalties {
		penalties += p.AmountMinor
	}
	breakdown := c.BreakdownJSON
	if breakdown == "" {
		breakdown = "{}"
	}

	q := sqlcgen.New(dbtx(ctx, r.db))
	id, err := q.InsertPayment(ctx, sqlcgen.InsertPaymentParams{
		StayID:           c.StayID,
		IdempotencyKey:   c.IdempotencyKey,
		HoraCorteUtc:     formatTime(c.CutoffAt),
		CurrencyCode:     string(c.Currency),
		TarifaMinor:      int64(c.TariffMinor),
		PenalidadesMinor: int64(penalties),
		TotalMinor:       int64(c.TariffMinor + penalties),
		MethodID:         sql.NullInt64{Int64: c.MethodID, Valid: c.MethodID != 0},
		Referencia:       nullString(c.Reference),
		DesgloseJson:     breakdown,
		Operador:         nullString(c.Operator),
	})
	if err != nil {
		return 0, mapConstraintError(err)
	}

	for _, p := range c.Penalties {
		if err := q.InsertPaymentPenalty(ctx, sqlcgen.InsertPaymentPenaltyParams{
			PaymentID:      id,
			PenaltyID:      p.PenaltyID,
			NombreSnapshot: p.NameSnapshot,
			MontoMinor:     int64(p.AmountMinor),
		}); err != nil {
			return 0, mapConstraintError(err)
		}
	}
	return id, nil
}

// InsertReversal espeja los importes LEYÉNDOLOS del cobro original, no del
// llamador: así el asiento negativo cuadra al céntimo aunque algo haya cambiado.
func (r *PaymentRepo) InsertReversal(ctx context.Context, rv *payment.Reversal) error {
	if strings.TrimSpace(rv.Reason) == "" {
		return domain.ErrReversalReasonRequired
	}
	q := sqlcgen.New(dbtx(ctx, r.db))

	orig, err := q.GetPaymentByID(ctx, rv.ChargeID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrReversalWithoutCharge
	}
	if err != nil {
		return err
	}
	if orig.Tipo != "COBRO" || orig.Anulado != 0 {
		return domain.ErrReversalWithoutCharge
	}

	_, err = q.InsertReversal(ctx, sqlcgen.InsertReversalParams{
		StayID:           orig.StayID,
		AnulaPaymentID:   sql.NullInt64{Int64: orig.ID, Valid: true},
		IdempotencyKey:   rv.IdempotencyKey,
		HoraCorteUtc:     formatTime(rv.CutoffAt),
		CurrencyCode:     orig.CurrencyCode,
		TarifaMinor:      -orig.TarifaMinor,
		PenalidadesMinor: -orig.PenalidadesMinor,
		TotalMinor:       -orig.TotalMinor,
		MotivoAnulacion:  nullString(rv.Reason),
		Operador:         nullString(rv.Operator),
	})
	return mapConstraintError(err)
}

func (r *PaymentRepo) MarkVoided(ctx context.Context, chargeID int64) error {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).MarkPaymentVoided(ctx, chargeID)
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		return domain.ErrReversalAlreadyExists
	}
	return nil
}

func (r *PaymentRepo) IsIdempotencyUsed(ctx context.Context, key string) (bool, error) {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).CountPaymentsByIdempotencyKey(ctx, key)
	return n > 0, err
}

func (r *PaymentRepo) GetActiveCharge(ctx context.Context, stayID int64) (*payment.Charge, int64, error) {
	q := sqlcgen.New(dbtx(ctx, r.db))
	row, err := q.GetActiveChargeByStay(ctx, stayID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	cutoff, err := parseTime(row.HoraCorteUtc)
	if err != nil {
		return nil, 0, err
	}
	lines, err := q.ListPaymentPenalties(ctx, row.ID)
	if err != nil {
		return nil, 0, err
	}
	c := &payment.Charge{
		StayID:         row.StayID,
		IdempotencyKey: row.IdempotencyKey,
		CutoffAt:       cutoff,
		Currency:       money.CurrencyCode(row.CurrencyCode),
		TariffMinor:    money.Amount(row.TarifaMinor),
		MethodID:       row.MethodID.Int64,
		Reference:      row.Referencia.String,
		BreakdownJSON:  row.DesgloseJson,
		Operator:       row.Operador.String,
	}
	for _, l := range lines {
		c.Penalties = append(c.Penalties, payment.PenaltyLine{
			PenaltyID:    l.PenaltyID,
			NameSnapshot: l.NombreSnapshot,
			AmountMinor:  money.Amount(l.MontoMinor),
		})
	}
	return c, row.ID, nil
}
