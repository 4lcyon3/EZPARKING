package hours_test

import (
	"testing"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/hours"
)

func at(weekday time.Weekday, hh, mm int) time.Time {
	// Semana de referencia: domingo 2026-12-20 .. sábado 2026-12-26.
	base := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	return base.AddDate(0, 0, int(weekday)).Add(time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute)
}

func TestScheduleTurnos(t *testing.T) {
	s := hours.Schedule{}
	for i := range s {
		s[i] = hours.Day{Weekday: i, OpenLocal: "08:00", CloseLocal: "20:00"}
	}
	// Sábado con turno nocturno que cruza la medianoche.
	s[6] = hours.Day{Weekday: 6, OpenLocal: "20:00", CloseLocal: "06:00"}
	// Domingo cerrado.
	s[0] = hours.Day{Weekday: 0, Closed: true}

	cases := []struct {
		name string
		t    time.Time
		want bool
	}{
		{"dentro del turno de día", at(3, 10, 0), true},
		{"antes de abrir", at(3, 7, 59), false},
		{"después de cerrar", at(3, 20, 0), false},
		{"sábado por la noche", at(6, 23, 0), true},
		{"madrugada heredada del sábado", at(0, 3, 0), true},
		{"domingo cerrado tras la cola", at(0, 12, 0), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := s.IsOpenAt(c.t); got != c.want {
				t.Fatalf("IsOpenAt(%s) = %v, se esperaba %v", c.t.Format("Mon 15:04"), got, c.want)
			}
		})
	}
}

func TestScheduleVeinticuatroHoras(t *testing.T) {
	var s hours.Schedule
	for i := range s {
		s[i] = hours.Day{Weekday: i, AlwaysOpen: true}
	}
	if !s.IsOpenAt(at(1, 3, 30)) {
		t.Fatal("un local 24 h nunca está fuera de horario")
	}
}
