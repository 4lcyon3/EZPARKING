package ingress

import "fmt"

// OutOfHoursWarning no es un fallo: es una advertencia que la interfaz debe
// mostrar antes de confirmar un ingreso fuera del horario del establecimiento.
// El trabajador puede aceptarla explícitamente; el registro queda marcado
// FUERA_HORARIO para su revisión. Espeja el contrato de BlacklistWarning.
type OutOfHoursWarning struct {
	AtLocal string // hora local del ingreso, legible
	DayName string // nombre del día de la semana
	Window  string // horario de ese día, o "Cerrado"
}

func (e *OutOfHoursWarning) Error() string {
	return fmt.Sprintf("El ingreso de %s (%s) está fuera del horario del establecimiento: %s",
		e.AtLocal, e.DayName, e.Window)
}
