package billing

import (
	"context"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/payment"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
)

// immediateWindow clasifica una anulación como inmediata. Es un DATO para la
// auditoría y los reportes de errores, no un permiso: anular exige siempre el
// mismo control, con o sin inmediatez.
const immediateWindow = 10 * time.Minute

// VoidPreview describe el cobro a revertir y sus consecuencias, para que la
// interfaz advierta ANTES de confirmar.
type VoidPreview struct {
	ChargeID    int64
	StayID      int64
	Ticket      string
	Plate       string
	TotalMinor  int64
	Currency    money.CurrencyCode
	Digits      int
	MethodName  string
	PaidAt      time.Time
	Occupancy   string
	Immediate   bool
	PINRequired bool
	Reasons     []string
}

type VoidInput struct {
	StayID      int64
	Reason      string
	Description string
	Operator    string
	PIN         string
}

type VoidResult struct {
	StayID      int64
	Ticket      string
	AmountMinor int64
	Currency    money.CurrencyCode
	Immediate   bool
}

func (s *Service) VoidPreview(ctx context.Context, stayID int64, operator string) (VoidPreview, error) {
	st, charge, id, err := s.loadActiveCharge(ctx, stayID)
	if err != nil {
		return VoidPreview{}, err
	}
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return VoidPreview{}, err
	}
	methods, err := s.d.Methods.List(ctx)
	if err != nil {
		return VoidPreview{}, err
	}
	name := ""
	for _, m := range methods {
		if m.ID == charge.MethodID {
			name = m.Name
		}
	}
	hash, err := s.d.Settings.AdminPINHash(ctx)
	if err != nil {
		return VoidPreview{}, err
	}
	return VoidPreview{
		ChargeID: id, StayID: st.ID, Ticket: st.TicketCode, Plate: string(st.Plate),
		TotalMinor: int64(charge.Total()), Currency: charge.Currency, Digits: prof.MinorDigits,
		MethodName: name, PaidAt: charge.CutoffAt, Occupancy: string(st.Occupancy),
		Immediate:   s.isImmediate(charge),
		PINRequired: hash != "",
		Reasons:     payment.ReversalReasons,
	}, nil
}

// Void anula un cobro mediante un asiento negativo. Nunca borra el cobro original:
// lo marca como anulado y reabre la estancia (§7, §11.5).
// El motivo es obligatorio y no tiene valor por defecto: sin él, la auditoría
// no sirve para entender por qué se revirtió el dinero.
func (s *Service) Void(ctx context.Context, in VoidInput) (VoidResult, error) {
	now := s.d.Clock.Now().UTC()
	operator := strings.TrimSpace(in.Operator)

	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return VoidResult{}, domain.ErrReversalReasonRequired
	}
	description := strings.TrimSpace(in.Description)
	if reason == "Otro" && description == "" {
		return VoidResult{}, domain.ErrReversalReasonRequired
	}

	st, charge, id, err := s.loadActiveCharge(ctx, in.StayID)
	if err != nil {
		return VoidResult{}, err
	}
	hash, err := s.d.Settings.AdminPINHash(ctx)
	if err != nil {
		return VoidResult{}, err
	}
	// Con PIN configurado se exige siempre, también en anulaciones inmediatas.
	if hash != "" && !s.d.Hasher.Verify(hash, in.PIN) {
		return VoidResult{}, domain.ErrInvalidPIN
	}

	immediate := s.isImmediate(charge)
	fullReason := reason
	if description != "" {
		fullReason = reason + " — " + description
	}
	key := newKey()

	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Payments.InsertReversal(c, &payment.Reversal{
			ChargeID: id, IdempotencyKey: key, CutoffAt: now,
			Currency: charge.Currency, Reason: fullReason, Operator: operator,
		}); err != nil {
			return err
		}
		if err := s.d.Payments.MarkVoided(c, id); err != nil {
			return err
		}
		if err := s.d.Stays.MarkReopened(c, st.ID); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: operator, Operation: "ANULACION_COBRO",
			Entity: "payments", EntityID: id,
			BeforeJSON: encode(map[string]any{
				"financiero": string(st.Financial), "ocupacion": string(st.Occupancy),
				"total_minor": charge.Total(), "pago_id": id,
			}),
			AfterJSON: encode(map[string]any{
				"financiero": "PENDIENTE", "ocupacion": "DENTRO",
				"anulacion_de": id, "motivo": fullReason, "anulacion_inmediata": immediate,
			}),
			Description: "Anulación del cobro " + st.TicketCode + " · " + fullReason,
		})
	})
	if err != nil {
		return VoidResult{}, err
	}

	return VoidResult{
		StayID: st.ID, Ticket: st.TicketCode,
		AmountMinor: int64(charge.Total()), Currency: charge.Currency, Immediate: immediate,
	}, nil
}

// SetAdminPIN guarda el PIN cifrado. Cadena vacía lo desactiva.
func (s *Service) SetAdminPIN(ctx context.Context, pin string) error {
	hash := ""
	if strings.TrimSpace(pin) != "" {
		h, err := s.d.Hasher.Hash(pin)
		if err != nil {
			return err
		}
		hash = h
	}
	if err := s.d.Settings.SetAdminPINHash(ctx, hash); err != nil {
		return err
	}
	return s.d.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.d.Clock.Now().UTC(), Operation: "CONFIGURACION",
		Entity: "settings", AfterJSON: encode(map[string]any{"pin_admin_configurado": hash != ""}),
		Description: "PIN de administrador actualizado",
	})
}

func (s *Service) loadActiveCharge(ctx context.Context, stayID int64) (*stay.Stay, *payment.Charge, int64, error) {
	st, err := s.d.Stays.GetByID(ctx, stayID)
	if err != nil {
		return nil, nil, 0, err
	}
	charge, id, err := s.d.Payments.GetActiveCharge(ctx, stayID)
	if err != nil {
		return nil, nil, 0, err
	}
	if charge == nil {
		return nil, nil, 0, domain.ErrReversalWithoutCharge
	}
	return st, charge, id, nil
}

func (s *Service) isImmediate(charge *payment.Charge) bool {
	elapsed := s.d.Clock.Now().UTC().Sub(charge.CutoffAt)
	return elapsed >= 0 && elapsed <= immediateWindow
}
