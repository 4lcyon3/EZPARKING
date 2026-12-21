// Package pricing calcula el importe de una estancia.
// Es una función pura: no lee el reloj del sistema, no consulta la base de
// datos y no depende de Wails. Recibe instantes y devuelve un desglose auditable.
package pricing

import (
	"errors"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
)

var (
	ErrEmptyTariff = errors.New("la tarifa no tiene tramos")
	ErrInvalidTier = errors.New("tramo de tarifa inválido")
	ErrNotTotal    = errors.New("la tarifa no cubre toda duración: el último tramo debe repetirse o ser recurrente")
	ErrBadClock    = errors.New("hora fija inválida: se esperaba HH:MM")
	ErrMissingTime = errors.New("faltan la hora de ingreso o la de corte")
)

type Input struct {
	EntryAt  time.Time
	CutoffAt time.Time
	Location *time.Location // zona del establecimiento; nil = UTC
	Quantity int            // unidades contratadas al ingresar (por defecto 1)
	Courtesy time.Duration  // minutos de cortesía opcionales; 0 = desactivado
	Tiers    []tariff.Tier
}

// Segment es una línea del desglose que se muestra al cobrar y se guarda
// junto al pago. Permite reconstruir el cálculo años después.
type Segment struct {
	Order       int
	Kind        tariff.TierKind
	From, To    time.Time
	Units       int
	UnitMinutes int
	AmountMinor int64
	Note        string
}

type Result struct {
	TotalMinor    int64
	CoverageUntil time.Time
	HasCoverage   bool
	Exceeded      bool
	FreeOfCharge  bool
	Stay          time.Duration
	Segments      []Segment
}

func Calculate(in Input) (Result, error) {
	if in.EntryAt.IsZero() || in.CutoffAt.IsZero() {
		return Result{}, ErrMissingTime
	}
	if in.CutoffAt.Before(in.EntryAt) {
		return Result{}, domain.ErrClockBackwards
	}
	tiers, err := normalize(in.Tiers)
	if err != nil {
		return Result{}, err
	}

	loc := in.Location
	if loc == nil {
		loc = time.UTC
	}
	qty := in.Quantity
	if qty < 1 {
		qty = 1
	}

	res := Result{Stay: in.CutoffAt.Sub(in.EntryAt)}
	res.CoverageUntil, res.HasCoverage, err = Coverage(in.EntryAt, tiers, qty, loc)
	if err != nil {
		return Result{}, err
	}
	res.Exceeded = res.HasCoverage && in.CutoffAt.After(res.CoverageUntil)

	// Cortesía: si la estancia no supera el margen, no se cobra nada.
	// Si lo supera, se cobra la estancia completa desde el ingreso.
	if in.Courtesy > 0 && res.Stay <= in.Courtesy {
		res.FreeOfCharge = true
		return res, nil
	}

	cursor := in.EntryAt
	for i, t := range tiers {
		if t.Kind == tariff.TierRecurring {
			if !in.CutoffAt.After(cursor) {
				break
			}
			seg := recurringSegment(t, cursor, in.CutoffAt, i+1)
			res.Segments = append(res.Segments, seg)
			res.TotalMinor += seg.AmountMinor
			break
		}

		n := 1
		if i == 0 {
			n = qty
		}
		end, err := blockEnd(cursor, t, n, loc)
		if err != nil {
			return Result{}, err
		}

		// El bloque se cobra COMPLETO aunque el vehículo salga antes.
		seg := Segment{
			Order: i + 1, Kind: t.Kind, From: cursor, To: end, Units: n,
			AmountMinor: t.PriceMinor * int64(n), Note: "bloque contratado",
		}
		if t.LimitMode == tariff.LimitDuration {
			seg.UnitMinutes = t.LimitMinutes
		}
		res.Segments = append(res.Segments, seg)
		res.TotalMinor += seg.AmountMinor
		cursor = end

		if !in.CutoffAt.After(cursor) {
			break
		}
		if i != len(tiers)-1 {
			continue
		}

		units, err := repeatUnits(cursor, in.CutoffAt, t, loc)
		if err != nil {
			return Result{}, err
		}
		if units > 0 {
			extra := Segment{
				Order: i + 2, Kind: t.Kind, From: cursor, To: in.CutoffAt, Units: units,
				AmountMinor: t.PriceMinor * int64(units), Note: "bloque adicional",
			}
			if t.LimitMode == tariff.LimitDuration {
				extra.UnitMinutes = t.LimitMinutes
			}
			res.Segments = append(res.Segments, extra)
			res.TotalMinor += extra.AmountMinor
		}
		break
	}
	return res, nil
}

// Coverage calcula hasta cuándo llega lo contratado. Las tarifas por unidad
// desde el minuto cero no tienen periodo contratado: devuelven hasCoverage=false.
func Coverage(entry time.Time, tiers []tariff.Tier, qty int, loc *time.Location) (time.Time, bool, error) {
	ordered, err := normalize(tiers)
	if err != nil {
		return time.Time{}, false, err
	}
	if qty < 1 {
		qty = 1
	}
	if loc == nil {
		loc = time.UTC
	}
	first := ordered[0]
	if first.Kind != tariff.TierBlock {
		return entry, false, nil
	}
	end, err := blockEnd(entry, first, qty, loc)
	return end, true, err
}

// repeatUnits cuenta los bloques iniciados tras la cobertura. En HORA_FIJA se
// cuentan OCURRENCIAS del reloj: dividir por la duración del primer bloque
// cobraría de más, porque ese primero suele ser parcial.
func repeatUnits(from, cutoff time.Time, t tariff.Tier, loc *time.Location) (int, error) {
	if t.LimitMode == tariff.LimitDuration {
		return ceilUnits(cutoff.Sub(from), time.Duration(t.LimitMinutes)*time.Minute), nil
	}
	units := 0
	cur := from
	for cur.Before(cutoff) {
		next, err := nextClock(cur, t.LimitClockLocal, false, loc)
		if err != nil {
			return 0, err
		}
		units++
		cur = next
		if units > 100000 {
			return 0, errors.New("estancia desproporcionada: revisa las fechas")
		}
	}
	return units, nil
}

func recurringSegment(t tariff.Tier, from, to time.Time, order int) Segment {
	d := to.Sub(from)
	unit := time.Duration(t.UnitMinutes) * time.Minute
	seg := Segment{Order: order, Kind: t.Kind, From: from, To: to,
		UnitMinutes: t.UnitMinutes, Note: "tiempo adicional"}

	if t.Fraction == tariff.FractionProportional {
		// Redondeo al céntimo más cercano con enteros. Cero float64.
		dSec := int64((d + time.Second - 1) / time.Second)
		uSec := int64(unit / time.Second)
		seg.AmountMinor = (t.PriceMinor*dSec + uSec/2) / uSec
		seg.Units = 1
		seg.Note = "tiempo adicional proporcional"
		return seg
	}
	seg.Units = ceilUnits(d, unit)
	seg.AmountMinor = t.PriceMinor * int64(seg.Units)
	return seg
}

// Validate expone las mismas reglas que aplica Calculate, para que el editor
// pueda rechazar una tarifa inválida antes de publicarla. Una sola fuente de
// verdad: si el motor acepta los tramos, el cobro podrá calcularse.
func Validate(tiers []tariff.Tier) error {
	_, err := normalize(tiers)
	return err
}
