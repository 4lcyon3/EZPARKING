package migrations

import (
	"io/fs"
	"strings"
	"testing"
)

// TestFSEmbebido verifica que las migraciones viajan dentro del binario.
// Sin esto, un //go:embed mal escrito compila igual y falla en tiempo de ejecución.
func TestFSEmbebido(t *testing.T) {
	entries, err := fs.ReadDir(FS, ".")
	if err != nil {
		t.Fatalf("leer FS embebido: %v", err)
	}
	for _, e := range entries {
		info, _ := e.Info()
		t.Logf("embebido: %s (%d bytes)", e.Name(), info.Size())
	}

	sqls, err := fs.Glob(FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if len(sqls) == 0 {
		t.Fatal("el FS embebido no contiene ningún .sql: revisa la directiva //go:embed")
	}

	for _, name := range sqls {
		b, err := fs.ReadFile(FS, name)
		if err != nil {
			t.Fatalf("leer %s: %v", name, err)
		}
		if len(b) == 0 {
			t.Fatalf("%s está vacío", name)
		}
		if !strings.HasPrefix(string(b), "-- +goose Up") {
			t.Fatalf("%s no empieza con '-- +goose Up' (¿BOM o espacios al inicio?)", name)
		}
	}
}
