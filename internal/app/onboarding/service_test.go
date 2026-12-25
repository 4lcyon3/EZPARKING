package onboarding_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	apponboarding "github.com/4lcyon3/ezparking/internal/app/onboarding"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func setup(t *testing.T) (*apponboarding.Service, *sql.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "onboarding.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	svc := apponboarding.New(apponboarding.Deps{
		Installation: sqlite.NewInstallationRepo(db),
		Onboarding:   sqlite.NewOnboardingRepo(db),
		Clock:        fixedClock{now: time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)},
	})
	return svc, db
}

// El catálogo del Seed no es actividad: una instalación recién creada debe ver
// el asistente aunque ya tenga tipos, tarifas, métodos y perfil.
func TestInstalacionNuevaRequiereAsistente(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)

	st, err := svc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Required || st.Done {
		t.Fatalf("instalación nueva: %+v", st)
	}
	if st.HasActivity {
		t.Fatal("el catálogo sembrado no cuenta como actividad")
	}
	if st.Currency != "USD" || st.Timezone != "UTC" {
		t.Fatalf("perfil provisional inesperado: %+v", st)
	}
}

// La protección decisiva: un negocio que ya opera no ve el asistente, y el
// marcador queda reconciliado en la base para no volver a evaluarlo.
func TestInstalacionConOperacionNuncaVeElAsistente(t *testing.T) {
	ctx := context.Background()
	svc, db := setup(t)

	if _, err := db.ExecContext(ctx, `
		INSERT INTO stays(ticket_code,vehicle_type_id,entrada_utc,tariff_version_id,
			cobertura_hasta_utc,tariff_snapshot_json,ocupacion,financiero)
		VALUES('T-000001',1,'2026-12-26T08:00:00Z',1,'2026-12-26T09:00:00Z','{}','DENTRO','PENDIENTE')`); err != nil {
		t.Fatal(err)
	}

	st, err := svc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Required || !st.Done || !st.HasActivity {
		t.Fatalf("instalación con operación: %+v", st)
	}

	prof, err := sqlite.NewInstallationRepo(db).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !prof.OnboardingDone {
		t.Fatal("el marcador debe quedar persistido, no solo devuelto")
	}

	again, err := svc.Status(ctx)
	if err != nil || again.Required {
		t.Fatalf("segunda consulta: %+v (%v)", again, err)
	}
}

func TestMarcarCompletadoEsIdempotente(t *testing.T) {
	ctx := context.Background()
	svc, db := setup(t)
	repo := sqlite.NewOnboardingRepo(db)
	at := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)

	for i := 0; i < 3; i++ {
		if err := repo.MarkDone(ctx, at); err != nil {
			t.Fatal(err)
		}
	}
	st, err := svc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Required || !st.Done {
		t.Fatalf("tras marcar completado: %+v", st)
	}
	if st.HasActivity {
		t.Fatal("marcar completado no inventa actividad")
	}
}

// Los egresos también son operación: un negocio que solo registró gastos ya
// está usando la aplicación.
func TestEgresosCuentanComoActividad(t *testing.T) {
	ctx := context.Background()
	svc, db := setup(t)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO expenses(concepto,category_id,monto_minor,currency_code,hora_utc)
		VALUES('Recibo de luz',1,15000,'PEN','2026-12-26T08:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	st, err := svc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Required || !st.HasActivity {
		t.Fatalf("con egresos: %+v", st)
	}
}
