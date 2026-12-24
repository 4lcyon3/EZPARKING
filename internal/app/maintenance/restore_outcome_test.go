package maintenance_test

import (
	"context"
	"os"
	"testing"

	"github.com/4lcyon3/ezparking/internal/infra/backup"
)

// El resultado del arranque debe quedar persistido: si no, un fallo al aplicar
// la restauración sería invisible para el administrador.
func TestResultadoDeRestauracionQuedaRegistrado(t *testing.T) {
	ctx := context.Background()
	h := setup(t)

	b, err := h.svc.CreateNow(ctx, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.PrepareRestore(ctx, b.Name, "RESTAURAR", "", "admin"); err != nil {
		t.Fatal(err)
	}

	h.db.Close()
	res, err := backup.ApplyPendingAt(h.data)
	if err != nil || !res.Applied {
		t.Fatalf("aplicar: %v (%+v)", err, res)
	}

	out, err := h.mgr.Outcome()
	if err != nil {
		t.Fatal(err)
	}
	if !out.Applied || out.Source != b.Name || out.Error != "" || out.At.IsZero() {
		t.Fatalf("resultado persistido inesperado: %+v", out)
	}
	if out.SafetyCopy == "" {
		t.Fatal("debe registrar la copia del estado previo")
	}

	if err := h.mgr.ClearOutcome(); err != nil {
		t.Fatal(err)
	}
	out2, err := h.mgr.Outcome()
	if err != nil || out2.Applied || !out2.At.IsZero() {
		t.Fatalf("tras reconocer no debe quedar aviso: %+v (%v)", out2, err)
	}
}

func TestRestauracionFallidaSeInformaYConservaElMarcador(t *testing.T) {
	ctx := context.Background()
	h := setup(t)

	b, err := h.svc.CreateNow(ctx, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.PrepareRestore(ctx, b.Name, "RESTAURAR", "", "admin"); err != nil {
		t.Fatal(err)
	}
	p, err := h.mgr.Pending()
	if err != nil || p.Source == "" {
		t.Fatalf("pendiente: %+v (%v)", p, err)
	}

	// La copia preparada se daña entre la preparación y el arranque.
	if err := os.WriteFile(p.StagedPath, []byte("esto no es una base de datos"), 0o600); err != nil {
		t.Fatal(err)
	}

	h.db.Close()
	if _, err := backup.ApplyPendingAt(h.data); err == nil {
		t.Fatal("una copia corrupta no debe aplicarse")
	}

	out, err := h.mgr.Outcome()
	if err != nil {
		t.Fatal(err)
	}
	if out.Applied || out.Error == "" || out.Source != b.Name {
		t.Fatalf("el fallo debe quedar registrado: %+v", out)
	}

	// El marcador se conserva para que el administrador pueda cancelar.
	cur, err := h.mgr.Pending()
	if err != nil || cur.Source == "" {
		t.Fatal("el marcador debe seguir para poder cancelar la restauración")
	}
}
