package notify_test

import (
	"context"
	"testing"
	"time"

	appnotify "github.com/4lcyon3/ezparking/internal/app/notify"
	dnotify "github.com/4lcyon3/ezparking/internal/domain/notify"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

type restoreClock struct{ now time.Time }

func (c restoreClock) Now() time.Time { return c.now }

type restoreRules struct{ active bool }

func (r restoreRules) List(context.Context) ([]dnotify.Rule, error) {
	ev, _ := dnotify.EventByCode("RESTAURACION")
	return []dnotify.Rule{{Event: ev, Active: r.active}}, nil
}

type restoreFeed struct{ calls int }

func (f *restoreFeed) ExpiredCoverage(context.Context, time.Time) ([]appnotify.StayFact, error) {
	f.calls++
	return nil, nil
}
func (f *restoreFeed) Prolonged(context.Context, time.Time, int) ([]appnotify.StayFact, error) {
	f.calls++
	return nil, nil
}
func (f *restoreFeed) OutOfHours(context.Context, time.Time) ([]appnotify.Fact, error) {
	f.calls++
	return nil, nil
}
func (f *restoreFeed) Thefts(context.Context, time.Time) ([]appnotify.Fact, error) {
	f.calls++
	return nil, nil
}
func (f *restoreFeed) BlacklistHits(context.Context, time.Time) ([]appnotify.Fact, error) {
	f.calls++
	return nil, nil
}

type restoreSource struct{ res ports.RestoreOutcome }

func (s restoreSource) Outcome() (ports.RestoreOutcome, error) { return s.res, nil }

func TestAvisoDeRestauracion(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 24, 8, 30, 0, 0, time.UTC)

	cases := []struct {
		name     string
		active   bool
		res      ports.RestoreOutcome
		want     int
		severity appnotify.Severity
	}{
		{
			name:   "aplicada es aviso",
			active: true,
			res:    ports.RestoreOutcome{Applied: true, Source: "copia.db", SafetyCopy: "previo.db", At: at},
			want:   1, severity: appnotify.SeverityWarning,
		},
		{
			name:   "fallida es critica",
			active: true,
			res:    ports.RestoreOutcome{Source: "copia.db", Error: "integridad", At: at},
			want:   1, severity: appnotify.SeverityCritical,
		},
		{
			name:   "regla desactivada no avisa",
			active: false,
			res:    ports.RestoreOutcome{Source: "copia.db", Error: "integridad", At: at},
			want:   0,
		},
		{
			name:   "sin resultado no avisa",
			active: true,
			res:    ports.RestoreOutcome{},
			want:   0,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := appnotify.New(appnotify.Deps{
				Rules:   restoreRules{active: c.active},
				Feed:    &restoreFeed{},
				Restore: restoreSource{res: c.res},
				Clock:   restoreClock{now: at.Add(time.Hour)},
			})
			got, err := svc.Pending(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != c.want {
				t.Fatalf("avisos = %d, se esperaban %d (%+v)", len(got), c.want, got)
			}
			if c.want == 0 {
				return
			}
			if got[0].Severity != c.severity {
				t.Fatalf("severidad = %s, se esperaba %s", got[0].Severity, c.severity)
			}
			if got[0].Reference != "copia.db" || got[0].Key == "" {
				t.Fatalf("aviso incompleto: %+v", got[0])
			}

			// La clave debe ser estable entre sondeos para que verlo o
			// descartarlo no lo haga reaparecer.
			again, err := svc.Pending(ctx)
			if err != nil || len(again) != 1 || again[0].Key != got[0].Key {
				t.Fatalf("clave inestable: %+v (%v)", again, err)
			}
		})
	}
}
