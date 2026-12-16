package sqlite_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/payment"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

func TestFlujoIngresoCobroAnulacionRecobro(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t) // helper de db_test.go: siembra tipos, tarifa y métodos

	stays := sqlite.NewStayRepo(db)
	pays := sqlite.NewPaymentRepo(db)
	audit := sqlite.NewAuditWriter(db)
	txm := sqlite.NewTxManager(db)

	if _, err := db.ExecContext(ctx,
		`INSERT INTO penalties(id,nombre,monto_minor) VALUES(1,'Perdida de ticket',500)`); err != nil {
		t.Fatal(err)
	}

	entry := time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)
	cutoff := entry.Add(2*time.Hour + 3*time.Minute)

	mustErr := func(t *testing.T, got, want error) {
		t.Helper()
		if !errors.Is(got, want) {
			t.Fatalf("error = %v, se esperaba %v", got, want)
		}
	}

	// 1. Ingreso con placa normalizada.
	s := &stay.Stay{
		TicketCode: "T-1001", VehicleTypeID: 1, Plate: vehicle.Normalize("xyz-789"),
		EntryAt: entry, TariffVersionID: 1, QuantityContracted: 1,
		CoverageUntil: entry.Add(2 * time.Hour), TariffSnapshotJSON: "{}", Operator: "operador1",
	}
	if err := stays.Insert(ctx, s); err != nil {
		t.Fatalf("ingreso: %v", err)
	}
	if s.ID == 0 || s.Plate != "XYZ789" {
		t.Fatalf("id=%d placa=%q", s.ID, s.Plate)
	}

	// 2. Placa duplicada activa.
	dup := *s
	dup.TicketCode = "T-1002"
	mustErr(t, stays.Insert(ctx, &dup), domain.ErrPlateDuplicate)

	// 3. Dos bicicletas sin placa coexisten.
	for _, code := range []string{"T-2001", "T-2002"} {
		b := &stay.Stay{TicketCode: code, VehicleTypeID: 2, EntryAt: entry,
			TariffVersionID: 1, CoverageUntil: entry.Add(time.Hour)}
		if err := stays.Insert(ctx, b); err != nil {
			t.Fatalf("bicicleta %s: %v", code, err)
		}
	}

	// 4. Cobro con penalidad, dentro de una transacción con auditoría.
	charge := &payment.Charge{
		StayID: s.ID, IdempotencyKey: "k-1", CutoffAt: cutoff, Currency: "PEN",
		TariffMinor: 700, MethodID: 1, Operator: "operador1",
		Penalties: []payment.PenaltyLine{{PenaltyID: 1, NameSnapshot: "Perdida de ticket", AmountMinor: 500}},
	}
	var chargeID int64
	err := txm.Within(ctx, func(c context.Context) error {
		id, err := pays.InsertCharge(c, charge)
		if err != nil {
			return err
		}
		chargeID = id
		if err := stays.MarkPaid(c, s.ID, "MANUAL", cutoff); err != nil {
			return err
		}
		return audit.Write(c, ports.AuditEntry{
			Timestamp: cutoff, Operator: "operador1", Operation: "COBRO",
			Entity: "payments", EntityID: id, Description: "Cobro T-1001",
		})
	})
	if err != nil {
		t.Fatalf("cobro: %v", err)
	}

	got, err := stays.GetByID(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Financial != stay.FinancialPaid || got.Occupancy != stay.OccupancyInside {
		t.Fatalf("tras cobrar: %s / %s (se esperaba PAGADO / DENTRO)", got.Financial, got.Occupancy)
	}

	// 5. Doble cobro e idempotencia repetida.
	dup2 := *charge
	dup2.IdempotencyKey = "k-2"
	_, err = pays.InsertCharge(ctx, &dup2)
	mustErr(t, err, domain.ErrPaymentAlreadyExists)

	dup3 := *charge
	dup3.StayID = 3 // la bicicleta
	_, err = pays.InsertCharge(ctx, &dup3)
	mustErr(t, err, domain.ErrPaymentIdempotency)

	mustErr(t, stays.MarkPaid(ctx, s.ID, "MANUAL", cutoff), domain.ErrStayAlreadyPaid)

	// 6. Salida física manual.
	if err := stays.MarkOut(ctx, s.ID, cutoff.Add(10*time.Minute)); err != nil {
		t.Fatalf("salida: %v", err)
	}
	got, _ = stays.GetByID(ctx, s.ID)
	if got.Occupancy != stay.OccupancyOut || got.ExitAt == nil {
		t.Fatal("la salida física no se registró")
	}

	// 7. Anulación completa en una transacción.
	err = txm.Within(ctx, func(c context.Context) error {
		if err := pays.InsertReversal(c, &payment.Reversal{
			ChargeID: chargeID, IdempotencyKey: "r-1", CutoffAt: cutoff.Add(20 * time.Minute),
			Reason: "Placa equivocada", Operator: "admin",
		}); err != nil {
			return err
		}
		if err := pays.MarkVoided(c, chargeID); err != nil {
			return err
		}
		if err := stays.MarkReopened(c, s.ID); err != nil {
			return err
		}
		return audit.Write(c, ports.AuditEntry{
			Timestamp: cutoff, Operator: "admin", Operation: "ANULACION",
			Entity: "payments", EntityID: chargeID, Description: "Placa equivocada",
		})
	})
	if err != nil {
		t.Fatalf("anulación: %v", err)
	}

	got, _ = stays.GetByID(ctx, s.ID)
	if got.Financial != stay.FinancialPending || got.Occupancy != stay.OccupancyInside || got.ExitAt != nil {
		t.Fatal("la anulación no reabrió la estancia correctamente")
	}

	mustErr(t, pays.InsertReversal(ctx, &payment.Reversal{
		ChargeID: chargeID, IdempotencyKey: "r-2", CutoffAt: cutoff, Reason: "Otro",
	}), domain.ErrReversalWithoutCharge)

	mustErr(t, pays.InsertReversal(ctx, &payment.Reversal{
		ChargeID: chargeID, IdempotencyKey: "r-3", CutoffAt: cutoff, Reason: "  ",
	}), domain.ErrReversalReasonRequired)

	// 8. Re-cobro correcto, sin penalidad.
	rec := &payment.Charge{StayID: s.ID, IdempotencyKey: "k-3", CutoffAt: cutoff,
		Currency: money.CurrencyCode("PEN"), TariffMinor: 700, MethodID: 1}
	if err := txm.Within(ctx, func(c context.Context) error {
		if _, err := pays.InsertCharge(c, rec); err != nil {
			return err
		}
		return stays.MarkPaid(c, s.ID, "MANUAL", cutoff)
	}); err != nil {
		t.Fatalf("re-cobro: %v", err)
	}

	// 9. Balance neto: 1200 - 1200 + 700 = 700.
	var neto int64
	if err := db.QueryRow("SELECT COALESCE(SUM(monto),0) FROM v_movimientos").Scan(&neto); err != nil {
		t.Fatal(err)
	}
	if neto != 700 {
		t.Fatalf("balance = %d céntimos, se esperaban 700", neto)
	}

	// 10. Listado: los vehículos dentro primero.
	page, err := stays.List(ctx, stay.Filter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total == 0 || page.Items[0].Occupancy != stay.OccupancyInside {
		t.Fatal("el listado no prioriza los vehículos dentro")
	}
}
