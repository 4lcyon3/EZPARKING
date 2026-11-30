package vehicle_test

import (
	"testing"

	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
)

func TestNormalize(t *testing.T) {
	cases := []struct{ raw, want string }{
		{"abc-123", "ABC123"},
		{"  ABC 123  ", "ABC123"},
		{"ab.c_123", "ABC123"},
		{"", ""},
		{"abc 123-xyz", "ABC123XYZ"},
	}
	for _, c := range cases {
		if got := vehicle.Normalize(c.raw).String(); got != c.want {
			t.Errorf("Normalize(%q)=%q, want %q", c.raw, got, c.want)
		}
	}
}

func TestPlateValid(t *testing.T) {
	if !vehicle.Plate("ABC123").Valid() {
		t.Error("placa válida rechazada")
	}
	if vehicle.Plate("ABC-123").Valid() {
		t.Error("placa con guion aceptada")
	}
	if !vehicle.Plate("").Valid() {
		t.Error("placa vacía rechazada")
	}
	if vehicle.Plate("ABCDEFGHIJKLMNOPQRSTUV").Valid() {
		t.Error("placa >20 aceptada")
	}
}
