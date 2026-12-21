package tariff

// Draft es una propuesta de tarifa que aún no se ha publicado.
// El editor la construye, la valida y la previsualiza sin escribir nada.
type Draft struct {
	SchemeID       int64 // 0 = esquema nuevo
	Name           string
	VehicleTypeID  int64 // 0 = aplica a todos los tipos
	Unit           SchemeUnit
	AllowsQuantity bool
	Tiers          []Tier
}

// SameTiers compara los tramos ignorando identificadores: si el contenido no
// cambió, no tiene sentido publicar una versión nueva.
func SameTiers(a, b []Tier) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := a[i], b[i]
		if x.Kind != y.Kind || x.LimitMode != y.LimitMode ||
			x.LimitMinutes != y.LimitMinutes || x.LimitClockLocal != y.LimitClockLocal ||
			x.ForceNextDay != y.ForceNextDay || x.Repeat != y.Repeat ||
			x.UnitMinutes != y.UnitMinutes || x.PriceMinor != y.PriceMinor ||
			x.Fraction != y.Fraction {
			return false
		}
	}
	return true
}

// NormalizeTiers rellena los valores por defecto que la persistencia exige y
// fija el orden secuencial. La política de fracción solo aplica a tramos
// recurrentes; en un bloque es irrelevante, pero la columna es NOT NULL.
// Se aplica ANTES de comparar con la versión vigente: si no, un draft sin
// fracción explícita parecería distinto de la versión guardada y publicaría
// una versión nueva en cada guardado.
func NormalizeTiers(tiers []Tier) []Tier {
	out := make([]Tier, len(tiers))
	for i, t := range tiers {
		if t.Fraction == "" {
			t.Fraction = FractionStarted
		}
		t.Order = i + 1
		out[i] = t
	}
	return out
}
