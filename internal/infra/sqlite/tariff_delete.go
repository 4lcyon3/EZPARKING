package sqlite

import (
	"context"

	"github.com/4lcyon3/ezparking/internal/domain"
)

// SQL explícito: el borrado son tres sentencias encadenadas y no necesita
// código generado. Se borra de hijo a padre para no depender de ON DELETE CASCADE.

func (r *TariffRepo) CountSchemeUsage(ctx context.Context, schemeID int64) (int, error) {
	var n int
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		`SELECT COUNT(*) FROM stays
		 WHERE tariff_version_id IN (SELECT id FROM tariff_scheme_versions WHERE scheme_id = ?)`,
		schemeID).Scan(&n)
	return n, err
}

// DeleteScheme elimina un esquema que nunca se usó. La comprobación de uso va
// dentro de la misma transacción: sin ella, un ingreso concurrente podría
// referenciar la versión entre el conteo y el borrado.
func (r *TariffRepo) DeleteScheme(ctx context.Context, schemeID int64) error {
	db := dbtx(ctx, r.db)

	var used int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM stays
		 WHERE tariff_version_id IN (SELECT id FROM tariff_scheme_versions WHERE scheme_id = ?)`,
		schemeID).Scan(&used); err != nil {
		return err
	}
	if used > 0 {
		return domain.ErrTariffInUse
	}

	for _, q := range []string{
		`DELETE FROM tariff_tiers WHERE version_id IN (SELECT id FROM tariff_scheme_versions WHERE scheme_id = ?)`,
		`DELETE FROM tariff_scheme_versions WHERE scheme_id = ?`,
		`DELETE FROM tariff_schemes WHERE id = ?`,
	} {
		if _, err := db.ExecContext(ctx, q, schemeID); err != nil {
			return mapConstraintError(err)
		}
	}
	return nil
}

// CountSchemeInside cuenta vehículos DENTRO con alguna versión del esquema.
// Es la condición que impide retirar una tarifa que se está vendiendo ahora.
func (r *TariffRepo) CountSchemeInside(ctx context.Context, schemeID int64) (int, error) {
	var n int
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		`SELECT COUNT(*) FROM stays
		 WHERE ocupacion = 'DENTRO'
		   AND tariff_version_id IN (SELECT id FROM tariff_scheme_versions WHERE scheme_id = ?)`,
		schemeID).Scan(&n)
	return n, err
}
