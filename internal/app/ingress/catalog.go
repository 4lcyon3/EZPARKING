package ingress

import (
	"context"

	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
)

// Catalog alimenta los selectores del diálogo de ingreso.
type Catalog struct {
	Types       []vehicle.Type
	Schemes     []tariff.Scheme
	Currency    money.CurrencyCode
	MinorDigits int
	Timezone    string
}

func (s *Service) Catalog(ctx context.Context) (Catalog, error) {
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return Catalog{}, err
	}
	types, err := s.d.Types.List(ctx)
	if err != nil {
		return Catalog{}, err
	}
	active := make([]vehicle.Type, 0, len(types))
	for _, t := range types {
		if t.Active {
			active = append(active, t)
		}
	}
	schemes, err := s.d.Tariffs.ListSchemes(ctx)
	if err != nil {
		return Catalog{}, err
	}
	return Catalog{
		Types: active, Schemes: schemes,
		Currency: prof.Currency, MinorDigits: prof.MinorDigits, Timezone: prof.Timezone,
	}, nil
}

func (s *Service) AllTypes(ctx context.Context) ([]vehicle.Type, error) {
	return s.d.Types.List(ctx)
}
