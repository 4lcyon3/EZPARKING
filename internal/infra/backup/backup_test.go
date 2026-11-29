package backup_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/infra/backup"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

func TestCrearVerificarYRetener(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	db, err := sqlite.Open(ctx, filepath.Join(dir, "ezparking.db"))
	if err != nil {
		t.Fatalf("abrir base: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	bdir := filepath.Join(dir, "backups")
	if err := os.MkdirAll(bdir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Archivos ajenos que la retención jamás debe tocar.
	for _, n := range []string{"notas.txt", "ezparking-prueba.db"} {
		if err := os.WriteFile(filepath.Join(bdir, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	base := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		if _, err := backup.Create(ctx, db, bdir, base.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatalf("respaldo %d: %v", i, err)
		}
	}

	names, err := backup.List(bdir)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 5 {
		t.Fatalf("respaldos válidos = %d, se esperaban 5", len(names))
	}

	if _, err := backup.Create(ctx, db, bdir, base); err == nil {
		t.Fatal("se esperaba rechazo por nombre duplicado")
	}

	removed, err := backup.Prune(bdir, 3)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 2 {
		t.Fatalf("eliminados = %d, se esperaban 2", removed)
	}

	names, _ = backup.List(bdir)
	if len(names) != 3 {
		t.Fatalf("tras la retención quedan %d, se esperaban 3", len(names))
	}
	for _, n := range []string{"notas.txt", "ezparking-prueba.db"} {
		if _, err := os.Stat(filepath.Join(bdir, n)); err != nil {
			t.Fatalf("la retención borró un archivo ajeno: %s", n)
		}
	}

	path, when, err := backup.Newest(bdir)
	if err != nil {
		t.Fatal(err)
	}
	if !when.Equal(base.Add(4 * time.Hour)) {
		t.Fatalf("respaldo más reciente = %v, se esperaba %v", when, base.Add(4*time.Hour))
	}
	if err := backup.Verify(ctx, path); err != nil {
		t.Fatalf("el respaldo más reciente no es válido: %v", err)
	}
}

func TestVerifyRechazaArchivoInvalido(t *testing.T) {
	p := filepath.Join(t.TempDir(), "basura.db")
	if err := os.WriteFile(p, []byte("esto no es una base de datos"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := backup.Verify(context.Background(), p); err == nil {
		t.Fatal("se esperaba rechazo de un archivo que no es SQLite")
	}
}
