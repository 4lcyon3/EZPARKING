// Package blacklist modela el registro de placas restringidas.
// El motivo siempre acompaña a la placa: es el dato que el trabajador verá
// al registrar un ingreso (§3.5) y la razón por la que se aplicó la advertencia.
package blacklist

import "time"

type Entry struct {
	ID        int64
	Plate     string
	Reason    string
	CreatedAt time.Time
	Active    bool
}
