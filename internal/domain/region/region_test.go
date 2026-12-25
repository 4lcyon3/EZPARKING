package region_test

import (
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/region"
)

func TestCatalogoEsCoherente(t *testing.T) {
	if len(region.Catalog) == 0 {
		t.Fatal("el catálogo no puede estar vacío")
	}
	countries := map[string]bool{}
	for _, r := range region.Catalog {
		if countries[r.Country] {
			t.Fatalf("país repetido: %s", r.Country)
		}
		countries[r.Country] = true

		if len(r.Country) != 2 {
			t.Fatalf("%s: el código de país debe tener 2 letras", r.Country)
		}
		if len(r.Currency) != 3 {
			t.Fatalf("%s: la divisa debe tener 3 letras (%s)", r.Country, r.Currency)
		}
		if r.MinorDigits != 0 && r.MinorDigits != 2 && r.MinorDigits != 3 {
			t.Fatalf("%s: decimales %d no permitidos por la base", r.Country, r.MinorDigits)
		}
		if r.Name == "" || len(r.Timezones) == 0 {
			t.Fatalf("%s: región incompleta", r.Country)
		}
		for _, tz := range r.Timezones {
			if _, err := time.LoadLocation(tz); err != nil {
				t.Fatalf("%s: zona inválida %q: %v", r.Country, tz, err)
			}
		}
	}
}

func TestDivisasSinSubunidad(t *testing.T) {
	for _, code := range []string{"CL", "PY"} {
		r, ok := region.ByCountry(code)
		if !ok {
			t.Fatalf("falta %s en el catálogo", code)
		}
		if r.MinorDigits != 0 {
			t.Fatalf("%s usa %d decimales, se esperaban 0", code, r.MinorDigits)
		}
	}
	pe, _ := region.ByCountry("PE")
	if pe.Currency != "PEN" || pe.MinorDigits != 2 {
		t.Fatalf("Perú: %+v", pe)
	}
}

func TestBusquedaPorPaisYZona(t *testing.T) {
	if _, ok := region.ByCountry(" pe "); !ok {
		t.Fatal("la búsqueda por país debe tolerar espacios y minúsculas")
	}
	r, ok := region.ForTimezone("America/Lima")
	if !ok || r.Country != "PE" {
		t.Fatalf("zona Lima: %+v (%v)", r, ok)
	}
	if _, ok := region.ForTimezone("Local"); ok {
		t.Fatal(`"Local" no es una zona IANA y no debe reconocerla`)
	}
	if region.DefaultTimezone("MX") != "America/Mexico_City" {
		t.Fatal("la zona propuesta debe ser la principal del país")
	}
	if region.DefaultTimezone("ZZ") != "" {
		t.Fatal("un país desconocido no debe inventar zona")
	}
}

func TestSugerenciaDetectada(t *testing.T) {
	s := region.Suggest("America/Bogota", -300)
	if !s.Detected {
		t.Fatal("una zona del catálogo debe detectarse")
	}
	if s.Country != "CO" || s.Currency != "COP" || s.MinorDigits != 2 {
		t.Fatalf("sugerencia: %+v", s)
	}
	if s.Timezone != "America/Bogota" {
		t.Fatalf("debe conservar la zona exacta del sistema: %q", s.Timezone)
	}
}

// El caso de Windows: el sistema no expone un nombre IANA. No se propone país
// ni divisa, pero se acercan los candidatos por desplazamiento.
func TestSugerenciaNoInventaCuandoNoDetecta(t *testing.T) {
	s := region.Suggest("Local", -300)
	if s.Detected {
		t.Fatal(`"Local" no puede darse por detectado`)
	}
	if s.Country != "" || s.Currency != "" || s.Timezone != "" {
		t.Fatalf("sin detección no debe proponer país ni divisa: %+v", s)
	}
	if len(s.Candidates) == 0 {
		t.Fatal("con desplazamiento -300 deben aparecer candidatos")
	}
	found := false
	for _, c := range s.Candidates {
		if c == "PE" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Perú debería estar entre los candidatos: %+v", s.Candidates)
	}
}

func TestSugerenciaConDesplazamientoDesconocido(t *testing.T) {
	s := region.Suggest("Local", 999)
	if s.Detected || len(s.Candidates) != 0 {
		t.Fatalf("un desplazamiento imposible no debe sugerir nada: %+v", s)
	}
}
