package region

import (
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/money"
)

type Region struct {
	Country     string // ISO-3166 alfa-2
	Name        string
	Currency    money.CurrencyCode
	MinorDigits int
	Timezones   []string
}

var Catalog = []Region{
	{"PE", "Perú", "PEN", 2, []string{"America/Lima"}},
	{"CO", "Colombia", "COP", 2, []string{"America/Bogota"}},
	{"MX", "México", "MXN", 2, []string{"America/Mexico_City", "America/Cancun", "America/Tijuana"}},
	{"CL", "Chile", "CLP", 0, []string{"America/Santiago", "America/Punta_Arenas"}},
	{"AR", "Argentina", "ARS", 2, []string{"America/Argentina/Buenos_Aires"}},
	{"EC", "Ecuador", "USD", 2, []string{"America/Guayaquil"}},
	{"BO", "Bolivia", "BOB", 2, []string{"America/La_Paz"}},
	{"PY", "Paraguay", "PYG", 0, []string{"America/Asuncion"}},
	{"UY", "Uruguay", "UYU", 2, []string{"America/Montevideo"}},
	{"VE", "Venezuela", "VES", 2, []string{"America/Caracas"}},
	{"PA", "Panamá", "USD", 2, []string{"America/Panama"}},
	{"CR", "Costa Rica", "CRC", 2, []string{"America/Costa_Rica"}},
	{"GT", "Guatemala", "GTQ", 2, []string{"America/Guatemala"}},
	{"SV", "El Salvador", "USD", 2, []string{"America/El_Salvador"}},
	{"HN", "Honduras", "HNL", 2, []string{"America/Tegucigalpa"}},
	{"NI", "Nicaragua", "NIO", 2, []string{"America/Managua"}},
	{"DO", "República Dominicana", "DOP", 2, []string{"America/Santo_Domingo"}},
	{"CU", "Cuba", "CUP", 2, []string{"America/Havana"}},
	{"BR", "Brasil", "BRL", 2, []string{"America/Sao_Paulo", "America/Manaus"}},
	{"ES", "España", "EUR", 2, []string{"Europe/Madrid", "Atlantic/Canary"}},
	{"US", "Estados Unidos", "USD", 2, []string{"America/New_York", "America/Chicago", "America/Denver", "America/Los_Angeles"}},
}

func ByCountry(code string) (Region, bool) {
	code = strings.ToUpper(strings.TrimSpace(code))
	for _, r := range Catalog {
		if r.Country == code {
			return r, true
		}
	}
	return Region{}, false
}

func ForTimezone(tz string) (Region, bool) {
	tz = strings.TrimSpace(tz)
	if tz == "" {
		return Region{}, false
	}
	for _, r := range Catalog {
		for _, z := range r.Timezones {
			if z == tz {
				return r, true
			}
		}
	}
	return Region{}, false
}

// DefaultTimezone devuelve la zona que se propone para un país.
func DefaultTimezone(country string) string {
	if r, ok := ByCountry(country); ok && len(r.Timezones) > 0 {
		return r.Timezones[0]
	}
	return ""
}

type Suggestion struct {
	Detected bool

	Country     string
	Timezone    string
	Currency    money.CurrencyCode
	MinorDigits int

	SystemTimezone      string
	SystemOffsetMinutes int
	Candidates          []string
}

func Suggest(zoneName string, offsetMinutes int) Suggestion {
	out := Suggestion{
		SystemTimezone:      strings.TrimSpace(zoneName),
		SystemOffsetMinutes: offsetMinutes,
	}
	if r, ok := ForTimezone(out.SystemTimezone); ok {
		out.Detected = true
		out.Country = r.Country
		out.Timezone = out.SystemTimezone
		out.Currency = r.Currency
		out.MinorDigits = r.MinorDigits
		return out
	}
	out.Candidates = countriesAtOffset(offsetMinutes, time.Now())
	return out
}

func countriesAtOffset(offsetMinutes int, at time.Time) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 4)
	for _, r := range Catalog {
		for _, tz := range r.Timezones {
			loc, err := time.LoadLocation(tz)
			if err != nil {
				continue
			}
			_, off := at.In(loc).Zone()
			if off/60 == offsetMinutes && !seen[r.Country] {
				seen[r.Country] = true
				out = append(out, r.Country)
			}
			break
		}
	}
	return out
}
