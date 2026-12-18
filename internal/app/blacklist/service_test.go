package blacklist_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	appblacklist "github.com/4lcyon3/ezparking/internal/app/blacklist"
	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/infra/platform"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

func setup(t *testing.T, start time.Time) (*appblacklist.Service, *ingress.Service, func()) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "blacklist.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlite.Seed(ctx, db); err != nil {
		db.Close()
		t.Fatal(err)
	}
	clock := platform.SystemClock{}
	_ = start
	bl := appblacklist.New(
		sqlite.NewBlacklistRepo(db),
		sqlite.NewAuditWriter(db),
		clock,
	)
	in := ingress.New(ingress.Deps{
		Stays: sqlite.NewStayRepo(db), Types: sqlite.NewVehicleTypeRepo(db),
		Tariffs: sqlite.NewTariffRepo(db), Installation: sqlite.NewInstallationRepo(db),
		Blacklist: sqlite.NewBlacklistRepo(db), Audit: sqlite.NewAuditWriter(db),
		Tx: sqlite.NewTxManager(db), Clock: clock,
	})
	cleanup := func() { db.Close() }
	return bl, in, cleanup
}

func TestAgregarYConsultar(t *testing.T) {
	ctx := context.Background()
	svc, _, cleanup := setup(t, time.Now())
	defer cleanup()

	if err := svc.Add(ctx, "abc-123", "Robo reportado", "admin"); err != nil {
		t.Fatalf("agregar: %v", err)
	}
	entry, err := svc.Get(ctx, "ABC 123")
	if err != nil {
		t.Fatalf("obtener: %v", err)
	}
	if entry.Plate != "ABC123" || entry.Reason != "Robo reportado" || !entry.Active {
		t.Fatalf("entrada inesperada: %+v", entry)
	}

	// Caso inválido: motivo vacío
	if err := svc.Add(ctx, "ABC123", "", "admin"); !errors.Is(err, domain.ErrBlacklistInvalid) {
		t.Fatalf("motivo vacío: error = %v", err)
	}

	// Caso inválido: placa demasiado larga (más de 20 caracteres tras normalizar)
	longPlate := "ABCDEFGHIJKLMNOPQRSTUVWXYZ123456" // 32 caracteres
	if err := svc.Add(ctx, longPlate, "x", "admin"); !errors.Is(err, domain.ErrBlacklistInvalid) {
		t.Fatalf("placa inválida: error = %v", err)
	}
}

func TestRetirarYReactivar(t *testing.T) {
	ctx := context.Background()
	svc, _, cleanup := setup(t, time.Now())
	defer cleanup()

	if err := svc.Add(ctx, "RET001", "Mal comportamiento", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Remove(ctx, "RET001", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Remove(ctx, "RET001", "admin"); !errors.Is(err, domain.ErrBlacklistMissing) {
		t.Fatalf("segunda retirada: error = %v", err)
	}
	page, err := svc.List(ctx, true, "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 0 {
		t.Fatalf("activas = %d, se esperaba 0 tras retirar", page.Total)
	}

	if err := svc.Add(ctx, "RET001", "Reingreso", "admin"); err != nil {
		t.Fatal(err)
	}
	entry, _ := svc.Get(ctx, "RET001")
	if entry.Reason != "Reingreso" || !entry.Active {
		t.Fatalf("reactivación incorrecta: %+v", entry)
	}
}

func TestAdvertenciaEnIngreso(t *testing.T) {
	ctx := context.Background()
	svc, in, cleanup := setup(t, time.Now())
	defer cleanup()

	if err := svc.Add(ctx, "WARN-01", "Vehículo con deuda", "admin"); err != nil {
		t.Fatal(err)
	}
	_, err := in.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "WARN-01", SchemeID: 1, Operator: "op1",
	})
	var warn *ingress.BlacklistWarning
	if !errors.As(err, &warn) {
		t.Fatalf("se esperaba advertencia, llegó: %v", err)
	}
	if warn.Plate != "WARN01" || warn.Reason != "Vehículo con deuda" {
		t.Fatalf("advertencia: %+v", warn)
	}

	// Con confirmación explícita el vehículo se registra y se audita.
	st, err := in.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "WARN-01", SchemeID: 1, Operator: "op1", AllowBlacklisted: true,
	})
	if err != nil {
		t.Fatalf("ingreso confirmado: %v", err)
	}
	if st.Plate != "WARN01" {
		t.Fatalf("placa registrada: %q", st.Plate)
	}
}
