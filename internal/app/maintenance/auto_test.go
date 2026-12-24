package maintenance_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	appmaintenance "github.com/4lcyon3/ezparking/internal/app/maintenance"
	"github.com/4lcyon3/ezparking/internal/infra/backup"
	"github.com/4lcyon3/ezparking/internal/infra/security"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type movableClock struct{ now time.Time }

func (c *movableClock) Now() time.Time          { return c.now }
func (c *movableClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func setupAuto(t *testing.T) (*appmaintenance.Service, *appmaintenance.Auto, *movableClock, *harness) {
	t.Helper()
	//ctx := context.Background()
	h := setup(t)
	clock := &movableClock{now: time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)}
	repo := sqlite.NewMaintenanceRepo(h.db)
	svc := appmaintenance.New(appmaintenance.Deps{
		Backups: h.mgr, Repo: repo, Settings: sqlite.NewSettingsRepo(h.db),
		Hasher: security.PINHasher{}, Audit: sqlite.NewAuditWriter(h.db), Clock: clock,
	})
	return svc, appmaintenance.NewAuto(svc, repo), clock, h
}

func TestPeriodoOmiteSinActividad(t *testing.T) {
	ctx := context.Background()
	svc, auto, clock, h := setupAuto(t)

	// Actividad real: el ingreso audita, así que el conteo sube.
	insertStay(t, h.db, "T-UNO")
	first := auto.RunOnce(ctx, "intervalo", false)
	if !first.Created || first.Name == "" {
		t.Fatalf("primera copia: %+v", first)
	}

	// Sin nada nuevo, el tick siguiente no debe crear otro archivo.
	clock.Advance(time.Hour)
	second := auto.RunOnce(ctx, "intervalo", false)
	if !second.Skipped || second.Created {
		t.Fatalf("sin actividad debía omitirse: %+v", second)
	}
	list, _ := svc.List(ctx)
	if len(list) != 1 {
		t.Fatalf("se crearon %d copias, se esperaba 1", len(list))
	}

	// Nueva actividad: vuelve a respaldar.
	insertStay(t, h.db, "T-DOS")
	third := auto.RunOnce(ctx, "intervalo", false)
	if !third.Created {
		t.Fatalf("con actividad debía respaldar: %+v", third)
	}
	st, err := svc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Auto.SkippedCount != 1 {
		t.Fatalf("omisiones registradas = %d, se esperaba 1", st.Auto.SkippedCount)
	}
	if st.Auto.LastName != third.Name || st.Auto.LastError != "" {
		t.Fatalf("estado del último intento: %+v", st.Auto)
	}
}

func TestCierreRespaldaYPoliticaSeRespeta(t *testing.T) {
	ctx := context.Background()
	svc, auto, _, h := setupAuto(t)

	insertStay(t, h.db, "T-CIERRE")
	auto.Start()
	res := auto.Stop()
	if !res.Created {
		t.Fatalf("el cierre debía crear copia: %+v", res)
	}
	list, _ := svc.List(ctx)
	if len(list) != 1 {
		t.Fatalf("copias tras el cierre = %d, se esperaba 1", len(list))
	}

	// Desactivar el respaldo de cierre se respeta.
	if err := svc.SaveAutoSettings(ctx, appmaintenance.AutoInput{
		AutoEnabled: true, IntervalMinutes: 60, KeepCopies: 14, BackupOnExit: false, Operator: "admin",
	}); err != nil {
		t.Fatal(err)
	}
	insertStay(t, h.db, "T-SIN-CIERRE")
	auto.Start()
	res2 := auto.Stop()
	if !res2.Skipped || res2.Created {
		t.Fatalf("con la política desactivada no debía respaldar: %+v", res2)
	}
}

func TestRetencionAplicaLaPolitica(t *testing.T) {
	ctx := context.Background()
	svc, auto, clock, h := setupAuto(t)

	if err := svc.SaveAutoSettings(ctx, appmaintenance.AutoInput{
		AutoEnabled: true, IntervalMinutes: 5, KeepCopies: 2, BackupOnExit: true, Operator: "admin",
	}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		insertStay(t, h.db, "T-RET-"+string(rune('A'+i)))
		clock.Advance(10 * time.Minute)
		if r := auto.RunOnce(ctx, "intervalo", false); !r.Created {
			t.Fatalf("copia %d no creada: %+v", i, r)
		}
		time.Sleep(1100 * time.Millisecond) // el nombre lleva marca de segundos
	}
	list, err := svc.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("tras la retención quedan %d copias, se esperaban 2", len(list))
	}
}

func TestPoliticaInvalidaSeRechaza(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := setupAuto(t)

	cases := []appmaintenance.AutoInput{
		{AutoEnabled: true, IntervalMinutes: 1, KeepCopies: 14, BackupOnExit: true},
		{AutoEnabled: true, IntervalMinutes: 5000, KeepCopies: 14, BackupOnExit: true},
		{AutoEnabled: true, IntervalMinutes: 60, KeepCopies: 0, BackupOnExit: true},
		{AutoEnabled: true, IntervalMinutes: 60, KeepCopies: 900, BackupOnExit: true},
	}
	for i, in := range cases {
		if err := svc.SaveAutoSettings(ctx, in); !errors.Is(err, appmaintenance.ErrAutoInvalid) {
			t.Fatalf("caso %d: error = %v", i, err)
		}
	}
}

func TestProximaEjecucionSeInforma(t *testing.T) {
	ctx := context.Background()
	svc, auto, _, h := setupAuto(t)
	insertStay(t, h.db, "T-NEXT")
	if r := auto.RunOnce(ctx, "intervalo", false); !r.Created {
		t.Fatal(r)
	}
	st, err := svc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Auto.NextRun.IsZero() || !st.Auto.NextRun.After(st.Auto.LastSuccess) {
		t.Fatalf("próxima ejecución mal calculada: %+v", st.Auto)
	}
	if filepath.Base(st.DBPath) != "ezparking.db" {
		t.Fatalf("ruta de base inesperada: %s", st.DBPath)
	}
	_ = backup.DefaultKeep
}
