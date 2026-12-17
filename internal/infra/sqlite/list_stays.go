package sqlite

import (
	"context"
	"database/sql"
	"strings"

	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

const stayColumns = `id, ticket_code, vehicle_type_id, placa_norm, descripcion, entrada_utc,
tariff_version_id, cantidad_contratada, cobertura_hasta_utc, tariff_snapshot_json,
ocupacion, financiero, incidencia, salida_fisica_utc, salida_modo, operador`

// List usa filtros dinámicos, algo que sqlc no genera. Se concatenan SOLO
// fragmentos fijos de SQL; every valor del usuario viaja como parámetro '?'.
// Ningún dato introducido por una persona se interpola en la cadena.
func (r *StayRepo) List(ctx context.Context, f stay.Filter) (stay.Page, error) {
	var cond []string
	var args []any

	if q := vehicle.Normalize(f.PlateQuery); q != "" {
		cond = append(cond, "placa_norm LIKE ?")
		args = append(args, "%"+string(q)+"%")
	}
	if f.TypeID != 0 {
		cond = append(cond, "vehicle_type_id = ?")
		args = append(args, f.TypeID)
	}
	if f.Occupancy != nil {
		cond = append(cond, "ocupacion = ?")
		args = append(args, string(*f.Occupancy))
	}
	if f.From != nil {
		cond = append(cond, "entrada_utc >= ?")
		args = append(args, formatTime(*f.From))
	}
	if f.Until != nil {
		cond = append(cond, "entrada_utc < ?")
		args = append(args, formatTime(*f.Until))
	}
	if f.Financial != nil {
		cond = append(cond, "financiero = ?")
		args = append(args, string(*f.Financial))
	}

	where := ""
	if len(cond) > 0 {
		where = " WHERE " + strings.Join(cond, " AND ")
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	db := dbtx(ctx, r.db)

	var total int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM stays"+where, args...).Scan(&total); err != nil {
		return stay.Page{}, err
	}

	// Los vehículos dentro siempre primero, luego los más recientes.
	col, ok := sortColumns[f.SortBy]
	dir := "ASC"
	if f.SortBy == "" {
		col, ok, dir = "entrada_utc", true, "DESC"
	} else if f.SortDesc {
		dir = "DESC"
	}
	if !ok {
		col, dir = "entrada_utc", "DESC"
	}

	// Los vehículos dentro siempre primero (§3.2); el orden elegido actúa
	// dentro de cada grupo, no lo rompe.
	order := " ORDER BY CASE WHEN ocupacion = 'DENTRO' THEN 0 ELSE 1 END, " + col + " " + dir + ", id DESC"
	query := "SELECT " + stayColumns + " FROM stays" + where + order + " LIMIT ? OFFSET ?"

	rows, err := db.QueryContext(ctx, query, append(args, limit, offset)...)
	if err != nil {
		return stay.Page{}, err
	}
	defer rows.Close()

	page := stay.Page{Total: total, Items: make([]stay.Stay, 0, limit)}
	for rows.Next() {
		raw, err := scanStay(rows)
		if err != nil {
			return stay.Page{}, err
		}
		s, err := toStay(raw)
		if err != nil {
			return stay.Page{}, err
		}
		page.Items = append(page.Items, *s)
	}
	return page, rows.Err()
}

func scanStay(sc interface{ Scan(...any) error }) (sqlcgen.Stay, error) {
	var s sqlcgen.Stay
	err := sc.Scan(&s.ID, &s.TicketCode, &s.VehicleTypeID, &s.PlacaNorm, &s.Descripcion,
		&s.EntradaUtc, &s.TariffVersionID, &s.CantidadContratada, &s.CoberturaHastaUtc,
		&s.TariffSnapshotJson, &s.Ocupacion, &s.Financiero, &s.Incidencia,
		&s.SalidaFisicaUtc, &s.SalidaModo, &s.Operador)
	return s, err
}

var _ = sql.NullString{}

var sortColumns = map[string]string{
	"tipo":    "vehicle_type_id",
	"placa":   "placa_norm",
	"ingreso": "entrada_utc",
	"estado":  "ocupacion",
}
