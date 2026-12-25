package uiapi

import (
	"context"

	apponboarding "github.com/4lcyon3/ezparking/internal/app/onboarding"
	"github.com/4lcyon3/ezparking/internal/domain"
)

type OnboardingService struct{ svc *apponboarding.Service }

func NewOnboardingService(s *apponboarding.Service) *OnboardingService {
	return &OnboardingService{svc: s}
}

func init() {
	errorCodes[domain.ErrOnboardingInvalid] = "ONBOARDING_INVALID"
	errorCodes[domain.ErrOnboardingTimezone] = "ONBOARDING_TIMEZONE_INVALID"
	errorCodes[domain.ErrOnboardingCurrencyLocked] = "ONBOARDING_CURRENCY_LOCKED"
	errorCodes[domain.ErrOnboardingNameRequired] = "ONBOARDING_NAME_REQUIRED"
	errorCodes[domain.ErrOnboardingCountryUnknown] = "ONBOARDING_COUNTRY_UNKNOWN"
	errorCodes[domain.ErrOnboardingCurrencyMismatch] = "ONBOARDING_CURRENCY_MISMATCH"
	errorCodes[domain.ErrOnboardingHoursInvalid] = "ONBOARDING_HOURS_INVALID"
	errorCodes[domain.ErrOnboardingTypeInvalid] = "ONBOARDING_TYPE_INVALID"
	errorCodes[domain.ErrOnboardingTariffInvalid] = "ONBOARDING_TARIFF_INVALID"
	errorCodes[domain.ErrOnboardingPINInvalid] = "ONBOARDING_PIN_INVALID"
}

type OnboardingStatusDTO struct {
	Required    bool   `json:"required"`
	Done        bool   `json:"done"`
	HasActivity bool   `json:"hasActivity"`
	Currency    string `json:"currency"`
	MinorDigits int    `json:"minorDigits"`
	Country     string `json:"country"`
	Timezone    string `json:"timezone"`
	Language    string `json:"language"`
}

type RegionDTO struct {
	Country     string   `json:"country"`
	Name        string   `json:"name"`
	Currency    string   `json:"currency"`
	MinorDigits int      `json:"minorDigits"`
	Timezones   []string `json:"timezones"`
}

type LanguageDTO struct {
	Code      string `json:"code"`
	Label     string `json:"label"`
	Available bool   `json:"available"`
}

type OnboardingSuggestionsDTO struct {
	Detected            bool          `json:"detected"`
	Country             string        `json:"country"`
	Timezone            string        `json:"timezone"`
	Currency            string        `json:"currency"`
	MinorDigits         int           `json:"minorDigits"`
	SystemTimezone      string        `json:"systemTimezone"`
	SystemOffsetMinutes int           `json:"systemOffsetMinutes"`
	Candidates          []string      `json:"candidates"`
	Regions             []RegionDTO   `json:"regions"`
	Languages           []LanguageDTO `json:"languages"`
	LanguageNote        string        `json:"languageNote"`
}

type OnboardingVehicleTypeDTO struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	IconKey       string `json:"iconKey"`
	RequiresPlate bool   `json:"requiresPlate"`
}

type CompleteRequest struct {
	Name     string `json:"name"`
	Document string `json:"document"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`

	Country     string `json:"country"`
	Timezone    string `json:"timezone"`
	Currency    string `json:"currency"`
	MinorDigits int    `json:"minorDigits"`

	HoursPreset string `json:"hoursPreset"`

	VehicleTypeID int64  `json:"vehicleTypeId"`
	TariffName    string `json:"tariffName"`
	PriceMinor    int64  `json:"priceMinor"`
	UnitMinutes   int    `json:"unitMinutes"`

	PIN      string `json:"pin"`
	Operator string `json:"operator"`
}

type CompleteResultDTO struct {
	AlreadyDone      bool    `json:"alreadyDone"`
	SchemeID         int64   `json:"schemeId"`
	VersionID        int64   `json:"versionId"`
	DeletedSchemes   []int64 `json:"deletedSchemes"`
	ArchivedSchemes  []int64 `json:"archivedSchemes"`
	FallbackArchived []int64 `json:"fallbackArchived"`
	ArchivedTypes    []int64 `json:"archivedTypes"`
	PINConfigured    bool    `json:"pinConfigured"`
}

func (s *OnboardingService) Status() (OnboardingStatusDTO, error) {
	st, err := s.svc.Status(context.Background())
	if err != nil {
		return OnboardingStatusDTO{}, err
	}
	return OnboardingStatusDTO{
		Required: st.Required, Done: st.Done, HasActivity: st.HasActivity,
		Currency: st.Currency, MinorDigits: st.MinorDigits,
		Country: st.Country, Timezone: st.Timezone, Language: st.Language,
	}, nil
}

func (s *OnboardingService) Suggestions() (OnboardingSuggestionsDTO, error) {
	ctx := context.Background()
	sug, err := s.svc.Suggestions(ctx)
	if err != nil {
		return OnboardingSuggestionsDTO{}, err
	}
	out := OnboardingSuggestionsDTO{
		Detected: sug.Detected, Country: sug.Country, Timezone: sug.Timezone,
		Currency: sug.Currency, MinorDigits: sug.MinorDigits,
		SystemTimezone: sug.SystemTimezone, SystemOffsetMinutes: sug.SystemOffsetMinutes,
		Candidates: sug.Candidates,
		Regions:    make([]RegionDTO, 0, len(s.svc.Regions())),
		// Un solo idioma disponible hoy. La nota evita prometer algo que la
		// interfaz todavía no hace.
		Languages:    []LanguageDTO{{Code: "es", Label: "Español", Available: true}},
		LanguageNote: "Más idiomas próximamente",
	}
	for _, r := range s.svc.Regions() {
		out.Regions = append(out.Regions, RegionDTO{
			Country: r.Country, Name: r.Name, Currency: string(r.Currency),
			MinorDigits: r.MinorDigits, Timezones: r.Timezones,
		})
	}
	if out.Candidates == nil {
		out.Candidates = []string{}
	}
	return out, nil
}

// ResolveCountry devuelve divisa y zona del país elegido a mano. Cambiar de
// país nunca debe conservar la divisa anterior.
func (s *OnboardingService) ResolveCountry(country string) (OnboardingSuggestionsDTO, error) {
	sug, err := s.svc.ForCountry(context.Background(), country)
	if err != nil {
		return OnboardingSuggestionsDTO{}, err
	}
	return OnboardingSuggestionsDTO{
		Detected: sug.Detected, Country: sug.Country, Timezone: sug.Timezone,
		Currency: sug.Currency, MinorDigits: sug.MinorDigits,
		Candidates: []string{}, Regions: []RegionDTO{}, Languages: []LanguageDTO{},
	}, nil
}

func (s *OnboardingService) VehicleTypes() ([]OnboardingVehicleTypeDTO, error) {
	rows, err := s.svc.ActiveTypes(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]OnboardingVehicleTypeDTO, 0, len(rows))
	for _, t := range rows {
		out = append(out, OnboardingVehicleTypeDTO{
			ID: t.ID, Name: t.Name, IconKey: t.IconKey, RequiresPlate: t.RequiresPlate,
		})
	}
	return out, nil
}

func (s *OnboardingService) Complete(r CompleteRequest) (CompleteResultDTO, error) {
	res, err := s.svc.Complete(context.Background(), apponboarding.CompleteInput{
		Name: r.Name, Document: r.Document, Address: r.Address, Phone: r.Phone,
		Country: r.Country, Timezone: r.Timezone, Currency: r.Currency, MinorDigits: r.MinorDigits,
		HoursPreset: r.HoursPreset, VehicleTypeID: r.VehicleTypeID,
		TariffName: r.TariffName, PriceMinor: r.PriceMinor, UnitMinutes: r.UnitMinutes,
		PIN: r.PIN, Operator: r.Operator,
	})
	if err != nil {
		return CompleteResultDTO{}, err
	}
	return CompleteResultDTO{
		AlreadyDone: res.AlreadyDone, SchemeID: res.SchemeID, VersionID: res.VersionID,
		DeletedSchemes: res.DeletedSchemes, ArchivedSchemes: res.ArchivedSchemes,
		FallbackArchived: res.FallbackArchived, ArchivedTypes: res.ArchivedTypes,
		PINConfigured: res.PINConfigured,
	}, nil
}
