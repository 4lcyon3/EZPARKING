package expense_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	appexpense "github.com/4lcyon3/ezparking/internal/app/expense"
	"github.com/4lcyon3/ezparking/internal/domain"
	dexpense "github.com/4lcyon3/ezparking/internal/domain/expense"
	"github.com/4lcyon3/ezparking/internal/infra/security"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time { return c.now }

func setup(t *testing.T, start time.Time) (*appexpense.Service, *sql.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "expense.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	svc := appexpense.New(appexpense.Deps{
		Expenses:     sqlite.NewExpenseRepo(db),
		Installation: sqlite.NewInstallationRepo(db),
		Settings:     sqlite.NewSettingsRepo(db),
		Hasher:       security.PINHasher{},
		Audit:        sqlite.NewAuditWriter(db),
		Tx:           sqlite.NewTxManager(db),
		Clock:        &testClock{now: start},
	})
	return svc, db
}

func balance(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var n int64
	if err := db.QueryRow("SELECT COALESCE(SUM(monto),0) FROM v_movimientos").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRegistrarYAnularEgreso(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	svc, db := setup(t, now)

	cats, err := svc.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) < 5 {
		t.Fatalf("categorías sembradas = %d, se esperaban al menos 5", len(cats))
	}

	e, err := svc.Register(ctx, appexpense.RegisterInput{
		Concept: "Recibo de luz", CategoryID: cats[0].ID, AmountMinor: 15000,
		Notes: "Diciembre", Operator: "admin",
	})
	if err != nil {
		t.Fatalf("registrar: %v", err)
	}
	if e.ID == 0 || e.Currency == "" || e.CategoryName == "" {
		t.Fatalf("egreso incompleto: %+v", e)
	}
	if balance(t, db) != -15000 {
		t.Fatalf("balance = %d, se esperaba -15000", balance(t, db))
	}

	page, err := svc.List(ctx, dexpense.Filter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.SumMinor != 15000 {
		t.Fatalf("listado: total=%d suma=%d", page.Total, page.SumMinor)
	}

	// Sin motivo no se anula.
	if err := svc.Void(ctx, e.ID, "  ", "admin", ""); !errors.Is(err, domain.ErrExpenseReasonRequired) {
		t.Fatalf("sin motivo: error = %v", err)
	}
	if err := svc.Void(ctx, e.ID, "Duplicado", "admin", ""); err != nil {
		t.Fatalf("anular: %v", err)
	}
	if balance(t, db) != 0 {
		t.Fatalf("el egreso anulado debe dejar de contar: balance = %d", balance(t, db))
	}
	if err := svc.Void(ctx, e.ID, "Otra vez", "admin", ""); !errors.Is(err, domain.ErrExpenseAlreadyVoided) {
		t.Fatalf("segunda anulación: error = %v", err)
	}

	// El registro se conserva: nada se borra.
	var count, voided int
	if err := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(anulado),0) FROM expenses").Scan(&count, &voided); err != nil {
		t.Fatal(err)
	}
	if count != 1 || voided != 1 {
		t.Fatalf("historial: filas=%d anuladas=%d", count, voided)
	}

	// Por defecto el listado oculta los anulados, pero pueden verse.
	page, _ = svc.List(ctx, dexpense.Filter{Limit: 10})
	if page.Total != 0 || page.SumMinor != 0 {
		t.Fatal("el listado por defecto no debe incluir anulados")
	}
	page, _ = svc.List(ctx, dexpense.Filter{Limit: 10, IncludeVoided: true})
	if page.Total != 1 || page.SumMinor != 0 {
		t.Fatalf("con anulados: total=%d suma=%d (la suma solo cuenta activos)", page.Total, page.SumMinor)
	}
}

func TestEgresosInvalidos(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t, time.Now())

	if _, err := svc.Register(ctx, appexpense.RegisterInput{Concept: "", CategoryID: 1, AmountMinor: 100}); !errors.Is(err, domain.ErrExpenseInvalid) {
		t.Fatalf("concepto vacío: error = %v", err)
	}
	if _, err := svc.Register(ctx, appexpense.RegisterInput{Concept: "x", CategoryID: 1, AmountMinor: 0}); !errors.Is(err, domain.ErrExpenseInvalid) {
		t.Fatalf("importe cero: error = %v", err)
	}
	if _, err := svc.Register(ctx, appexpense.RegisterInput{Concept: "x", CategoryID: 999, AmountMinor: 100}); !errors.Is(err, domain.ErrExpenseInvalid) {
		t.Fatalf("categoría inexistente: error = %v", err)
	}
}

func TestAnulacionConPIN(t *testing.T) {
	ctx := context.Background()
	svc, db := setup(t, time.Now())

	if err := sqlite.NewSettingsRepo(db).SetAdminPINHash(ctx, mustHash(t, "4821")); err != nil {
		t.Fatal(err)
	}
	e, err := svc.Register(ctx, appexpense.RegisterInput{Concept: "Agua", CategoryID: 1, AmountMinor: 5000})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Void(ctx, e.ID, "Error", "admin", "0000"); !errors.Is(err, domain.ErrInvalidPIN) {
		t.Fatalf("PIN incorrecto: error = %v", err)
	}
	if balance(t, db) != -5000 {
		t.Fatal("un rechazo no debe alterar el balance")
	}
	if err := svc.Void(ctx, e.ID, "Error", "admin", "4821"); err != nil {
		t.Fatalf("PIN correcto: %v", err)
	}
}

func mustHash(t *testing.T, pin string) string {
	t.Helper()
	h, err := security.PINHasher{}.Hash(pin)
	if err != nil {
		t.Fatal(err)
	}
	return h
}
