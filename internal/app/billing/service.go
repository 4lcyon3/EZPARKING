// Package billing implementa el cobro y el registro de salida física.
// El importe lo calcula SIEMPRE el motor de dominio: aquí no hay aritmética
// de precios duplicada ni lectura del reloj fuera del puerto Clock.
package billing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/payment"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/pricing"
	"github.com/4lcyon3/ezparking/internal/domain/settings"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
)

type Deps struct {
	Stays        ports.StayRepository
	Payments     ports.PaymentRepository
	Penalties    ports.PenaltyRepository
	Methods      ports.PaymentMethodRepository
	Settings     ports.SettingsRepository
	Installation ports.InstallationRepository
	Audit        ports.AuditWriter
	Tx           ports.Tx
	Clock        ports.Clock
	Hasher       ports.SecretHasher
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

type Catalog struct {
	Penalties []payment.Penalty
	Methods   []payment.Method
	ExitMode  settings.ExitMode
	Currency  money.CurrencyCode
	Digits    int
}

type Quote struct {
	StayID        int64
	Ticket        string
	Plate         string
	VehicleTypeID int64
	EntryAt       time.Time
	CutoffAt      time.Time
	Stay          time.Duration
	Currency      money.CurrencyCode
	TariffMinor   int64
	SchemeName    string
	Segments      []pricing.Segment
	HasCoverage   bool
	CoverageUntil time.Time
	Exceeded      bool
}

type ChargeInput struct {
	StayID         int64
	PenaltyIDs     []int64
	MethodID       int64
	Reference      string
	Operator       string
	IdempotencyKey string
}

type Receipt struct {
	PaymentID      int64
	StayID         int64
	Ticket         string
	TariffMinor    int64
	PenaltiesMinor int64
	TotalMinor     int64
	Currency       money.CurrencyCode
	MethodName     string
	PaidAt         time.Time
	ExitRegistered bool
	Lines          []payment.PenaltyLine
}

func (s *Service) Catalog(ctx context.Context) (Catalog, error) {
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return Catalog{}, err
	}
	pen, err := s.d.Penalties.List(ctx)
	if err != nil {
		return Catalog{}, err
	}
	met, err := s.d.Methods.List(ctx)
	if err != nil {
		return Catalog{}, err
	}
	mode, err := s.d.Settings.ExitMode(ctx)
	if err != nil {
		return Catalog{}, err
	}
	return Catalog{Penalties: pen, Methods: met, ExitMode: mode, Currency: prof.Currency, Digits: prof.MinorDigits}, nil
}

// Quote calcula el importe a cobrar en este instante, sin registrar nada.
func (s *Service) Quote(ctx context.Context, stayID int64) (Quote, error) {
	st, err := s.d.Stays.GetByID(ctx, stayID)
	if err != nil {
		return Quote{}, err
	}
	return s.quoteFor(ctx, st, s.d.Clock.Now().UTC())
}

func (s *Service) quoteFor(ctx context.Context, st *stay.Stay, cutoff time.Time) (Quote, error) {
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return Quote{}, err
	}
	snap, err := tariff.ParseSnapshot(st.TariffSnapshotJSON)
	if err != nil {
		return Quote{}, err
	}
	res, err := pricing.Calculate(pricing.Input{
		EntryAt: st.EntryAt, CutoffAt: cutoff, Location: prof.Location(),
		Quantity: st.QuantityContracted, Tiers: snap.Tiers,
	})
	if err != nil {
		return Quote{}, err
	}
	return Quote{
		StayID: st.ID, Ticket: st.TicketCode, Plate: string(st.Plate), VehicleTypeID: st.VehicleTypeID,
		EntryAt: st.EntryAt, CutoffAt: cutoff, Stay: res.Stay, Currency: prof.Currency,
		TariffMinor: res.TotalMinor, SchemeName: snap.SchemeName, Segments: res.Segments,
		HasCoverage: res.HasCoverage, CoverageUntil: res.CoverageUntil, Exceeded: res.Exceeded,
	}, nil
}

// Charge confirma el pago. La clave de idempotencia garantiza que un doble clic
// o un reintento de red no produzcan dos cobros (§8, integridad financiera).
func (s *Service) Charge(ctx context.Context, in ChargeInput) (Receipt, error) {
	now := s.d.Clock.Now().UTC()

	st, err := s.d.Stays.GetByID(ctx, in.StayID)
	if err != nil {
		return Receipt{}, err
	}
	if st.Financial != stay.FinancialPending {
		return Receipt{}, domain.ErrStayAlreadyPaid
	}
	if st.Occupancy != stay.OccupancyInside {
		return Receipt{}, domain.ErrStayNotChargeable
	}

	quote, err := s.quoteFor(ctx, st, now)
	if err != nil {
		return Receipt{}, err
	}
	lines, err := s.resolvePenalties(ctx, in.PenaltyIDs)
	if err != nil {
		return Receipt{}, err
	}
	methods, err := s.d.Methods.List(ctx)
	if err != nil {
		return Receipt{}, err
	}
	methodName := ""
	for _, m := range methods {
		if m.ID == in.MethodID && m.Active {
			methodName = m.Name
		}
	}
	if methodName == "" {
		return Receipt{}, domain.ErrPaymentMethodInvalid
	}
	mode, err := s.d.Settings.ExitMode(ctx)
	if err != nil {
		return Receipt{}, err
	}

	key := strings.TrimSpace(in.IdempotencyKey)
	if key == "" {
		key = newKey()
	}
	operator := strings.TrimSpace(in.Operator)

	charge := &payment.Charge{
		StayID: st.ID, IdempotencyKey: key, CutoffAt: now, Currency: quote.Currency,
		TariffMinor: money.Amount(quote.TariffMinor), Penalties: lines,
		MethodID: in.MethodID, Reference: strings.TrimSpace(in.Reference),
		BreakdownJSON: breakdown(quote), Operator: operator,
	}

	var id int64
	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		pid, err := s.d.Payments.InsertCharge(c, charge)
		if err != nil {
			return err
		}
		id = pid
		if err := s.d.Stays.MarkPaid(c, st.ID, string(mode), now); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: operator, Operation: "COBRO",
			Entity: "payments", EntityID: pid,
			AfterJSON: encode(map[string]any{
				"ticket": st.TicketCode, "placa": string(st.Plate),
				"tarifa_minor": charge.TariffMinor, "penalidades_minor": totalLines(lines),
				"total_minor": charge.Total(), "metodo_id": in.MethodID,
				"modo_salida": string(mode), "clave": key,
			}),
			Description: "Cobro " + st.TicketCode,
		})
	})
	if err != nil {
		return Receipt{}, err
	}

	return Receipt{
		PaymentID: id, StayID: st.ID, Ticket: st.TicketCode,
		TariffMinor: quote.TariffMinor, PenaltiesMinor: int64(totalLines(lines)),
		TotalMinor: int64(charge.Total()), Currency: quote.Currency, MethodName: methodName,
		PaidAt: now, ExitRegistered: mode == settings.ExitAutomatic, Lines: lines,
	}, nil
}

// RegisterExit cierra la permanencia física. No genera ningún movimiento
// económico ni recalcula el importe (§11.4).
func (s *Service) RegisterExit(ctx context.Context, stayID int64, operator string) error {
	now := s.d.Clock.Now().UTC()
	st, err := s.d.Stays.GetByID(ctx, stayID)
	if err != nil {
		return err
	}
	if st.Occupancy != stay.OccupancyInside {
		return domain.ErrStayNotInside
	}
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Stays.MarkOut(c, stayID, now); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: strings.TrimSpace(operator), Operation: "SALIDA",
			Entity: "stays", EntityID: stayID,
			BeforeJSON:  encode(map[string]any{"ocupacion": string(st.Occupancy)}),
			AfterJSON:   encode(map[string]any{"ocupacion": "SALIDO", "salida_utc": now.Format(time.RFC3339)}),
			Description: "Salida física " + st.TicketCode,
		})
	})
}

func (s *Service) resolvePenalties(ctx context.Context, ids []int64) ([]payment.PenaltyLine, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	catalog, err := s.d.Penalties.List(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]payment.Penalty, len(catalog))
	for _, p := range catalog {
		byID[p.ID] = p
	}
	lines := make([]payment.PenaltyLine, 0, len(ids))
	for _, id := range ids {
		p, ok := byID[id]
		if !ok || !p.Active {
			return nil, domain.ErrPenaltyInvalid
		}
		// Nombre e importe congelados: cambiar la penalidad mañana no altera este cobro.
		lines = append(lines, payment.PenaltyLine{PenaltyID: p.ID, NameSnapshot: p.Name, AmountMinor: p.AmountMinor})
	}
	return lines, nil
}

func totalLines(lines []payment.PenaltyLine) money.Amount {
	var t money.Amount
	for _, l := range lines {
		t += l.AmountMinor
	}
	return t
}

func breakdown(q Quote) string {
	segs := make([]map[string]any, 0, len(q.Segments))
	for _, s := range q.Segments {
		segs = append(segs, map[string]any{
			"orden": s.Order, "tipo": string(s.Kind), "unidades": s.Units,
			"unidad_minutos": s.UnitMinutes, "importe_minor": s.AmountMinor,
			"desde": s.From.UTC().Format(time.RFC3339), "hasta": s.To.UTC().Format(time.RFC3339),
			"nota": s.Note,
		})
	}
	return encode(map[string]any{
		"tarifa": q.SchemeName, "permanencia_segundos": int64(q.Stay.Seconds()),
		"excedio_cobertura": q.Exceeded, "tramos": segs,
	})
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func newKey() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Now().UTC().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b[:])
}

// SetExitMode cambia la política de salida. Afecta solo a operaciones futuras:
// cada cobro guarda el modo con el que se cerró (§D3).
func (s *Service) SetExitMode(ctx context.Context, mode settings.ExitMode) error {
	if !mode.Valid() {
		return errors.New("modo de salida inválido")
	}
	if err := s.d.Settings.SetExitMode(ctx, mode); err != nil {
		return err
	}
	return s.d.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.d.Clock.Now().UTC(), Operation: "CONFIGURACION",
		Entity: "settings", AfterJSON: encode(map[string]any{"modo_salida": string(mode)}),
		Description: "Modo de salida actualizado",
	})
}
