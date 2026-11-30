// Package money define valores monetarios en unidades mínimas de divisa.
// Cero float64: todo el dinero viaja como int64.
package money

import "fmt"

// Amount es una cantidad monetaria en unidades mínimas (céntimos, sen, fils…).
type Amount int64

// CurrencyCode es el código ISO 4217 de una divisa (3 letras mayúsculas).
type CurrencyCode string

func (c CurrencyCode) Valid() bool {
	if len(c) != 3 {
		return false
	}
	for _, r := range c {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

// Pair combina un importe con su divisa. Se usa en fronteras (UI, exportación).
type Pair struct {
	Amount   Amount
	Currency CurrencyCode
}

func (p Pair) String() string { return fmt.Sprintf("%d %s", p.Amount, p.Currency) }

// Add suma dos importes de la misma divisa. Si difieren, entra en pánico:
// es un error de programación, no un error de dominio.
func Add(a, b Pair) Pair {
	if a.Currency != b.Currency {
		panic("money: sumar divisas distintas es un error de programación")
	}
	return Pair{Amount: a.Amount + b.Amount, Currency: a.Currency}
}
