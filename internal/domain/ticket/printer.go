package ticket

import (
	"errors"
	"strings"
	"time"
)

var ErrOutcomeInvalid = errors.New("el resultado de la impresión no es válido")

type Outcome string

const (
	OutcomeConfirmed   Outcome = "CONFIRMADA"
	OutcomeFailed      Outcome = "FALLO"
	OutcomeUnconfirmed Outcome = "SIN_CONFIRMAR"
)

func ParseOutcome(s string) (Outcome, bool) {
	switch Outcome(strings.ToUpper(strings.TrimSpace(s))) {
	case OutcomeConfirmed:
		return OutcomeConfirmed, true
	case OutcomeFailed:
		return OutcomeFailed, true
	case OutcomeUnconfirmed:
		return OutcomeUnconfirmed, true
	default:
		return "", false
	}
}

func (o Outcome) Label() string {
	switch o {
	case OutcomeConfirmed:
		return "Confirmada por el operador"
	case OutcomeFailed:
		return "No salió el papel"
	default:
		return "Sin confirmar"
	}
}

// Printer es una impresora real instalada en el equipo. Se lee del sistema
// operativo: nunca se inventa una lista.
type Printer struct {
	Name    string
	Default bool
	Shared  bool
	Offline bool
}

// PrintResult es la constancia de qué pasó con una impresión concreta.
type PrintResult struct {
	ID         int64
	PrintID    int64
	Outcome    Outcome
	Printer    string
	Detail     string
	Operator   string
	RecordedAt time.Time
}
