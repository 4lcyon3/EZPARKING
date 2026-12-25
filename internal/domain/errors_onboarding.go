package domain

import "errors"

var (
	ErrOnboardingInvalid        = errors.New("la configuración inicial no es válida")
	ErrOnboardingTimezone       = errors.New("la zona horaria no es válida")
	ErrOnboardingCurrencyLocked = errors.New("la divisa no puede cambiar: ya existen movimientos financieros")

	ErrOnboardingNameRequired     = errors.New("el nombre del establecimiento es obligatorio")
	ErrOnboardingCountryUnknown   = errors.New("elige un país de la lista")
	ErrOnboardingCurrencyMismatch = errors.New("la divisa no corresponde al país elegido")
	ErrOnboardingHoursInvalid     = errors.New("la opción de horario no es válida")
	ErrOnboardingTypeInvalid      = errors.New("elige un tipo de vehículo activo")
	ErrOnboardingTariffInvalid    = errors.New("la tarifa necesita un precio mayor que cero")
	ErrOnboardingPINInvalid       = errors.New("el PIN debe tener entre 4 y 12 caracteres")
)
