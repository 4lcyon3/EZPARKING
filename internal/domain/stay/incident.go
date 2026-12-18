package stay

import "time"

// DeriveIncident calcula la incidencia visible sin escribirla en la base.
//
// Las incidencias de hechos reales (fuga, retiro) se persisten al ocurrir.
// Las temporales se derivan al leer: dependen del reloj, no de un suceso, y
// persistirlas obligaría a un proceso periódico que el MVP no necesita.
//
// Una tarifa por unidad no tiene cobertura contratada: en ese caso
// CoverageUntil == EntryAt y nunca se marca periodo vencido.
func DeriveIncident(s *Stay, now time.Time) Incident {
	// Si ya hay una incidencia persistente (distinta de NINGUNA y no vacía), se respeta.
	if s.Incident != "" && s.Incident != IncidentNone {
		return s.Incident
	}
	// Si no hay incidencia persistente, se deriva de las condiciones actuales.
	if s.Occupancy == OccupancyInside &&
		s.CoverageUntil.After(s.EntryAt) &&
		now.After(s.CoverageUntil) {
		return IncidentPeriodExpired
	}
	return IncidentNone
}
