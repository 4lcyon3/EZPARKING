package logging_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/logging"
)

func TestEscribeLeeYFiltra(t *testing.T) {
	dir := t.TempDir()
	l, err := logging.New(dir, logging.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	base := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	l.Write(ports.LogEntry{At: base, Level: "info", Source: "backend", Message: "arranque"})
	l.Write(ports.LogEntry{At: base.Add(time.Minute), Level: "ERROR", Source: "ui",
		Code: "INTERNAL", Message: "fallo no previsto"})
	l.Write(ports.LogEntry{At: base.Add(2 * time.Minute), Level: "DEBUG", Source: "sql", Message: "consulta"})

	all, err := l.Read(ports.LogFilter{})
	if err != nil {
		t.Fatal(err)
	}
	// DEBUG queda por debajo del nivel mínimo por defecto (INFO).
	if len(all) != 2 {
		t.Fatalf("entradas = %d, se esperaban 2", len(all))
	}
	if !all[0].At.After(all[1].At) {
		t.Fatal("deben venir de la más reciente a la más antigua")
	}

	errs, err := l.Read(ports.LogFilter{Level: "ERROR"})
	if err != nil || len(errs) != 1 || errs[0].Code != "INTERNAL" {
		t.Fatalf("filtro por nivel: %+v (%v)", errs, err)
	}

	found, err := l.Read(ports.LogFilter{Query: "fallo"})
	if err != nil || len(found) != 1 {
		t.Fatalf("filtro por texto: %+v (%v)", found, err)
	}
}

// Cada arranque archiva la sesión anterior y abre un latest.log nuevo: el
// historial nunca se pisa.
func TestArranqueConservaLaSesionAnterior(t *testing.T) {
	dir := t.TempDir()

	first, err := logging.New(dir, logging.Options{})
	if err != nil {
		t.Fatal(err)
	}
	first.Write(ports.LogEntry{Level: "INFO", Source: "backend", Message: "sesion uno"})
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := logging.New(dir, logging.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	second.Write(ports.LogEntry{Level: "INFO", Source: "backend", Message: "sesion dos"})

	// El activo debe contener solo la sesión nueva.
	raw, err := os.ReadFile(filepath.Join(dir, "latest.log"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "sesion uno") {
		t.Fatal("latest.log no debe arrastrar la sesión anterior")
	}
	if !strings.Contains(string(raw), "sesion dos") {
		t.Fatal("latest.log debe tener la sesión en curso")
	}

	// Y la anterior debe seguir legible desde su archivo archivado.
	rows, err := second.Read(ports.LogFilter{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("deben leerse ambas sesiones: %+v", rows)
	}

	archived, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(archived) != 2 {
		t.Fatalf("archivos = %d, se esperaban latest + 1 archivado", len(archived))
	}
}

func TestRotaPorTamanoYAplicaLimiteDeCinco(t *testing.T) {
	dir := t.TempDir()
	l, err := logging.New(dir, logging.Options{MaxBytes: 400, Keep: 5})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	for i := 0; i < 60; i++ {
		l.Write(ports.LogEntry{
			At: time.Now().UTC(), Level: "INFO", Source: "test",
			Message: strings.Repeat("x", 40),
		})
		time.Sleep(time.Millisecond)
	}

	st, err := l.Stats()
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Files) > 5 {
		t.Fatalf("archivos = %d, el tope es 5 incluido latest.log", len(st.Files))
	}
	if len(st.Files) < 2 {
		t.Fatal("se esperaba al menos una rotación por tamaño")
	}
	if st.Files[0].Name != "latest.log" {
		t.Fatalf("el primero debe ser latest.log: %s", st.Files[0].Name)
	}

	rows, err := l.Read(ports.LogFilter{Limit: 5000})
	if err != nil || len(rows) == 0 {
		t.Fatalf("tras rotar debe seguir habiendo entradas legibles: %v", err)
	}
}

func TestReceptorNilNoRompe(t *testing.T) {
	var l *logging.Logger
	l.Write(ports.LogEntry{Level: "ERROR", Message: "sin logger configurado"})
	if _, err := l.Read(ports.LogFilter{}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Stats(); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestPruneRespetaElTopeEnAmbosExtremos(t *testing.T) {
	// Caso del pánico: un solo archivado con tope cinco. No debe borrar nada.
	dir := t.TempDir()
	first, err := logging.New(dir, logging.Options{})
	if err != nil {
		t.Fatal(err)
	}
	first.Write(ports.LogEntry{Level: "ERROR", Source: "backend", Message: "sesion previa"})
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := logging.New(dir, logging.Options{})
	if err != nil {
		t.Fatalf("arrancar con un solo archivado no debe romper: %v", err)
	}
	st, err := second.Stats()
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Files) != 2 {
		t.Fatalf("archivos = %d, se esperaban latest + 1 archivado intacto", len(st.Files))
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}

	// Tope pequeño con muchas rotaciones: debe recortar exactamente a Keep.
	dir2 := t.TempDir()
	l, err := logging.New(dir2, logging.Options{MaxBytes: 300, Keep: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for i := 0; i < 40; i++ {
		l.Write(ports.LogEntry{Level: "ERROR", Source: "test", Message: strings.Repeat("y", 40)})
		time.Sleep(time.Millisecond)
	}
	st2, err := l.Stats()
	if err != nil {
		t.Fatal(err)
	}
	if len(st2.Files) != 2 {
		t.Fatalf("archivos = %d, con Keep=2 deben quedar latest + 1 archivado", len(st2.Files))
	}
	if st2.Files[0].Name != "latest.log" {
		t.Fatalf("el primero debe ser latest.log: %s", st2.Files[0].Name)
	}
}
