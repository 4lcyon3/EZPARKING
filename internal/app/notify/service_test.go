package notify_test

import (
	"context"
	"errors"
	"testing"
	"time"

	appnotify "github.com/4lcyon3/ezparking/internal/app/notify"
	dnotify "github.com/4lcyon3/ezparking/internal/domain/notify"
)

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time          { return c.now }
func (c *fixedClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

type fakeRules struct{ rules []dnotify.Rule }

func (f fakeRules) List(context.Context) ([]dnotify.Rule, error) { return f.rules, nil }

type fakeFeed struct {
	expired   []appnotify.StayFact
	prolonged []appnotify.StayFact
	outHours  []appnotify.Fact
	thefts    []appnotify.Fact
	blacklist []appnotify.Fact

	prolongedMin int
	calls        int
}

func (f *fakeFeed) ExpiredCoverage(context.Context, time.Time) ([]appnotify.StayFact, error) {
	f.calls++
	return f.expired, nil
}
func (f *fakeFeed) Prolonged(_ context.Context, _ time.Time, min int) ([]appnotify.StayFact, error) {
	f.calls++
	f.prolongedMin = min
	return f.prolonged, nil
}
func (f *fakeFeed) OutOfHours(context.Context, time.Time) ([]appnotify.Fact, error) {
	f.calls++
	return f.outHours, nil
}
func (f *fakeFeed) Thefts(context.Context, time.Time) ([]appnotify.Fact, error) {
	f.calls++
	return f.thefts, nil
}
func (f *fakeFeed) BlacklistHits(context.Context, time.Time) ([]appnotify.Fact, error) {
	f.calls++
	return f.blacklist, nil
}

type fakeBackup struct {
	path string
	at   time.Time
	err  error
}

func (f fakeBackup) Latest(context.Context) (string, time.Time, error) { return f.path, f.at, nil }
func (f fakeBackup) Check(context.Context, string) error               { return f.err }

func rule(code string, active bool, threshold int) dnotify.Rule {
	ev, _ := dnotify.EventByCode(code)
	return dnotify.Rule{Event: ev, Active: active, ThresholdMinutes: threshold}
}

func TestReglaDesactivadaNoProduceAvisos(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	feed := &fakeFeed{thefts: []appnotify.Fact{{ID: 1, At: now, Reference: "T-1", StayID: 1}}}
	svc := appnotify.New(appnotify.Deps{
		Rules: fakeRules{rules: []dnotify.Rule{rule("FUGA", false, 0)}},
		Feed:  feed, Clock: &fixedClock{now: now},
	})

	got, err := svc.Pending(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("regla desactivada produjo %d avisos", len(got))
	}
	if feed.calls != 0 {
		t.Fatalf("sin reglas activas no debe consultarse el feed: %d llamadas", feed.calls)
	}
}

func TestAvisosPorEventoYSeveridad(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	entry := now.Add(-20 * time.Hour)

	feed := &fakeFeed{
		expired:   []appnotify.StayFact{{ID: 1, Ticket: "T-1", Plate: "AAA111", EntryAt: entry, CoverageUntil: now.Add(-time.Hour)}},
		prolonged: []appnotify.StayFact{{ID: 2, Ticket: "T-2", EntryAt: entry}},
		outHours:  []appnotify.Fact{{ID: 3, StayID: 3, At: now.Add(-2 * time.Hour), Reference: "T-3"}},
		thefts:    []appnotify.Fact{{ID: 4, StayID: 4, At: now.Add(-30 * time.Minute), Reference: "T-4"}},
		blacklist: []appnotify.Fact{{ID: 5, StayID: 5, At: now.Add(-3 * time.Hour), Reference: "T-5 · BBB222", Detail: "Deuda"}},
	}
	svc := appnotify.New(appnotify.Deps{
		Rules: fakeRules{rules: []dnotify.Rule{
			rule("PERIODO_VENCIDO", true, 0),
			rule("PERMANENCIA_PROLONGADA", true, 720),
			rule("FUERA_HORARIO", true, 0),
			rule("FUGA", true, 0),
			rule("LISTA_NEGRA", true, 0),
		}},
		Feed: feed, Clock: &fixedClock{now: now},
	})

	got, err := svc.Pending(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 {
		t.Fatalf("avisos = %d, se esperaban 5", len(got))
	}
	if got[0].Code != "FUGA" || got[0].Severity != appnotify.SeverityCritical {
		t.Fatalf("la fuga debe ir primero y ser crítica: %+v", got[0])
	}
	if feed.prolongedMin != 720 {
		t.Fatalf("umbral enviado al feed = %d, se esperaba 720", feed.prolongedMin)
	}
	for _, a := range got {
		if a.Key == "" || a.Reference == "" {
			t.Fatalf("aviso incompleto: %+v", a)
		}
	}
}

// La clave debe ser estable aunque avance el reloj: si cambiara, un aviso
// descartado reaparecería en el siguiente sondeo.
func TestClaveEstableEntreSondeos(t *testing.T) {
	ctx := context.Background()
	clock := &fixedClock{now: time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)}
	feed := &fakeFeed{prolonged: []appnotify.StayFact{{ID: 7, Ticket: "T-7", EntryAt: clock.now.Add(-30 * time.Hour)}}}
	svc := appnotify.New(appnotify.Deps{
		Rules: fakeRules{rules: []dnotify.Rule{rule("PERMANENCIA_PROLONGADA", true, 720)}},
		Feed:  feed, Clock: clock,
	})

	first, err := svc.Pending(ctx)
	if err != nil || len(first) != 1 {
		t.Fatalf("primer sondeo: %v (%d avisos)", err, len(first))
	}
	clock.Advance(5 * time.Minute)
	second, err := svc.Pending(ctx)
	if err != nil || len(second) != 1 {
		t.Fatalf("segundo sondeo: %v", err)
	}
	if first[0].Key != second[0].Key {
		t.Fatalf("la clave cambió: %q → %q", first[0].Key, second[0].Key)
	}
	if first[0].Message == second[0].Message {
		t.Fatal("el mensaje sí debe reflejar la permanencia actualizada")
	}
}

func TestUmbralPorDefectoCuandoEsCero(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	feed := &fakeFeed{}
	svc := appnotify.New(appnotify.Deps{
		Rules: fakeRules{rules: []dnotify.Rule{rule("PERMANENCIA_PROLONGADA", true, 0)}},
		Feed:  feed, Clock: &fixedClock{now: now},
	})
	if _, err := svc.Pending(ctx); err != nil {
		t.Fatal(err)
	}
	if feed.prolongedMin != 720 {
		t.Fatalf("umbral = %d, se esperaba el valor por defecto 720", feed.prolongedMin)
	}
}

func TestRespaldo(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)

	cases := []struct {
		name    string
		backup  fakeBackup
		wantKey string
	}{
		{"sin respaldo", fakeBackup{}, "RESPALDO_FALLIDO:ausente"},
		{"antiguo", fakeBackup{path: "a.db", at: now.Add(-48 * time.Hour)}, "RESPALDO_FALLIDO:antiguo"},
		{"corrupto", fakeBackup{path: "b.db", at: now, err: errors.New("integridad")}, "RESPALDO_FALLIDO:corrupto:b.db"},
		{"sano", fakeBackup{path: "c.db", at: now.Add(-time.Hour)}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := appnotify.New(appnotify.Deps{
				Rules:  fakeRules{rules: []dnotify.Rule{rule("RESPALDO_FALLIDO", true, 0)}},
				Feed:   &fakeFeed{},
				Backup: c.backup,
				Clock:  &fixedClock{now: now},
			})
			got, err := svc.Pending(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if c.wantKey == "" {
				if len(got) != 0 {
					t.Fatalf("respaldo sano no debe avisar: %+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Key != c.wantKey {
				t.Fatalf("clave = %+v, se esperaba %q", got, c.wantKey)
			}
			if got[0].Severity != appnotify.SeverityCritical {
				t.Fatal("un fallo de respaldo debe ser crítico")
			}
		})
	}
}
