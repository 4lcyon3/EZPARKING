package maintenance_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	appmaintenance "github.com/4lcyon3/ezparking/internal/app/maintenance"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/infra/backup"
	"github.com/4lcyon3/ezparking/internal/infra/security"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time { return c.now }

type harness struct {
	svc  *appmaintenance.Service
	db   *sql.DB
	mgr  *backup.Manager
	dir  string
	data string
}

func setup(t *testing.T) *harness {
	t.Helper()
	ctx := context.Background()
	data := t.TempDir()
	dbPath := filepath.Join(data, "ezparking.db")

	db, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(data, "backups")
	mgr := &backup.Manager{DB: db, DBPath: dbPath, Dir: dir, Keep: backup.DefaultKeep}
	svc := appmaintenance.New(appmaintenance.Deps{
		Backups: mgr, Settings: sqlite.NewSettingsRepo(db), Hasher: security.PINHasher{},
		Audit: sqlite.NewAuditWriter(db),
		Clock: &fixedClock{now: time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)},
	})
	return &harness{svc: svc, db: db, mgr: mgr, dir: dir, data: data}
}

func countStays(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM stays").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func insertStay(t *testing.T, db *sql.DB, ticket string) {
	t.Helper()
	_, err := db.Exec(`INSERT INTO stays(ticket_code,vehicle_type_id,entrada_utc,tariff_version_id,
		cobertura_hasta_utc,tariff_snapshot_json,ocupacion,financiero)
		VALUES(?,1,'2026-12-24T09:00:00Z',1,'2026-12-24T09:00:00Z','{}','DENTRO','PENDIENTE')`, ticket)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCrearVerificarYListar(t *testing.T) {
	ctx := context.Background()
	h := setup(t)

	b, err := h.svc.CreateNow(ctx, "admin")
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	if b.Name == "" || b.SizeBytes <= 0 {
		t.Fatalf("copia incompleta: %+v", b)
	}
	if err := h.svc.Verify(ctx, b.Name); err != nil {
		t.Fatalf("verificar: %v", err)
	}

	list, err := h.svc.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("listado: %v (%d)", err, len(list))
	}
	st, err := h.svc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Count != 1 || st.NewestName != b.Name || st.DBSizeBytes <= 0 {
		t.Fatalf("estado inesperado: %+v", st)
	}
}

func TestRestaurarExigeConfirmacionYPIN(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	b, err := h.svc.CreateNow(ctx, "admin")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := h.svc.PrepareRestore(ctx, b.Name, "restaurar", "", "admin"); !errors.Is(err, appmaintenance.ErrConfirmText) {
		t.Fatalf("confirmación en minúsculas: error = %v", err)
	}

	if err := sqlite.NewSettingsRepo(h.db).SetAdminPINHash(ctx, mustHash(t, "4821")); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.PrepareRestore(ctx, b.Name, "RESTAURAR", "0000", "admin"); !errors.Is(err, domain.ErrInvalidPIN) {
		t.Fatalf("PIN incorrecto: error = %v", err)
	}
	if p, _ := h.mgr.Pending(); p.Source != "" {
		t.Fatal("un rechazo no debe dejar nada preparado")
	}

	plan, err := h.svc.PrepareRestore(ctx, b.Name, "RESTAURAR", "4821", "admin")
	if err != nil {
		t.Fatalf("preparar: %v", err)
	}
	if plan.Source != b.Name || plan.SafetyCopy == "" {
		t.Fatalf("plan incompleto: %+v", plan)
	}
	if _, err := h.svc.PrepareRestore(ctx, b.Name, "RESTAURAR", "4821", "admin"); !errors.Is(err, appmaintenance.ErrRestorePending) {
		t.Fatalf("segunda preparación: error = %v", err)
	}

	if err := h.svc.CancelRestore(ctx, "admin"); err != nil {
		t.Fatal(err)
	}
	if p, _ := h.mgr.Pending(); p.Source != "" {
		t.Fatal("cancelar debe limpiar el marcador")
	}
	if err := h.svc.CancelRestore(ctx, "admin"); !errors.Is(err, appmaintenance.ErrNothingPending) {
		t.Fatalf("cancelar sin pendiente: error = %v", err)
	}
}

// TestRestauracionSeAplicaAlArrancar es la prueba decisiva: el estado posterior
// al respaldo desaparece y el previo queda guardado en una copia.
func TestRestauracionSeAplicaAlArrancar(t *testing.T) {
	ctx := context.Background()
	h := setup(t)

	insertStay(t, h.db, "T-ANTES")
	b, err := h.svc.CreateNow(ctx, "admin")
	if err != nil {
		t.Fatal(err)
	}
	insertStay(t, h.db, "T-DESPUES")
	if countStays(t, h.db) != 2 {
		t.Fatal("se esperaban dos estancias antes de restaurar")
	}

	if _, err := h.svc.PrepareRestore(ctx, b.Name, "RESTAURAR", "", "admin"); err != nil {
		t.Fatal(err)
	}

	// El arranque ocurre con la base cerrada: nadie debe tenerla abierta.
	h.db.Close()
	res, err := backup.ApplyPendingAt(h.data)
	if err != nil {
		t.Fatalf("aplicar: %v", err)
	}
	if !res.Applied || res.Source != b.Name || res.SafetyCopy == "" {
		t.Fatalf("resultado inesperado: %+v", res)
	}

	db2, err := sqlite.Open(ctx, h.mgr.DBPath)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}
	defer db2.Close()
	if n := countStays(t, db2); n != 1 {
		t.Fatalf("tras restaurar hay %d estancias, se esperaba 1", n)
	}
	var ticket string
	if err := db2.QueryRow("SELECT ticket_code FROM stays").Scan(&ticket); err != nil {
		t.Fatal(err)
	}
	if ticket != "T-ANTES" {
		t.Fatalf("se restauró el estado equivocado: %s", ticket)
	}

	// La copia previa permite volver al estado anterior a la restauración.
	if err := backup.Verify(ctx, res.SafetyCopy); err != nil {
		t.Fatalf("la copia previa no es válida: %v", err)
	}
	if p, _ := h.mgr.Pending(); p.Source != "" {
		t.Fatal("el marcador debe desaparecer tras aplicarse")
	}
	res2, err := backup.ApplyPendingAt(h.data)
	if err != nil || res2.Applied {
		t.Fatal("sin marcador no debe aplicarse nada")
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
