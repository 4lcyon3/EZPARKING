// Package installation describe el perfil del establecimiento: una instalación
// administra un único estacionamiento con una única divisa.
package installation

import (
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/money"
)

type Profile struct {
	Currency       money.CurrencyCode
	MinorDigits    int
	Country        string
	Timezone       string
	Language       string
	OnboardingDone bool
}

// Location devuelve la zona horaria del establecimiento. Los límites de hora
// fija de las tarifas se calculan en esta zona, no en UTC.
func (p Profile) Location() *time.Location {
	loc, err := time.LoadLocation(p.Timezone)
	if err != nil || loc == nil {
		return time.UTC
	}
	return loc
}
