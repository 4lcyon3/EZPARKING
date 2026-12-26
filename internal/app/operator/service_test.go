package operator_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appoperator "github.com/4lcyon3/ezparking/internal/app/operator"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func setup(t *testing.T) (*appoperator.Service, *sqlite.OperatorRepo) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "operator.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	repo := sqlite.NewOperatorRepo(db)
	svc := appoperator.New(appoperator.Deps{
		Repo: repo, Audit: sqlite.NewAuditWriter(db),
		Clock: fixedClock{now: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)},
	})
	return svc, repo
}

func TestSinNombreDevuelveValorNeutro(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	n, err := svc.Name(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != appoperator.Fallback {
		t.Fatalf("nombre = %q, se esperaba el valor neutro", n)
	}
}

func TestGuardarYLeer(t *testing.T) {
	ctx := context.Background()
	svc, repo := setup(t)
	got, err := svc.SetName(ctx, "  María Quispe  ", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if got != "María Quispe" {
		t.Fatalf("nombre guardado = %q", got)
	}
	n, err := svc.Name(ctx)
	if err != nil || n != "María Quispe" {
		t.Fatalf("lectura = %q (%v)", n, err)
	}
	persisted, err := repo.Name(ctx)
	if err != nil || persisted != "María Quispe" {
		t.Fatalf("persistido = %q (%v)", persisted, err)
	}
}

func TestNombreInvalidoSeRechaza(t *testing.T) {
	ctx := context.Background()
	cases := []string{"", " ", "a", strings.Repeat("x", 41), "\n\t"}
	for _, in := range cases {
		svc, _ := setup(t)
		if _, err := svc.SetName(ctx, in, "admin"); !errors.Is(err, appoperator.ErrNameInvalid) {
			t.Fatalf("entrada %q: error = %v", in, err)
		}
		n, _ := svc.Name(ctx)
		if n != appoperator.Fallback {
			t.Fatalf("un rechazo no debe escribir: %q", n)
		}
	}
}

func TestCaracteresDeControlSeEliminan(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	got, err := svc.SetName(ctx, "Ana\n\tRojas", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(got, "\n\t") {
		t.Fatalf("el nombre no debe traer control: %q", got)
	}
	if got != "AnaRojas" {
		t.Fatalf("nombre = %q", got)
	}
}

func TestReemplazarNombre(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	if _, err := svc.SetName(ctx, "Turno mañana", "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetName(ctx, "Turno tarde", "admin"); err != nil {
		t.Fatal(err)
	}
	n, _ := svc.Name(ctx)
	if n != "Turno tarde" {
		t.Fatalf("nombre = %q", n)
	}
}
