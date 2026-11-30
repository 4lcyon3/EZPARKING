// Package payment modela cobros, penalidades y anulaciones.
package payment

import (
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/money"
)

type Kind string

const KindCharge Kind = "COBRO"
const KindReversal Kind = "ANULACION"

type Method struct {
	ID      int64
	Name    string
	IconKey string
	Active  bool
}

type PenaltyLine struct {
	PenaltyID    int64
	NameSnapshot string
	AmountMinor  money.Amount
}

// Charge representa un cobro confirmado. Se inserta en una sola transacción
// junto con sus líneas de penalidades y el log de auditoría.
type Charge struct {
	StayID         int64
	IdempotencyKey string
	CutoffAt       time.Time
	Currency       money.CurrencyCode
	TariffMinor    money.Amount
	Penalties      []PenaltyLine
	MethodID       int64
	Reference      string
	BreakdownJSON  string
	Operator       string
}

// Total devuelve tarifa + suma de penalidades.
func (c *Charge) Total() money.Amount {
	t := c.TariffMinor
	for _, p := range c.Penalties {
		t += p.AmountMinor
	}
	return t
}

// Reversal es la anulación de un cobro previo. El motivo es obligatorio.
type Reversal struct {
	ChargeID       int64
	IdempotencyKey string
	CutoffAt       time.Time
	Currency       money.CurrencyCode
	AmountMinor    money.Amount // negativo
	Reason         string
	Operator       string
}
