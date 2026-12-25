package onboarding

import (
	"context"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/region"
)

type Deps struct {
	Installation ports.InstallationRepository
	Onboarding   ports.OnboardingRepository
	Clock        ports.Clock
	LocalZone    func() (name string, offsetMinutes int)
	Profile      ports.ProfileAdmin
	Tariffs      ports.TariffRepository
	Types        ports.VehicleTypeRepository
	Hours        ports.HoursRepository
	Settings     ports.SettingsRepository
	Hasher       ports.SecretHasher
	Audit        ports.AuditWriter
	Tx           ports.Tx
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

type Status struct {
	Required    bool
	Done        bool
	HasActivity bool
	Currency    string
	MinorDigits int
	Country     string
	Timezone    string
	Language    string
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return Status{}, err
	}
	activity, err := s.d.Onboarding.HasActivity(ctx)
	if err != nil {
		return Status{}, err
	}

	done := prof.OnboardingDone
	if !done && activity {
		if err := s.d.Onboarding.MarkDone(ctx, s.now()); err != nil {
			return Status{}, err
		}
		done = true
	}

	return Status{
		Required: !done, Done: done, HasActivity: activity,
		Currency: string(prof.Currency), MinorDigits: prof.MinorDigits,
		Country: prof.Country, Timezone: prof.Timezone, Language: prof.Language,
	}, nil
}

type Suggestions struct {
	Detected            bool
	Country             string
	Timezone            string
	Currency            string
	MinorDigits         int
	SystemTimezone      string
	SystemOffsetMinutes int
	Candidates          []string
}

func (s *Service) Suggestions(ctx context.Context) (Suggestions, error) {
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return Suggestions{}, err
	}

	name, offset := s.localZone()
	sug := region.Suggest(name, offset)

	out := Suggestions{
		Detected:            sug.Detected,
		Country:             sug.Country,
		Timezone:            sug.Timezone,
		Currency:            string(sug.Currency),
		MinorDigits:         sug.MinorDigits,
		SystemTimezone:      sug.SystemTimezone,
		SystemOffsetMinutes: sug.SystemOffsetMinutes,
		Candidates:          sug.Candidates,
	}

	if prof.Country != "" {
		if r, ok := region.ByCountry(prof.Country); ok {
			out.Detected = true
			out.Country = r.Country
			out.Currency = string(r.Currency)
			out.MinorDigits = r.MinorDigits
			out.Timezone = prof.Timezone
			if out.Timezone == "" || out.Timezone == "UTC" {
				out.Timezone = region.DefaultTimezone(r.Country)
			}
		}
	}
	return out, nil
}

func (s *Service) ForCountry(ctx context.Context, country string) (Suggestions, error) {
	r, ok := region.ByCountry(country)
	if !ok {
		return Suggestions{}, nil
	}
	return Suggestions{
		Detected: true, Country: r.Country, Timezone: region.DefaultTimezone(r.Country),
		Currency: string(r.Currency), MinorDigits: r.MinorDigits,
	}, nil
}

func (s *Service) Regions() []region.Region { return region.Catalog }

func (s *Service) localZone() (string, int) {
	if s.d.LocalZone != nil {
		return s.d.LocalZone()
	}
	_, offset := time.Now().Zone()
	return time.Local.String(), offset / 60
}

func (s *Service) now() time.Time {
	if s.d.Clock == nil {
		return time.Now().UTC()
	}
	return s.d.Clock.Now().UTC()
}
