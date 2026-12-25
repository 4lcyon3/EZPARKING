package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

type OnboardingRepo struct{ db *sql.DB }

func NewOnboardingRepo(db *sql.DB) *OnboardingRepo { return &OnboardingRepo{db: db} }

var _ ports.OnboardingRepository = (*OnboardingRepo)(nil)

func (r *OnboardingRepo) MarkDone(ctx context.Context, at time.Time) error {
	_ = at
	_, err := dbtx(ctx, r.db).ExecContext(ctx,
		"UPDATE installation_profile SET onboarding_completado = 1 WHERE id = 1")
	return mapConstraintError(err)
}

func (r *OnboardingRepo) HasActivity(ctx context.Context) (bool, error) {
	var n int64
	err := dbtx(ctx, r.db).QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM stays)
		     + (SELECT COUNT(*) FROM payments)
		     + (SELECT COUNT(*) FROM expenses)
		     + (SELECT COUNT(*) FROM withdrawals)`).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *OnboardingRepo) SaveProfile(ctx context.Context, p installation.Profile) error {
	code := strings.ToUpper(strings.TrimSpace(string(p.Currency)))
	if len(code) != 3 {
		return domain.ErrOnboardingInvalid
	}

	if p.MinorDigits != 0 && p.MinorDigits != 2 && p.MinorDigits != 3 {
		return domain.ErrOnboardingInvalid
	}
	tz := strings.TrimSpace(p.Timezone)
	if tz == "" {
		return domain.ErrOnboardingTimezone
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return domain.ErrOnboardingTimezone
	}
	lang := strings.TrimSpace(p.Language)
	if lang == "" {
		lang = "es"
	}

	ex := dbtx(ctx, r.db)

	var current string
	if err := ex.QueryRowContext(ctx,
		"SELECT currency_code FROM installation_profile WHERE id = 1").Scan(&current); err != nil {
		return mapConstraintError(err)
	}
	if !strings.EqualFold(current, code) {
		locked, err := r.hasFinancialMovements(ctx)
		if err != nil {
			return err
		}
		if locked {
			return domain.ErrOnboardingCurrencyLocked
		}
	}

	_, err := ex.ExecContext(ctx, `
		UPDATE installation_profile
		SET currency_code = ?, minor_digits = ?, pais = ?, timezone = ?, idioma = ?
		WHERE id = 1`,
		code, p.MinorDigits, strings.TrimSpace(p.Country), tz, lang)
	return mapConstraintError(err)
}

func (r *OnboardingRepo) hasFinancialMovements(ctx context.Context) (bool, error) {
	var n int64
	err := dbtx(ctx, r.db).QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM payments) + (SELECT COUNT(*) FROM expenses)`).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *OnboardingRepo) ArchiveOtherTypes(ctx context.Context, keepID int64) ([]int64, error) {
	ex := dbtx(ctx, r.db)

	rows, err := ex.QueryContext(ctx,
		"SELECT id FROM vehicle_types WHERE id <> ? AND activo = 1 ORDER BY id", keepID)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, 8)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if len(ids) == 0 {
		return []int64{}, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	_, err = ex.ExecContext(ctx,
		"UPDATE vehicle_types SET activo = 0, archivado = 1 WHERE id IN ("+
			strings.Join(placeholders, ",")+")", args...)
	if err != nil {
		return nil, mapConstraintError(err)
	}
	return ids, nil
}
