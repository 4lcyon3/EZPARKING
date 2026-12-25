package onboarding

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/region"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
)

// Presets de horario del paso 3. "keep" deja lo que ya haya, para quien prefiere
// afinarlo después en Configuración.
const (
	HoursAlways  = "always"
	HoursWeekday = "weekday"
	HoursKeep    = "keep"
)

const (
	defaultTariffName   = "Por hora"
	defaultUnitMinutes  = 60
	defaultWeekdayOpen  = "08:00"
	defaultWeekdayClose = "20:00"
	minPINLen           = 4
	maxPINLen           = 12
)

type CompleteInput struct {
	Name     string
	Document string
	Address  string
	Phone    string

	Country     string
	Timezone    string
	Currency    string
	MinorDigits int

	HoursPreset string

	VehicleTypeID int64
	TariffName    string
	PriceMinor    int64
	UnitMinutes   int

	PIN      string
	Operator string
}

type CompleteResult struct {
	// AlreadyDone evita duplicar la tarifa si la interfaz reintenta tras un
	// corte: el segundo intento no vuelve a escribir nada.
	AlreadyDone bool

	SchemeID  int64
	VersionID int64

	DeletedSchemes  []int64
	ArchivedSchemes []int64
	// FallbackArchived son las plantilla que no se pudieron borrar y se
	// archivaron en su lugar. Se informa para que no sea un fallo silencioso.
	FallbackArchived []int64

	// ArchivedTypes son los tipos de vehículo que no se eligieron. Se archivan
	// para que el diálogo de ingreso ofrezca solo lo que de verdad se puede
	// registrar; siguen restaurables desde Configuración.
	ArchivedTypes []int64

	PINConfigured bool
}

type cleanInput struct {
	Business      installation.Business
	Currency      money.CurrencyCode
	MinorDigits   int
	HoursPreset   string
	VehicleTypeID int64
	TariffName    string
	PriceMinor    int64
	UnitMinutes   int
	PIN           string
	Operator      string
}

// Complete guarda la configuración inicial y deja la instalación lista para
// operar. Todo ocurre en una transacción: si algo falla, no queda un negocio a
// medias con la divisa cambiada y sin tarifa.
func (s *Service) Complete(ctx context.Context, in CompleteInput) (CompleteResult, error) {
	st, err := s.Status(ctx)
	if err != nil {
		return CompleteResult{}, err
	}
	if !st.Required {
		return CompleteResult{AlreadyDone: true}, nil
	}

	clean, err := s.validate(ctx, in)
	if err != nil {
		return CompleteResult{}, err
	}

	now := s.now()
	res := CompleteResult{
		DeletedSchemes:   []int64{},
		ArchivedSchemes:  []int64{},
		FallbackArchived: []int64{},
		ArchivedTypes:    []int64{},
	}

	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Profile.UpdateBusiness(c, clean.Business, now); err != nil {
			return err
		}
		if err := s.d.Onboarding.SaveProfile(c, installation.Profile{
			Currency: clean.Currency, MinorDigits: clean.MinorDigits,
			Country: clean.Business.Country, Timezone: clean.Business.Timezone,
			Language: clean.Business.Language,
		}); err != nil {
			return err
		}
		if err := s.applyHours(c, clean.HoursPreset); err != nil {
			return err
		}

		scheme := &tariff.Scheme{
			Name: clean.TariffName, VehicleTypeID: clean.VehicleTypeID,
			Unit: tariff.UnitHour, AllowsQuantity: false, Active: true,
		}
		if err := s.d.Tariffs.InsertScheme(c, scheme); err != nil {
			return err
		}
		// NormalizeTiers fija el orden y la política de fracción que la
		// persistencia exige; sin él la columna NOT NULL quedaría vacía.
		tiers := tariff.NormalizeTiers([]tariff.Tier{{
			Kind: tariff.TierRecurring, UnitMinutes: clean.UnitMinutes,
			PriceMinor: clean.PriceMinor, Fraction: tariff.FractionStarted,
		}})
		v, err := s.d.Tariffs.PublishVersion(c, scheme.ID, tiers, now)
		if err != nil {
			return err
		}
		res.SchemeID, res.VersionID = scheme.ID, v.ID

		if err := s.retireSeedSchemes(c, scheme.ID, &res); err != nil {
			return err
		}

		archived, err := s.d.Onboarding.ArchiveOtherTypes(c, clean.VehicleTypeID)
		if err != nil {
			return err
		}
		res.ArchivedTypes = archived

		if clean.PIN != "" {
			hash, err := s.d.Hasher.Hash(clean.PIN)
			if err != nil {
				return err
			}
			if err := s.d.Settings.SetAdminPINHash(c, hash); err != nil {
				return err
			}
			res.PINConfigured = true
		}

		if err := s.d.Onboarding.MarkDone(c, now); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: clean.Operator, Operation: "ONBOARDING_COMPLETAR",
			Entity: "installation_profile", EntityID: 1,
			AfterJSON: encode(map[string]any{
				"negocio": clean.Business.Name, "pais": clean.Business.Country,
				"divisa": string(clean.Currency), "decimales": clean.MinorDigits,
				"zona": clean.Business.Timezone, "horario": clean.HoursPreset,
				"tarifa_esquema_id": res.SchemeID, "tarifa_version_id": res.VersionID,
				"precio_minor": clean.PriceMinor, "pin": res.PINConfigured,
				"plantilla_borradas": res.DeletedSchemes, "plantilla_archivadas": res.ArchivedSchemes,
				"tipos_archivados": res.ArchivedTypes,
			}),
			Description: "Configuración inicial completada: " + clean.Business.Name,
		})
	})
	if err != nil {
		return CompleteResult{}, err
	}
	return res, nil
}

func (s *Service) validate(ctx context.Context, in CompleteInput) (cleanInput, error) {
	b := installation.Business{
		Name: in.Name, Document: in.Document, Address: in.Address, Phone: in.Phone,
		Country: strings.ToUpper(strings.TrimSpace(in.Country)),
		// Un solo idioma disponible hoy. Se fija aquí para que no llegue uno
		// que la interfaz no sabe mostrar.
		Language: "es",
		Timezone: strings.TrimSpace(in.Timezone),
	}.Normalized()

	if b.Name == "" {
		return cleanInput{}, domain.ErrOnboardingNameRequired
	}
	r, ok := region.ByCountry(b.Country)
	if !ok {
		return cleanInput{}, domain.ErrOnboardingCountryUnknown
	}
	if b.Timezone == "" {
		b.Timezone = region.DefaultTimezone(r.Country)
	}
	if _, err := time.LoadLocation(b.Timezone); err != nil {
		return cleanInput{}, domain.ErrOnboardingTimezone
	}

	// La divisa puede omitirse: se toma la del país. Los decimales no se
	// corrigen en silencio, porque son el campo que define cómo se cobra.
	code := strings.ToUpper(strings.TrimSpace(in.Currency))
	if code == "" {
		code = string(r.Currency)
	}
	if code != string(r.Currency) || in.MinorDigits != r.MinorDigits {
		return cleanInput{}, domain.ErrOnboardingCurrencyMismatch
	}

	preset := strings.TrimSpace(in.HoursPreset)
	if preset == "" {
		preset = HoursAlways
	}
	if preset != HoursAlways && preset != HoursWeekday && preset != HoursKeep {
		return cleanInput{}, domain.ErrOnboardingHoursInvalid
	}

	vt, err := s.d.Types.Get(ctx, in.VehicleTypeID)
	if err != nil {
		if errors.Is(err, domain.ErrVehicleTypeNotFound) {
			return cleanInput{}, domain.ErrOnboardingTypeInvalid
		}
		return cleanInput{}, err
	}
	if !vt.Active {
		return cleanInput{}, domain.ErrOnboardingTypeInvalid
	}

	if in.PriceMinor <= 0 {
		return cleanInput{}, domain.ErrOnboardingTariffInvalid
	}
	unit := in.UnitMinutes
	if unit <= 0 {
		unit = defaultUnitMinutes
	}
	name := strings.TrimSpace(in.TariffName)
	if name == "" {
		name = defaultTariffName + " · " + vt.Name
	}

	pin := strings.TrimSpace(in.PIN)
	if pin != "" && (len(pin) < minPINLen || len(pin) > maxPINLen) {
		return cleanInput{}, domain.ErrOnboardingPINInvalid
	}

	operator := strings.TrimSpace(in.Operator)
	if operator == "" {
		operator = "admin"
	}

	return cleanInput{
		Business: b, Currency: money.CurrencyCode(code), MinorDigits: r.MinorDigits,
		HoursPreset: preset, VehicleTypeID: vt.ID,
		TariffName: name, PriceMinor: in.PriceMinor, UnitMinutes: unit,
		PIN: pin, Operator: operator,
	}, nil
}

func (s *Service) applyHours(ctx context.Context, preset string) error {
	if preset == HoursKeep {
		return nil
	}
	for i := 0; i < 7; i++ {
		d := hours.Day{Weekday: i, AlwaysOpen: true}
		if preset == HoursWeekday {
			if i == 0 { // domingo
				d = hours.Day{Weekday: i, Closed: true}
			} else {
				d = hours.Day{Weekday: i, OpenLocal: defaultWeekdayOpen, CloseLocal: defaultWeekdayClose}
			}
		}
		if err := d.Validate(); err != nil {
			return err
		}
		if err := s.d.Hours.Update(ctx, d); err != nil {
			return err
		}
	}
	return nil
}

// retireSeedSchemes retira las tarifas de plantilla con la misma semántica que
// el resto del producto: lo que nunca se usó se borra, lo que tiene historial se
// archiva, y lo que tiene vehículos dentro no se toca.
func (s *Service) retireSeedSchemes(ctx context.Context, keepID int64, res *CompleteResult) error {
	schemes, err := s.d.Tariffs.ListAllSchemes(ctx)
	if err != nil {
		return err
	}
	for _, sc := range schemes {
		if sc.ID == keepID || sc.Archived {
			continue
		}
		inside, err := s.d.Tariffs.CountSchemeInside(ctx, sc.ID)
		if err != nil {
			return err
		}
		if inside > 0 {
			continue
		}
		usage, err := s.d.Tariffs.CountSchemeUsage(ctx, sc.ID)
		if err != nil {
			return err
		}
		if err := s.d.Tariffs.SetSchemeActive(ctx, sc.ID, false); err != nil {
			return err
		}
		if usage == 0 {
			if err := s.d.Tariffs.DeleteScheme(ctx, sc.ID); err == nil {
				res.DeletedSchemes = append(res.DeletedSchemes, sc.ID)
				continue
			}
			// Borrar falló: archivar conserva el historial y permite terminar.
			res.FallbackArchived = append(res.FallbackArchived, sc.ID)
		}
		if err := s.d.Tariffs.SetSchemeArchived(ctx, sc.ID, true); err != nil {
			return err
		}
		res.ArchivedSchemes = append(res.ArchivedSchemes, sc.ID)
	}
	return nil
}

// ActiveTypes ofrece los tipos entre los que elegir la primera tarifa. Se
// filtran aquí para que la interfaz no tenga que conocer la regla.
func (s *Service) ActiveTypes(ctx context.Context) ([]vehicle.Type, error) {
	all, err := s.d.Types.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]vehicle.Type, 0, len(all))
	for _, t := range all {
		if t.Active {
			out = append(out, t)
		}
	}
	return out, nil
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
