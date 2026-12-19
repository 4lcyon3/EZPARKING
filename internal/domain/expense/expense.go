// Package expense modela los gastos del establecimiento.
// Un egreso nunca se borra: se anula con motivo y deja de contar en el balance.
package expense

import (
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/money"
)

type Category struct {
	ID     int64
	Name   string
	Active bool
}

type Expense struct {
	ID           int64
	Concept      string
	CategoryID   int64
	CategoryName string
	AmountMinor  money.Amount
	Currency     money.CurrencyCode
	At           time.Time
	Notes        string
	Operator     string
	Voided       bool
	VoidReason   string
}

type Filter struct {
	Query         string
	CategoryID    int64
	From, To      *time.Time
	IncludeVoided bool
	Limit, Offset int
}

type Page struct {
	Items []Expense
	Total int
	// SumMinor totaliza solo los egresos activos del filtro: es la cifra que
	// el administrador compara con la facturación del periodo.
	SumMinor money.Amount
	// Currency y Digits acompañan a los importes para que la interfaz no
	// tenga que adivinar cómo formatearlos.
	Currency string
	Digits   int
}
