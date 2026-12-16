// Package domain contiene los errores tipados del núcleo de negocio.
package domain

import "errors"

var (
	ErrPlateDuplicate         = errors.New("ya existe un vehículo activo con esa placa")
	ErrPlateBlacklisted       = errors.New("la placa figura en la lista negra")
	ErrPaymentAlreadyExists   = errors.New("el vehículo ya fue cobrado")
	ErrPaymentIdempotency     = errors.New("clave de idempotencia ya utilizada")
	ErrStayNotFound           = errors.New("estancia no encontrada")
	ErrStayAlreadyPaid        = errors.New("la estancia ya está pagada")
	ErrStayNotPaid            = errors.New("la estancia no está pagada")
	ErrReversalWithoutCharge  = errors.New("solo se puede anular un cobro activo")
	ErrReversalAlreadyExists  = errors.New("el cobro ya fue anulado")
	ErrTariffVersionInvalid   = errors.New("la versión de tarifa no es válida")
	ErrClockBackwards         = errors.New("el reloj del sistema retrocedió; cobro bloqueado")
	ErrTicketDuplicate        = errors.New("el código de ticket ya existe")
	ErrStayNotInside          = errors.New("el vehículo no está dentro del estacionamiento")
	ErrReversalReasonRequired = errors.New("el motivo de anulación es obligatorio")
	ErrVehicleTypeNotFound    = errors.New("tipo de vehículo no encontrado")
	ErrTariffSchemeNotFound   = errors.New("tarifa no encontrada")
	ErrNoInstallationProfile  = errors.New("falta el perfil de la instalación")
	ErrPlateRequired          = errors.New("este tipo de vehículo requiere placa")
	ErrVehicleTypeInactive    = errors.New("el tipo de vehículo está deshabilitado")
	ErrPlateInvalid           = errors.New("la placa contiene caracteres no válidos")
	ErrTariffSchemeInactive   = errors.New("la tarifa está deshabilitada")
	ErrTariffTypeMismatch     = errors.New("la tarifa no corresponde a este tipo de vehículo")
)
