package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

type VehicleTypeRepo struct{ db *sql.DB }

func NewVehicleTypeRepo(db *sql.DB) *VehicleTypeRepo { return &VehicleTypeRepo{db: db} }

var _ ports.VehicleTypeRepository = (*VehicleTypeRepo)(nil)

func (r *VehicleTypeRepo) List(ctx context.Context) ([]vehicle.Type, error) {
	rows, err := sqlcgen.New(dbtx(ctx, r.db)).ListVehicleTypes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]vehicle.Type, 0, len(rows))
	for _, t := range rows {
		out = append(out, toVehicleType(t))
	}
	return out, nil
}

func (r *VehicleTypeRepo) Get(ctx context.Context, id int64) (*vehicle.Type, error) {
	row, err := sqlcgen.New(dbtx(ctx, r.db)).GetVehicleType(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrVehicleTypeNotFound
	}
	if err != nil {
		return nil, err
	}
	t := toVehicleType(row)
	return &t, nil
}

func toVehicleType(row sqlcgen.VehicleType) vehicle.Type {
	return vehicle.Type{
		ID:            row.ID,
		Name:          row.Nombre,
		IconKey:       row.IconoKey,
		RequiresPlate: row.RequierePlaca != 0,
		Active:        row.Activo != 0,
	}
}
