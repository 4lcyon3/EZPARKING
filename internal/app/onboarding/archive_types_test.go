package onboarding_test

import (
	"context"
	"testing"
)

func activeTypeCount(t *testing.T, r *rig) int {
	t.Helper()
	var n int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM vehicle_types WHERE activo = 1").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func archivedTypeCount(t *testing.T, r *rig) int {
	t.Helper()
	var n int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM vehicle_types WHERE archivado = 1").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// El diálogo de ingreso solo debe ofrecer lo que se puede registrar: tras el
// asistente queda un único tipo activo, el elegido.
func TestTiposNoElegidosQuedanArchivados(t *testing.T) {
	ctx := context.Background()
	svc, r := fullDeps(t, nil)

	if n := activeTypeCount(t, r); n != 5 {
		t.Fatalf("se partía de %d tipos activos, se esperaban 5", n)
	}

	in := validInput() // Automóvil, id 1
	res, err := svc.Complete(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ArchivedTypes) != 4 {
		t.Fatalf("tipos archivados = %v, se esperaban 4", res.ArchivedTypes)
	}
	for _, id := range res.ArchivedTypes {
		if id == in.VehicleTypeID {
			t.Fatal("el tipo elegido no debe archivarse")
		}
	}
	if n := activeTypeCount(t, r); n != 1 {
		t.Fatalf("quedan %d tipos activos, se esperaba 1", n)
	}
	if n := archivedTypeCount(t, r); n != 4 {
		t.Fatalf("archivados = %d, se esperaban 4", n)
	}

	// El elegido sigue activo y sin archivar.
	var active, archived int
	if err := r.db.QueryRow(
		"SELECT activo, archivado FROM vehicle_types WHERE id = ?", in.VehicleTypeID,
	).Scan(&active, &archived); err != nil {
		t.Fatal(err)
	}
	if active != 1 || archived != 0 {
		t.Fatalf("el tipo elegido quedó activo=%d archivado=%d", active, archived)
	}

	// Y sigue siendo el único ofrecido para registrar.
	types, err := svc.ActiveTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(types) != 1 || types[0].ID != in.VehicleTypeID {
		t.Fatalf("tipos ofrecidos: %+v", types)
	}
}

func TestArchivadoRespetaOtroTipoElegido(t *testing.T) {
	ctx := context.Background()
	svc, r := fullDeps(t, nil)
	in := validInput()
	in.VehicleTypeID = 4 // Bicicleta, sin placa obligatoria

	res, err := svc.Complete(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ArchivedTypes) != 4 {
		t.Fatalf("archivados: %v", res.ArchivedTypes)
	}
	var active int
	if err := r.db.QueryRow("SELECT activo FROM vehicle_types WHERE id = 4").Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 1 {
		t.Fatal("la bicicleta elegida debía seguir activa")
	}
	if n := activeTypeCount(t, r); n != 1 {
		t.Fatalf("quedan %d tipos activos", n)
	}
}

func TestReintentoNoVuelveAArchivar(t *testing.T) {
	ctx := context.Background()
	svc, r := fullDeps(t, nil)
	if _, err := svc.Complete(ctx, validInput()); err != nil {
		t.Fatal(err)
	}
	second, err := svc.Complete(ctx, validInput())
	if err != nil {
		t.Fatal(err)
	}
	if !second.AlreadyDone || len(second.ArchivedTypes) != 0 {
		t.Fatalf("el reintento no debe tocar tipos: %+v", second)
	}
	if n := archivedTypeCount(t, r); n != 4 {
		t.Fatalf("archivados tras el reintento = %d", n)
	}
}

// El rollback debe devolver los tipos a su estado activo original.
func TestFalloDevuelveLosTipos(t *testing.T) {
	ctx := context.Background()
	svc, r := fullDeps(t, failingHasher{})
	in := validInput()
	in.PIN = "4821"

	if _, err := svc.Complete(ctx, in); err == nil {
		t.Fatal("el fallo del hash debía propagarse")
	}
	if n := activeTypeCount(t, r); n != 5 {
		t.Fatalf("tras el rollback hay %d tipos activos, se esperaban 5", n)
	}
	if n := archivedTypeCount(t, r); n != 0 {
		t.Fatalf("tras el rollback hay %d tipos archivados, se esperaban 0", n)
	}
}
