// Package config administra la configuración del establecimiento. Los catálogos
// se desactivan, nunca se borran: un tipo o método usado por cobros históricos
// debe seguir existiendo para que los reportes tengan sentido.
package config

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/catalog"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/domain/notify"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/settings"
)

type Deps struct {
	Profile      ports.ProfileAdmin
	Types        ports.VehicleTypeAdmin
	Methods      ports.PaymentMethodAdmin
	Penalties    ports.PenaltyAdmin
	Categories   ports.ExpenseCategoryAdmin
	Hours        ports.HoursRepository
	Notify       ports.NotificationRepository
	Installation ports.InstallationRepository
	Settings     ports.SettingsRepository
	Hasher       ports.SecretHasher
	Audit        ports.AuditWriter
	Tx           ports.Tx
	Clock        ports.Clock
	Lifecycle    ports.CatalogLifecycle
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

type Overview struct {
	Business       installation.Business
	Currency       string
	MinorDigits    int
	CurrencyLocked bool
	ExitMode       settings.ExitMode
	PINConfigured  bool
	VehicleIcons   []string
	MethodIcons    []string
	WeekdayNames   []string
}

func (s *Service) Overview(ctx context.Context) (Overview, error) {
	b, err := s.d.Profile.Business(ctx)
	if err != nil {
		return Overview{}, err
	}
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return Overview{}, err
	}
	locked, err := s.d.Profile.HasMovements(ctx)
	if err != nil {
		return Overview{}, err
	}
	mode, err := s.d.Settings.ExitMode(ctx)
	if err != nil {
		return Overview{}, err
	}
	hash, err := s.d.Settings.AdminPINHash(ctx)
	if err != nil {
		return Overview{}, err
	}
	return Overview{
		Business: b, Currency: string(prof.Currency), MinorDigits: prof.MinorDigits,
		CurrencyLocked: locked, ExitMode: mode, PINConfigured: hash != "",
		VehicleIcons: catalog.VehicleIcons(), MethodIcons: catalog.MethodIcons(),
		WeekdayNames: hours.WeekdayNames,
	}, nil
}

func (s *Service) SaveBusiness(ctx context.Context, b installation.Business, operator string) error {
	b = b.Normalized()
	if err := catalog.ValidateName(b.Name); err != nil {
		return err
	}
	if _, err := time.LoadLocation(b.Timezone); err != nil {
		return domain.ErrTimezoneInvalid
	}
	if b.Language == "" {
		b.Language = "es"
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Profile.UpdateBusiness(c, b, now); err != nil {
			return err
		}
		return s.audit(c, now, operator, "CONFIG_NEGOCIO", "installation_profile", 1,
			encode(map[string]any{
				"nombre": b.Name, "documento": b.Document, "zona": b.Timezone,
				"idioma": b.Language, "pais": b.Country,
			}), "Datos del negocio actualizados")
	})
}

func (s *Service) SetExitMode(ctx context.Context, mode settings.ExitMode, operator string) error {
	if !mode.Valid() {
		return domain.ErrCatalogNotFound
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Settings.SetExitMode(c, mode); err != nil {
			return err
		}
		return s.audit(c, now, operator, "CONFIG_OPERACION", "settings", 0,
			encode(map[string]any{"modo_salida": string(mode)}), "Modo de salida actualizado")
	})
}

// SetPIN guarda el PIN cifrado. Cadena vacía lo desactiva.
func (s *Service) SetPIN(ctx context.Context, pin string, operator string) error {
	hash := ""
	if strings.TrimSpace(pin) != "" {
		h, err := s.d.Hasher.Hash(pin)
		if err != nil {
			return err
		}
		hash = h
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Settings.SetAdminPINHash(c, hash); err != nil {
			return err
		}
		return s.audit(c, now, operator, "CONFIG_SEGURIDAD", "settings", 0,
			encode(map[string]any{"pin_configurado": hash != ""}), "PIN de administrador actualizado")
	})
}

func (s *Service) VehicleTypes(ctx context.Context) ([]catalog.VehicleType, error) {
	return s.d.Types.ListAll(ctx)
}

func (s *Service) SaveVehicleType(ctx context.Context, v catalog.VehicleType, operator string) error {
	v.Name = strings.TrimSpace(v.Name)
	if err := catalog.ValidateName(v.Name); err != nil {
		return err
	}
	if err := catalog.ValidateVehicleIcon(v.IconKey); err != nil {
		return err
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if v.ID == 0 {
			if err := s.d.Types.Insert(c, &v); err != nil {
				return err
			}
		} else if err := s.d.Types.Update(c, v); err != nil {
			return err
		}
		return s.audit(c, now, operator, "CONFIG_TIPO_VEHICULO", "vehicle_types", v.ID,
			encode(map[string]any{"nombre": v.Name, "icono": v.IconKey, "requiere_placa": v.RequiresPlate}),
			"Tipo de vehículo guardado")
	})
}

func (s *Service) SetVehicleTypeActive(ctx context.Context, id int64, active bool, operator string) error {
	return s.setActive(ctx, id, active, operator, "vehicle_types", s.d.Types.SetActive)
}

func (s *Service) PaymentMethods(ctx context.Context) ([]catalog.Method, error) {
	return s.d.Methods.ListAll(ctx)
}

func (s *Service) SavePaymentMethod(ctx context.Context, m catalog.Method, operator string) error {
	m.Name = strings.TrimSpace(m.Name)
	if err := catalog.ValidateName(m.Name); err != nil {
		return err
	}
	if err := catalog.ValidateMethodIcon(m.IconKey); err != nil {
		return err
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if m.ID == 0 {
			if err := s.d.Methods.Insert(c, &m); err != nil {
				return err
			}
		} else if err := s.d.Methods.Update(c, m); err != nil {
			return err
		}
		return s.audit(c, now, operator, "CONFIG_METODO_PAGO", "payment_methods", m.ID,
			encode(map[string]any{"nombre": m.Name, "icono": m.IconKey}), "Método de pago guardado")
	})
}

func (s *Service) SetPaymentMethodActive(ctx context.Context, id int64, active bool, operator string) error {
	return s.setActive(ctx, id, active, operator, "payment_methods", s.d.Methods.SetActive)
}

func (s *Service) Penalties(ctx context.Context) ([]catalog.Penalty, error) {
	return s.d.Penalties.ListAll(ctx)
}

func (s *Service) SavePenalty(ctx context.Context, p catalog.Penalty, operator string) error {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	if err := catalog.ValidateName(p.Name); err != nil {
		return err
	}
	if err := catalog.ValidateAmount(int64(p.AmountMinor)); err != nil {
		return err
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if p.ID == 0 {
			if err := s.d.Penalties.Insert(c, &p); err != nil {
				return err
			}
		} else if err := s.d.Penalties.Update(c, p); err != nil {
			return err
		}
		return s.audit(c, now, operator, "CONFIG_PENALIDAD", "penalties", p.ID,
			encode(map[string]any{"nombre": p.Name, "monto_minor": int64(p.AmountMinor)}),
			"Penalidad guardada")
	})
}

func (s *Service) SetPenaltyActive(ctx context.Context, id int64, active bool, operator string) error {
	return s.setActive(ctx, id, active, operator, "penalties", s.d.Penalties.SetActive)
}

func (s *Service) ExpenseCategories(ctx context.Context) ([]catalog.Category, error) {
	return s.d.Categories.ListAll(ctx)
}

func (s *Service) SaveExpenseCategory(ctx context.Context, c catalog.Category, operator string) error {
	c.Name = strings.TrimSpace(c.Name)
	if err := catalog.ValidateName(c.Name); err != nil {
		return err
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(ctx2 context.Context) error {
		if c.ID == 0 {
			if err := s.d.Categories.Insert(ctx2, &c); err != nil {
				return err
			}
		} else if err := s.d.Categories.Update(ctx2, c); err != nil {
			return err
		}
		return s.audit(ctx2, now, operator, "CONFIG_CATEGORIA_EGRESO", "expense_categories", c.ID,
			encode(map[string]any{"nombre": c.Name}), "Categoría de egreso guardada")
	})
}

func (s *Service) SetExpenseCategoryActive(ctx context.Context, id int64, active bool, operator string) error {
	return s.setActive(ctx, id, active, operator, "expense_categories", s.d.Categories.SetActive)
}

func (s *Service) Hours(ctx context.Context) ([]hours.Day, error) { return s.d.Hours.List(ctx) }

func (s *Service) SaveHours(ctx context.Context, days []hours.Day, operator string) error {
	if len(days) == 0 {
		return domain.ErrHoursInvalid
	}
	for _, d := range days {
		if err := d.Validate(); err != nil {
			return err
		}
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		for _, d := range days {
			if err := s.d.Hours.Update(c, d); err != nil {
				return err
			}
		}
		return s.audit(c, now, operator, "CONFIG_HORARIOS", "business_hours", 0,
			encode(days), "Horarios del establecimiento actualizados")
	})
}

func (s *Service) Notifications(ctx context.Context) ([]notify.Rule, error) {
	return s.d.Notify.List(ctx)
}

func (s *Service) SetNotification(ctx context.Context, code string, active bool, threshold int, operator string) error {
	ev, ok := notify.EventByCode(code)
	if !ok {
		return domain.ErrNotificationUnknown
	}
	if !ev.RequiresThreshold {
		threshold = 0
	} else if threshold <= 0 {
		threshold = ev.DefaultThreshold
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Notify.Update(c, code, active, threshold, now); err != nil {
			return err
		}
		return s.audit(c, now, operator, "CONFIG_NOTIFICACION", "notification_rules", 0,
			encode(map[string]any{"evento": code, "activo": active, "umbral_minutos": threshold}),
			"Regla de notificación actualizada")
	})
}

func (s *Service) setActive(ctx context.Context, id int64, active bool, operator, entity string,
	fn func(context.Context, int64, bool) error) error {
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := fn(c, id, active); err != nil {
			return err
		}
		return s.audit(c, now, operator, "CONFIG_ESTADO", entity, id,
			encode(map[string]any{"activo": active}), "Estado de registro actualizado")
	})
}

func (s *Service) audit(ctx context.Context, at time.Time, operator, op, entity string, id int64, after, desc string) error {
	return s.d.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: at, Operator: strings.TrimSpace(operator), Operation: op,
		Entity: entity, EntityID: id, AfterJSON: after, Description: desc,
	})
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
