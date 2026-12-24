package diagnostics_test

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	appdiagnostics "github.com/4lcyon3/ezparking/internal/app/diagnostics"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/logging"
)

type movableClock struct{ now time.Time }

func (c *movableClock) Now() time.Time          { return c.now }
func (c *movableClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

// El nombre lleva milisegundos: dos reportes del mismo segundo ya no se pisan.
func TestReporteLlevaMilisegundosEnElNombre(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setup(t)
	res, err := svc.Export(ctx, "fallo", 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	pat := regexp.MustCompile(`^ezparking-soporte-\d{8}-\d{6}\.\d{3}\.txt$`)
	if !pat.MatchString(res.Filename) {
		t.Fatalf("nombre sin milisegundos: %s", res.Filename)
	}
}

func TestDosReportesDelMismoSegundoNoSePisan(t *testing.T) {
	ctx := context.Background()
	l, err := logging.New(t.TempDir(), logging.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	withDirectory(t, nil)
	sup := newMemSupport()
	clock := &movableClock{now: base}
	svc := appdiagnostics.New(appdiagnostics.Deps{
		Logs: l, Support: sup, Version: "0.1.0", Clock: clock,
	})

	a, err := svc.Export(ctx, "primero", 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Millisecond)
	b, err := svc.Export(ctx, "segundo", 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if a.Filename == b.Filename {
		t.Fatalf("dos reportes del mismo segundo compartieron nombre: %s", a.Filename)
	}
	list, _ := svc.Packages(ctx)
	if len(list) != 2 {
		t.Fatalf("se esperaban 2 reportes conservados, hay %d", len(list))
	}
}

// Sin perfil, las horas caen a UTC pero siempre llevan su desplazamiento, para
// que quien lee el reporte no tenga que adivinar la zona.
func TestReporteImprimeHoraConDesplazamiento(t *testing.T) {
	ctx := context.Background()
	svc, l, sup := setup(t)
	l.Write(ports.LogEntry{At: base, Level: "ERROR", Source: "backend", Code: "INTERNAL", Message: "fallo"})
	res, err := svc.Export(ctx, "nota", 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	text := string(sup.files[res.Filename])
	if !strings.Contains(text, "+00:00") {
		t.Fatal("las horas deben llevar el desplazamiento respecto a UTC")
	}
	if !strings.Contains(text, base.Format("2006-01-02 15:04:05")) {
		t.Fatal("la hora del fallo debe aparecer en el reporte")
	}
	if !strings.Contains(text, "Zona:") {
		t.Fatal("el reporte debe declarar la zona usada")
	}
}
