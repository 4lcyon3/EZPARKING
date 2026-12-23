package ingress_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type previewHours struct{ days []hours.Day }

func (p previewHours) List(context.Context) ([]hours.Day, error) { return p.days, nil }
func (p previewHours) Update(context.Context, hours.Day) error   { return nil }

var _ ports.HoursRepository = previewHours{}

type previewClock struct{ now time.Time }

func (c *previewClock) Now() time.Time { return c.now }

func TestPreviewInformaFueraDeHorario(t *testing.T) {
	ctx := context.Background()
	// Domingo 2026-12-20 22:00 con domingo cerrado.
	start := time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC)

	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "preview-hours.db"))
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
		Tx: sqlite.NewTxManager(db), Clock: &previewClock{now: start}, Hours: previewHours{days: days},
	})

	p, err := svc.Preview(ctx, ingress.RegisterInput{VehicleTypeID: 1, SchemeID: 1})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !p.OutOfHours {
		t.Fatal("a las 22:00 de un domingo cerrado el preview debe informar fuera de horario")
	}
	if p.HoursDay != "Domingo" || p.HoursWindow != "Cerrado" {
		t.Fatalf("detalles de horario: %+v", p)
	}

	// Dentro de horario: el preview no debe marcar nada.
	svcOpen := ingress.New(ingress.Deps{
		Stays: sqlite.NewStayRepo(db), Types: sqlite.NewVehicleTypeRepo(db),
		Tariffs: sqlite.NewTariffRepo(db), Installation: sqlite.NewInstallationRepo(db),
		Blacklist: sqlite.NewBlacklistRepo(db), Audit: sqlite.NewAuditWriter(db),
		Tx:    sqlite.NewTxManager(db),
		Clock: &previewClock{now: time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)},
		Hours: previewHours{days: days},
	})
	p2, err := svcOpen.Preview(ctx, ingress.RegisterInput{VehicleTypeID: 1, SchemeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p2.OutOfHours {
		t.Fatal("lunes 10:00 dentro de horario no debe marcarse")
	}
}
