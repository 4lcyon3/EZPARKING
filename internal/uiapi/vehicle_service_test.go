package uiapi_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
	"github.com/4lcyon3/ezparking/internal/uiapi"
)

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

// TestNombreHistoricoTrasDesactivarTipos es la regresión del bug: al desactivar
// o archivar un tipo, las estancias ya registradas deben conservar su nombre y
// su icono, no degradarse al genérico "Vehículo".
func TestNombreHistoricoTrasDesactivarTipos(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "historico.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}

	stays := sqlite.NewStayRepo(db)
	ing := ingress.New(ingress.Deps{
		Stays: stays, Types: sqlite.NewVehicleTypeRepo(db),
		Tariffs: sqlite.NewTariffRepo(db), Installation: sqlite.NewInstallationRepo(db),
		Blacklist: sqlite.NewBlacklistRepo(db), Audit: sqlite.NewAuditWriter(db),
		Tx: sqlite.NewTxManager(db), Clock: fixedClock{t: now},
	})

	// Bicicleta sembrada: id 4, icono "bicycle", sin placa obligatoria.
	st, err := ing.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 4, SchemeID: 4, Operator: "op1",
	})
	if err != nil {
		t.Fatalf("ingreso: %v", err)
	}
	if st.Plate != "" {
		t.Fatalf("la bicicleta no debía tener placa: %q", st.Plate)
	}

	// El administrador desactiva el tipo (o lo archiva): la fila sigue existiendo.
	if _, err := db.ExecContext(ctx, "UPDATE vehicle_types SET activo = 0 WHERE id = 4"); err != nil {
		t.Fatal(err)
	}

	page, err := uiapi.NewVehicleService(ing).List(uiapi.ListRequest{Limit: 10})
	if err != nil {
		t.Fatalf("listado: %v", err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("filas = %d, se esperaba 1", len(page.Items))
	}
	got := page.Items[0]
	if got.VehicleTypeName != "Bicicleta" {
		t.Fatalf("nombre histórico = %q, se esperaba %q (bug del genérico)", got.VehicleTypeName, "Bicicleta")
	}
	if got.IconKey != "bicycle" {
		t.Fatalf("icono histórico = %q, se esperaba %q", got.IconKey, "bicycle")
	}
}
