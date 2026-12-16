package ingress_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

// Este es un test de INTEGRACIÓN: cablea repositorios reales sobre SQLite en
// un archivo temporal. El código de producción del paquete ingress sigue sin
// importar infraestructura; solo el test hace el cableado.

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

type fakeBlacklist struct{ reason string }

func (f fakeBlacklist) Lookup(_ context.Context, _ vehicle.Plate) (string, bool, error) {
	return f.reason, true, nil
}

func setup(t *testing.T, now time.Time) (*ingress.Service, *sql.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "ingress.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	svc := ingress.New(ingress.Deps{
		Stays:        sqlite.NewStayRepo(db),
		Types:        sqlite.NewVehicleTypeRepo(db),
		Tariffs:      sqlite.NewTariffRepo(db),
		Installation: sqlite.NewInstallationRepo(db),
		Audit:        sqlite.NewAuditWriter(db),
		Tx:           sqlite.NewTxManager(db),
		Clock:        fixedClock{t: now},
	})
	return svc, db
}

func TestIngreso(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, db := setup(t, now)

	st, err := svc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "abc-123", SchemeID: 1, Operator: "operador1",
	})
	if err != nil {
		t.Fatalf("ingreso: %v", err)
	}
	if st.Plate != "ABC123" || st.TicketCode != "T-000001" {
		t.Fatalf("placa=%q ticket=%q", st.Plate, st.TicketCode)
	}
	if st.Occupancy != stay.OccupancyInside || st.Financial != stay.FinancialPending {
		t.Fatal("estados iniciales incorrectos")
	}
	if !st.EntryAt.Equal(now) {
		t.Fatal("la hora de ingreso debe ser la del reloj inyectado")
	}
	snap, err := tariff.ParseSnapshot(st.TariffSnapshotJSON)
	if err != nil || len(snap.Tiers) != 1 || snap.SchemeName == "" {
		t.Fatalf("snapshot inválido: %+v (%v)", snap, err)
	}

	t.Run("placa_duplicada", func(t *testing.T) {
		_, err := svc.Register(ctx, ingress.RegisterInput{VehicleTypeID: 1, Plate: "ABC 123", SchemeID: 1})
		if !errors.Is(err, domain.ErrPlateDuplicate) {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("bicicletas_sin_placa", func(t *testing.T) {
		for i := 0; i < 2; i++ {
			b, err := svc.Register(ctx, ingress.RegisterInput{VehicleTypeID: 4, SchemeID: 4})
			if err != nil {
				t.Fatalf("bicicleta %d: %v", i, err)
			}
			if b.Plate != "" || b.TicketCode == "" {
				t.Fatal("la bicicleta debe quedar sin placa y con ticket")
			}
		}
	})

	t.Run("placa_obligatoria", func(t *testing.T) {
		_, err := svc.Register(ctx, ingress.RegisterInput{VehicleTypeID: 1, SchemeID: 1})
		if !errors.Is(err, domain.ErrPlateRequired) {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("tarifa_de_otro_tipo", func(t *testing.T) {
		_, err := svc.Register(ctx, ingress.RegisterInput{VehicleTypeID: 1, Plate: "ZZZ999", SchemeID: 2})
		if !errors.Is(err, domain.ErrTariffTypeMismatch) {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("tipo_deshabilitado", func(t *testing.T) {
		if _, err := db.ExecContext(ctx, "UPDATE vehicle_types SET activo=0 WHERE id=5"); err != nil {
			t.Fatal(err)
		}
		_, err := svc.Register(ctx, ingress.RegisterInput{VehicleTypeID: 5, Plate: "CAM001", SchemeID: 5})
		if !errors.Is(err, domain.ErrVehicleTypeInactive) {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("auditoria_registrada", func(t *testing.T) {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM audit_log WHERE tipo_op='INGRESO'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 3 {
			t.Fatalf("ingresos auditados = %d, se esperaban 3", n)
		}
	})
}

func TestEdicion(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, db := setup(t, now)

	st, err := svc.Register(ctx, ingress.RegisterInput{VehicleTypeID: 1, Plate: "AAA111", SchemeID: 1})
	if err != nil {
		t.Fatal(err)
	}

	edited, err := svc.Edit(ctx, ingress.EditInput{
		StayID: st.ID, VehicleTypeID: 2, Plate: "bbb-222", SchemeID: 2, Operator: "admin",
	})
	if err != nil {
		t.Fatalf("edición: %v", err)
	}
	if edited.Plate != "BBB222" || edited.VehicleTypeID != 2 {
		t.Fatal("la edición no aplicó los cambios")
	}
	if !edited.EntryAt.Equal(now) {
		t.Fatal("la hora de ingreso NUNCA debe cambiar")
	}

	var before, after int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM audit_log WHERE tipo_op='EDICION_VEHICULO' AND antes_json IS NOT NULL AND despues_json IS NOT NULL`).
		Scan(&before); err != nil {
		t.Fatal(err)
	}
	if before != 1 {
		t.Fatalf("auditoría con antes/después = %d", before)
	}

	// Tras el cobro, editar queda bloqueado.
	if err := sqlite.NewStayRepo(db).MarkPaid(ctx, st.ID, "MANUAL", now); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Edit(ctx, ingress.EditInput{StayID: st.ID, VehicleTypeID: 1, Plate: "CCC333", SchemeID: 1})
	if !errors.Is(err, domain.ErrStayAlreadyPaid) {
		t.Fatalf("error = %v, se esperaba ErrStayAlreadyPaid", err)
	}
	_ = after
}

func TestPreviewYListaNegra(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 30, 19, 45, 0, 0, time.UTC)
	svc, db := setup(t, now)

	// Tarifa nocturna con bloque hasta las 08:00 y exceso por hora.
	if _, err := db.ExecContext(ctx, `
		INSERT INTO tariff_schemes(id,nombre_libre,vehicle_type_id,unidad_contratacion,permite_cantidad,activo,creado_utc)
			VALUES(10,'Nocturna',1,'NOCHE',1,1,'2026-11-30T00:00:00Z');
		INSERT INTO tariff_scheme_versions(id,scheme_id,version,publicado_utc) VALUES(10,10,1,'2026-11-30T00:00:00Z');
		INSERT INTO tariff_tiers(version_id,orden,kind,limite_modo,limite_hora_local,precio_minor)
			VALUES(10,1,'BLOQUE','HORA_FIJA','08:00',1000);
		INSERT INTO tariff_tiers(version_id,orden,kind,unidad_minutos,precio_minor,politica_fraccion)
			VALUES(10,2,'RECURRENTE',60,300,'INICIADA_COMPLETA');`); err != nil {
		t.Fatal(err)
	}

	pv, err := svc.Preview(ctx, ingress.RegisterInput{VehicleTypeID: 1, Plate: "NOC001", SchemeID: 10, Quantity: 2})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !pv.HasCoverage || !pv.CoverageUntil.Equal(time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("cobertura = %v, se esperaba 02/12 08:00", pv.CoverageUntil)
	}
	if pv.ContractedMinor != 2000 {
		t.Fatalf("contratado = %d, se esperaba 2000 (2 noches)", pv.ContractedMinor)
	}

	// Puerto de lista negra conectado: advierte, y permite confirmar.
	warnSvc := ingress.New(ingress.Deps{
		Stays: sqlite.NewStayRepo(db), Types: sqlite.NewVehicleTypeRepo(db),
		Tariffs: sqlite.NewTariffRepo(db), Installation: sqlite.NewInstallationRepo(db),
		Audit: sqlite.NewAuditWriter(db), Tx: sqlite.NewTxManager(db),
		Clock: fixedClock{t: now}, Blacklist: fakeBlacklist{reason: "Robo reportado"},
	})
	_, err = warnSvc.Register(ctx, ingress.RegisterInput{VehicleTypeID: 1, Plate: "ROB001", SchemeID: 1})
	var w *ingress.BlacklistWarning
	if !errors.As(err, &w) || w.Reason != "Robo reportado" {
		t.Fatalf("se esperaba advertencia de lista negra, llegó %v", err)
	}
	if _, err := warnSvc.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "ROB001", SchemeID: 1, AllowBlacklisted: true,
	}); err != nil {
		t.Fatalf("con confirmación explícita debería registrarse: %v", err)
	}
}
