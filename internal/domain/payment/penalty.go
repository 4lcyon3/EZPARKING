package payment

import "github.com/4lcyon3/ezparking/internal/domain/money"

// Penalty es una penalidad del catálogo configurable por el administrador.
// Al aplicarse a un cobro se congela su nombre y su importe (§3.4).
type Penalty struct {
	ID          int64
	Name        string
	Description string
	AmountMinor money.Amount
	Active      bool
}
