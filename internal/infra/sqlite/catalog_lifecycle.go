package sqlite

import (
	"context"
	"database/sql"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/catalog"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

type CatalogLifecycleRepo struct{ db *sql.DB }

func NewCatalogLifecycleRepo(db *sql.DB) *CatalogLifecycleRepo { return &CatalogLifecycleRepo{db: db} }

var _ ports.CatalogLifecycle = (*CatalogLifecycleRepo)(nil)

// Las tablas y consultas salen de un conjunto cerrado del dominio: el kind
// nunca se interpola como texto libre del usuario.
func (r *CatalogLifecycleRepo) Usage(ctx context.Context, kind catalog.Kind, id int64) (int, int, error) {
	var usage, inside int
	q := dbtx(ctx, r.db)

	switch kind {
	case catalog.KindTypes:
		if err := q.QueryRowContext(ctx, `
			SELECT (SELECT COUNT(*) FROM stays WHERE vehicle_type_id = ?)
			     + (SELECT COUNT(*) FROM tariff_schemes WHERE vehicle_type_id = ?)`,
			id, id).Scan(&usage); err != nil {
			return 0, 0, err
		}
		err := q.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM stays WHERE vehicle_type_id = ? AND ocupacion = 'DENTRO'", id).Scan(&inside)
		return usage, inside, err

	case catalog.KindMethods:
		err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM payments WHERE method_id = ?", id).Scan(&usage)
		return usage, 0, err

	case catalog.KindPenalties:
		err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM payment_penalties WHERE penalty_id = ?", id).Scan(&usage)
		return usage, 0, err

	case catalog.KindCategories:
		err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM expenses WHERE category_id = ?", id).Scan(&usage)
		return usage, 0, err
	}
	return 0, 0, domain.ErrCatalogNotFound
}

func (r *CatalogLifecycleRepo) SetArchived(ctx context.Context, kind catalog.Kind, id int64, archived bool) error {
	table, ok := catalogTable(kind)
	if !ok {
		return domain.ErrCatalogNotFound
	}
	// Archivar siempre implica inactivo: nada archivado puede seguir ofreciéndose.
	q := "UPDATE " + table + " SET archivado = ?, activo = CASE WHEN ? = 1 THEN 0 ELSE activo END WHERE id = ?"
	flag := boolToInt(archived)
	return execOne(ctx, r.db, q, flag, flag, id)
}

// Delete borra físicamente un registro sin uso. La comprobación va dentro de la
// misma transacción: sin ella, un cobro concurrente podría referenciarlo entre
// el conteo y el borrado.
func (r *CatalogLifecycleRepo) Delete(ctx context.Context, kind catalog.Kind, id int64) error {
	table, ok := catalogTable(kind)
	if !ok {
		return domain.ErrCatalogNotFound
	}
	usage, _, err := r.Usage(ctx, kind, id)
	if err != nil {
		return err
	}
	if usage > 0 {
		return domain.ErrCatalogInUse
	}
	return execOne(ctx, r.db, "DELETE FROM "+table+" WHERE id = ?", id)
}

func catalogTable(kind catalog.Kind) (string, bool) {
	switch kind {
	case catalog.KindTypes:
		return "vehicle_types", true
	case catalog.KindMethods:
		return "payment_methods", true
	case catalog.KindPenalties:
		return "penalties", true
	case catalog.KindCategories:
		return "expense_categories", true
	}
	return "", false
}
