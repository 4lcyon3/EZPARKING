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

// CountSchemeInside cuenta vehículos DENTRO con alguna versión del esquema.
// Una tarifa inactiva puede tener vehículos que entraron antes de desactivarla.
func (r *TariffRepo) CountSchemeInside(ctx context.Context, schemeID int64) (int, error) {
	var n int
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		`SELECT COUNT(*) FROM stays
		 WHERE ocupacion = 'DENTRO'
		   AND tariff_version_id IN (SELECT id FROM tariff_scheme_versions WHERE scheme_id = ?)`,
		schemeID).Scan(&n)
	return n, err
}

func (r *TariffRepo) SetSchemeArchived(ctx context.Context, id int64, archived bool) error {
	// Archivar siempre implica inactiva: no puede haber una tarifa archivada
	// ofreciéndose en el ingreso.
	q := `UPDATE tariff_schemes SET archivado = ?, activo = CASE WHEN ? = 1 THEN 0 ELSE activo END WHERE id = ?`
	flag := int64(0)
	if archived {
		flag = 1
	}
	res, err := dbtx(ctx, r.db).ExecContext(ctx, q, flag, flag, id)
	if err != nil {
		return mapConstraintError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrTariffSchemeNotFound
	}
	return nil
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
