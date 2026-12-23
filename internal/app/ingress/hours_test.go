package ingress_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type fakeHours struct{ days []hours.Day }

func (f fakeHours) List(context.Context) ([]hours.Day, error) { return f.days, nil }
func (f fakeHours) Update(context.Context, hours.Day) error   { return nil }

var _ ports.HoursRepository = fakeHours{}

type hoursClock struct{ now time.Time }

func (c *hoursClock) Now() time.Time          { return c.now }
func (c *hoursClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func setupHours(t *testing.T, start time.Time, days []hours.Day) (*ingress.Service, *hoursClock) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "hours.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	clock := &hoursClock{now: start}
	svc := ingress.New(ingress.Deps{
		Stays: sqlite.NewStayRepo(db), Types: sqlite.NewVehicleTypeRepo(db),
		Tariffs: sqlite.NewTariffRepo(db), Installation: sqlite.NewInstallationRepo(db),
		Blacklist: sqlite.NewBlacklistRepo(db), Audit: sqlite.NewAuditWriter(db),
		Tx: sqlite.NewTxManager(db), Clock: clock, Hours: fakeHours{days: days},
	})
	return svc, clock
}

func weekdaySchedule() []hours.Day {
	days := make([]hours.Day, 7)
	for i := range days {
		days[i] = hours.Day{Weekday: i, OpenLocal: "08:00", CloseLocal: "20:00"}
	}
	// Sábado nocturno que cruza la medianoche; domingo cerrado.
	days[6] = hours.Day{Weekday: 6, OpenLocal: "20:00", CloseLocal: "06:00"}
	days[0] = hours.Day{Weekday: 0, Closed: true}
	return days
}

// TestIngresoFueraDeHorario verifica la PERSISTENCIA de la incidencia.
// El flujo de advertencia (sin confirmar no se escribe) lo cubre
// hours_warning_test.go; aquí se confirma explícitamente para comprobar que
// el registro queda marcado FUERA_HORARIO.
func TestIngresoFueraDeHorario(t *testing.T) {
	ctx := context.Background()
	// Domingo 2026-12-20, 03:00: dentro de la cola del turno del sábado.
	start := time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC)
	svc, clock := setupHours(t, start, weekdaySchedule())

	dentro, err := svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "HOR-01", SchemeID: 1, Operator: "op1",
	})
	if err != nil {
		t.Fatalf("ingreso en cola de turno: %v", err)
	}
	got, err := svc.Get(ctx, dentro.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Incident != stay.IncidentNone {
		t.Fatalf("a las 03:00 heredadas del sábado no debía marcarse: %s", got.Incident)
	}

	// Avanzamos a las 22:00 del domingo cerrado: fuera de horario.
	// Se confirma explícitamente para probar que la incidencia se persiste.
	clock.Advance(19 * time.Hour)
	fuera, err := svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "HOR-02", SchemeID: 1, Operator: "op1", AllowOutOfHours: true,
	})
	if err != nil {
		t.Fatalf("ingreso fuera de horario confirmado: %v", err)
	}
	got, err = svc.Get(ctx, fuera.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Incident != stay.Incident("FUERA_HORARIO") {
		t.Fatalf("incidencia = %s, se esperaba FUERA_HORARIO", got.Incident)
	}
}
