package pricing

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/tariff"
)

// normalize ordena los tramos y exige que la tarifa esté definida para
// CUALQUIER duración. Una tarifa que "se queda sin reglas" no puede guardarse.
func normalize(tiers []tariff.Tier) ([]tariff.Tier, error) {
	if len(tiers) == 0 {
		return nil, ErrEmptyTariff
	}
	out := make([]tariff.Tier, len(tiers))
	copy(out, tiers)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Order < out[j].Order })

	for i := range out {
		t := &out[i]
		t.Order = i + 1
		if t.PriceMinor < 0 {
			return nil, fmt.Errorf("%w: el precio no puede ser negativo", ErrInvalidTier)
		}
		switch t.Kind {
		case tariff.TierBlock:
			switch t.LimitMode {
			case tariff.LimitDuration:
				if t.LimitMinutes <= 0 {
					return nil, fmt.Errorf("%w: bloque sin duración", ErrInvalidTier)
				}
			case tariff.LimitClock:
				if _, _, err := parseClock(t.LimitClockLocal); err != nil {
					return nil, err
				}
			default:
				return nil, fmt.Errorf("%w: bloque sin modo de límite", ErrInvalidTier)
			}
		case tariff.TierRecurring:
			if t.UnitMinutes <= 0 {
				return nil, fmt.Errorf("%w: tramo recurrente sin unidad", ErrInvalidTier)
			}
			if i != len(out)-1 {
				return nil, fmt.Errorf("%w: el tramo recurrente debe ser el último", ErrInvalidTier)
			}
		default:
			return nil, fmt.Errorf("%w: tipo de tramo desconocido", ErrInvalidTier)
		}
	}
	if last := out[len(out)-1]; last.Kind == tariff.TierBlock && !last.Repeat {
		return nil, ErrNotTotal
	}
	return out, nil
}

func parseClock(hhmm string) (int, int, error) {
	parts := strings.Split(hhmm, ":")
	if len(parts) != 2 {
		return 0, 0, ErrBadClock
	}
	h, e1 := strconv.Atoi(parts[0])
	m, e2 := strconv.Atoi(parts[1])
	if e1 != nil || e2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, ErrBadClock
	}
	return h, m, nil
}

// nextClock devuelve la siguiente vez que el reloj LOCAL marca HH:MM,
// estrictamente después de from. Se usa calendario local, no suma de 24 h,
// para que los cambios de horario de verano no desplacen la hora contratada.
func nextClock(from time.Time, hhmm string, forceNextDay bool, loc *time.Location) (time.Time, error) {
	h, m, err := parseClock(hhmm)
	if err != nil {
		return time.Time{}, err
	}
	l := from.In(loc)
	cand := time.Date(l.Year(), l.Month(), l.Day(), h, m, 0, 0, loc)
	if forceNextDay {
		cand = cand.AddDate(0, 0, 1)
	}
	if !cand.After(from) {
		cand = cand.AddDate(0, 0, 1)
	}
	return cand, nil
}

func blockEnd(from time.Time, t tariff.Tier, n int, loc *time.Location) (time.Time, error) {
	if t.LimitMode == tariff.LimitDuration {
		return from.Add(time.Duration(t.LimitMinutes*n) * time.Minute), nil
	}
	end := from
	for i := 0; i < n; i++ {
		var err error
		end, err = nextClock(end, t.LimitClockLocal, t.ForceNextDay && i == 0, loc)
		if err != nil {
			return time.Time{}, err
		}
	}
	return end, nil
}

func ceilUnits(d, unit time.Duration) int {
	if d <= 0 || unit <= 0 {
		return 0
	}
	return int((d + unit - 1) / unit)
}
