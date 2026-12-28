package ticket_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appticket "github.com/4lcyon3/ezparking/internal/app/ticket"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	dticket "github.com/4lcyon3/ezparking/internal/domain/ticket"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
	"github.com/4lcyon3/ezparking/internal/infra/ticketpdf"
)

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time { return c.now }

type memSink struct {
	files  map[string][]byte
	opened []string
	dirs   int
}

func newMemSink() *memSink { return &memSink{files: map[string][]byte{}} }

func (m *memSink) Save(name string, data []byte) (string, error) {
	m.files[name] = data
	return "/tmp/tickets/" + name, nil
}
func (m *memSink) Open(path string) error { m.opened = append(m.opened, path); return nil }
func (m *memSink) OpenDir() error         { m.dirs++; return nil }

type rig struct {
	svc   *appticket.Service
	sink  *memSink
	repo  *sqlite.TicketRepo
	clock *fixedClock
	id    int64
}

func setup(t *testing.T) *rig {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "ticket.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}

	entry := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	sc, err := sqlite.NewTariffRepo(db).SchemeByID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	v, err := sqlite.NewTariffRepo(db).LatestVersion(ctx, sc.ID)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := tariff.NewSnapshot(sc, v, entry).JSON()
	if err != nil {
		t.Fatal(err)
	}
	st := &stay.Stay{
		TicketCode: "T-000001", VehicleTypeID: 1, Plate: "ABC123",
		Description: "Sedán gris", EntryAt: entry, TariffVersionID: v.ID,
		QuantityContracted: 1, CoverageUntil: entry, TariffSnapshotJSON: snap,
		Occupancy: stay.OccupancyInside, Financial: stay.FinancialPending,
		Incident: stay.IncidentNone, Operator: "María",
	}
	if err := sqlite.NewStayRepo(db).Insert(ctx, st); err != nil {
		t.Fatal(err)
	}

	clock := &fixedClock{now: entry.Add(90 * time.Minute)}
	sink := newMemSink()
	repo := sqlite.NewTicketRepo(db)
	svc := appticket.New(appticket.Deps{
		Stays: sqlite.NewStayRepo(db), Types: sqlite.NewVehicleTypeRepo(db),
		Payments: sqlite.NewPaymentRepo(db), Methods: sqlite.NewPaymentMethodRepo(db),
		Installation: sqlite.NewInstallationRepo(db), Profile: sqlite.NewProfileRepo(db),
		Prints: repo, Renderer: ticketpdf.Renderer{}, Sink: sink,
		Audit: sqlite.NewAuditWriter(db), Tx: sqlite.NewTxManager(db), Clock: clock,
	})
	return &rig{svc: svc, sink: sink, repo: repo, clock: clock, id: st.ID}
}

func TestFichaCompleta(t *testing.T) {
	ctx := context.Background()
	r := setup(t)
	d, err := r.svc.Detail(ctx, r.id)
	if err != nil {
		t.Fatal(err)
	}
	if d.Ticket != "T-000001" || d.Plate != "ABC123" || d.VehicleType == "" {
		t.Fatalf("ficha: %+v", d)
	}
	if d.SchemeName == "" || d.Currency == "" || d.Location == nil {
		t.Fatalf("faltan datos del establecimiento o la tarifa: %+v", d)
	}
	if d.DurationSeconds != 5400 {
		t.Fatalf("permanencia = %d s, se esperaban 5400", d.DurationSeconds)
	}
	if d.PrintCount != 0 || d.NextNumber() != 1 || d.ReasonRequired() {
		t.Fatal("sin impresiones no debe exigirse motivo")
	}
	if d.Paid() {
		t.Fatal("sin cobro la ficha no debe traer pago")
	}
}

func TestPrimeraImpresionSinMotivo(t *testing.T) {
	ctx := context.Background()
	r := setup(t)
	res, err := r.svc.Print(ctx, appticket.PrintInput{
		StayID: r.id, Format: "T58", Operator: "María",
	})
	if err != nil {
		t.Fatalf("primera impresión: %v", err)
	}
	if res.Number != 1 || res.PrintCount != 1 || res.Reason != "" {
		t.Fatalf("resultado: %+v", res)
	}
	data := r.sink.files[res.Filename]
	if len(data) < 400 || string(data[:4]) != "%PDF" {
		t.Fatal("no se generó un PDF real")
	}
	if len(r.sink.opened) != 1 {
		t.Fatal("el archivo debía abrirse con el programa del sistema")
	}
	if !strings.HasPrefix(res.Filename, "ticket-T-000001-") {
		t.Fatalf("nombre del archivo: %s", res.Filename)
	}
}

func TestReimpresionExigeMotivoYLoRegistra(t *testing.T) {
	ctx := context.Background()
	r := setup(t)
	if _, err := r.svc.Print(ctx, appticket.PrintInput{StayID: r.id, Format: "T80"}); err != nil {
		t.Fatal(err)
	}

	_, err := r.svc.Print(ctx, appticket.PrintInput{StayID: r.id, Format: "T80"})
	if !errors.Is(err, dticket.ErrReasonRequired) {
		t.Fatalf("reimpresión sin motivo: %v", err)
	}
	if n, _ := r.repo.Count(ctx, r.id); n != 1 {
		t.Fatalf("un rechazo no debe contar: %d", n)
	}
	if len(r.sink.files) != 1 {
		t.Fatal("un rechazo no debe generar archivo")
	}

	r.clock.now = r.clock.now.Add(time.Minute)
	res, err := r.svc.Print(ctx, appticket.PrintInput{
		StayID: r.id, Format: "T80", Reason: "  Ticket extraviado  ", Operator: "María",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Number != 2 || res.Reason != "Ticket extraviado" {
		t.Fatalf("resultado: %+v", res)
	}

	d, err := r.svc.Detail(ctx, r.id)
	if err != nil {
		t.Fatal(err)
	}
	if d.PrintCount != 2 || !d.ReasonRequired() || len(d.Prints) != 2 {
		t.Fatalf("historial: %+v", d)
	}
	if d.Prints[0].Number != 2 || d.Prints[0].Reason != "Ticket extraviado" {
		t.Fatalf("la más reciente debe ir primero: %+v", d.Prints[0])
	}
}

func TestFormatoInvalido(t *testing.T) {
	ctx := context.Background()
	r := setup(t)
	if _, err := r.svc.Print(ctx, appticket.PrintInput{StayID: r.id, Format: "carta"}); !errors.Is(err, dticket.ErrFormatInvalid) {
		t.Fatalf("formato inválido: %v", err)
	}
	if len(r.sink.files) != 0 {
		t.Fatal("no debía generarse nada")
	}
}

func TestLosTresFormatosGeneranPDF(t *testing.T) {
	ctx := context.Background()
	for _, f := range []string{"T58", "T80", "A4"} {
		r := setup(t)
		res, err := r.svc.Print(ctx, appticket.PrintInput{StayID: r.id, Format: f})
		if err != nil {
			t.Fatalf("formato %s: %v", f, err)
		}
		if string(r.sink.files[res.Filename][:4]) != "%PDF" {
			t.Fatalf("formato %s no produjo PDF", f)
		}
	}
}
