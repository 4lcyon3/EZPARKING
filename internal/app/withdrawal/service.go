// Package withdrawal registra salidas sin cobro y su reversión controlada.
package withdrawal

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/pricing"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	dw "github.com/4lcyon3/ezparking/internal/domain/withdrawal"
)

type Deps struct {
	Stays        ports.StayRepository
	Withdrawals  ports.WithdrawalRepository
	Installation ports.InstallationRepository
	Audit        ports.AuditWriter
	Tx           ports.Tx
	Clock        ports.Clock
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

type ReasonOption struct {
	Code  string
	Label string
}

func Reasons() []ReasonOption {
	return []ReasonOption{
		{Code: string(dw.ReasonTheft), Label: "Fuga"},
		{Code: string(dw.ReasonAuthorized), Label: "Retiro autorizado"},
		{Code: string(dw.ReasonOther), Label: "Otro motivo"},
	}
}

type RegisterInput struct {
	StayID      int64
	Reason      string
	Description string
	Operator    string
}

type Result struct {
	WithdrawalID       int64
	StayID             int64
	Ticket             string
	Reason             string
	EstimatedLossMinor int64
	Currency           money.CurrencyCode
	At                 time.Time
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (Result, error) {
	now := s.d.Clock.Now().UTC()
	operator := strings.TrimSpace(in.Operator)

	reason := dw.Reason(strings.TrimSpace(in.Reason))
	if !reason.Valid() {
		return Result{}, domain.ErrWithdrawalReasonRequired
	}
	description := strings.TrimSpace(in.Description)
	if reason == dw.ReasonOther && description == "" {
		return Result{}, domain.ErrWithdrawalReasonRequired
	}

	st, err := s.d.Stays.GetByID(ctx, in.StayID)
	if err != nil {
		return Result{}, err
	}
	if st.Occupancy != stay.OccupancyInside {
		return Result{}, domain.ErrStayNotInside
	}
	// Un vehículo ya cobrado se cierra con "Registrar salida", no con un retiro.
	if st.Financial != stay.FinancialPending {
		return Result{}, domain.ErrStayAlreadyPaid
	}

	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return Result{}, err
	}
	loss, calculable := s.estimateLoss(st, now, prof.Location())

	w := &dw.Withdrawal{
		StayID: st.ID, Reason: reason, Description: description,
		At: now, EstimatedLossMinor: loss, Operator: operator,
	}

	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Withdrawals.Insert(c, w); err != nil {
			return err
		}
		if err := s.d.Stays.MarkWithdrawn(c, st.ID, now, reason.Incident()); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: operator, Operation: "RETIRO",
			Entity: "withdrawals", EntityID: w.ID,
			BeforeJSON: encode(map[string]any{
				"ocupacion": string(st.Occupancy), "financiero": string(st.Financial),
			}),
			AfterJSON: encode(map[string]any{
				"ocupacion": "SALIDO", "motivo": string(reason), "descripcion": description,
				"perdida_estimada_minor": loss, "perdida_calculable": calculable,
			}),
			Description: "Retiro " + st.TicketCode + " · " + string(reason),
		})
	})
	if err != nil {
		return Result{}, err
	}

	return Result{
		WithdrawalID: w.ID, StayID: st.ID, Ticket: st.TicketCode, Reason: string(reason),
		EstimatedLossMinor: int64(loss), Currency: prof.Currency, At: now,
	}, nil
}

// Revert deshace un retiro registrado por error. El retiro original se conserva
// marcado como revertido; nunca se borra (decisión D26, §7).
func (s *Service) Revert(ctx context.Context, stayID int64, reason, operator string) error {
	now := s.d.Clock.Now().UTC()
	motive := strings.TrimSpace(reason)
	if motive == "" {
		return domain.ErrWithdrawalReasonRequired
	}
	w, err := s.d.Withdrawals.GetActiveByStay(ctx, stayID)
	if err != nil {
		return err
	}
	if w == nil {
		return domain.ErrWithdrawalNotFound
	}
	st, err := s.d.Stays.GetByID(ctx, stayID)
	if err != nil {
		return err
	}

	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Withdrawals.Revert(c, w.ID, motive, now); err != nil {
			return err
		}
		if err := s.d.Stays.ReopenAfterWithdrawal(c, stayID); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: strings.TrimSpace(operator), Operation: "REVERSION_RETIRO",
			Entity: "withdrawals", EntityID: w.ID,
			BeforeJSON:  encode(map[string]any{"ocupacion": string(st.Occupancy), "motivo": string(w.Reason)}),
			AfterJSON:   encode(map[string]any{"ocupacion": "DENTRO", "incidencia": "NINGUNA", "motivo_reversion": motive}),
			Description: "Reversión del retiro " + st.TicketCode + " · " + motive,
		})
	})
}

// estimateLoss calcula lo que se habría cobrado. Si el snapshot no permite
// calcularlo, el retiro NO se bloquea: se registra pérdida 0 y se deja constancia.
func (s *Service) estimateLoss(st *stay.Stay, now time.Time, loc *time.Location) (money.Amount, bool) {
	snap, err := tariff.ParseSnapshot(st.TariffSnapshotJSON)
	if err != nil {
		return 0, false
	}
	res, err := pricing.Calculate(pricing.Input{
		EntryAt: st.EntryAt, CutoffAt: now, Location: loc,
		Quantity: st.QuantityContracted, Tiers: snap.Tiers,
	})
	if err != nil {
		return 0, false
	}
	return money.Amount(res.TotalMinor), true
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
