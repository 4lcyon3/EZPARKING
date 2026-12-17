package uiapi

import (
	"encoding/json"
	"errors"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain"
)

type appError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

var errorCodes = map[error]string{
	domain.ErrPlateDuplicate:       "PLATE_DUPLICATE",
	domain.ErrPlateRequired:        "PLATE_REQUIRED",
	domain.ErrPlateInvalid:         "PLATE_INVALID",
	domain.ErrVehicleTypeNotFound:  "TYPE_NOT_FOUND",
	domain.ErrVehicleTypeInactive:  "TYPE_INACTIVE",
	domain.ErrTariffSchemeNotFound: "TARIFF_NOT_FOUND",
	domain.ErrTariffSchemeInactive: "TARIFF_INACTIVE",
	domain.ErrTariffTypeMismatch:   "TARIFF_MISMATCH",
	domain.ErrTariffVersionInvalid: "TARIFF_VERSION_INVALID",
	domain.ErrStayNotFound:         "STAY_NOT_FOUND",
	domain.ErrStayAlreadyPaid:      "STAY_ALREADY_PAID",
	domain.ErrClockBackwards:       "CLOCK_BACKWARDS",
}

// MarshalError se conecta a application.Options.MarshalError: la interfaz
// recibe un código estable y puede reaccionar (por ejemplo, pedir confirmación
// ante una placa en lista negra) sin depender del texto del mensaje.
func MarshalError(err error) []byte {
	if err == nil {
		return nil
	}
	out := appError{Code: "INTERNAL", Message: err.Error()}

	var w *ingress.BlacklistWarning
	if errors.As(err, &w) {
		out.Code = "BLACKLIST"
		out.Message = w.Error()
		out.Details = map[string]string{"plate": w.Plate, "reason": w.Reason}
	} else {
		for known, code := range errorCodes {
			if errors.Is(err, known) {
				out.Code = code
				out.Message = known.Error()
				break
			}
		}
	}
	b, mErr := json.Marshal(out)
	if mErr != nil {
		return nil
	}
	return b
}
