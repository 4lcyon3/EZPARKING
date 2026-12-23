package ingress_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type warnHours struct{ days []hours.Day }

func (w warnHours) List(context.Context) ([]hours.Day, error) { return w.days, nil }
func (w warnHours) Update(context.Context, hours.Day) error   { return nil }

var _ ports.HoursRepository = warnHours{}

type warnClock struct{ now time.Time }

func (c *warnClock) Now() time.Time { return c.now }

func TestAdvertenciaFueraDeHorario(t *testing.T) {
	ctx := context.Background()
	// Domingo 2026-12-20 22:00, con domingo cerrado.
	start := time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC)

	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "warn.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}

	days := make([]hours.Day, 7)
	for i := range days {
		days[i] = hours.Day{Weekday: i, OpenLocal: "08:00", CloseLocal: "20:00"}
	}
	days[0] = hours.Day{Weekday: 0, Closed: true}

	svc := ingress.New(ingress.Deps{
		Stays: sqlite.NewStayRepo(db), Types: sqlite.NewVehicleTypeRepo(db),
		Tariffs: sqlite.NewTariffRepo(db), Installation: sqlite.NewInstallationRepo(db),
		Blacklist: sqlite.NewBlacklistRepo(db), Audit: sqlite.NewAuditWriter(db),
		Tx: sqlite.NewTxManager(db), Clock: &warnClock{now: start}, Hours: warnHours{days: days},
	})

	// Sin confirmación: advertencia y NADA escrito.
	_, err = svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "OH-01", SchemeID: 1, Operator: "op1",
	})
	var oh *ingress.OutOfHoursWarning
	if !errors.As(err, &oh) {
		t.Fatalf("se esperaba OutOfHoursWarning, llegó: %v", err)
	}
	if oh.DayName != "Domingo" || oh.Window != "Cerrado" {
		t.Fatalf("detalles de la advertencia: %+v", oh)
	}
	page, err := svc.List(ctx, stay.Filter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 0 {
		t.Fatalf("sin confirmación no debía escribirse nada: %d filas", page.Total)
	}

	// Con confirmación: se registra y queda FUERA_HORARIO.
	st, err := svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "OH-01", SchemeID: 1, Operator: "op1", AllowOutOfHours: true,
	})
	if err != nil {
		t.Fatalf("ingreso confirmado: %v", err)
	}
	got, err := svc.Get(ctx, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Incident != stay.Incident("FUERA_HORARIO") {
		t.Fatalf("incidencia = %s, se esperaba FUERA_HORARIO", got.Incident)
	}
}
