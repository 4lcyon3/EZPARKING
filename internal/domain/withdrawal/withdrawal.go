// Package withdrawal modela la salida de un vehículo sin cobro.
// Nunca genera un movimiento de ingreso económico (§3.6, §11.4).
package withdrawal

import (
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/money"
)

type Reason string

const (
	ReasonTheft      Reason = "FUGA"
	ReasonAuthorized Reason = "AUTORIZADO"
	ReasonOther      Reason = "OTRO"
)

func (r Reason) Valid() bool {
	return r == ReasonTheft || r == ReasonAuthorized || r == ReasonOther
}

// Incident maps el motivo al estado de incidencia que verá la tabla.
func (r Reason) Incident() string {
	switch r {
	case ReasonTheft:
		return "FUGA"
	case ReasonAuthorized:
		return "RETIRO_AUTORIZADO"
	default:
		return "OTRO"
	}
}

type Withdrawal struct {
	ID                 int64
	StayID             int64
	Reason             Reason
	Description        string
	At                 time.Time
	EstimatedLossMinor money.Amount
	Operator           string
}
