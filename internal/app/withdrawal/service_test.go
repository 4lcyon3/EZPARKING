package withdrawal_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	appwithdrawal "github.com/4lcyon3/ezparking/internal/app/withdrawal"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time          { return c.now }
func (c *testClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func setup(t *testing.T, start time.Time) (*appwithdrawal.Service, *ingress.Service, *sql.DB, *testClock) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "withdrawal.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}

	clock := &testClock{now: start}
	stays := sqlite.NewStayRepo(db)
	audit := sqlite.NewAuditWriter(db)
	tx := sqlite.NewTxManager(db)
	inst := sqlite.NewInstallationRepo(db)

	w := appwithdrawal.New(appwithdrawal.Deps{
		Stays: stays, Withdrawals: sqlite.NewWithdrawalRepo(db),
		Installation: inst, Audit: audit, Tx: tx, Clock: clock,
	})
	in := ingress.New(ingress.Deps{
		Stays: stays, Types: sqlite.NewVehicleTypeRepo(db), Tariffs: sqlite.NewTariffRepo(db),
		Installation: inst, Audit: audit, Tx: tx, Clock: clock,
	})
	return w, in, db, clock
}

func enter(t *testing.T, in *ingress.Service, ctx context.Context, plate string) *stay.Stay {
	t.Helper()
	st, err := in.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: plate, SchemeID: 1, Operator: "op1",
	})
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestRetiroPorFuga(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, db, clock := setup(t, start)

	st := enter(t, in, ctx, "fug-001")
	clock.Advance(2 * time.Hour)

	res, err := svc.Register(ctx, appwithdrawal.RegisterInput{
		StayID: st.ID, Reason: "FUGA", Description: "El conductor se fue sin pagar", Operator: "op1",
	})
	if err != nil {
		t.Fatalf("retiro: %v", err)
	}
	if res.EstimatedLossMinor != 1000 {
		t.Fatalf("pérdida estimada = %d, se esperaba 1000 (2 h × 5.00)", res.EstimatedLossMinor)
	}

	g, err := sqlite.NewStayRepo(db).GetByID(ctx, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if g.Occupancy != stay.OccupancyOut || g.Incident != stay.IncidentTheft {
		t.Fatalf("estado tras la fuga: %s / %s", g.Occupancy, g.Incident)
	}
	if g.Financial != stay.FinancialPending {
		t.Fatal("una fuga no debe marcar el registro como pagado")
	}

	// Una fuga NUNCA genera ingreso económico.
	var neto int64
	if err := db.QueryRow("SELECT COALESCE(SUM(monto),0) FROM v_movimientos").Scan(&neto); err != nil {
		t.Fatal(err)
	}
	if neto != 0 {
		t.Fatalf("la fuga generó un movimiento de %d céntimos", neto)
	}
	var cobros int
	if err := db.QueryRow("SELECT COUNT(*) FROM payments").Scan(&cobros); err != nil {
		t.Fatal(err)
	}
	if cobros != 0 {
		t.Fatalf("la fuga registró %d cobros", cobros)
	}

	// No se puede retirar dos veces.
	if _, err := svc.Register(ctx, appwithdrawal.RegisterInput{
		StayID: st.ID, Reason: "FUGA", Operator: "op1",
	}); !errors.Is(err, domain.ErrStayNotInside) {
		t.Fatalf("segundo retiro: error = %v", err)
	}
}

func TestRevertirRetiro(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, db, clock := setup(t, start)

	st := enter(t, in, ctx, "rev-001")
	clock.Advance(time.Hour)
	if _, err := svc.Register(ctx, appwithdrawal.RegisterInput{
		StayID: st.ID, Reason: "FUGA", Operator: "op1",
	}); err != nil {
		t.Fatal(err)
	}

	if err := svc.Revert(ctx, st.ID, "   ", "op1"); !errors.Is(err, domain.ErrWithdrawalReasonRequired) {
		t.Fatalf("reversión sin motivo: error = %v", err)
	}
	if err := svc.Revert(ctx, st.ID, "Registro equivocado", "admin"); err != nil {
		t.Fatalf("reversión: %v", err)
	}

	g, _ := sqlite.NewStayRepo(db).GetByID(ctx, st.ID)
	if g.Occupancy != stay.OccupancyInside || g.Incident != stay.IncidentNone || g.ExitAt != nil {
		t.Fatalf("la reversión no reabrió el registro: %+v", g)
	}

	// El historial se conserva: el retiro original sigue almacenado, revertido.
	var total, revertidos int
	if err := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(revertido),0) FROM withdrawals").
		Scan(&total, &revertidos); err != nil {
		t.Fatal(err)
	}
	if total != 1 || revertidos != 1 {
		t.Fatalf("retiros=%d revertidos=%d: el historial no se conservó", total, revertidos)
	}

	// Tras revertir se puede volver a retirar el mismo vehículo.
	clock.Advance(time.Hour)
	if _, err := svc.Register(ctx, appwithdrawal.RegisterInput{
		StayID: st.ID, Reason: "AUTORIZADO", Description: "Autorizó el administrador", Operator: "op1",
	}); err != nil {
		t.Fatalf("segundo retiro tras revertir: %v", err)
	}
	if err := svc.Revert(ctx, st.ID, "Otra corrección", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Revert(ctx, st.ID, "Ya no hay retiro", "admin"); !errors.Is(err, domain.ErrWithdrawalNotFound) {
		t.Fatalf("revertir sin retiro activo: error = %v", err)
	}
}

func TestRetirosInvalidos(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, _, clock := setup(t, start)
	st := enter(t, in, ctx, "inv-001")
	clock.Advance(time.Hour)

	if _, err := svc.Register(ctx, appwithdrawal.RegisterInput{StayID: st.ID, Reason: ""}); !errors.Is(err, domain.ErrWithdrawalReasonRequired) {
		t.Fatalf("sin motivo: error = %v", err)
	}
	if _, err := svc.Register(ctx, appwithdrawal.RegisterInput{StayID: st.ID, Reason: "INVENTADO"}); !errors.Is(err, domain.ErrWithdrawalReasonRequired) {
		t.Fatalf("motivo desconocido: error = %v", err)
	}
	if _, err := svc.Register(ctx, appwithdrawal.RegisterInput{StayID: st.ID, Reason: "OTRO"}); !errors.Is(err, domain.ErrWithdrawalReasonRequired) {
		t.Fatalf("'OTRO' sin descripción: error = %v", err)
	}
}

func TestPeriodoVencidoSeDerivaAlListar(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 19, 45, 0, 0, time.UTC)
	_, in, db, clock := setup(t, start)

	// Tarifa nocturna con bloque hasta las 08:00 del día siguiente.
	if _, err := db.ExecContext(ctx, `
		INSERT INTO tariff_schemes(id,nombre_libre,vehicle_type_id,unidad_contratacion,permite_cantidad,activo,creado_utc)
			VALUES(10,'Nocturna',1,'NOCHE',0,1,'2026-11-30T00:00:00Z');
		INSERT INTO tariff_scheme_versions(id,scheme_id,version,publicado_utc) VALUES(10,10,1,'2026-11-30T00:00:00Z');
		INSERT INTO tariff_tiers(version_id,orden,kind,limite_modo,limite_hora_local,precio_minor)
			VALUES(10,1,'BLOQUE','HORA_FIJA','08:00',1000);
		INSERT INTO tariff_tiers(version_id,orden,kind,unidad_minutos,precio_minor,politica_fraccion)
			VALUES(10,2,'RECURRENTE',60,300,'INICIADA_COMPLETA');`); err != nil {
		t.Fatal(err)
	}

	if _, err := in.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "noc-001", SchemeID: 10,
	}); err != nil {
		t.Fatal(err)
	}

	page, err := in.List(ctx, stay.Filter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Items[0].Incident != stay.IncidentNone {
		t.Fatal("dentro de la cobertura no debe haber incidencia")
	}

	clock.Advance(13 * time.Hour) // pasa de las 08:00 del día siguiente
	page, err = in.List(ctx, stay.Filter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Items[0].Incident != stay.IncidentPeriodExpired {
		t.Fatalf("incidencia = %s, se esperaba PERIODO_VENCIDO", page.Items[0].Incident)
	}

	// Es derivada: la base no se modificó.
	var persisted string
	if err := db.QueryRow("SELECT incidencia FROM stays WHERE placa_norm='NOC001'").Scan(&persisted); err != nil {
		t.Fatal(err)
	}
	if persisted != "NINGUNA" {
		t.Fatalf("la incidencia temporal no debe persistirse, quedó %s", persisted)
	}
}
