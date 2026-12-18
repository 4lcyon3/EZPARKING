package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/blacklist"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

type BlacklistRepo struct{ db *sql.DB }

func NewBlacklistRepo(db *sql.DB) *BlacklistRepo { return &BlacklistRepo{db: db} }

var _ ports.BlacklistRepository = (*BlacklistRepo)(nil)
var _ ports.BlacklistChecker = (*BlacklistRepo)(nil)

// Lookup es el contrato mínimo que consume el caso de uso de ingreso.
func (r *BlacklistRepo) Lookup(ctx context.Context, plate vehicle.Plate) (string, bool, error) {
	if plate == "" {
		return "", false, nil
	}
	row, err := sqlcgen.New(dbtx(ctx, r.db)).GetBlacklistByPlate(ctx, string(plate))
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if row.Activo == 0 {
		return "", false, nil
	}
	return row.Motivo, true, nil
}

func (r *BlacklistRepo) Add(ctx context.Context, plate vehicle.Plate, reason string, at time.Time) error {
	if !plate.Valid() || plate == "" || strings.TrimSpace(reason) == "" {
		return domain.ErrBlacklistInvalid
	}
	existing, err := sqlcgen.New(dbtx(ctx, r.db)).GetBlacklistByPlate(ctx, string(plate))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return mapConstraintError(err)
	}
	params := sqlcgen.UpsertBlacklistParams{
		PlacaNorm: string(plate), Motivo: strings.TrimSpace(reason), CreadoUtc: formatTime(at),
	}
	if !errors.Is(err, sql.ErrNoRows) && existing.Activo == 0 {
		if _, err := sqlcgen.New(dbtx(ctx, r.db)).ReactivateBlacklist(ctx, sqlcgen.ReactivateBlacklistParams{
			Motivo: params.Motivo, CreadoUtc: params.CreadoUtc, PlacaNorm: params.PlacaNorm,
		}); err != nil {
			return mapConstraintError(err)
		}
		return nil
	}
	if _, err := sqlcgen.New(dbtx(ctx, r.db)).UpsertBlacklist(ctx, params); err != nil {
		return mapConstraintError(err)
	}
	return nil
}

func (r *BlacklistRepo) Remove(ctx context.Context, plate vehicle.Plate) error {
	if plate == "" {
		return domain.ErrBlacklistMissing
	}
	n, err := sqlcgen.New(dbtx(ctx, r.db)).DeactivateBlacklist(ctx, string(plate))
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		return domain.ErrBlacklistMissing
	}
	return nil
}

// List aplica el filtro de búsqueda sobre placa normalizada y motivo.
// Con query vacío los patrones quedan como '%%' y devuelven todo el conjunto.
func (r *BlacklistRepo) List(ctx context.Context, active bool, query string, limit, offset int) ([]blacklist.Entry, int, error) {
	q := sqlcgen.New(dbtx(ctx, r.db))
	activeFlag := int64(0)
	if active {
		activeFlag = 1
	}
	platePattern := "%" + string(vehicle.Normalize(query)) + "%"
	reasonPattern := "%" + strings.TrimSpace(query) + "%"

	total, err := q.CountBlacklist(ctx, sqlcgen.CountBlacklistParams{
		Activo: activeFlag, PlacaNorm: platePattern, Motivo: reasonPattern,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.ListBlacklist(ctx, sqlcgen.ListBlacklistParams{
		Activo: activeFlag, PlacaNorm: platePattern, Motivo: reasonPattern,
		Limit: int64(limit), Offset: int64(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]blacklist.Entry, 0, len(rows))
	for _, row := range rows {
		t, err := parseTime(row.CreadoUtc)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, blacklist.Entry{
			ID: row.ID, Plate: row.PlacaNorm, Reason: row.Motivo,
			CreatedAt: t, Active: row.Activo != 0,
		})
	}
	return out, int(total), nil
}

func (r *BlacklistRepo) Get(ctx context.Context, plate vehicle.Plate) (*blacklist.Entry, error) {
	row, err := sqlcgen.New(dbtx(ctx, r.db)).GetBlacklistByPlate(ctx, string(plate))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrBlacklistMissing
	}
	if err != nil {
		return nil, err
	}
	t, err := parseTime(row.CreadoUtc)
	if err != nil {
		return nil, err
	}
	return &blacklist.Entry{
		ID: row.ID, Plate: row.PlacaNorm, Reason: row.Motivo,
		CreatedAt: t, Active: row.Activo != 0,
	}, nil
}
