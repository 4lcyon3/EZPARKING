package pricing_test

import (
	"errors"
	"testing"
	"time"
	_ "time/tzdata" // necesario en Windows: sin él, LoadLocation falla

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/pricing"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
)

func ts(s string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		panic(err)
	}
	return t.UTC()
}

func block(min int, price int64) tariff.Tier {
	return tariff.Tier{Kind: tariff.TierBlock, LimitMode: tariff.LimitDuration, LimitMinutes: min, PriceMinor: price}
}
func blockRepeat(min int, price int64) tariff.Tier { t := block(min, price); t.Repeat = true; return t }
func night(hhmm string, price int64) tariff.Tier {
	return tariff.Tier{Kind: tariff.TierBlock, LimitMode: tariff.LimitClock, LimitClockLocal: hhmm, PriceMinor: price}
}
func nightRepeat(hhmm string, price int64) tariff.Tier {
	t := night(hhmm, price)
	t.Repeat = true
	return t
}
func hourly(unit int, price int64) tariff.Tier {
	return tariff.Tier{Kind: tariff.TierRecurring, UnitMinutes: unit, PriceMinor: price, Fraction: tariff.FractionStarted}
}
func proportional(unit int, price int64) tariff.Tier {
	t := hourly(unit, price)
	t.Fraction = tariff.FractionProportional
	return t
}

func TestCalculate(t *testing.T) {
	esc := []tariff.Tier{block(120, 400), hourly(60, 300)}
	noc := []tariff.Tier{night("08:00", 1000), hourly(60, 300)}
	dia := []tariff.Tier{block(1440, 2000), hourly(60, 300)}
	diaR := []tariff.Tier{blockRepeat(1440, 2000)}
	nocR := []tariff.Tier{nightRepeat("08:00", 1000)}
	hora := []tariff.Tier{hourly(60, 500)}
	prop := []tariff.Tier{block(120, 400), proportional(60, 300)}
	tres := []tariff.Tier{block(120, 400), block(180, 500), hourly(60, 200)}

	cases := []struct {
		name          string
		tiers         []tariff.Tier
		entry, cutoff string
		qty           int
		want          int64
	}{
		{"D4_1h25", esc, "2026-11-22 08:00", "2026-11-22 09:25", 1, 400},
		{"D4_2h00_exacto", esc, "2026-11-22 08:00", "2026-11-22 10:00", 1, 400},
		{"D4_2h03", esc, "2026-11-22 08:00", "2026-11-22 10:03", 1, 700},
		{"D4_3h01", esc, "2026-11-22 08:00", "2026-11-22 11:01", 1, 1000},
		{"D4_0min", esc, "2026-11-22 08:00", "2026-11-22 08:00", 1, 400},
		{"nocturna_sale_antes", noc, "2026-11-22 19:45", "2026-11-22 23:00", 1, 1000},
		{"nocturna_cruza_medianoche", noc, "2026-11-22 19:45", "2026-11-23 07:00", 1, 1000},
		{"nocturna_limite_exacto", noc, "2026-11-22 19:45", "2026-11-23 08:00", 1, 1000},
		{"nocturna_con_exceso", noc, "2026-11-22 19:45", "2026-11-23 09:30", 1, 1600},
		{"nocturna_madrugada", noc, "2026-11-23 06:00", "2026-11-23 07:00", 1, 1000},
		{"tres_noches_contratadas", noc, "2026-11-22 19:45", "2026-11-25 07:00", 3, 3000},
		{"noche_repetida_regression", nocR, "2026-11-22 19:45", "2026-11-25 09:00", 1, 4000},
		{"noche_repetida_una_mas", nocR, "2026-11-22 19:45", "2026-11-23 09:00", 1, 2000},
		{"tres_dias_sale_antes", dia, "2026-11-23 07:00", "2026-11-25 20:00", 3, 6000},
		{"tres_dias_mas_3h_hora", dia, "2026-11-23 07:00", "2026-11-26 10:00", 3, 6900},
		{"tres_dias_mas_3h_bloque", diaR, "2026-11-23 07:00", "2026-11-26 10:00", 3, 8000},
		{"un_dia_se_queda_tres", diaR, "2026-11-23 07:00", "2026-11-26 07:00", 1, 6000},
		{"cruce_de_mes", dia, "2026-11-30 22:00", "2026-12-02 22:00", 2, 4000},
		{"por_hora_1h25", hora, "2026-11-22 08:00", "2026-11-22 09:25", 1, 1000},
		{"por_hora_0min", hora, "2026-11-22 08:00", "2026-11-22 08:00", 1, 0},
		{"proporcional_2h30", prop, "2026-11-22 08:00", "2026-11-22 10:30", 1, 550},
		{"tres_tramos_6h", tres, "2026-11-22 08:00", "2026-11-22 14:00", 1, 1100},
		{"tres_tramos_3h", tres, "2026-11-22 08:00", "2026-11-22 11:00", 1, 900},
		{"tres_tramos_1h", tres, "2026-11-22 08:00", "2026-11-22 09:00", 1, 400},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := pricing.Calculate(pricing.Input{
				EntryAt: ts(c.entry), CutoffAt: ts(c.cutoff), Quantity: c.qty, Tiers: c.tiers,
			})
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if got.TotalMinor != c.want {
				t.Fatalf("total = %d, se esperaba %d", got.TotalMinor, c.want)
			}
			var suma int64
			for _, s := range got.Segments {
				suma += s.AmountMinor
			}
			if suma != got.TotalMinor {
				t.Fatalf("el desglose (%d) no cuadra con el total (%d)", suma, got.TotalMinor)
			}
		})
	}
}

func TestCobertura(t *testing.T) {
	noc := []tariff.Tier{night("08:00", 1000), hourly(60, 300)}
	r, err := pricing.Calculate(pricing.Input{
		EntryAt: ts("2026-11-22 19:45"), CutoffAt: ts("2026-11-22 20:00"), Tiers: noc,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.HasCoverage || !r.CoverageUntil.Equal(ts("2026-11-23 08:00")) {
		t.Fatalf("cobertura = %v, se esperaba 23/11 08:00", r.CoverageUntil)
	}
	if r.Exceeded {
		t.Fatal("no debería marcar exceso dentro de la cobertura")
	}

	// Tarifa por hora: no hay periodo contratado.
	h, err := pricing.Calculate(pricing.Input{
		EntryAt: ts("2026-11-22 08:00"), CutoffAt: ts("2026-11-22 09:00"),
		Tiers: []tariff.Tier{hourly(60, 500)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if h.HasCoverage || h.Exceeded {
		t.Fatal("una tarifa por hora no debe tener cobertura contratada")
	}
}

func TestRelojAtrasado(t *testing.T) {
	_, err := pricing.Calculate(pricing.Input{
		EntryAt: ts("2026-11-22 10:00"), CutoffAt: ts("2026-11-22 09:00"),
		Tiers: []tariff.Tier{block(120, 400), hourly(60, 300)},
	})
	if !errors.Is(err, domain.ErrClockBackwards) {
		t.Fatalf("error = %v, se esperaba ErrClockBackwards", err)
	}
}

func TestCortesia(t *testing.T) {
	tiers := []tariff.Tier{block(120, 400), hourly(60, 300)}
	free, err := pricing.Calculate(pricing.Input{
		EntryAt: ts("2026-11-22 08:00"), CutoffAt: ts("2026-11-22 08:09"),
		Courtesy: 10 * time.Minute, Tiers: tiers,
	})
	if err != nil || !free.FreeOfCharge || free.TotalMinor != 0 {
		t.Fatalf("9 min con cortesía de 10 debería ser gratis: %+v (%v)", free, err)
	}
	paid, err := pricing.Calculate(pricing.Input{
		EntryAt: ts("2026-11-22 08:00"), CutoffAt: ts("2026-11-22 08:11"),
		Courtesy: 10 * time.Minute, Tiers: tiers,
	})
	if err != nil || paid.TotalMinor != 400 {
		t.Fatalf("11 min con cortesía de 10 debería cobrar el bloque: %+v (%v)", paid, err)
	}
}

func TestValidacion(t *testing.T) {
	cases := []struct {
		name  string
		tiers []tariff.Tier
	}{
		{"sin_tramos", nil},
		{"bloque_sin_limite", []tariff.Tier{{Kind: tariff.TierBlock, PriceMinor: 100}}},
		{"recurrente_no_final", []tariff.Tier{hourly(60, 300), block(60, 100)}},
		{"ultimo_bloque_sin_repetir", []tariff.Tier{block(120, 400)}},
		{"hora_invalida", []tariff.Tier{night("8:70", 1000), hourly(60, 300)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := pricing.Calculate(pricing.Input{
				EntryAt: ts("2026-11-22 08:00"), CutoffAt: ts("2026-11-22 09:00"), Tiers: c.tiers,
			})
			if err == nil {
				t.Fatal("se esperaba rechazo de una tarifa inválida")
			}
		})
	}
}

func TestHorarioDeVerano(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Skipf("sin base de zonas horarias: %v", err)
	}
	entry := time.Date(2026, 3, 28, 19, 45, 0, 0, madrid)
	want := time.Date(2026, 3, 30, 8, 0, 0, 0, madrid)

	r, err := pricing.Calculate(pricing.Input{
		EntryAt: entry.UTC(), CutoffAt: entry.Add(time.Hour).UTC(),
		Location: madrid, Quantity: 2,
		Tiers: []tariff.Tier{night("08:00", 1000), hourly(60, 300)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.CoverageUntil.Equal(want) {
		t.Fatalf("cobertura = %v, se esperaba %v", r.CoverageUntil.In(madrid), want)
	}
	if r.TotalMinor != 2000 {
		t.Fatalf("total = %d, se esperaba 2000 (2 noches)", r.TotalMinor)
	}
}
