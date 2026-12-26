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

type closedHours struct{ days []hours.Day }

func (c closedHours) List(context.Context) ([]hours.Day, error) { return c.days, nil }
func (c closedHours) Update(context.Context, hours.Day) error   { return nil }

var _ ports.HoursRepository = closedHours{}

type closedClock struct{ now time.Time }

func (c *closedClock) Now() time.Time { return c.now }

func closedSetup(t *testing.T, start time.Time, days []hours.Day) *ingress.Service {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "closed.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	return ingress.New(ingress.Deps{
		Stays: sqlite.NewStayRepo(db), Types: sqlite.NewVehicleTypeRepo(db),
		Tariffs: sqlite.NewTariffRepo(db), Installation: sqlite.NewInstallationRepo(db),
		Blacklist: sqlite.NewBlacklistRepo(db), Audit: sqlite.NewAuditWriter(db),
		Tx: sqlite.NewTxManager(db), Clock: &closedClock{now: start},
		Hours: closedHours{days: days},
	})
}

func closedWeek() []hours.Day {
	days := make([]hours.Day, 7)
	for i := range days {
		days[i] = hours.Day{Weekday: i, OpenLocal: "08:00", CloseLocal: "20:00"}
	}
	days[0] = hours.Day{Weekday: 0, Closed: true} // domingo cerrado
	return days
}

// El diálogo de confirmación depende de estos campos: sin ellos la interfaz
// no tiene forma de saber que el establecimiento está cerrado.
func TestPreviewInformaDiaCerrado(t *testing.T) {
	ctx := context.Background()
	// Domingo 2026-12-20 a las 22:00, con el domingo cerrado.
	svc := closedSetup(t, time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC), closedWeek())

	p, err := svc.Preview(ctx, ingress.RegisterInput{VehicleTypeID: 1, SchemeID: 1})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !p.OutOfHours {
		t.Fatal("un domingo cerrado debe informar fuera de horario")
	}
	if p.HoursDay != "Domingo" || p.HoursWindow != "Cerrado" || p.HoursAt != "22:00" {
		t.Fatalf("datos del aviso: %+v", p)
	}
}

func TestPreviewDentroDeHorarioNoAvisa(t *testing.T) {
	ctx := context.Background()
	// Lunes 2026-12-21 a las 10:00, dentro de 08:00–20:00.
	svc := closedSetup(t, time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC), closedWeek())

	p, err := svc.Preview(ctx, ingress.RegisterInput{VehicleTypeID: 1, SchemeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p.OutOfHours {
		t.Fatal("dentro de horario no debe avisar")
	}
	if p.HoursDay != "Lunes" || p.HoursWindow != "08:00–20:00" {
		t.Fatalf("datos informativos: %+v", p)
	}
}

// El aviso no bloquea: el backend registra y persiste la incidencia.
func TestDiaCerradoRegistraYMarca(t *testing.T) {
	ctx := context.Background()
	svc := closedSetup(t, time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC), closedWeek())

	st, err := svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "CER-01", SchemeID: 1, Operator: "admin",
	})
	if err != nil {
		t.Fatalf("el día cerrado no debe impedir registrar: %v", err)
	}
	got, err := svc.Get(ctx, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Incident != stay.Incident("FUERA_HORARIO") {
		t.Fatalf("incidencia = %s, se esperaba FUERA_HORARIO", got.Incident)
	}
}

func TestPreviewSinHorariosConfiguradosNoAvisa(t *testing.T) {
	ctx := context.Background()
	svc := closedSetup(t, time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC), nil)

	p, err := svc.Preview(ctx, ingress.RegisterInput{VehicleTypeID: 1, SchemeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p.OutOfHours {
		t.Fatal("sin horario definido no se penaliza al vehículo")
	}
	if p.HoursWindow != "Sin definir" {
		t.Fatalf("ventana = %q", p.HoursWindow)
	}
}
