package stay_test

import (
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/stay"
)

func TestDeriveIncident(t *testing.T) {
	entry := time.Date(2026, 11, 30, 19, 45, 0, 0, time.UTC)
	coverage := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

	cases := []struct {
		name string
		s    stay.Stay
		now  time.Time
		want stay.Incident
	}{
		{
			name: "dentro_de_cobertura",
			s:    stay.Stay{Occupancy: stay.OccupancyInside, EntryAt: entry, CoverageUntil: coverage},
			now:  coverage.Add(-time.Hour), want: stay.IncidentNone,
		},
		{
			name: "cobertura_vencida",
			s:    stay.Stay{Occupancy: stay.OccupancyInside, EntryAt: entry, CoverageUntil: coverage},
			now:  coverage.Add(time.Minute), want: stay.IncidentPeriodExpired,
		},
		{
			name: "pagado_y_vencido_sigue_rojo",
			s: stay.Stay{Occupancy: stay.OccupancyInside, Financial: stay.FinancialPaid,
				EntryAt: entry, CoverageUntil: coverage},
			now: coverage.Add(time.Hour), want: stay.IncidentPeriodExpired,
		},
		{
			name: "tarifa_por_hora_sin_cobertura",
			s:    stay.Stay{Occupancy: stay.OccupancyInside, EntryAt: entry, CoverageUntil: entry},
			now:  entry.Add(72 * time.Hour), want: stay.IncidentNone,
		},
		{
			name: "ya_salio_no_se_marca",
			s:    stay.Stay{Occupancy: stay.OccupancyOut, EntryAt: entry, CoverageUntil: coverage},
			now:  coverage.Add(time.Hour), want: stay.IncidentNone,
		},
		{
			name: "incidencia_persistida_tiene_prioridad",
			s: stay.Stay{Occupancy: stay.OccupancyOut, Incident: stay.IncidentTheft,
				EntryAt: entry, CoverageUntil: coverage},
			now: coverage.Add(time.Hour), want: stay.IncidentTheft,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := c.s
			if got := stay.DeriveIncident(&s, c.now); got != c.want {
				t.Fatalf("incidencia = %s, se esperaba %s", got, c.want)
			}
		})
	}
}
