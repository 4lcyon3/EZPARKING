package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

type TariffRepo struct{ db *sql.DB }

func NewTariffRepo(db *sql.DB) *TariffRepo { return &TariffRepo{db: db} }

var _ ports.TariffRepository = (*TariffRepo)(nil)

func (r *TariffRepo) VersionByID(ctx context.Context, id int64) (*tariff.Version, error) {
	q := sqlcgen.New(dbtx(ctx, r.db))
	row, err := q.GetTariffVersion(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTariffVersionInvalid
	}
	if err != nil {
		return nil, err
	}
	return r.buildVersion(ctx, q, row)
}

func (r *TariffRepo) LatestVersion(ctx context.Context, schemeID int64) (*tariff.Version, error) {
	q := sqlcgen.New(dbtx(ctx, r.db))
	row, err := q.LatestTariffVersion(ctx, schemeID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTariffVersionInvalid
	}
	if err != nil {
		return nil, err
	}
	return r.buildVersion(ctx, q, row)
}

func (r *TariffRepo) ListSchemes(ctx context.Context) ([]tariff.Scheme, error) {
	rows, err := sqlcgen.New(dbtx(ctx, r.db)).ListTariffSchemes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]tariff.Scheme, 0, len(rows))
	for _, s := range rows {
		out = append(out, toScheme(s))
	}
	return out, nil
}

func (r *TariffRepo) SchemeByID(ctx context.Context, id int64) (*tariff.Scheme, error) {
	row, err := sqlcgen.New(dbtx(ctx, r.db)).GetTariffScheme(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTariffSchemeNotFound
	}
	if err != nil {
		return nil, err
	}
	s := toScheme(row)
	return &s, nil
}

func toScheme(s sqlcgen.TariffScheme) tariff.Scheme {
	return tariff.Scheme{
		ID:             s.ID,
		Name:           s.NombreLibre,
		VehicleTypeID:  s.VehicleTypeID.Int64,
		Unit:           tariff.SchemeUnit(s.UnidadContratacion),
		AllowsQuantity: s.PermiteCantidad != 0,
		Active:         s.Activo != 0,
		Archived:       s.Archivado != 0,
	}
}

func (r *TariffRepo) buildVersion(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.TariffSchemeVersion) (*tariff.Version, error) {
	published, err := parseTime(row.PublicadoUtc)
	if err != nil {
		return nil, err
	}
	tiers, err := q.ListTariffTiersByVersion(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	v := &tariff.Version{ID: row.ID, SchemeID: row.SchemeID, Version: int(row.Version), Published: published}
	for _, t := range tiers {
		v.Tiers = append(v.Tiers, tariff.Tier{
			ID:              t.ID,
			VersionID:       t.VersionID,
			Order:           int(t.Orden),
			Kind:            tariff.TierKind(t.Kind),
			LimitMode:       tariff.LimitMode(t.LimiteModo.String),
			LimitMinutes:    int(t.LimiteMinutos.Int64),
			LimitClockLocal: t.LimiteHoraLocal.String,
			ForceNextDay:    t.ForzarDiaSiguiente != 0,
			Repeat:          t.Repetir != 0,
			UnitMinutes:     int(t.UnidadMinutos.Int64),
			PriceMinor:      t.PrecioMinor,
			Fraction:        tariff.FractionPolicy(t.PoliticaFraccion),
		})
	}
	return v, nil
}
