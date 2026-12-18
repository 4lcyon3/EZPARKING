package billing_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/billing"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/settings"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

func TestAnulacionReabreEstancia(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, db, clock := setup(t, start)

	st := chargeOnce(t, svc, in, ctx, clock, "undo-01") // cobra 1000 a las 15:00
	clock.Advance(3 * time.Minute)

	pv, err := svc.VoidPreview(ctx, st.ID, "op1")
	if err != nil {
		t.Fatal(err)
	}
	if !pv.Immediate {
		t.Fatal("un cobro de hace 3 minutos debe marcarse como inmediato")
	}
	if pv.PINRequired {
		t.Fatal("sin PIN configurado no debe exigirse PIN")
	}
	if pv.TotalMinor != 1000 {
		t.Fatalf("la vista previa debe mostrar el cobro real: %d", pv.TotalMinor)
	}
	if len(pv.Reasons) == 0 {
		t.Fatal("debe ofrecer el catálogo de motivos")
	}

	if balanceOf(t, db) != 1000 {
		t.Fatalf("balance previo = %d", balanceOf(t, db))
	}
	res, err := svc.Void(ctx, billing.VoidInput{StayID: st.ID, Reason: "Placa equivocada", Operator: "op1"})
	if err != nil {
		t.Fatalf("anulación: %v", err)
	}
	if !res.Immediate || res.AmountMinor != 1000 {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	if balanceOf(t, db) != 0 {
		t.Fatalf("el balance debe volver a 0, quedó %d", balanceOf(t, db))
	}

	stays := sqlite.NewStayRepo(db)
	g, err := stays.GetByID(ctx, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if g.Financial != stay.FinancialPending || g.Occupancy != stay.OccupancyInside || g.ExitAt != nil {
		t.Fatalf("la estancia no se reabrió correctamente: %+v", g)
	}

	if _, err := svc.Void(ctx, billing.VoidInput{
		StayID: st.ID, Reason: "Otro", Description: "x", Operator: "op1",
	}); !errors.Is(err, domain.ErrReversalWithoutCharge) {
		t.Fatalf("segunda anulación: error = %v", err)
	}

	// El tiempo sigue corriendo desde el ingreso original (13:00).
	// A las 17:03 han iniciado 5 horas → 2500.
	clock.Advance(2 * time.Hour)
	rec, err := svc.Charge(ctx, billing.ChargeInput{
		StayID: st.ID, MethodID: 1, Operator: "op1", IdempotencyKey: "k-re",
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.TariffMinor != 2500 {
		t.Fatalf("re-cobro = %d, se esperaba 2500 (5 h iniciadas desde el ingreso original)", rec.TariffMinor)
	}
}

func TestAnulacionConPIN(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, db, clock := setup(t, start)

	if err := svc.SetAdminPIN(ctx, "4821"); err != nil {
		t.Fatal(err)
	}
	st := chargeOnce(t, svc, in, ctx, clock, "pin-01") // cobra 1000 a las 15:00

	// Con PIN configurado se exige SIEMPRE, incluso en anulaciones inmediatas.
	clock.Advance(2 * time.Minute)
	pv, err := svc.VoidPreview(ctx, st.ID, "op1")
	if err != nil {
		t.Fatal(err)
	}
	if !pv.Immediate || !pv.PINRequired {
		t.Fatalf("inmediata pero con PIN obligatorio: %+v", pv)
	}
	if _, err := svc.Void(ctx, billing.VoidInput{
		StayID: st.ID, Reason: "Placa equivocada", Operator: "op1",
	}); !errors.Is(err, domain.ErrInvalidPIN) {
		t.Fatalf("anulación inmediata sin PIN: error = %v", err)
	}

	// Fuera de la ventana informativa el control es el mismo.
	clock.Advance(30 * time.Minute)
	pv, err = svc.VoidPreview(ctx, st.ID, "op1")
	if err != nil {
		t.Fatal(err)
	}
	if pv.Immediate || !pv.PINRequired {
		t.Fatalf("fuera de ventana: %+v", pv)
	}

	_, err = svc.Void(ctx, billing.VoidInput{
		StayID: st.ID, Reason: "Placa equivocada", Operator: "op1", PIN: "0000",
	})
	if !errors.Is(err, domain.ErrInvalidPIN) {
		t.Fatalf("PIN incorrecto: error = %v", err)
	}
	if balanceOf(t, db) != 1000 {
		t.Fatalf("una anulación rechazada no debe alterar el balance: %d", balanceOf(t, db))
	}

	if _, err := svc.Void(ctx, billing.VoidInput{
		StayID: st.ID, Reason: "Placa equivocada", Operator: "op1", PIN: "4821",
	}); err != nil {
		t.Fatalf("PIN correcto: %v", err)
	}
	if balanceOf(t, db) != 0 {
		t.Fatalf("balance tras anular = %d", balanceOf(t, db))
	}
}

func TestAnulacionRequiereMotivo(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, db, clock := setup(t, start)
	st := chargeOnce(t, svc, in, ctx, clock, "mot-01")

	if _, err := svc.Void(ctx, billing.VoidInput{StayID: st.ID, Reason: "", Operator: "op1"}); !errors.Is(err, domain.ErrReversalReasonRequired) {
		t.Fatalf("sin motivo: error = %v", err)
	}
	if _, err := svc.Void(ctx, billing.VoidInput{StayID: st.ID, Reason: "   ", Operator: "op1"}); !errors.Is(err, domain.ErrReversalReasonRequired) {
		t.Fatalf("motivo en blanco: error = %v", err)
	}
	if _, err := svc.Void(ctx, billing.VoidInput{StayID: st.ID, Reason: "Otro", Operator: "op1"}); !errors.Is(err, domain.ErrReversalReasonRequired) {
		t.Fatalf("'Otro' sin descripción: error = %v", err)
	}
	if balanceOf(t, db) != 1000 {
		t.Fatalf("los rechazos no deben alterar el balance: %d", balanceOf(t, db))
	}
}

func TestAnulacionTrasSalidaAutomatica(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	svc, in, db, clock := setup(t, start)

	if err := svc.SetExitMode(ctx, settings.ExitAutomatic); err != nil {
		t.Fatal(err)
	}
	st := chargeOnce(t, svc, in, ctx, clock, "auto-01")

	stays := sqlite.NewStayRepo(db)
	g, _ := stays.GetByID(ctx, st.ID)
	if g.Occupancy != stay.OccupancyOut {
		t.Fatal("el modo automático debió cerrar la permanencia")
	}

	clock.Advance(time.Minute)
	if _, err := svc.Void(ctx, billing.VoidInput{
		StayID: st.ID, Reason: "Monto incorrecto", Operator: "op1",
	}); err != nil {
		t.Fatal(err)
	}
	g, _ = stays.GetByID(ctx, st.ID)
	if g.Occupancy != stay.OccupancyInside || g.ExitAt != nil || g.ExitMode != "" {
		t.Fatalf("la anulación debe revertir también el cierre automático: %+v", g)
	}
	if balanceOf(t, db) != 0 {
		t.Fatalf("balance tras anular = %d", balanceOf(t, db))
	}
}
