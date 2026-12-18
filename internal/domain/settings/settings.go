// Package settings contiene los parámetros operativos configurables.
package settings

// ExitMode define si el cobro cierra la permanencia o si la salida física
// se registra aparte (decisión D3, configurable por el administrador).
type ExitMode string

const (
	ExitManual    ExitMode = "MANUAL"
	ExitAutomatic ExitMode = "AUTOMATICA"
)

func (m ExitMode) Valid() bool { return m == ExitManual || m == ExitAutomatic }

func ParseExitMode(raw string) ExitMode {
	if ExitMode(raw) == ExitAutomatic {
		return ExitAutomatic
	}
	return ExitManual
}
