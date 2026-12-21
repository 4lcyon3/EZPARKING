package tariff_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	apptariff "github.com/4lcyon3/ezparking/internal/app/tariff"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/pricing"
	dtariff "github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time { return c.now }

func setup(t *testing.T) (*apptariff.Service, *ingress.Service, *sqlite.TariffRepo, *sql.DB) {
	t.Helper()
	ctx := context.Background()

	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "tariff.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}

	clock := &testClock{now: time.Date(2026, 12, 1, 19, 45, 0, 0, time.UTC)}
	repo := sqlite.NewTariffRepo(db)
	audit := sqlite.NewAuditWriter(db)
	tx := sqlite.NewTxManager(db)
	types := sqlite.NewVehicleTypeRepo(db)
	inst := sqlite.NewInstallationRepo(db)

	svc := apptariff.New(apptariff.Deps{
		Tariffs: repo, Types: types, Installation: inst, Audit: audit, Tx: tx, Clock: clock,
	})
	in := ingress.New(ingress.Deps{
		Stays: sqlite.NewStayRepo(db), Types: types, Tariffs: repo,
		Installation: inst, Audit: audit, Tx: tx, Clock: clock,
	})
	return svc, in, repo, db
}

func hourly(unit int, price int64) dtariff.Tier {
	return dtariff.Tier{
		Kind: dtariff.TierRecurring, UnitMinutes: unit,
		PriceMinor: price, Fraction: dtariff.FractionStarted,
	}
}

func night(clock string, price int64) dtariff.Tier {
	return dtariff.Tier{
		Kind: dtariff.TierBlock, LimitMode: dtariff.LimitClock,
		LimitClockLocal: clock, PriceMinor: price,
	}
}

func TestCrearYVersionar(t *testing.T) {
	ctx := context.Background()
	svc, _, repo, _ := setup(t)

	draft := dtariff.Draft{
		Name: "Nocturna", VehicleTypeID: 1, Unit: dtariff.UnitNight,
		AllowsQuantity: true, Tiers: []dtariff.Tier{night("08:00", 1000), hourly(60, 300)},
	}
	res, err := svc.Save(ctx, draft, "admin")
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	if !res.NewVersion || res.VersionNum != 1 {
		t.Fatalf("primera versión: %+v", res)
	}

	// Guardar sin cambiar tramos no infla el historial.
	draft.SchemeID = res.SchemeID
	draft.Name = "Nocturna (renombrada)"
	res2, err := svc.Save(ctx, draft, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if res2.NewVersion || res2.VersionNum != 1 {
		t.Fatalf("no debía publicar versión nueva: %+v", res2)
	}

	// Cambiar un precio sí publica versión nueva, y la anterior sigue intacta.
	draft.Tiers[1].PriceMinor = 400
	res3, err := svc.Save(ctx, draft, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if !res3.NewVersion || res3.VersionNum != 2 {
		t.Fatalf("segunda versión: %+v", res3)
	}

	old, err := repo.VersionByID(ctx, res.VersionID)
	if err != nil {
		t.Fatal(err)
	}
	if old.Tiers[1].PriceMinor != 300 {
		t.Fatalf("la versión 1 fue alterada: %d", old.Tiers[1].PriceMinor)
	}
	fresh, err := repo.LatestVersion(ctx, res.SchemeID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Tiers[1].PriceMinor != 400 || fresh.Version != 2 {
		t.Fatalf("versión vigente incorrecta: %+v", fresh)
	}
}

func TestValidacionAntesDeGuardar(t *testing.T) {
	ctx := context.Background()
	svc, _, repo, _ := setup(t)

	cases := []struct {
		name  string
		draft dtariff.Draft
	}{
		{"sin_nombre", dtariff.Draft{Tiers: []dtariff.Tier{hourly(60, 500)}}},
		{"sin_tramos", dtariff.Draft{Name: "X"}},
		{"ultimo_bloque_sin_repetir", dtariff.Draft{Name: "X", Tiers: []dtariff.Tier{night("08:00", 1000)}}},
		{"recurrente_no_final", dtariff.Draft{Name: "X", Tiers: []dtariff.Tier{hourly(60, 300), night("08:00", 1000)}}},
		{"hora_invalida", dtariff.Draft{Name: "X", Tiers: []dtariff.Tier{night("8:70", 1000), hourly(60, 300)}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := svc.Save(ctx, c.draft, "admin"); err == nil {
				t.Fatal("se esperaba rechazo antes de escribir")
			}
		})
	}

	all, err := repo.ListAllSchemes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 5 {
		t.Fatalf("esquemas = %d, se esperaban solo los 5 sembrados", len(all))
	}
}

func TestPreviewCoincideConElMotor(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := setup(t)

	tiers := []dtariff.Tier{night("08:00", 1000), hourly(60, 300)}
	// 19:45 → 09:30 del día siguiente = 13 h 45 min.
	res, err := svc.Preview(ctx, apptariff.PreviewInput{Tiers: tiers, StayMinutes: 13*60 + 45, Quantity: 1})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	// Bloque nocturno 1000 + 1 h 30 de exceso → 2 horas iniciadas × 300 = 600.
	if res.TotalMinor != 1600 {
		t.Fatalf("preview = %d, se esperaba 1600", res.TotalMinor)
	}
	if !res.HasCover {
		t.Fatal("una tarifa con bloque debe informar cobertura")
	}

	if _, err := svc.Preview(ctx, apptariff.PreviewInput{
		Tiers: []dtariff.Tier{night("08:00", 1000)}, StayMinutes: 60,
	}); !errors.Is(err, pricing.ErrNotTotal) {
		t.Fatalf("preview con tarifa inválida: error = %v", err)
	}
}

func TestDesactivarTarifa(t *testing.T) {
	ctx := context.Background()
	svc, _, repo, _ := setup(t)

	if err := svc.SetActive(ctx, 1, false, "admin"); err != nil {
		t.Fatal(err)
	}
	active, err := repo.ListSchemes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range active {
		if s.ID == 1 {
			t.Fatal("la tarifa desactivada sigue apareciendo en el catálogo operativo")
		}
	}
	all, _ := repo.ListAllSchemes(ctx)
	if len(all) != 5 {
		t.Fatal("desactivar no debe eliminar el esquema del historial")
	}
	if err := svc.SetActive(ctx, 999, true, "admin"); !errors.Is(err, domain.ErrTariffSchemeNotFound) {
		t.Fatalf("esquema inexistente: error = %v", err)
	}
}

func TestEliminarTarifa(t *testing.T) {
	ctx := context.Background()
	svc, in, repo, db := setup(t)

	// Tarifa nueva y ACTIVA: eliminar exige desactivar primero.
	res, err := svc.Save(ctx, dtariff.Draft{
		Name: "Temporal de prueba", Unit: dtariff.UnitHour, Tiers: []dtariff.Tier{hourly(60, 500)},
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Delete(ctx, res.SchemeID, "admin"); !errors.Is(err, domain.ErrTariffMustBeInactive) {
		t.Fatalf("eliminar activa: error = %v", err)
	}

	// Inactiva y sin historial: borrado físico real.
	if err := svc.SetActive(ctx, res.SchemeID, false, "admin"); err != nil {
		t.Fatal(err)
	}
	info, err := svc.Delete(ctx, res.SchemeID, "admin")
	if err != nil {
		t.Fatalf("eliminar inactiva sin uso: %v", err)
	}
	if !info.WillDelete {
		t.Fatalf("debía borrarse físicamente: %+v", info)
	}
	if _, err := repo.SchemeByID(ctx, res.SchemeID); !errors.Is(err, domain.ErrTariffSchemeNotFound) {
		t.Fatalf("la tarifa sigue existiendo: %v", err)
	}
	if _, err := repo.VersionByID(ctx, res.VersionID); err == nil {
		t.Fatal("la versión de la tarifa eliminada sigue existiendo")
	}

	// Vehículo DENTRO con la tarifa 1: aunque se desactive, archivar está bloqueado.
	if _, err := in.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "TAR001", SchemeID: 1, Operator: "op1",
	}); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetActive(ctx, 1, false, "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Delete(ctx, 1, "admin"); !errors.Is(err, domain.ErrTariffInside) {
		t.Fatalf("archivar con vehículos dentro: error = %v", err)
	}

	// El vehículo sale: ahora se archiva, y el historial queda intacto.
	if err := sqlite.NewStayRepo(db).MarkOut(ctx, 1, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	info, err = svc.Delete(ctx, 1, "admin")
	if err != nil {
		t.Fatalf("archivar sin vehículos dentro: %v", err)
	}
	if !info.WillArchive || info.WillDelete {
		t.Fatalf("debía archivarse, no borrarse: %+v", info)
	}
	sc, err := repo.SchemeByID(ctx, 1)
	if err != nil {
		t.Fatal("la tarifa usada desapareció del historial")
	}
	if !sc.Archived || sc.Active {
		t.Fatalf("estado tras archivar: %+v", sc)
	}
	if _, err := repo.LatestVersion(ctx, 1); err != nil {
		t.Fatal("la versión usada desapareció pese al archivado")
	}

	// Restaurar la devuelve a la lista, inactiva.
	if err := svc.Restore(ctx, 1, "admin"); err != nil {
		t.Fatal(err)
	}
	sc, _ = repo.SchemeByID(ctx, 1)
	if sc.Archived || sc.Active {
		t.Fatalf("tras restaurar debe quedar inactiva y no archivada: %+v", sc)
	}
}
