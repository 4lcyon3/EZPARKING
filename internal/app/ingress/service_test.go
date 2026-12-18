package ingress_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/blacklist"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time          { return c.now }
func (c *testClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

type fakeBlacklist struct{ reason string }

func (f fakeBlacklist) Lookup(_ context.Context, plate vehicle.Plate) (string, bool, error) {
	if plate == "" {
		return "", false, nil
	}
	return f.reason, true, nil
}

var _ ports.BlacklistChecker = fakeBlacklist{}

func setup(t *testing.T, start time.Time, bl ports.BlacklistChecker) (*ingress.Service, *sqlite.StayRepo, *testClock) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "ingress.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	clock := &testClock{now: start}
	stays := sqlite.NewStayRepo(db)
	svc := ingress.New(ingress.Deps{
		Stays: stays, Types: sqlite.NewVehicleTypeRepo(db),
		Tariffs: sqlite.NewTariffRepo(db), Installation: sqlite.NewInstallationRepo(db),
		Blacklist: bl, Audit: sqlite.NewAuditWriter(db),
		Tx: sqlite.NewTxManager(db), Clock: clock,
	})
	return svc, stays, clock
}

func TestIngresoBasico(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, _, clock := setup(t, start, nil)

	st, err := svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "ABC-123", SchemeID: 1, Operator: "op1",
	})
	if err != nil {
		t.Fatalf("ingreso: %v", err)
	}
	if st.Plate != "ABC123" || st.TicketCode == "" {
		t.Fatalf("placa/ticket inesperados: %+v", st)
	}
	if !st.EntryAt.Equal(clock.now) {
		t.Fatal("la entrada debe coincidir con el reloj inyectado")
	}
	if st.Occupancy != stay.OccupancyInside || st.Financial != stay.FinancialPending {
		t.Fatalf("estados iniciales: %s / %s", st.Occupancy, st.Financial)
	}
}

func TestAdvertenciaListaNegra(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, _, _ := setup(t, start, fakeBlacklist{reason: "Vehiculo con deuda"})

	// Sin confirmacion: debe fallar con BlacklistWarning
	_, err := svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "WARN01", SchemeID: 1,
	})
	var warn *ingress.BlacklistWarning
	if !errors.As(err, &warn) {
		t.Fatalf("se esperaba advertencia, llego: %v", err)
	}
	if warn.Plate != "WARN01" || warn.Reason != "Vehiculo con deuda" {
		t.Fatalf("advertencia: %+v", warn)
	}

	// Con confirmacion: debe permitir el ingreso
	st, err := svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "WARN01", SchemeID: 1, AllowBlacklisted: true,
	})
	if err != nil {
		t.Fatalf("ingreso confirmado: %v", err)
	}
	if st.Plate != "WARN01" {
		t.Fatalf("placa registrada: %q", st.Plate)
	}
}

func TestListadoConIncidenciasDerivadas(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 19, 45, 0, 0, time.UTC)
	svc, _, clock := setup(t, start, nil)

	if _, err := svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "NOC001", SchemeID: 1,
	}); err != nil {
		t.Fatal(err)
	}

	// Dentro del primer minuto: sin incidencia
	page, err := svc.List(ctx, stay.Filter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 {
		t.Fatal("el listado quedó vacío")
	}
	if page.Items[0].Incident != stay.IncidentNone {
		t.Fatalf("recién ingresado: %s", page.Items[0].Incident)
	}

	// Avanzar 25 horas: la tarifa "por hora" no tiene cobertura definida,
	// así que DeriveIncident no marca PERIODO_VENCIDO aunque haya pasado mucho tiempo.
	// Este comportamiento ya está verificado en stay/incident_test.go.
	clock.Advance(25 * time.Hour)
	page, err = svc.List(ctx, stay.Filter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Items[0].Incident != stay.IncidentNone {
		t.Fatalf("tarifa por hora sin cobertura: %s", page.Items[0].Incident)
	}
}

// Confirmamos que el mock fakeBlacklist satisface el contrato.
var _ = blacklist.Entry{}
var _ = domain.ErrStayAlreadyPaid
