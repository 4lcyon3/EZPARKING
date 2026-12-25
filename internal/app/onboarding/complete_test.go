package onboarding_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	apponboarding "github.com/4lcyon3/ezparking/internal/app/onboarding"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/security"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

type rig struct {
	tariffs *sqlite.TariffRepo
	hours   *sqlite.HoursRepo
	db      *sql.DB
}

// fullDeps construye el servicio con todo lo que Complete necesita, usando
// los mismos repositorios que el arranque real.
func fullDeps(t *testing.T, hasher ports.SecretHasher) (*apponboarding.Service, *rig) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "complete.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	if hasher == nil {
		hasher = security.PINHasher{}
	}
	tariffs := sqlite.NewTariffRepo(db)
	hoursRepo := sqlite.NewHoursRepo(db)
	svc := apponboarding.New(apponboarding.Deps{
		Installation: sqlite.NewInstallationRepo(db),
		Onboarding:   sqlite.NewOnboardingRepo(db),
		Profile:      sqlite.NewProfileRepo(db),
		Tariffs:      tariffs,
		Types:        sqlite.NewVehicleTypeRepo(db),
		Hours:        hoursRepo,
		Settings:     sqlite.NewSettingsRepo(db),
		Hasher:       hasher,
		Audit:        sqlite.NewAuditWriter(db),
		Tx:           sqlite.NewTxManager(db),
		Clock:        fixedClock{now: time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)},
	})
	return svc, &rig{tariffs: tariffs, hours: hoursRepo, db: db}
}

func validInput() apponboarding.CompleteInput {
	return apponboarding.CompleteInput{
		Name: "Estacionamiento Central", Document: "20123456789",
		Country: "PE", Timezone: "America/Lima", Currency: "PEN", MinorDigits: 2,
		HoursPreset:   apponboarding.HoursAlways,
		VehicleTypeID: 1, TariffName: "Por hora", PriceMinor: 500,
		Operator: "admin",
	}
}

func TestCompletarDejaLaInstalacionLista(t *testing.T) {
	ctx := context.Background()
	svc, r := fullDeps(t, nil)

	res, err := svc.Complete(ctx, validInput())
	if err != nil {
		t.Fatalf("completar: %v", err)
	}
	if res.AlreadyDone || res.SchemeID == 0 || res.VersionID == 0 {
		t.Fatalf("resultado: %+v", res)
	}
	// Las cinco plantilla deben quedar retiradas, borradas o archivadas. El
	// camino exacto depende de si el borrado físico procede; lo que importa es
	// que ninguna siga ofreciéndose al registrar un ingreso.
	if len(res.DeletedSchemes)+len(res.ArchivedSchemes) != 5 {
		t.Fatalf("plantilla retirada: %+v", res)
	}

	st, err := svc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Required || !st.Done {
		t.Fatalf("tras completar: %+v", st)
	}
	if st.Currency != "PEN" || st.MinorDigits != 2 || st.Timezone != "America/Lima" || st.Country != "PE" {
		t.Fatalf("perfil guardado: %+v", st)
	}

	schemes, err := r.tariffs.ListAllSchemes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var active int
	for _, sc := range schemes {
		if sc.Active && !sc.Archived {
			active++
			if sc.ID != res.SchemeID {
				t.Fatalf("quedó otro esquema activo: %+v", sc)
			}
		}
	}
	if active != 1 {
		t.Fatalf("esquemas activos = %d, se esperaba 1", active)
	}

	// La tarifa creada debe tener versión publicada con su tramo.
	v, err := r.tariffs.LatestVersion(ctx, res.SchemeID)
	if err != nil {
		t.Fatalf("la tarifa debe ser utilizable de inmediato: %v", err)
	}
	if len(v.Tiers) != 1 || v.Tiers[0].PriceMinor != 500 || v.Tiers[0].Order != 1 {
		t.Fatalf("tramos publicados: %+v", v.Tiers)
	}
}

func TestCompletarEsIdempotente(t *testing.T) {
	ctx := context.Background()
	svc, r := fullDeps(t, nil)

	first, err := svc.Complete(ctx, validInput())
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Complete(ctx, validInput())
	if err != nil {
		t.Fatalf("segundo intento: %v", err)
	}
	if !second.AlreadyDone || second.SchemeID != 0 {
		t.Fatalf("el reintento no debe crear otra tarifa: %+v", second)
	}
	schemes, err := r.tariffs.ListAllSchemes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var active int
	for _, sc := range schemes {
		if sc.Active && !sc.Archived {
			active++
		}
	}
	if active != 1 || first.SchemeID == 0 {
		t.Fatalf("tras el reintento: %d esquemas activos", active)
	}
}

func TestValidacionNoEscribeNada(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name   string
		mutate func(*apponboarding.CompleteInput)
		want   error
	}{
		{"sin nombre", func(i *apponboarding.CompleteInput) { i.Name = "  " }, domain.ErrOnboardingNameRequired},
		{"país desconocido", func(i *apponboarding.CompleteInput) { i.Country = "ZZ" }, domain.ErrOnboardingCountryUnknown},
		{"divisa de otro país", func(i *apponboarding.CompleteInput) { i.Currency = "USD" }, domain.ErrOnboardingCurrencyMismatch},
		{"decimales que no corresponden", func(i *apponboarding.CompleteInput) { i.MinorDigits = 0 }, domain.ErrOnboardingCurrencyMismatch},
		{"zona inexistente", func(i *apponboarding.CompleteInput) { i.Timezone = "Marte/Olympus" }, domain.ErrOnboardingTimezone},
		{"horario desconocido", func(i *apponboarding.CompleteInput) { i.HoursPreset = "otro" }, domain.ErrOnboardingHoursInvalid},
		{"tipo inexistente", func(i *apponboarding.CompleteInput) { i.VehicleTypeID = 999 }, domain.ErrOnboardingTypeInvalid},
		{"precio cero", func(i *apponboarding.CompleteInput) { i.PriceMinor = 0 }, domain.ErrOnboardingTariffInvalid},
		{"pin corto", func(i *apponboarding.CompleteInput) { i.PIN = "12" }, domain.ErrOnboardingPINInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, _ := fullDeps(t, nil)
			in := validInput()
			c.mutate(&in)
			if _, err := svc.Complete(ctx, in); !errors.Is(err, c.want) {
				t.Fatalf("error = %v, se esperaba %v", err, c.want)
			}
			st, err := svc.Status(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !st.Required || st.Currency != "USD" || st.Timezone != "UTC" {
				t.Fatalf("un rechazo no debe escribir nada: %+v", st)
			}
		})
	}
}

func TestHorarioEntreSemana(t *testing.T) {
	ctx := context.Background()
	svc, r := fullDeps(t, nil)
	in := validInput()
	in.HoursPreset = apponboarding.HoursWeekday
	if _, err := svc.Complete(ctx, in); err != nil {
		t.Fatal(err)
	}
	days, err := r.hours.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 7 {
		t.Fatalf("días = %d", len(days))
	}
	for _, d := range days {
		if d.Weekday == 0 {
			if !d.Closed {
				t.Fatal("el domingo debía quedar cerrado")
			}
			continue
		}
		if d.OpenLocal != "08:00" || d.CloseLocal != "20:00" || d.Closed || d.AlwaysOpen {
			t.Fatalf("día %d: %+v", d.Weekday, d)
		}
	}
}

func TestPinQuedaConfigurado(t *testing.T) {
	ctx := context.Background()
	svc, r := fullDeps(t, nil)
	in := validInput()
	in.PIN = "4821"
	res, err := svc.Complete(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if !res.PINConfigured {
		t.Fatal("el PIN debía quedar configurado")
	}
	hash, err := sqlite.NewSettingsRepo(r.db).AdminPINHash(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if hash == "" || hash == "4821" {
		t.Fatal("el PIN debe guardarse hasheado, nunca en claro")
	}
	if !(security.PINHasher{}).Verify(hash, "4821") {
		t.Fatal("el hash guardado debe verificar con el PIN elegido")
	}
}

// failingHasher fuerza un fallo dentro de la transacción, después de haber
// escrito negocio, perfil, horario y tarifa. Demuestra el rollback.
type failingHasher struct{}

func (failingHasher) Hash(string) (string, error) { return "", errors.New("hash no disponible") }
func (failingHasher) Verify(string, string) bool  { return false }

func TestFalloEnTransaccionRevierteTodo(t *testing.T) {
	ctx := context.Background()
	svc, r := fullDeps(t, failingHasher{})
	in := validInput()
	in.PIN = "4821"

	if _, err := svc.Complete(ctx, in); err == nil {
		t.Fatal("el fallo del hash debía propagarse")
	}
	st, err := svc.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Required || st.Currency != "USD" || st.Timezone != "UTC" {
		t.Fatalf("la transacción no revirtió el perfil: %+v", st)
	}
	schemes, err := r.tariffs.ListAllSchemes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(schemes) != 5 {
		t.Fatalf("la transacción no revirtió las tarifas: %d esquemas", len(schemes))
	}
	for _, sc := range schemes {
		if !sc.Active || sc.Archived {
			t.Fatalf("una plantilla quedó retirada tras el rollback: %+v", sc)
		}
	}
}
