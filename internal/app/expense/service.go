// Package expense registra y anula los gastos del establecimiento.
// La divisa la fija el perfil de la instalación: nunca se elige por egreso,
// porque un solo establecimiento opera con una sola divisa (§11.1).
package expense

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/4lcyon3/ezparking/internal/domain"
	dexpense "github.com/4lcyon3/ezparking/internal/domain/expense"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

type Deps struct {
	Expenses     ports.ExpenseRepository
	Installation ports.InstallationRepository
	Settings     ports.SettingsRepository
	Hasher       ports.SecretHasher
	Audit        ports.AuditWriter
	Tx           ports.Tx
	Clock        ports.Clock
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

type RegisterInput struct {
	Concept     string
	CategoryID  int64
	AmountMinor int64
	Notes       string
	Operator    string
}

func (s *Service) Categories(ctx context.Context) ([]dexpense.Category, error) {
	return s.d.Expenses.Categories(ctx)
}

func (s *Service) List(ctx context.Context, f dexpense.Filter) (dexpense.Page, error) {
	page, err := s.d.Expenses.List(ctx, f)
	if err != nil {
		return dexpense.Page{}, err
	}
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return dexpense.Page{}, err
	}
	page.Currency = string(prof.Currency)
	page.Digits = prof.MinorDigits
	return page, nil
}

// PINRequired permite a la interfaz pedir el PIN solo cuando está configurado,
// en lugar de descubrirlo tras un intento fallido.
func (s *Service) PINRequired(ctx context.Context) (bool, error) {
	hash, err := s.d.Settings.AdminPINHash(ctx)
	if err != nil {
		return false, err
	}
	return hash != "", nil
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (*dexpense.Expense, error) {
	concept := strings.TrimSpace(in.Concept)
	if concept == "" || in.AmountMinor <= 0 {
		return nil, domain.ErrExpenseInvalid
	}
	cats, err := s.d.Expenses.Categories(ctx)
	if err != nil {
		return nil, err
	}
	var category *dexpense.Category
	for i := range cats {
		if cats[i].ID == in.CategoryID && cats[i].Active {
			category = &cats[i]
		}
	}
	if category == nil {
		return nil, domain.ErrExpenseInvalid
	}
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return nil, err
	}

	now := s.d.Clock.Now().UTC()
	operator := strings.TrimSpace(in.Operator)
	e := &dexpense.Expense{
		Concept: concept, CategoryID: category.ID, CategoryName: category.Name,
		AmountMinor: money.Amount(in.AmountMinor), Currency: prof.Currency,
		At: now, Notes: strings.TrimSpace(in.Notes), Operator: operator,
	}

	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Expenses.Insert(c, e); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: operator, Operation: "EGRESO",
			Entity: "expenses", EntityID: e.ID,
			AfterJSON: encode(map[string]any{
				"concepto": e.Concept, "categoria": category.Name,
				"monto_minor": int64(e.AmountMinor), "divisa": string(e.Currency),
			}),
			Description: "Egreso " + e.Concept,
		})
	})
	if err != nil {
		return nil, err
	}
	return e, nil
}

// Void anula un egreso. Exige motivo y, si hay PIN configurado, también el PIN:
// el mismo control que protege las anulaciones de cobro.
func (s *Service) Void(ctx context.Context, id int64, reason, operator, pin string) error {
	motive := strings.TrimSpace(reason)
	if motive == "" {
		return domain.ErrExpenseReasonRequired
	}
	hash, err := s.d.Settings.AdminPINHash(ctx)
	if err != nil {
		return err
	}
	if hash != "" && !s.d.Hasher.Verify(hash, pin) {
		return domain.ErrInvalidPIN
	}
	e, err := s.d.Expenses.Get(ctx, id)
	if err != nil {
		return err
	}
	if e.Voided {
		return domain.ErrExpenseAlreadyVoided
	}

	now := s.d.Clock.Now().UTC()
	op := strings.TrimSpace(operator)
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Expenses.Void(c, id, motive, now); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: op, Operation: "ANULACION_EGRESO",
			Entity: "expenses", EntityID: id,
			BeforeJSON:  encode(map[string]any{"concepto": e.Concept, "monto_minor": int64(e.AmountMinor)}),
			AfterJSON:   encode(map[string]any{"anulado": true, "motivo": motive}),
			Description: "Anulación de egreso " + e.Concept + " · " + motive,
		})
	})
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
