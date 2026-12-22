package hours

import "time"

// Schedule es el horario semanal completo, indexado por time.Weekday
// (0=domingo .. 6=sábado), tal como lo guarda Configuración.
type Schedule [7]Day

// IsOpenAt indica si el establecimiento está abierto en el instante local t.
//
// Un turno que cruza la medianoche (cierre <= apertura) empieza el día D y
// termina el D+1, por eso un instante también está cubierto si cae en la cola
// del turno del día anterior. Consultar solo el día de t daría falsos
// "fuera de horario" en las primeras horas de la mañana.
func (s Schedule) IsOpenAt(t time.Time) bool {
	today := s[int(t.Weekday())]
	if today.AlwaysOpen {
		return true
	}
	if !today.Closed && sameDayCovers(today, t) {
		return true
	}
	return prevTailCovers(s[(int(t.Weekday())+6)%7], t)
}

// sameDayCovers evalúa la parte del turno que cae dentro del propio día de t.
func sameDayCovers(d Day, t time.Time) bool {
	open, ok1 := minutes(d.OpenLocal)
	closeM, ok2 := minutes(d.CloseLocal)
	if !ok1 || !ok2 {
		return true // horario mal formado: no se penaliza al vehículo
	}
	now := t.Hour()*60 + t.Minute()
	if closeM > open {
		return now >= open && now < closeM
	}
	return now >= open // la cola de la madrugada la aporta el día anterior
}

// prevTailCovers evalúa si t cae en la madrugada que prolonga el turno de ayer.
func prevTailCovers(d Day, t time.Time) bool {
	if d.Closed || d.AlwaysOpen {
		return false
	}
	open, ok1 := minutes(d.OpenLocal)
	closeM, ok2 := minutes(d.CloseLocal)
	if !ok1 || !ok2 || closeM > open {
		return false
	}
	return t.Hour()*60+t.Minute() < closeM
}
