package sqlite

import (
	"context"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
)

// Estos dos UPDATE se escriben de forma explícita y parametrizada: no dependen
// del código generado, lo que evita un ciclo entre el esquema y la compilación.
const (
	markStayWithdrawnSQL = `
UPDATE stays SET ocupacion = 'SALIDO', salida_fisica_utc = ?, incidencia = ?, salida_modo = NULL
WHERE id = ? AND ocupacion = 'DENTRO'`

	reopenStayAfterWithdrawalSQL = `
UPDATE stays SET ocupacion = 'DENTRO', salida_fisica_utc = NULL, incidencia = 'NINGUNA', salida_modo = NULL
WHERE id = ? AND financiero = 'PENDIENTE'`
)

// MarkWithdrawn cierra la permanencia sin cobro y deja constancia del motivo.
// salida_modo queda en NULL: un retiro no es una salida física manual.
func (r *StayRepo) MarkWithdrawn(ctx context.Context, id int64, at time.Time, incident string) error {
	res, err := dbtx(ctx, r.db).ExecContext(ctx, markStayWithdrawnSQL, formatTime(at), incident, id)
	if err != nil {
		return mapConstraintError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		if _, e := r.GetByID(ctx, id); e != nil {
			return e
		}
		return domain.ErrStayNotInside
	}
	return nil
}

// ReopenAfterWithdrawal devuelve el vehículo a "dentro" tras revertir un retiro.
// Solo aplica a estancias sin cobro: un pago confirmado no se reabre por aquí.
func (r *StayRepo) ReopenAfterWithdrawal(ctx context.Context, id int64) error {
	res, err := dbtx(ctx, r.db).ExecContext(ctx, reopenStayAfterWithdrawalSQL, id)
	if err != nil {
		return mapConstraintError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		if _, e := r.GetByID(ctx, id); e != nil {
			return e
		}
		return domain.ErrStayAlreadyPaid
	}
	return nil
}
