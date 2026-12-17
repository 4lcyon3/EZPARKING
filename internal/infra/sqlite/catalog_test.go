package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

func TestCatalogoInicial(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	// Idempotencia: sembrar dos veces no duplica nada.
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatalf("primera siembra: %v", err)
	}
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatalf("segunda siembra: %v", err)
	}

	types, err := sqlite.NewVehicleTypeRepo(db).List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(types) != 5 {
		t.Fatalf("tipos = %d, se esperaban 5", len(types))
	}
	var bikeFound bool
	for _, v := range types {
		if v.Name == "Bicicleta" {
			bikeFound = true
			if v.RequiresPlate {
				t.Fatal("la bicicleta no debería exigir placa")
			}
		}
	}
	if !bikeFound {
		t.Fatal("falta la categoría Bicicleta")
	}

	tariffs := sqlite.NewTariffRepo(db)
	schemes, err := tariffs.ListSchemes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(schemes) != 5 {
		t.Fatalf("tarifas = %d, se esperaban 5", len(schemes))
	}
	for _, s := range schemes {
		v, err := tariffs.LatestVersion(ctx, s.ID)
		if err != nil {
			t.Fatalf("tarifa %s sin versión: %v", s.Name, err)
		}
		if len(v.Tiers) != 1 || v.Tiers[0].UnitMinutes != 60 {
			t.Fatalf("la plantilla de %s debería tener un tramo horario", s.Name)
		}
	}

	profile, err := sqlite.NewInstallationRepo(db).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if profile.Location() == nil || profile.Currency == "" {
		t.Fatal("perfil de instalación incompleto")
	}
	if profile.OnboardingDone {
		t.Fatal("el perfil sembrado debe quedar pendiente de onboarding")
	}
}

func TestEstanciasNoSeEliminan(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	if _, err := db.ExecContext(ctx, "DELETE FROM stays WHERE id = 1"); err == nil {
		t.Fatal("se esperaba rechazo del borrado de una estancia")
	}
}

func TestOrdenPorColumna(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	repo := sqlite.NewStayRepo(db)

	if _, err := db.ExecContext(ctx, insertStay,
		9, "T-9001", 1, "AAA000", "2026-11-30T14:00:00Z", 1, "2026-11-30T16:00:00Z"); err != nil {
		t.Fatal(err)
	}

	page, err := repo.List(ctx, stay.Filter{SortBy: "placa", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) < 2 || page.Items[0].Plate != "AAA000" {
		t.Fatalf("orden por placa ascendente incorrecto: %+v", page.Items)
	}

	if err := repo.MarkPaid(ctx, 1, "MANUAL", time.Now()); err != nil {
		t.Fatal(err)
	}
	paid := stay.FinancialPaid
	page, err = repo.List(ctx, stay.Filter{Financial: &paid, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.Items[0].ID != 1 {
		t.Fatalf("filtro por estado financiero incorrecto: %+v", page)
	}
}
