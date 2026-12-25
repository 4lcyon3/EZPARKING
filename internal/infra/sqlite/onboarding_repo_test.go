package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

func onboardingDB(t *testing.T) (*sqlite.OnboardingRepo, *sqlite.InstallationRepo, *sql.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "onboarding.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	return sqlite.NewOnboardingRepo(db), sqlite.NewInstallationRepo(db), db
}

func TestGuardarPerfilCorrigeElProvisional(t *testing.T) {
	ctx := context.Background()
	repo, inst, _ := onboardingDB(t)

	before, err := inst.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if before.Currency != "USD" || before.Timezone != "UTC" {
		t.Fatalf("se partía de un perfil distinto al provisional: %+v", before)
	}

	err = repo.SaveProfile(ctx, installation.Profile{
		Currency: "PEN", MinorDigits: 2, Country: "PE",
		Timezone: "America/Lima", Language: "es",
	})
	if err != nil {
		t.Fatalf("guardar perfil: %v", err)
	}

	after, err := inst.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if after.Currency != "PEN" || after.MinorDigits != 2 || after.Country != "PE" ||
		after.Timezone != "America/Lima" || after.Language != "es" {
		t.Fatalf("perfil guardado: %+v", after)
	}
	if after.OnboardingDone {
		t.Fatal("guardar el perfil no debe marcar el asistente como completado")
	}
	if after.Location().String() != "America/Lima" {
		t.Fatalf("la zona del perfil debe resolver: %s", after.Location())
	}
}

func TestDivisasSinSubunidadSeAceptan(t *testing.T) {
	ctx := context.Background()
	repo, inst, _ := onboardingDB(t)
	if err := repo.SaveProfile(ctx, installation.Profile{
		Currency: "CLP", MinorDigits: 0, Country: "CL", Timezone: "America/Santiago",
	}); err != nil {
		t.Fatal(err)
	}
	p, _ := inst.Get(ctx)
	if p.MinorDigits != 0 || p.Currency != "CLP" {
		t.Fatalf("Chile sin decimales: %+v", p)
	}
	if p.Language != "es" {
		t.Fatalf("el idioma debe caer a español: %q", p.Language)
	}
}

func TestPerfilInvalidoSeRechaza(t *testing.T) {
	ctx := context.Background()
	repo, _, _ := onboardingDB(t)

	cases := []struct {
		name string
		p    installation.Profile
		want error
	}{
		{"decimales no permitidos", installation.Profile{Currency: "PEN", MinorDigits: 1, Timezone: "America/Lima"}, domain.ErrOnboardingInvalid},
		{"divisa corta", installation.Profile{Currency: "PE", MinorDigits: 2, Timezone: "America/Lima"}, domain.ErrOnboardingInvalid},
		{"zona vacía", installation.Profile{Currency: "PEN", MinorDigits: 2}, domain.ErrOnboardingTimezone},
		{"zona inexistente", installation.Profile{Currency: "PEN", MinorDigits: 2, Timezone: "Marte/Olympus"}, domain.ErrOnboardingTimezone},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := repo.SaveProfile(ctx, c.p); !errors.Is(err, c.want) {
				t.Fatalf("error = %v, se esperaba %v", err, c.want)
			}
		})
	}
}

// La regla que protege el historial: con movimientos financieros la divisa
// queda fija, pero el resto del perfil sigue siendo corregible.
func TestDivisaBloqueadaConMovimientos(t *testing.T) {
	ctx := context.Background()
	repo, inst, db := onboardingDB(t)

	if err := repo.SaveProfile(ctx, installation.Profile{
		Currency: "PEN", MinorDigits: 2, Country: "PE", Timezone: "America/Lima",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO expenses(concepto,category_id,monto_minor,currency_code,hora_utc)
		VALUES('Recibo de luz',1,15000,'PEN','2026-12-26T08:00:00Z')`); err != nil {
		t.Fatal(err)
	}

	err := repo.SaveProfile(ctx, installation.Profile{
		Currency: "USD", MinorDigits: 2, Country: "US", Timezone: "America/Lima",
	})
	if !errors.Is(err, domain.ErrOnboardingCurrencyLocked) {
		t.Fatalf("cambiar divisa con movimientos: error = %v", err)
	}

	// Corregir la zona sin tocar la divisa sí debe permitirse.
	if err := repo.SaveProfile(ctx, installation.Profile{
		Currency: "PEN", MinorDigits: 2, Country: "PE", Timezone: "America/Bogota",
	}); err != nil {
		t.Fatalf("corregir zona con movimientos: %v", err)
	}
	p, _ := inst.Get(ctx)
	if p.Currency != "PEN" || p.Timezone != "America/Bogota" {
		t.Fatalf("perfil tras corregir zona: %+v", p)
	}
}

func TestMarcadorEsIdempotente(t *testing.T) {
	ctx := context.Background()
	repo, inst, _ := onboardingDB(t)
	at := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		if err := repo.MarkDone(ctx, at); err != nil {
			t.Fatal(err)
		}
	}
	p, _ := inst.Get(ctx)
	if !p.OnboardingDone {
		t.Fatal("el marcador debe quedar fijado")
	}
}
