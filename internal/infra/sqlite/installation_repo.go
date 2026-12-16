package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

type InstallationRepo struct{ db *sql.DB }

func NewInstallationRepo(db *sql.DB) *InstallationRepo { return &InstallationRepo{db: db} }

var _ ports.InstallationRepository = (*InstallationRepo)(nil)

func (r *InstallationRepo) Get(ctx context.Context) (installation.Profile, error) {
	row, err := sqlcgen.New(dbtx(ctx, r.db)).GetInstallationProfile(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return installation.Profile{}, domain.ErrNoInstallationProfile
	}
	if err != nil {
		return installation.Profile{}, err
	}
	return installation.Profile{
		Currency:       money.CurrencyCode(row.CurrencyCode),
		MinorDigits:    int(row.MinorDigits),
		Country:        row.Pais.String,
		Timezone:       row.Timezone,
		Language:       row.Idioma,
		OnboardingDone: row.OnboardingCompletado != 0,
	}, nil
}
