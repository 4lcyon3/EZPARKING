package sqlite

import (
	"context"
	"database/sql"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/catalog"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// Un repositorio por catálogo: cada puerto tiene sus propios ListAll/Insert/
// Update/SetActive y un solo struct no podría satisfacer cuatro firmas distintas.
// El conteo de uso viaja en el listado para que la interfaz sepa, sin llamadas
// extra, si el botón debe decir «Eliminar» o «Archivar».

type VehicleTypeAdminRepo struct{ db *sql.DB }

func NewVehicleTypeAdminRepo(db *sql.DB) *VehicleTypeAdminRepo { return &VehicleTypeAdminRepo{db: db} }

var _ ports.VehicleTypeAdmin = (*VehicleTypeAdminRepo)(nil)

func (r *VehicleTypeAdminRepo) ListAll(ctx context.Context) ([]catalog.VehicleType, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT v.id, v.nombre, v.icono_key, v.requiere_placa, v.activo, v.archivado, v.creado_utc,
		       (SELECT COUNT(*) FROM stays s WHERE s.vehicle_type_id = v.id)
		     + (SELECT COUNT(*) FROM tariff_schemes t WHERE t.vehicle_type_id = v.id) AS uso,
		       (SELECT COUNT(*) FROM stays s WHERE s.vehicle_type_id = v.id AND s.ocupacion = 'DENTRO') AS dentro
		FROM vehicle_types v ORDER BY v.nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]catalog.VehicleType, 0, 8)
	for rows.Next() {
		var v catalog.VehicleType
		var req, active, archived int64
		var created string
		if err := rows.Scan(&v.ID, &v.Name, &v.IconKey, &req, &active, &archived, &created,
			&v.UsageCount, &v.InsideCount); err != nil {
			return nil, err
		}
		t, err := parseTime(created)
		if err != nil {
			return nil, err
		}
		v.RequiresPlate = req != 0
		v.Active = active != 0
		v.Archived = archived != 0
		v.CreatedAt = t
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *VehicleTypeAdminRepo) Insert(ctx context.Context, v *catalog.VehicleType) error {
	res, err := dbtx(ctx, r.db).ExecContext(ctx,
		"INSERT INTO vehicle_types(nombre, icono_key, requiere_placa, activo) VALUES(?,?,?,1)",
		v.Name, v.IconKey, boolToInt(v.RequiresPlate))
	if err != nil {
		return mapCatalogError(err)
	}
	v.ID, _ = res.LastInsertId()
	v.Active = true
	return nil
}

func (r *VehicleTypeAdminRepo) Update(ctx context.Context, v catalog.VehicleType) error {
	return execOne(ctx, r.db,
		"UPDATE vehicle_types SET nombre = ?, icono_key = ?, requiere_placa = ? WHERE id = ?",
		v.Name, v.IconKey, boolToInt(v.RequiresPlate), v.ID)
}

func (r *VehicleTypeAdminRepo) SetActive(ctx context.Context, id int64, active bool) error {
	return execOne(ctx, r.db, "UPDATE vehicle_types SET activo = ? WHERE id = ?", boolToInt(active), id)
}

type PaymentMethodAdminRepo struct{ db *sql.DB }

func NewPaymentMethodAdminRepo(db *sql.DB) *PaymentMethodAdminRepo {
	return &PaymentMethodAdminRepo{db: db}
}

var _ ports.PaymentMethodAdmin = (*PaymentMethodAdminRepo)(nil)

func (r *PaymentMethodAdminRepo) ListAll(ctx context.Context) ([]catalog.Method, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT m.id, m.nombre, m.icono_key, m.activo, m.archivado,
		       (SELECT COUNT(*) FROM payments p WHERE p.method_id = m.id) AS uso
		FROM payment_methods m ORDER BY m.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]catalog.Method, 0, 6)
	for rows.Next() {
		var m catalog.Method
		var active, archived int64
		if err := rows.Scan(&m.ID, &m.Name, &m.IconKey, &active, &archived, &m.UsageCount); err != nil {
			return nil, err
		}
		m.Active = active != 0
		m.Archived = archived != 0
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *PaymentMethodAdminRepo) Insert(ctx context.Context, m *catalog.Method) error {
	res, err := dbtx(ctx, r.db).ExecContext(ctx,
		"INSERT INTO payment_methods(nombre, icono_key, activo) VALUES(?,?,1)", m.Name, m.IconKey)
	if err != nil {
		return mapCatalogError(err)
	}
	m.ID, _ = res.LastInsertId()
	m.Active = true
	return nil
}

func (r *PaymentMethodAdminRepo) Update(ctx context.Context, m catalog.Method) error {
	return execOne(ctx, r.db,
		"UPDATE payment_methods SET nombre = ?, icono_key = ? WHERE id = ?", m.Name, m.IconKey, m.ID)
}

func (r *PaymentMethodAdminRepo) SetActive(ctx context.Context, id int64, active bool) error {
	return execOne(ctx, r.db, "UPDATE payment_methods SET activo = ? WHERE id = ?", boolToInt(active), id)
}

type PenaltyAdminRepo struct{ db *sql.DB }

func NewPenaltyAdminRepo(db *sql.DB) *PenaltyAdminRepo { return &PenaltyAdminRepo{db: db} }

var _ ports.PenaltyAdmin = (*PenaltyAdminRepo)(nil)

func (r *PenaltyAdminRepo) ListAll(ctx context.Context) ([]catalog.Penalty, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT p.id, p.nombre, p.descripcion, p.monto_minor, p.activo, p.archivado,
		       (SELECT COUNT(*) FROM payment_penalties pp WHERE pp.penalty_id = p.id) AS uso
		FROM penalties p ORDER BY p.nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]catalog.Penalty, 0, 6)
	for rows.Next() {
		var p catalog.Penalty
		var desc sql.NullString
		var amount, active, archived int64
		if err := rows.Scan(&p.ID, &p.Name, &desc, &amount, &active, &archived, &p.UsageCount); err != nil {
			return nil, err
		}
		p.Description = desc.String
		p.AmountMinor = money.Amount(amount)
		p.Active = active != 0
		p.Archived = archived != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PenaltyAdminRepo) Insert(ctx context.Context, p *catalog.Penalty) error {
	res, err := dbtx(ctx, r.db).ExecContext(ctx,
		"INSERT INTO penalties(nombre, descripcion, monto_minor, activo) VALUES(?,?,?,1)",
		p.Name, nullString(p.Description), int64(p.AmountMinor))
	if err != nil {
		return mapCatalogError(err)
	}
	p.ID, _ = res.LastInsertId()
	p.Active = true
	return nil
}

// Update cambia el monto para aplicaciones FUTURAS. Las ya cobradas guardan
// nombre y monto congelados en payment_penalties.
func (r *PenaltyAdminRepo) Update(ctx context.Context, p catalog.Penalty) error {
	return execOne(ctx, r.db,
		"UPDATE penalties SET nombre = ?, descripcion = ?, monto_minor = ? WHERE id = ?",
		p.Name, nullString(p.Description), int64(p.AmountMinor), p.ID)
}

func (r *PenaltyAdminRepo) SetActive(ctx context.Context, id int64, active bool) error {
	return execOne(ctx, r.db, "UPDATE penalties SET activo = ? WHERE id = ?", boolToInt(active), id)
}

type ExpenseCategoryAdminRepo struct{ db *sql.DB }

func NewExpenseCategoryAdminRepo(db *sql.DB) *ExpenseCategoryAdminRepo {
	return &ExpenseCategoryAdminRepo{db: db}
}

var _ ports.ExpenseCategoryAdmin = (*ExpenseCategoryAdminRepo)(nil)

func (r *ExpenseCategoryAdminRepo) ListAll(ctx context.Context) ([]catalog.Category, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT c.id, c.nombre, c.activo, c.archivado,
		       (SELECT COUNT(*) FROM expenses e WHERE e.category_id = c.id) AS uso
		FROM expense_categories c ORDER BY c.nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]catalog.Category, 0, 8)
	for rows.Next() {
		var c catalog.Category
		var active, archived int64
		if err := rows.Scan(&c.ID, &c.Name, &active, &archived, &c.UsageCount); err != nil {
			return nil, err
		}
		c.Active = active != 0
		c.Archived = archived != 0
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *ExpenseCategoryAdminRepo) Insert(ctx context.Context, c *catalog.Category) error {
	res, err := dbtx(ctx, r.db).ExecContext(ctx,
		"INSERT INTO expense_categories(nombre, activo) VALUES(?,1)", c.Name)
	if err != nil {
		return mapCatalogError(err)
	}
	c.ID, _ = res.LastInsertId()
	c.Active = true
	return nil
}

func (r *ExpenseCategoryAdminRepo) Update(ctx context.Context, c catalog.Category) error {
	return execOne(ctx, r.db, "UPDATE expense_categories SET nombre = ? WHERE id = ?", c.Name, c.ID)
}

func (r *ExpenseCategoryAdminRepo) SetActive(ctx context.Context, id int64, active bool) error {
	return execOne(ctx, r.db, "UPDATE expense_categories SET activo = ? WHERE id = ?", boolToInt(active), id)
}

func execOne(ctx context.Context, db *sql.DB, query string, args ...any) error {
	res, err := dbtx(ctx, db).ExecContext(ctx, query, args...)
	if err != nil {
		return mapCatalogError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrCatalogNotFound
	}
	return nil
}

func mapCatalogError(err error) error {
	if err == nil {
		return nil
	}
	if isUniqueViolation(err) {
		return domain.ErrCatalogDuplicate
	}
	return mapConstraintError(err)
}
