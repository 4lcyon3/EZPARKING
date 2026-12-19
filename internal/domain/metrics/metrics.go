// Package metrics define los agregados del panel y de los reportes.
// Los rangos se resuelven en la zona horaria del establecimiento: el "día"
// del negocio es el día local, no el día UTC.
package metrics

import (
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
)

type RangeCode string

const (
	RangeToday RangeCode = "today"
	Range7D    RangeCode = "7d"
	Range30D   RangeCode = "30d"
	RangeMonth RangeCode = "month"
)

func (c RangeCode) Valid() bool {
	return c == RangeToday || c == Range7D || c == Range30D || c == RangeMonth
}

// Resolve devuelve los bordes [from, to) del rango en la zona local.
// `to` es siempre el instante actual: el panel refleja lo ocurrido hasta ahora.
func Resolve(code RangeCode, now time.Time, loc *time.Location) (time.Time, time.Time, error) {
	if !code.Valid() {
		return time.Time{}, time.Time{}, domain.ErrInvalidRange
	}
	local := now.In(loc)
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)

	var from time.Time
	switch code {
	case RangeToday:
		from = midnight
	case Range7D:
		from = midnight.AddDate(0, 0, -6)
	case Range30D:
		from = midnight.AddDate(0, 0, -29)
	case RangeMonth:
		from = time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)
	}
	return from, now, nil
}

type MoneyTotals struct {
	GrossMinor     int64 // cobros activos
	ReversalsMinor int64 // anulaciones, en positivo
	PenaltiesMinor int64 // penalidades dentro de cobros activos
	ChargesCount   int
}

func (m MoneyTotals) NetMinor() int64 { return m.GrossMinor - m.ReversalsMinor }

type Summary struct {
	InsideNow int
	Exited    int
	Thefts    int
	Money     MoneyTotals
	Currency  string
	Digits    int
	From, To  time.Time
	RangeCode RangeCode
}

// Point es un bucket de la serie temporal del gráfico.
type Point struct {
	Label    string
	NetMinor int64
	Charges  int
}

type Overview struct {
	Summary Summary
	Series  []Point
}
