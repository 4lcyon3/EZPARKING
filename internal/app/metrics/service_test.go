package metrics_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	appmetrics "github.com/4lcyon3/ezparking/internal/app/metrics"
	dmetrics "github.com/4lcyon3/ezparking/internal/domain/metrics"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time          { return c.now }
func (c *testClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func setup(t *testing.T, start time.Time) (*appmetrics.Service, *testClock, func(q string, args ...any) error) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "metrics.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	clock := &testClock{now: start}
	svc := appmetrics.New(appmetrics.Deps{
		Metrics:      sqlite.NewMetricsRepo(db),
		Installation: sqlite.NewInstallationRepo(db),
		Clock:        clock,
	})
	exec := func(q string, args ...any) error {
		_, err := db.ExecContext(ctx, q, args...)
		return err
	}
	return svc, clock, exec
}

func mustExec(t *testing.T, exec func(string, ...any) error, q string, args ...any) {
	t.Helper()
	if err := exec(q, args...); err != nil {
		t.Fatalf("seed: %v", err)
	}
}

func TestOverviewHoy(t *testing.T) {
	ctx := context.Background()
	// El perfil sembrado usa zona UTC, así las horas locales coinciden con UTC.
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	svc, clock, exec := setup(t, base)

	f := func(h int) string { return base.Add(time.Duration(h) * time.Hour).Format(time.RFC3339) }

	// El seed NO crea penalidades: hay que sembrarla antes de referenciarla,
	// porque payment_penalties.penalty_id tiene clave foránea a penalties(id).
	mustExec(t, exec, `INSERT INTO penalties(id,nombre,descripcion,monto_minor,activo)
		VALUES(1,'Pérdida de ticket','Sin comprobante',200,1)`)

	// Estancia 1: dentro, pendiente.
	mustExec(t, exec, `INSERT INTO stays(id,ticket_code,vehicle_type_id,placa_norm,entrada_utc,
		tariff_version_id,cobertura_hasta_utc,tariff_snapshot_json,ocupacion,financiero)
		VALUES(1,'T-1',1,'A1',?,1,?,'{}','DENTRO','PENDIENTE')`, f(0), f(2))

	// Estancia 2: salió habiendo pagado.
	mustExec(t, exec, `INSERT INTO stays(id,ticket_code,vehicle_type_id,placa_norm,entrada_utc,
		tariff_version_id,cobertura_hasta_utc,tariff_snapshot_json,ocupacion,financiero,salida_fisica_utc)
		VALUES(2,'T-2',1,'A2',?,1,?,'{}','SALIDO','PAGADO',?)`, f(-1), f(1), f(3))

	// Estancia 3: fuga. También registra salida física, pero SIN pago:
	// cuenta en Fugas y no en Salidos, para que los indicadores no se solapen.
	mustExec(t, exec, `INSERT INTO stays(id,ticket_code,vehicle_type_id,entrada_utc,
		tariff_version_id,cobertura_hasta_utc,tariff_snapshot_json,ocupacion,financiero,incidencia,salida_fisica_utc)
		VALUES(3,'T-3',1,?,1,?,'{}','SALIDO','PENDIENTE','FUGA',?)`, f(-2), f(0), f(2))
	mustExec(t, exec, `INSERT INTO withdrawals(stay_id,motivo,hora_utc,perdida_estimada_minor)
		VALUES(3,'FUGA',?,500)`, f(2))

	// Cobro 1: estancia 1, 1000 + penalidad 200 = 1200.
	mustExec(t, exec, `INSERT INTO payments(id,stay_id,tipo,idempotency_key,hora_corte_utc,
		currency_code,tarifa_minor,penalidades_minor,total_minor,desglose_json)
		VALUES(1,1,'COBRO','k1',?,'PEN',1000,200,1200,'{}')`, f(1))
	mustExec(t, exec, `INSERT INTO payment_penalties(payment_id,penalty_id,nombre_snapshot,monto_minor)
		VALUES(1,1,'Pérdida de ticket',200)`)

	// Cobro 2: estancia 2, 700, luego anulado.
	mustExec(t, exec, `INSERT INTO payments(id,stay_id,tipo,idempotency_key,hora_corte_utc,
		currency_code,tarifa_minor,penalidades_minor,total_minor,desglose_json,anulado)
		VALUES(2,2,'COBRO','k2',?,'PEN',700,0,700,'{}',1)`, f(2))
	mustExec(t, exec, `INSERT INTO payments(id,stay_id,tipo,anula_payment_id,idempotency_key,
		hora_corte_utc,currency_code,tarifa_minor,penalidades_minor,total_minor,desglose_json,motivo_anulacion)
		VALUES(3,2,'ANULACION',2,'k3',?,'PEN',-700,0,-700,'{}','Monto incorrecto')`, f(2))

	// Re-cobro de la estancia 2 tras la anulación: 400.
	// No puede ir sobre la estancia 1: ya tiene un cobro activo y el índice
	// único parcial ux_cobro_activo_por_estancia lo rechazaría.
	mustExec(t, exec, `INSERT INTO payments(id,stay_id,tipo,idempotency_key,hora_corte_utc,
		currency_code,tarifa_minor,penalidades_minor,total_minor,desglose_json)
		VALUES(4,2,'COBRO','k4',?,'PEN',400,0,400,'{}')`, f(4))

	clock.Advance(5 * time.Hour) // ahora = 14:00

	ov, err := svc.Overview(ctx, dmetrics.RangeToday)
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	s := ov.Summary

	if s.InsideNow != 1 {
		t.Fatalf("dentro = %d, se esperaba 1", s.InsideNow)
	}
	if s.Exited != 1 {
		t.Fatalf("salidos con pago = %d, se esperaba 1 (la fuga no cuenta aquí)", s.Exited)
	}
	if s.Thefts != 1 {
		t.Fatalf("fugas = %d, se esperaba 1", s.Thefts)
	}
	// Bruto = 1200 + 400 (el cobro anulado no cuenta). Anulaciones = 700. Neto = 900.
	if s.Money.GrossMinor != 1600 {
		t.Fatalf("bruto = %d, se esperaba 1600", s.Money.GrossMinor)
	}
	if s.Money.ReversalsMinor != 700 {
		t.Fatalf("anulaciones = %d, se esperaba 700", s.Money.ReversalsMinor)
	}
	if s.Money.NetMinor() != 900 {
		t.Fatalf("neto = %d, se esperaba 900", s.Money.NetMinor())
	}
	if s.Money.PenaltiesMinor != 200 {
		t.Fatalf("penalidades = %d, se esperaba 200", s.Money.PenaltiesMinor)
	}
	if s.Money.ChargesCount != 2 {
		t.Fatalf("cobros = %d, se esperaba 2", s.Money.ChargesCount)
	}

	// La serie horaria debe cuadrar exactamente con el neto del resumen.
	var sum int64
	for _, p := range ov.Series {
		sum += p.NetMinor
	}
	if sum != 900 {
		t.Fatalf("la serie suma %d, se esperaba 900", sum)
	}
	if len(ov.Series) == 0 {
		t.Fatal("la serie no puede quedar vacía para el rango de hoy")
	}
	// Buckets continuos desde las 00:00 hasta las 14:00 inclusive.
	if len(ov.Series) != 15 {
		t.Fatalf("buckets = %d, se esperaban 15 (00:00..14:00)", len(ov.Series))
	}
}

func TestRangoInvalido(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setup(t, time.Now())
	if _, err := svc.Overview(ctx, dmetrics.RangeCode("ayer")); err == nil {
		t.Fatal("se esperaba rechazo de un rango desconocido")
	}
}
