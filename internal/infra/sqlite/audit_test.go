package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

func TestAuditoriaDentroYFueraDeTransaccion(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	audit := sqlite.NewAuditWriter(db)
	tx := sqlite.NewTxManager(db)

	entry := ports.AuditEntry{
		Timestamp: time.Now(), Operator: "operador1", Operation: "INGRESO",
		Entity: "stays", EntityID: 1, Description: "Ingreso ABC123",
		AfterJSON: sqlite.JSON(map[string]any{"placa": "ABC123"}),
	}

	if err := audit.Write(ctx, entry); err != nil {
		t.Fatalf("escritura directa: %v", err)
	}

	// Transacción confirmada: la entrada debe persistir.
	if err := tx.Within(ctx, func(c context.Context) error {
		return audit.Write(c, entry)
	}); err != nil {
		t.Fatalf("transacción confirmada: %v", err)
	}

	// Transacción revertida: la entrada NO debe persistir.
	boom := errors.New("fallo provocado")
	err = tx.Within(ctx, func(c context.Context) error {
		if err := audit.Write(c, entry); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("se esperaba el error provocado, llegó %v", err)
	}

	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM audit_log").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("entradas de auditoría = %d, se esperaban 2 (la revertida no cuenta)", n)
	}

	if err := audit.Write(ctx, ports.AuditEntry{}); err == nil {
		t.Fatal("se esperaba rechazo de una entrada sin tipo de operación")
	}
}
