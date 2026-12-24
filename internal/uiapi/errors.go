package uiapi

import (
	"encoding/json"
	"errors"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/pricing"
)

type appError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

var errorCodes = map[error]string{
	domain.ErrPlateDuplicate:           "PLATE_DUPLICATE",
	domain.ErrPlateRequired:            "PLATE_REQUIRED",
	domain.ErrPlateInvalid:             "PLATE_INVALID",
	domain.ErrVehicleTypeNotFound:      "TYPE_NOT_FOUND",
	domain.ErrVehicleTypeInactive:      "TYPE_INACTIVE",
	domain.ErrTariffSchemeNotFound:     "TARIFF_NOT_FOUND",
	domain.ErrTariffSchemeInactive:     "TARIFF_INACTIVE",
	domain.ErrTariffTypeMismatch:       "TARIFF_MISMATCH",
	domain.ErrTariffVersionInvalid:     "TARIFF_VERSION_INVALID",
	domain.ErrStayNotFound:             "STAY_NOT_FOUND",
	domain.ErrStayAlreadyPaid:          "STAY_ALREADY_PAID",
	domain.ErrStayNotInside:            "STAY_NOT_INSIDE",
	domain.ErrStayNotChargeable:        "STAY_NOT_CHARGEABLE",
	domain.ErrPaymentMethodInvalid:     "PAYMENT_METHOD_INVALID",
	domain.ErrPenaltyInvalid:           "PENALTY_INVALID",
	domain.ErrPaymentAlreadyExists:     "PAYMENT_EXISTS",
	domain.ErrPaymentIdempotency:       "PAYMENT_DUPLICATE",
	domain.ErrReversalWithoutCharge:    "REVERSAL_WITHOUT_CHARGE",
	domain.ErrReversalAlreadyExists:    "REVERSAL_EXISTS",
	domain.ErrClockBackwards:           "CLOCK_BACKWARDS",
	domain.ErrNoInstallationProfile:    "NO_PROFILE",
	domain.ErrReversalReasonRequired:   "REVERSAL_REASON_REQUIRED",
	domain.ErrInvalidPIN:               "INVALID_PIN",
	domain.ErrWithdrawalNotFound:       "WITHDRAWAL_NOT_FOUND",
	domain.ErrWithdrawalReasonRequired: "WITHDRAWAL_REASON_REQUIRED",
	domain.ErrBlacklistInvalid:         "BLACKLIST_INVALID",
	domain.ErrBlacklistMissing:         "BLACKLIST_NOT_FOUND",
	domain.ErrInvalidRange:             "INVALID_RANGE",
	domain.ErrExpenseInvalid:           "EXPENSE_INVALID",
	domain.ErrExpenseNotFound:          "EXPENSE_NOT_FOUND",
	domain.ErrExpenseAlreadyVoided:     "EXPENSE_ALREADY_VOIDED",
	domain.ErrExpenseReasonRequired:    "EXPENSE_REASON_REQUIRED",
	domain.ErrInvalidReportFormat:      "REPORT_FORMAT_INVALID",
	domain.ErrTariffNameRequired:       "TARIFF_NAME_REQUIRED",
	pricing.ErrEmptyTariff:             "TARIFF_EMPTY",
	pricing.ErrInvalidTier:             "TARIFF_TIER_INVALID",
	pricing.ErrNotTotal:                "TARIFF_NOT_TOTAL",
	pricing.ErrBadClock:                "TARIFF_CLOCK_INVALID",
	domain.ErrTariffInUse:              "TARIFF_IN_USE",
	domain.ErrTariffInside:             "TARIFF_INSIDE",
	domain.ErrTariffMustBeInactive:     "TARIFF_MUST_BE_INACTIVE",
	domain.ErrCatalogNameRequired:      "CATALOG_NAME_REQUIRED",
	domain.ErrCatalogAmountInvalid:     "CATALOG_AMOUNT_INVALID",
	domain.ErrCatalogDuplicate:         "CATALOG_DUPLICATE",
	domain.ErrCatalogIconInvalid:       "CATALOG_ICON_INVALID",
	domain.ErrCatalogInUse:             "CATALOG_IN_USE",
	domain.ErrCatalogNotFound:          "CATALOG_NOT_FOUND",
	domain.ErrTimezoneInvalid:          "TIMEZONE_INVALID",
	domain.ErrHoursInvalid:             "HOURS_INVALID",
	domain.ErrNotificationUnknown:      "NOTIFICATION_UNKNOWN",
	domain.ErrCatalogMustBeInactive:    "CATALOG_MUST_BE_INACTIVE",
	domain.ErrCatalogInside:            "CATALOG_INSIDE",
}

// MarshalError se conecta a application.Options.MarshalError: la interfaz recibe
// un código estable y puede reaccionar sin depender del texto del mensaje.
func MarshalError(err error) []byte {
	if err == nil {
		return nil
	}
	out := appError{Code: "INTERNAL", Message: err.Error()}

	var w *ingress.BlacklistWarning
	var oh *ingress.OutOfHoursWarning
	if errors.As(err, &w) {
		out.Code = "BLACKLIST"
		out.Message = w.Error()
		out.Details = map[string]string{"plate": w.Plate, "reason": w.Reason}
	} else if errors.As(err, &oh) {
		out.Code = "OUT_OF_HOURS"
		out.Message = oh.Error()
		out.Details = map[string]string{"at": oh.AtLocal, "day": oh.DayName, "window": oh.Window}
	} else {
		for known, code := range errorCodes {
			if errors.Is(err, known) {
				out.Code = code
				out.Message = known.Error()
				break
			}
		}
	}
	if errorLog != nil && out.Code == "INTERNAL" {
		errorLog.Write(ports.LogEntry{
			Level: "ERROR", Source: "backend", Code: "INTERNAL", Message: out.Message,
		})
	}
	b, mErr := json.Marshal(out)
	if mErr != nil {
		return nil
	}
	return b
}
