package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

// Estos métodos viven en un archivo aparte para separar lectura de escritura,
// pero operan sobre el mismo TariffRepo y la misma transacción del contexto.

func (r *TariffRepo) ListAllSchemes(ctx context.Context) ([]tariff.Scheme, error) {
	rows, err := sqlcgen.New(dbtx(ctx, r.db)).ListAllTariffSchemes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]tariff.Scheme, 0, len(rows))
	for _, s := range rows {
		out = append(out, toScheme(s))
	}
	return out, nil
}

func (r *TariffRepo) InsertScheme(ctx context.Context, s *tariff.Scheme) error {
	id, err := sqlcgen.New(dbtx(ctx, r.db)).InsertTariffScheme(ctx, sqlcgen.InsertTariffSchemeParams{
		NombreLibre:        s.Name,
		VehicleTypeID:      sql.NullInt64{Int64: s.VehicleTypeID, Valid: s.VehicleTypeID != 0},
		UnidadContratacion: string(s.Unit),
		PermiteCantidad:    boolToInt(s.AllowsQuantity),
		CreadoUtc:          formatTime(time.Now()),
	})
	if err != nil {
		return mapConstraintError(err)
	}
	s.ID = id
	s.Active = true
	return nil
}

func (r *TariffRepo) UpdateScheme(ctx context.Context, s *tariff.Scheme) error {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).UpdateTariffScheme(ctx, sqlcgen.UpdateTariffSchemeParams{
		NombreLibre:        s.Name,
		VehicleTypeID:      sql.NullInt64{Int64: s.VehicleTypeID, Valid: s.VehicleTypeID != 0},
		UnidadContratacion: string(s.Unit),
		PermiteCantidad:    boolToInt(s.AllowsQuantity),
		ID:                 s.ID,
	})
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		return domain.ErrTariffSchemeNotFound
	}
	return nil
}

func (r *TariffRepo) SetSchemeActive(ctx context.Context, id int64, active bool) error {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).SetTariffSchemeActive(ctx, sqlcgen.SetTariffSchemeActiveParams{
		Activo: boolToInt(active), ID: id,
	})
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		return domain.ErrTariffSchemeNotFound
	}
	return nil
}

func (r *TariffRepo) PublishVersion(ctx context.Context, schemeID int64, tiers []tariff.Tier, at time.Time) (*tariff.Version, error) {
	// Ningún llamador puede escribir una fracción vacía, aunque no pase por el
	// caso de uso: la base la rechazaría con un CHECK a mitad de la transacción.
	tiers = tariff.NormalizeTiers(tiers)

	q := sqlcgen.New(dbtx(ctx, r.db))

	num, err := q.NextTariffVersionNumber(ctx, schemeID)
	if err != nil {
		return nil, err
	}
	vid, err := q.InsertTariffVersion(ctx, sqlcgen.InsertTariffVersionParams{
		SchemeID: schemeID, Version: num, PublicadoUtc: formatTime(at),
	})
	if err != nil {
		return nil, mapConstraintError(err)
	}

	for i, t := range tiers {
		if err := q.InsertTariffTier(ctx, sqlcgen.InsertTariffTierParams{
			VersionID:          vid,
			Orden:              int64(i + 1),
			Kind:               string(t.Kind),
			LimiteModo:         nullString(string(t.LimitMode)),
			LimiteMinutos:      nullInt(t.LimitMinutes),
			LimiteHoraLocal:    nullString(t.LimitClockLocal),
			ForzarDiaSiguiente: boolToInt(t.ForceNextDay),
			Repetir:            boolToInt(t.Repeat),
			UnidadMinutos:      nullInt(t.UnitMinutes),
			PrecioMinor:        t.PriceMinor,
			PoliticaFraccion:   string(t.Fraction),
		}); err != nil {
			return nil, mapConstraintError(err)
		}
	}
	return r.VersionByID(ctx, vid)
}
func boolToInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func nullInt(v int) sql.NullInt64 {
	return sql.NullInt64{Int64: int64(v), Valid: v != 0}
}
