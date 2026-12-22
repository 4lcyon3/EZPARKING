// Package hours modela el horario del establecimiento en hora LOCAL.
// El día de semana usa la convención de time.Weekday: 0=domingo .. 6=sábado.
package hours

import (
	"strconv"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
)

type Day struct {
	Weekday    int
	OpenLocal  string
	CloseLocal string
	Closed     bool
	AlwaysOpen bool
}

// IsOpenAt indica si el instante, ya convertido a la zona del negocio, cae
// dentro del horario. Un cierre menor que la apertura se interpreta como
// horario que cruza la medianoche (por ejemplo 20:00 → 06:00).
func (d Day) IsOpenAt(local time.Time) bool {
	if d.AlwaysOpen {
		return true
	}
	if d.Closed {
		return false
	}
	open, ok1 := minutes(d.OpenLocal)
	closeM, ok2 := minutes(d.CloseLocal)
	if !ok1 || !ok2 {
		return true // horario mal formado: no se penaliza al vehículo
	}
	now := local.Hour()*60 + local.Minute()
	if closeM > open {
		return now >= open && now < closeM
	}
	return now >= open || now < closeM
}

func (d Day) Validate() error {
	if d.Weekday < 0 || d.Weekday > 6 {
		return domain.ErrHoursInvalid
	}
	if d.AlwaysOpen || d.Closed {
		return nil
	}
	if _, ok := minutes(d.OpenLocal); !ok {
		return domain.ErrHoursInvalid
	}
	if _, ok := minutes(d.CloseLocal); !ok {
		return domain.ErrHoursInvalid
	}
	return nil
}

func minutes(hhmm string) (int, bool) {
	parts := strings.Split(strings.TrimSpace(hhmm), ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

var WeekdayNames = []string{"Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"}
