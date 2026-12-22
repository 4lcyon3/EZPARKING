package sqlite

import (
	"errors"
	"strings"

	"github.com/4lcyon3/ezparking/internal/domain"
)

// mapConstraintError traduce los rechazos del motor a errores de dominio.
// Se concentra aquí para que ningún caso de uso conozca el texto de SQLite.
// Las pruebas de integración verifican cada traducción.
func mapConstraintError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "stays.placa_norm"):
		return domain.ErrPlateDuplicate
	case strings.Contains(msg, "stays.ticket_code"):
		return domain.ErrTicketDuplicate
	case strings.Contains(msg, "payments.idempotency_key"):
		return domain.ErrPaymentIdempotency
	case strings.Contains(msg, "payments.stay_id"):
		return domain.ErrPaymentAlreadyExists
	case strings.Contains(msg, "payments.anula_payment_id"):
		return domain.ErrReversalAlreadyExists
	default:
		return err
	}
}

func isUniqueViolation(err error) bool {
	var se interface{ Error() string }
	if errors.As(err, &se) {
		return strings.Contains(se.Error(), "UNIQUE constraint failed")
	}
	return false
}
