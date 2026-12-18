package billing_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/billing"
	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/settings"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/infra/security"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

// testClock es un reloj controlado que permite simular el paso del tiempo.
// El dominio nunca lee time.Now(): recibe la hora por el puerto Clock, y por eso
// podemos probar permanencias de horas o días en milisegundos.
type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time          { return c.now }
func (c *testClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func setup(t *testing.T, start time.Time) (*billing.Service, *ingress.Service, *sql.DB, *testClock) {
	t.Helper()
	ctx := context.Background()

	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "billing.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO penalties(id,nombre,descripcion,monto_minor,activo)
		 VALUES(1,'Pérdida de ticket','Sin comprobante',500,1)`); err != nil {
		t.Fatal(err)
	}

	clock := &testClock{now: start}
	stays := sqlite.NewStayRepo(db)
	audit := sqlite.NewAuditWriter(db)
	tx := sqlite.NewTxManager(db)
	inst := sqlite.NewInstallationRepo(db)

	b := billing.New(billing.Deps{
		Stays: stays, Payments: sqlite.NewPaymentRepo(db),
		Penalties: sqlite.NewPenaltyRepo(db), Methods: sqlite.NewPaymentMethodRepo(db),
		Settings: sqlite.NewSettingsRepo(db), Installation: inst,
		Audit: audit, Tx: tx, Clock: clock,
		Hasher: security.PINHasher{},
	})
	in := ingress.New(ingress.Deps{
		Stays: stays, Types: sqlite.NewVehicleTypeRepo(db), Tariffs: sqlite.NewTariffRepo(db),
		Installation: inst, Audit: audit, Tx: tx, Clock: clock,
	})
	return b, in, db, clock
}

// balanceOf lee el neto real de la vista de movimientos (céntimos).
func balanceOf(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var n int64
	if err := db.QueryRow("SELECT COALESCE(SUM(monto),0) FROM v_movimientos").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// chargeOnce registra un automóvil, deja pasar 2 horas y lo cobra con efectivo.
//
// El avance del reloj es imprescindible: con permanencia 0 una tarifa por hora
// cobra 0, y un cobro de importe cero haría que las pruebas de anulación pasasen
// sin verificar nada. La comprobación final impide ese falso positivo.
func chargeOnce(t *testing.T, svc *billing.Service, in *ingress.Service, ctx context.Context, clock *testClock, plate string) *stay.Stay {
	t.Helper()

	st, err := in.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: plate, SchemeID: 1, Operator: "op1",
	})
	if err != nil {
		t.Fatal(err)
	}

	clock.Advance(2 * time.Hour)

	rec, err := svc.Charge(ctx, billing.ChargeInput{
		StayID: st.ID, MethodID: 1, Operator: "op1", IdempotencyKey: "k-" + plate,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.TotalMinor <= 0 {
		t.Fatalf("el cobro de prueba debe tener importe positivo, fue %d", rec.TotalMinor)
	}
	return st
}

func TestCobroCompleto(t *testing.T) {
	ctx := context.Background()
	entry := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, db, clock := setup(t, entry)

	st, err := in.Register(ctx, ingress.RegisterInput{
		VehicleTypeID: 1, Plate: "cob-001", SchemeID: 1, Operator: "op1",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Tarifa sembrada: automóvil 5.00 por hora iniciada.
	// 2 h 03 min → 3 horas iniciadas → 15.00
	clock.Advance(2*time.Hour + 3*time.Minute)

	q, err := svc.Quote(ctx, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if q.TariffMinor != 1500 {
		t.Fatalf("tarifa = %d, se esperaba 1500 (3 horas iniciadas)", q.TariffMinor)
	}
	if len(q.Segments) == 0 {
		t.Fatal("el presupuesto debe traer desglose auditable")
	}

	rec, err := svc.Charge(ctx, billing.ChargeInput{
		StayID: st.ID, PenaltyIDs: []int64{1}, MethodID: 1, Operator: "op1", IdempotencyKey: "k-1",
	})
	if err != nil {
		t.Fatalf("cobro: %v", err)
	}
	if rec.TariffMinor != 1500 || rec.PenaltiesMinor != 500 || rec.TotalMinor != 2000 {
		t.Fatalf("importes incorrectos: %+v", rec)
	}
	if rec.MethodName != "Efectivo" {
		t.Fatalf("método = %q", rec.MethodName)
	}
	if rec.ExitRegistered {
		t.Fatal("con modo MANUAL el cobro no debe cerrar la permanencia")
	}
	if !rec.PaidAt.Equal(clock.Now()) {
		t.Fatal("la hora del cobro debe ser la referencia única del reloj")
	}

	got, err := sqlite.NewStayRepo(db).GetByID(ctx, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Financial != stay.FinancialPaid || got.Occupancy != stay.OccupancyInside {
		t.Fatalf("estados tras cobrar: %s / %s", got.Financial, got.Occupancy)
	}

	t.Run("doble_clic_no_duplica", func(t *testing.T) {
		_, err := svc.Charge(ctx, billing.ChargeInput{StayID: st.ID, MethodID: 1, IdempotencyKey: "k-1"})
		if !errors.Is(err, domain.ErrStayAlreadyPaid) && !errors.Is(err, domain.ErrPaymentIdempotency) {
			t.Fatalf("error = %v", err)
		}
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM payments").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("cobros registrados = %d, se esperaba 1", n)
		}
	})

	t.Run("penalidades_congeladas", func(t *testing.T) {
		if _, err := db.ExecContext(ctx, "UPDATE penalties SET nombre='Otro', monto_minor=9999 WHERE id=1"); err != nil {
			t.Fatal(err)
		}
		var nombre string
		var monto int64
		if err := db.QueryRow(
			"SELECT nombre_snapshot, monto_minor FROM payment_penalties WHERE payment_id=?", rec.PaymentID).
			Scan(&nombre, &monto); err != nil {
			t.Fatal(err)
		}
		if nombre != "Pérdida de ticket" || monto != 500 {
			t.Fatalf("la penalidad no quedó congelada: %s %d", nombre, monto)
		}
	})

	t.Run("salida_fisica_manual", func(t *testing.T) {
		clock.Advance(10 * time.Minute)
		if err := svc.RegisterExit(ctx, st.ID, "op1"); err != nil {
			t.Fatal(err)
		}
		g, _ := sqlite.NewStayRepo(db).GetByID(ctx, st.ID)
		if g.Occupancy != stay.OccupancyOut || g.ExitAt == nil {
			t.Fatal("la salida física no se registró")
		}
		if !g.ExitAt.Equal(clock.Now()) {
			t.Fatal("la hora de salida debe ser distinta de la del cobro")
		}
		if balanceOf(t, db) != 2000 {
			t.Fatalf("la salida alteró el balance: %d", balanceOf(t, db))
		}
		if err := svc.RegisterExit(ctx, st.ID, "op1"); !errors.Is(err, domain.ErrStayNotInside) {
			t.Fatalf("segunda salida: error = %v", err)
		}
	})
}

// TestCobroSinPermanencia documenta la regla: una tarifa por unidad no cobra
// nada en 0 segundos; un bloque contratado sí se cobra completo.
func TestCobroSinPermanencia(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, _, _ := setup(t, now)

	st, err := in.Register(ctx, ingress.RegisterInput{VehicleTypeID: 1, Plate: "zero-01", SchemeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	q, err := svc.Quote(ctx, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if q.TariffMinor != 0 || q.Stay != 0 {
		t.Fatalf("sin permanencia la tarifa por hora debe ser 0: %+v", q)
	}
}

// TestCobroUsaSnapshot verifica §11.3: el cobro se calcula con las condiciones
// congeladas al ingresar, aunque la tarifa del catálogo cambie después.
func TestCobroUsaSnapshot(t *testing.T) {
	ctx := context.Background()
	entry := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, db, clock := setup(t, entry)

	st, err := in.Register(ctx, ingress.RegisterInput{VehicleTypeID: 1, Plate: "snap-01", SchemeID: 1})
	if err != nil {
		t.Fatal(err)
	}

	// Simulamos el peor caso: alguien altera el precio de la tarifa vigente.
	if _, err := db.ExecContext(ctx, "UPDATE tariff_tiers SET precio_minor=9999 WHERE version_id=1"); err != nil {
		t.Fatal(err)
	}
	clock.Advance(2 * time.Hour)

	q, err := svc.Quote(ctx, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if q.TariffMinor != 1000 {
		t.Fatalf("tarifa = %d, se esperaba 1000 del snapshot original (2 h × 5.00)", q.TariffMinor)
	}
}

func TestModoSalidaAutomatica(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, db, clock := setup(t, now)

	if err := svc.SetExitMode(ctx, settings.ExitAutomatic); err != nil {
		t.Fatal(err)
	}
	st, err := in.Register(ctx, ingress.RegisterInput{VehicleTypeID: 1, Plate: "aut-001", SchemeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	clock.Advance(90 * time.Minute)

	rec, err := svc.Charge(ctx, billing.ChargeInput{StayID: st.ID, MethodID: 3, IdempotencyKey: "a-1"})
	if err != nil {
		t.Fatal(err)
	}
	if !rec.ExitRegistered {
		t.Fatal("con modo AUTOMATICA el cobro debe cerrar la permanencia")
	}
	if rec.TotalMinor != 1000 {
		t.Fatalf("total = %d, se esperaba 1000 (2 horas iniciadas)", rec.TotalMinor)
	}
	g, _ := sqlite.NewStayRepo(db).GetByID(ctx, st.ID)
	if g.Occupancy != stay.OccupancyOut || g.ExitAt == nil || g.ExitMode != "AUTOMATICA" {
		t.Fatalf("cierre automático incorrecto: %+v", g)
	}
	if !g.ExitAt.Equal(rec.PaidAt) {
		t.Fatal("en modo automático la salida coincide con la hora de cobro")
	}
}

func TestCobrosInvalidos(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, _, clock := setup(t, now)

	st, err := in.Register(ctx, ingress.RegisterInput{VehicleTypeID: 1, Plate: "inv-001", SchemeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Hour)

	if _, err := svc.Charge(ctx, billing.ChargeInput{StayID: st.ID, MethodID: 99}); !errors.Is(err, domain.ErrPaymentMethodInvalid) {
		t.Fatalf("método inválido: error = %v", err)
	}
	if _, err := svc.Charge(ctx, billing.ChargeInput{StayID: st.ID, MethodID: 1, PenaltyIDs: []int64{42}}); !errors.Is(err, domain.ErrPenaltyInvalid) {
		t.Fatalf("penalidad inválida: error = %v", err)
	}
	if err := svc.RegisterExit(ctx, st.ID, "op"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Charge(ctx, billing.ChargeInput{StayID: st.ID, MethodID: 1}); !errors.Is(err, domain.ErrStayNotChargeable) {
		t.Fatalf("cobro tras salida: error = %v", err)
	}
}
