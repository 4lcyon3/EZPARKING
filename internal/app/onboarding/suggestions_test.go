package onboarding_test

import (
	"context"
	"testing"
	"time"

	apponboarding "github.com/4lcyon3/ezparking/internal/app/onboarding"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

func withZone(t *testing.T, name string, offset int) *apponboarding.Service {
	t.Helper()
	_, db := setup(t)
	return apponboarding.New(apponboarding.Deps{
		Installation: sqlite.NewInstallationRepo(db),
		Onboarding:   sqlite.NewOnboardingRepo(db),
		Clock:        fixedClock{now: time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)},
		LocalZone:    func() (string, int) { return name, offset },
	})
}

func TestSugerenciasDetectaZonaDelSistema(t *testing.T) {
	ctx := context.Background()
	svc := withZone(t, "America/Lima", -300)

	sug, err := svc.Suggestions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !sug.Detected || sug.Country != "PE" || sug.Currency != "PEN" || sug.MinorDigits != 2 {
		t.Fatalf("sugerencia: %+v", sug)
	}
	if sug.Timezone != "America/Lima" {
		t.Fatalf("zona propuesta: %q", sug.Timezone)
	}
}

// El perfil sembrado trae USD/UTC. La sugerencia no debe arrastrar esa divisa:
// es justamente el error que el asistente existe para corregir.
func TestSugerenciasNoArrastraElPerfilProvisional(t *testing.T) {
	ctx := context.Background()
	svc := withZone(t, "America/Santiago", -240)

	sug, err := svc.Suggestions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sug.Currency == "USD" {
		t.Fatal("la divisa provisional USD no debe propagarse a la sugerencia")
	}
	if sug.Currency != "CLP" || sug.MinorDigits != 0 {
		t.Fatalf("Chile usa CLP sin decimales: %+v", sug)
	}
}

func TestSugerenciasSinDeteccionNoProponeDivisa(t *testing.T) {
	ctx := context.Background()
	svc := withZone(t, "Local", -300)

	sug, err := svc.Suggestions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sug.Detected || sug.Country != "" || sug.Currency != "" {
		t.Fatalf("sin detección no debe proponer país ni divisa: %+v", sug)
	}
	if len(sug.Candidates) == 0 {
		t.Fatal("debe acercar candidatos por desplazamiento")
	}
}

func TestElegirPaisCambiaDivisaYZona(t *testing.T) {
	ctx := context.Background()
	svc := withZone(t, "Local", 0)

	sug, err := svc.ForCountry(ctx, "MX")
	if err != nil {
		t.Fatal(err)
	}
	if sug.Currency != "MXN" || sug.Timezone != "America/Mexico_City" || sug.MinorDigits != 2 {
		t.Fatalf("México: %+v", sug)
	}

	empty, err := svc.ForCountry(ctx, "ZZ")
	if err != nil {
		t.Fatal(err)
	}
	if empty.Detected || empty.Currency != "" {
		t.Fatalf("un país desconocido no debe inventar divisa: %+v", empty)
	}

	if len(svc.Regions()) == 0 {
		t.Fatal("el catálogo debe estar disponible para el selector")
	}
}
