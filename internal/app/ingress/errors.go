package ingress

import "fmt"

// BlacklistWarning no es un fallo: es una advertencia que la interfaz debe
// mostrar al trabajador con su motivo, ofreciendo confirmar o cancelar (§3.5).
type BlacklistWarning struct {
	Plate  string
	Reason string
}

func (e *BlacklistWarning) Error() string {
	return fmt.Sprintf("vehículo restringido: la placa %s está en la lista negra (%s)", e.Plate, e.Reason)
}
