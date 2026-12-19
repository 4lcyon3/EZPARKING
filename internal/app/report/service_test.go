package report_test

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	appreport "github.com/4lcyon3/ezparking/internal/app/report"
	dreport "github.com/4lcyon3/ezparking/internal/domain/report"
	"github.com/4lcyon3/ezparking/internal/infra/export"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time { return c.now }

// memSink guarda en memoria: las pruebas no deben escribir en la carpeta real.
type memSink struct {
	name string
	data []byte
}

func (m *memSink) Save(name string, data []byte) (string, error) {
	m.name, m.data = name, data
	return "/tmp/" + name, nil
}
func (m *memSink) Open(string) error { return nil }

func setup(t *testing.T, start time.Time) (*appreport.Service, *sql.DB, *memSink) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "report.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	sink := &memSink{}
	svc := appreport.New(appreport.Deps{
		Reports:      sqlite.NewReportRepo(db),
		Installation: sqlite.NewInstallationRepo(db),
		Renderer:     export.Renderer{},
		Sink:         sink,
		Clock:        &testClock{now: start},
	})
	return svc, db, sink
}

func seed(t *testing.T, db *sql.DB, base time.Time) {
	t.Helper()
	ctx := context.Background()
	f := func(h int) string { return base.Add(time.Duration(h) * time.Hour).Format(time.RFC3339) }
	stmts := []struct {
		q    string
		args []any
	}{
		{`INSERT INTO stays(id,ticket_code,vehicle_type_id,placa_norm,entrada_utc,tariff_version_id,cobertura_hasta_utc,tariff_snapshot_json,ocupacion,financiero)
		  VALUES(1,'T-1',1,'AAA111',?,1,?,'{}','SALIDO','PAGADO')`, []any{f(0), f(2)}},
		{`INSERT INTO payments(id,stay_id,tipo,idempotency_key,hora_corte_utc,currency_code,tarifa_minor,penalidades_minor,total_minor,desglose_json,method_id)
		  VALUES(1,1,'COBRO','k1',?,'PEN',1000,0,1000,'{}',1)`, []any{f(1)}},
		{`INSERT INTO payments(id,stay_id,tipo,idempotency_key,hora_corte_utc,currency_code,tarifa_minor,penalidades_minor,total_minor,desglose_json,anulado)
		  VALUES(2,1,'COBRO','k2',?,'PEN',500,0,500,'{}',1)`, []any{f(2)}},
		{`INSERT INTO payments(id,stay_id,tipo,anula_payment_id,idempotency_key,hora_corte_utc,currency_code,tarifa_minor,penalidades_minor,total_minor,desglose_json,motivo_anulacion)
		  VALUES(3,1,'ANULACION',2,'k3',?,'PEN',-500,0,-500,'{}','Error')`, []any{f(2)}},
		{`INSERT INTO expenses(concepto,category_id,monto_minor,currency_code,hora_utc,operador)
		  VALUES('Recibo de luz',1,300,'PEN',?,'admin')`, []any{f(3)}},
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s.q, s.args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
}

func TestBalanceCuadra(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	svc, db, _ := setup(t, base.Add(6*time.Hour))
	seed(t, db, base)

	from, to, err := svc.ResolveRange(ctx, "today", "", "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Balance(ctx, from, to)
	if err != nil {
		t.Fatal(err)
	}
	// Solo el cobro activo cuenta: 1000. El anulado (500) no entra en el bruto.
	if b.GrossMinor != 1000 || b.ReversalsMinor != 500 {
		t.Fatalf("bruto=%d anulaciones=%d", b.GrossMinor, b.ReversalsMinor)
	}
	if b.NetMinor() != 500 {
		t.Fatalf("neto=%d, se esperaba 500", b.NetMinor())
	}
	if b.ExpensesMinor != 300 {
		t.Fatalf("egresos=%d, se esperaba 300", b.ExpensesMinor)
	}
	if b.ProfitMinor() != 200 {
		t.Fatalf("utilidad=%d, se esperaba 200 (500 - 300)", b.ProfitMinor())
	}

	// La columna de importes del detalle debe sumar exactamente la utilidad.
	rows, err := sqlite.NewReportRepo(db).AllMovements(ctx, dreport.Filter{From: from, To: to})
	if err != nil {
		t.Fatal(err)
	}
	var sum int64
	for _, m := range rows {
		sum += m.AmountMinor
	}
	if sum != b.ProfitMinor() {
		t.Fatalf("el detalle suma %d pero la utilidad es %d", sum, b.ProfitMinor())
	}
}

func TestExportarTresFormatos(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	svc, db, sink := setup(t, base.Add(6*time.Hour))
	seed(t, db, base)

	from, to, _ := svc.ResolveRange(ctx, "today", "", "")
	f := dreport.Filter{From: from, To: to}

	for _, format := range []dreport.Format{dreport.FormatCSV, dreport.FormatXLSX, dreport.FormatPDF} {
		res, err := svc.Export(ctx, f, format)
		if err != nil {
			t.Fatalf("exportar %s: %v", format, err)
		}
		if res.Rows == 0 || len(sink.data) == 0 {
			t.Fatalf("%s quedó vacío", format)
		}
		if !strings.HasSuffix(res.Filename, "."+string(format)) {
			t.Fatalf("extensión incorrecta: %s", res.Filename)
		}
	}

	// El XLSX debe ser legible de vuelta: no basta con producir bytes.
	res, err := svc.Export(ctx, f, dreport.FormatXLSX)
	if err != nil {
		t.Fatal(err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(sink.data))
	if err != nil {
		t.Fatalf("el XLSX generado no se puede abrir: %v", err)
	}
	defer book.Close()
	title, err := book.GetCellValue("Reporte", "A1")
	if err != nil || !strings.Contains(title, "ezparking") {
		t.Fatalf("cabecera del XLSX: %q (%v)", title, err)
	}
	_ = res
}
