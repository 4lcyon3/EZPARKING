package config_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	appconfig "github.com/4lcyon3/ezparking/internal/app/config"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/catalog"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/settings"
	"github.com/4lcyon3/ezparking/internal/infra/security"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time { return c.now }

func setup(t *testing.T) (*appconfig.Service, *sql.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "config.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	svc := appconfig.New(appconfig.Deps{
		Profile:      sqlite.NewProfileRepo(db),
		Types:        sqlite.NewVehicleTypeAdminRepo(db),
		Methods:      sqlite.NewPaymentMethodAdminRepo(db),
		Penalties:    sqlite.NewPenaltyAdminRepo(db),
		Categories:   sqlite.NewExpenseCategoryAdminRepo(db),
		Hours:        sqlite.NewHoursRepo(db),
		Notify:       sqlite.NewNotificationRepo(db),
		Installation: sqlite.NewInstallationRepo(db),
		Settings:     sqlite.NewSettingsRepo(db),
		Hasher:       security.PINHasher{},
		Audit:        sqlite.NewAuditWriter(db),
		Tx:           sqlite.NewTxManager(db),
		Clock:        &testClock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)},
	})
	return svc, db
}

func TestNegocioYDivisaBloqueada(t *testing.T) {
	ctx := context.Background()
	svc, db := setup(t)

	ov, err := svc.Overview(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ov.CurrencyLocked {
		t.Fatal("sin movimientos la divisa no debe estar bloqueada")
	}
	if ov.PINConfigured {
		t.Fatal("sin PIN configurado el overview debe decirlo")
	}

	b := ov.Business
	b.Name = "Estacionamiento Central"
	b.Document = "20123456789"
	b.Timezone = "America/Lima"
	b.Language = "es"
	if err := svc.SaveBusiness(ctx, b, "admin"); err != nil {
		t.Fatalf("guardar negocio: %v", err)
	}

	b.Name = "   "
	if err := svc.SaveBusiness(ctx, b, "admin"); !errors.Is(err, domain.ErrCatalogNameRequired) {
		t.Fatalf("nombre vacío: error = %v", err)
	}
	b.Name = "X"
	b.Timezone = "Marte/Olympus"
	if err := svc.SaveBusiness(ctx, b, "admin"); !errors.Is(err, domain.ErrTimezoneInvalid) {
		t.Fatalf("zona inválida: error = %v", err)
	}

	// Un movimiento financiero bloquea la divisa para siempre.
	if _, err := db.ExecContext(ctx, `
		INSERT INTO stays(id,ticket_code,vehicle_type_id,entrada_utc,tariff_version_id,
			cobertura_hasta_utc,tariff_snapshot_json,ocupacion,financiero)
		VALUES(1,'T-1',1,'2026-12-01T10:00:00Z',1,'2026-12-01T12:00:00Z','{}','SALIDO','PAGADO');
		INSERT INTO payments(stay_id,tipo,idempotency_key,hora_corte_utc,currency_code,
			tarifa_minor,penalidades_minor,total_minor,desglose_json)
		VALUES(1,'COBRO','k1','2026-12-01T12:00:00Z','PEN',500,0,500,'{}');`); err != nil {
		t.Fatal(err)
	}
	ov, err = svc.Overview(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !ov.CurrencyLocked {
		t.Fatal("con movimientos la divisa debe quedar bloqueada")
	}
	if ov.Business.Name != "Estacionamiento Central" {
		t.Fatalf("el nombre no se guardó: %q", ov.Business.Name)
	}
}

func TestCatalogosCrudYDesactivacion(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)

	v := catalog.VehicleType{Name: "Furgón", IconKey: "van", RequiresPlate: true}
	if err := svc.SaveVehicleType(ctx, v, "admin"); err != nil {
		t.Fatalf("crear tipo: %v", err)
	}
	all, err := svc.VehicleTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var created catalog.VehicleType
	for _, x := range all {
		if x.Name == "Furgón" {
			created = x
		}
	}
	if created.ID == 0 || !created.Active {
		t.Fatalf("tipo creado incorrecto: %+v", created)
	}

	if err := svc.SaveVehicleType(ctx, catalog.VehicleType{Name: "Furgón", IconKey: "van"}, "admin"); !errors.Is(err, domain.ErrCatalogDuplicate) {
		t.Fatalf("duplicado: error = %v", err)
	}
	if err := svc.SaveVehicleType(ctx, catalog.VehicleType{Name: "X", IconKey: "nave"}, "admin"); !errors.Is(err, domain.ErrCatalogIconInvalid) {
		t.Fatalf("icono inválido: error = %v", err)
	}

	created.Name = "Furgón grande"
	if err := svc.SaveVehicleType(ctx, created, "admin"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetVehicleTypeActive(ctx, created.ID, false, "admin"); err != nil {
		t.Fatal(err)
	}
	all, _ = svc.VehicleTypes(ctx)
	for _, x := range all {
		if x.ID == created.ID && (x.Active || x.Name != "Furgón grande") {
			t.Fatalf("estado o nombre incorrecto: %+v", x)
		}
	}
	if err := svc.SetVehicleTypeActive(ctx, 9999, true, "admin"); !errors.Is(err, domain.ErrCatalogNotFound) {
		t.Fatalf("id inexistente: error = %v", err)
	}

	m := catalog.Method{Name: "Tarjeta", IconKey: "card"}
	if err := svc.SavePaymentMethod(ctx, m, "admin"); err != nil {
		t.Fatal(err)
	}
	p := catalog.Penalty{Name: "Ticket perdido", AmountMinor: 500}
	if err := svc.SavePenalty(ctx, p, "admin"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SavePenalty(ctx, catalog.Penalty{Name: "X", AmountMinor: -1}, "admin"); !errors.Is(err, domain.ErrCatalogAmountInvalid) {
		t.Fatalf("monto negativo: error = %v", err)
	}
	c := catalog.Category{Name: "Publicidad"}
	if err := svc.SaveExpenseCategory(ctx, c, "admin"); err != nil {
		t.Fatal(err)
	}
}

func TestHorariosYNotificaciones(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)

	days, err := svc.Hours(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 7 {
		t.Fatalf("días sembrados = %d, se esperaban 7", len(days))
	}

	// Lunes nocturno que cruza la medianoche.
	days[1] = hours.Day{Weekday: 1, OpenLocal: "20:00", CloseLocal: "06:00"}
	days[0] = hours.Day{Weekday: 0, Closed: true}
	if err := svc.SaveHours(ctx, days[:2], "admin"); err != nil {
		t.Fatalf("guardar horarios: %v", err)
	}

	saved, _ := svc.Hours(ctx)
	loc := time.UTC
	if !saved[1].IsOpenAt(time.Date(2026, 12, 1, 23, 0, 0, 0, loc)) {
		t.Fatal("23:00 debe estar dentro de 20:00→06:00")
	}
	if !saved[1].IsOpenAt(time.Date(2026, 12, 1, 5, 0, 0, 0, loc)) {
		t.Fatal("05:00 debe estar dentro del tramo que cruza medianoche")
	}
	if saved[1].IsOpenAt(time.Date(2026, 12, 1, 12, 0, 0, 0, loc)) {
		t.Fatal("12:00 debe estar fuera del horario nocturno")
	}
	if saved[0].IsOpenAt(time.Date(2026, 11, 29, 12, 0, 0, 0, loc)) {
		t.Fatal("el domingo cerrado no debe abrir")
	}

	if err := svc.SaveHours(ctx, []hours.Day{{Weekday: 2, OpenLocal: "8:70", CloseLocal: "18:00"}}, "admin"); !errors.Is(err, domain.ErrHoursInvalid) {
		t.Fatalf("hora inválida: error = %v", err)
	}

	rules, err := svc.Notifications(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) < 6 {
		t.Fatalf("reglas = %d, se esperaban al menos 6 del catálogo", len(rules))
	}
	var prolonged bool
	for _, r := range rules {
		if r.Event.Code == "PERMANENCIA_PROLONGADA" {
			prolonged = r.Active && r.ThresholdMinutes == r.Event.DefaultThreshold
		}
	}
	if !prolonged {
		t.Fatal("la regla con umbral debe llegar activa con su valor por defecto")
	}

	if err := svc.SetNotification(ctx, "PERMANENCIA_PROLONGADA", false, 90, "admin"); err != nil {
		t.Fatal(err)
	}
	rules, _ = svc.Notifications(ctx)
	for _, r := range rules {
		if r.Event.Code == "PERMANENCIA_PROLONGADA" && (r.Active || r.ThresholdMinutes != 90) {
			t.Fatalf("regla no persistida: %+v", r)
		}
	}
	if err := svc.SetNotification(ctx, "EVENTO_INVENTADO", true, 0, "admin"); !errors.Is(err, domain.ErrNotificationUnknown) {
		t.Fatalf("evento desconocido: error = %v", err)
	}
}

func TestOperacionYPIN(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)

	if err := svc.SetExitMode(ctx, settings.ExitAutomatic, "admin"); err != nil {
		t.Fatal(err)
	}
	ov, _ := svc.Overview(ctx)
	if ov.ExitMode != settings.ExitAutomatic {
		t.Fatalf("modo = %s", ov.ExitMode)
	}

	if err := svc.SetPIN(ctx, "4821", "admin"); err != nil {
		t.Fatal(err)
	}
	ov, _ = svc.Overview(ctx)
	if !ov.PINConfigured {
		t.Fatal("el PIN debe figurar como configurado")
	}
	if err := svc.SetPIN(ctx, "", "admin"); err != nil {
		t.Fatal(err)
	}
	ov, _ = svc.Overview(ctx)
	if ov.PINConfigured {
		t.Fatal("el PIN vacío debe desactivarlo")
	}
	if err := svc.SetPIN(ctx, "12", "admin"); err == nil {
		t.Fatal("un PIN de 2 caracteres debe rechazarse")
	}
}
