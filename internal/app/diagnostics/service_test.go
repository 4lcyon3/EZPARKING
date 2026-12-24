package diagnostics_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	appdiagnostics "github.com/4lcyon3/ezparking/internal/app/diagnostics"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/logging"
)

var base = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

// memSupport guarda en memoria: las pruebas no escriben en la carpeta real ni
// abren programas del sistema. Registra las aperturas para poder verificarlas.
type memSupport struct {
	files    map[string][]byte
	order    []string
	opened   []string
	dirs     int
	failSave bool
}

func newMemSupport() *memSupport { return &memSupport{files: map[string][]byte{}} }

func (m *memSupport) Dir() string { return "/tmp/soporte" }

func (m *memSupport) Save(name string, data []byte) (string, error) {
	if m.failSave {
		return "", errors.New("disco lleno")
	}
	if _, exists := m.files[name]; !exists {
		m.order = append(m.order, name)
	}
	m.files[name] = data
	return "/tmp/soporte/" + name, nil
}

func (m *memSupport) List() ([]ports.SupportPackage, error) {
	out := make([]ports.SupportPackage, 0, len(m.order))
	for i := len(m.order) - 1; i >= 0; i-- {
		n := m.order[i]
		out = append(out, ports.SupportPackage{
			Name: n, Path: "/tmp/soporte/" + n,
			SizeBytes: int64(len(m.files[n])), CreatedAt: base,
		})
	}
	return out, nil
}

func (m *memSupport) Remove(name string) error {
	if _, ok := m.files[name]; !ok {
		return errors.New("no existe")
	}
	delete(m.files, name)
	for i, n := range m.order {
		if n == name {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	return nil
}

func (m *memSupport) Open(path string) error {
	m.opened = append(m.opened, path)
	return nil
}

func (m *memSupport) OpenDir() error {
	m.dirs++
	return nil
}

func (m *memSupport) OpenURL(url string) error {
	m.opened = append(m.opened, url)
	return nil
}

type fakeDirectory struct {
	contact ports.SupportContact
	err     error
}

func (f fakeDirectory) Fetch(context.Context) (ports.SupportContact, error) {
	return f.contact, f.err
}

// withDirectory instala el directorio y lo restaura: es estado de paquete y no
// debe contaminar otras pruebas.
func withDirectory(t *testing.T, d appdiagnostics.DirectorySource) {
	t.Helper()
	appdiagnostics.SetDirectorySource(d)
	t.Cleanup(func() { appdiagnostics.SetDirectorySource(nil) })
}

func setup(t *testing.T) (*appdiagnostics.Service, *logging.Logger, *memSupport) {
	t.Helper()
	l, err := logging.New(t.TempDir(), logging.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	withDirectory(t, nil)
	sup := newMemSupport()
	svc := appdiagnostics.New(appdiagnostics.Deps{
		Logs: l, Support: sup, Version: "0.1.0", Vendor: "GeneSYS",
		Clock: fixedClock{now: base},
	})
	return svc, l, sup
}

func TestReporteIncluyeLaNotaDelOperador(t *testing.T) {
	ctx := context.Background()
	svc, l, sup := setup(t)

	l.Write(ports.LogEntry{At: base.Add(-time.Minute), Level: "INFO", Source: "backend", Message: "arranque"})
	svc.ReportClient(ctx, "error", "ui", "INTERNAL", "fallo no previsto")

	res, err := svc.Export(ctx, "Intentaba cobrar y no me dejó", 200, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.Filename, "ezparking-soporte-") || !strings.HasSuffix(res.Filename, ".txt") {
		t.Fatalf("nombre del reporte: %s", res.Filename)
	}
	if res.Entries != 2 {
		t.Fatalf("entradas = %d, se esperaban 2", res.Entries)
	}

	text := string(sup.files[res.Filename])
	for _, want := range []string{
		"reporte de soporte", "Intentaba cobrar y no me dejó", "0.1.0", "GeneSYS",
		"INTERNAL", "no incluye cobros", "REGISTRO TÉCNICO",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("el reporte no contiene %q", want)
		}
	}
	// La nota va antes del registro: quien lo recibe lee primero el contexto.
	if strings.Index(text, "Intentaba cobrar") > strings.Index(text, "REGISTRO TÉCNICO") {
		t.Fatal("la descripción debe ir antes del registro técnico")
	}

	list, err := svc.Packages(ctx)
	if err != nil || len(list) != 1 || list[0].Name != res.Filename {
		t.Fatalf("historial: %+v (%v)", list, err)
	}
}

func TestSinNotaSeDeclaraExplicitamente(t *testing.T) {
	ctx := context.Background()
	svc, _, sup := setup(t)
	res, err := svc.Export(ctx, "   ", 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sup.files[res.Filename]), "(no se escribió una descripción)") {
		t.Fatal("un reporte sin descripción debe decirlo, no quedar ambiguo")
	}
}

func TestNotaSeRecortaAlMaximo(t *testing.T) {
	ctx := context.Background()
	svc, _, sup := setup(t)
	long := strings.Repeat("a", appdiagnostics.MaxNoteLen+500)
	res, err := svc.Export(ctx, long, 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	text := string(sup.files[res.Filename])
	if strings.Contains(text, strings.Repeat("a", appdiagnostics.MaxNoteLen+1)) {
		t.Fatal("la nota debe recortarse al máximo declarado")
	}
}

// Los mensajes que pueden llevar una placa se sustituyen: el diagnóstico no
// necesita el dato del cliente para entender el fallo.
func TestMensajeConIdentificadorSeOmite(t *testing.T) {
	ctx := context.Background()
	svc, l, sup := setup(t)
	l.Write(ports.LogEntry{
		At: base, Level: "WARN", Source: "backend", Code: "BLACKLIST",
		Message: "la placa ABC123 está en lista negra: deuda pendiente",
	})

	rows, err := svc.Entries(ctx, "", "", 10)
	if err != nil || len(rows) != 1 {
		t.Fatalf("entradas: %+v (%v)", rows, err)
	}
	if strings.Contains(rows[0].Message, "ABC123") {
		t.Fatalf("el identificador no debe viajar: %q", rows[0].Message)
	}

	res, err := svc.Export(ctx, "no me deja entrar", 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sup.files[res.Filename]), "ABC123") {
		t.Fatal("el reporte no debe contener la placa")
	}
}

func TestReportClientNormalizaNivelYOrigen(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setup(t)
	svc.ReportClient(ctx, "", "", "", "fallo sin clasificar")
	svc.ReportClient(ctx, "warn", "backend", "X", "aviso explícito")

	rows, err := svc.Entries(ctx, "", "", 10)
	if err != nil || len(rows) != 2 {
		t.Fatalf("entradas: %+v (%v)", rows, err)
	}
	var unclassified, explicit int
	for _, e := range rows {
		switch e.Message {
		case "fallo sin clasificar":
			unclassified++
			if e.Level != "ERROR" || e.Source != "ui" {
				t.Fatalf("valores por defecto: %+v", e)
			}
		case "aviso explícito":
			explicit++
			if e.Level != "WARN" || e.Source != "backend" {
				t.Fatalf("valores explícitos: %+v", e)
			}
		}
	}
	if unclassified != 1 || explicit != 1 {
		t.Fatalf("recuentos: sin clasificar=%d explícito=%d", unclassified, explicit)
	}
}

func TestEliminarReporte(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setup(t)
	res, err := svc.Export(ctx, "fallo", 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RemovePackage(ctx, res.Filename, "admin"); err != nil {
		t.Fatal(err)
	}
	list, _ := svc.Packages(ctx)
	if len(list) != 0 {
		t.Fatalf("quedaron %d reportes tras eliminar", len(list))
	}
	if err := svc.RemovePackage(ctx, "no-existe.txt", "admin"); err == nil {
		t.Fatal("eliminar algo inexistente debe informar el fallo")
	}
}

func TestExportPropagaFalloAlGuardar(t *testing.T) {
	ctx := context.Background()
	svc, _, sup := setup(t)
	sup.failSave = true
	if _, err := svc.Export(ctx, "fallo", 100, "admin"); err == nil {
		t.Fatal("si no se puede guardar, no debe declararse éxito")
	}
	list, _ := svc.Packages(ctx)
	if len(list) != 0 {
		t.Fatal("un guardado fallido no debe dejar rastro en el historial")
	}
}

// Los datos remotos acaban en un href mailto:/tel:. Una respuesta manipulada no
// puede inyectar otro esquema ni texto de control.
func TestContactoValidaLosDatosRemotos(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name      string
		in        ports.SupportContact
		wantEmail string
		wantPhone string
	}{
		{
			name:      "validos",
			in:        ports.SupportContact{Email: "soporte@dominio.com", Phone: "+51 999 999 999"},
			wantEmail: "soporte@dominio.com", wantPhone: "+51 999 999 999",
		},
		{
			name:      "esquema inyectado en correo",
			in:        ports.SupportContact{Email: "mailto:evil@x.com", Phone: "+51 999 999 999"},
			wantPhone: "+51 999 999 999",
		},
		{
			name: "correo sin dominio",
			in:   ports.SupportContact{Email: "alguien@localhost"},
		},
		{
			name:      "telefono con letras",
			in:        ports.SupportContact{Email: "soporte@dominio.com", Phone: "javascript:alert(1)"},
			wantEmail: "soporte@dominio.com",
		},
		{
			name: "telefono demasiado corto",
			in:   ports.SupportContact{Phone: "12345"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, _, _ := setup(t)
			withDirectory(t, fakeDirectory{contact: c.in})
			got := svc.Contact(ctx)
			if got.Email != c.wantEmail {
				t.Fatalf("correo = %q, se esperaba %q", got.Email, c.wantEmail)
			}
			if got.Phone != c.wantPhone {
				t.Fatalf("teléfono = %q, se esperaba %q", got.Phone, c.wantPhone)
			}
			wantHas := c.wantEmail != "" || c.wantPhone != ""
			if got.HasContacts != wantHas {
				t.Fatalf("HasContacts = %v, se esperaba %v", got.HasContacts, wantHas)
			}
		})
	}
}

func TestContactoLimpiaHorarioYProponeAvisoDeCopiaAntigua(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setup(t)
	withDirectory(t, fakeDirectory{contact: ports.SupportContact{
		Email: "soporte@dominio.com",
		Hours: "Lun\tVie\n" + strings.Repeat("x", 300),
		Stale: true,
	}})
	got := svc.Contact(ctx)
	if strings.ContainsAny(got.Hours, "\t\n") {
		t.Fatalf("el horario no debe traer caracteres de control: %q", got.Hours)
	}
	if len(got.Hours) > 120 {
		t.Fatalf("horario de %d caracteres, debe recortarse a 120", len(got.Hours))
	}
	if !got.Stale {
		t.Fatal("una copia antigua debe declararse como tal")
	}
}

func TestContactoSinDirectorioNoInventaDatos(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setup(t)
	got := svc.Contact(ctx)
	if got.HasContacts || got.Email != "" || got.Phone != "" {
		t.Fatalf("sin directorio no debe haber contactos: %+v", got)
	}
	// La página es una constante pública: se declara disponible solo si existe,
	// y si existe debe ser https.
	if got.HasPage != (got.PageURL != "") {
		t.Fatalf("HasPage incoherente con PageURL: %+v", got)
	}
	if got.HasPage && !strings.HasPrefix(got.PageURL, "https://") {
		t.Fatalf("la página de soporte debe ser https: %q", got.PageURL)
	}
}

func TestContactoToleranteAFalloDeRed(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setup(t)
	withDirectory(t, fakeDirectory{err: errors.New("sin red")})
	got := svc.Contact(ctx)
	if got.HasContacts {
		t.Fatal("un fallo de lectura no debe inventar contactos")
	}
}

func TestAbrirCarpetasYReporte(t *testing.T) {
	ctx := context.Background()
	svc, _, sup := setup(t)
	res, err := svc.Export(ctx, "fallo", 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.OpenPackage(ctx, res.Path); err != nil {
		t.Fatal(err)
	}
	if err := svc.OpenFolder(ctx); err != nil {
		t.Fatal(err)
	}
	if err := svc.OpenLogsFolder(ctx); err != nil {
		t.Fatal(err)
	}
	if len(sup.opened) != 2 || sup.dirs != 1 {
		t.Fatalf("aperturas = %+v, carpetas = %d", sup.opened, sup.dirs)
	}
}

func TestOverviewResumeNiveles(t *testing.T) {
	ctx := context.Background()
	svc, l, _ := setup(t)
	l.Write(ports.LogEntry{At: base.Add(-3 * time.Minute), Level: "ERROR", Source: "backend", Message: "fallo"})
	l.Write(ports.LogEntry{At: base.Add(-2 * time.Minute), Level: "WARN", Source: "backup", Message: "antiguo"})
	l.Write(ports.LogEntry{At: base.Add(-time.Minute), Level: "INFO", Source: "backend", Message: "ok"})

	// Installation es nil a propósito: el informe debe abrir sin perfil.
	ov, err := svc.Overview(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ov.Counts["ERROR"] != 1 || ov.Counts["WARN"] != 1 || ov.Counts["INFO"] != 1 {
		t.Fatalf("conteos: %+v", ov.Counts)
	}
	if ov.Version != "0.1.0" || ov.Vendor != "GeneSYS" || ov.TotalBytes <= 0 || len(ov.Files) == 0 {
		t.Fatalf("resumen: %+v", ov)
	}
	if ov.Timezone != "" {
		t.Fatalf("sin perfil la zona debe quedar vacía: %q", ov.Timezone)
	}
}

// Sin logger la aplicación sigue funcionando: bootstrap puede fallar al
// crearlo y el informe debe generarse vacío, no romper.
func TestSinLoggerNoRompe(t *testing.T) {
	ctx := context.Background()
	var noLogger *logging.Logger
	withDirectory(t, nil)
	sup := newMemSupport()
	svc := appdiagnostics.New(appdiagnostics.Deps{
		Logs: noLogger, Support: sup, Version: "0.1.0", Clock: fixedClock{now: base},
	})

	svc.ReportClient(ctx, "error", "ui", "X", "sin registro")

	ov, err := svc.Overview(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ov.Dir != "" || ov.TotalBytes != 0 || len(ov.Files) != 0 {
		t.Fatalf("resumen sin logger: %+v", ov)
	}
	rows, err := svc.Entries(ctx, "", "", 10)
	if err != nil || len(rows) != 0 {
		t.Fatalf("entradas sin logger: %+v (%v)", rows, err)
	}
	res, err := svc.Export(ctx, "algo falló", 100, "admin")
	if err != nil {
		t.Fatal(err)
	}
	text := string(sup.files[res.Filename])
	if res.Entries != 0 || !strings.Contains(text, "(sin mensajes registrados)") {
		t.Fatalf("el reporte debe generarse aunque no haya registro: %+v", res)
	}
	if !strings.Contains(text, "algo falló") {
		t.Fatal("la descripción del operador debe sobrevivir aunque no haya registro")
	}
	// Sin carpeta de registro no hay nada que abrir, y no debe intentarse.
	if err := svc.OpenLogsFolder(ctx); err != nil {
		t.Fatal(err)
	}
	if len(sup.opened) != 0 {
		t.Fatalf("no debía abrirse nada: %+v", sup.opened)
	}
}
