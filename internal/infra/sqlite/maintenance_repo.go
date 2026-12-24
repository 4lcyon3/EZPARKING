package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

type MaintenanceRepo struct{ db *sql.DB }

func NewMaintenanceRepo(db *sql.DB) *MaintenanceRepo { return &MaintenanceRepo{db: db} }

var _ ports.MaintenanceRepository = (*MaintenanceRepo)(nil)

const maintenanceColumns = `auto_enabled, interval_minutes, keep_copies, backup_on_exit,
	last_attempt_utc, last_success_utc, last_name, last_error, last_activity, skipped_count`

func (r *MaintenanceRepo) Config(ctx context.Context) (ports.MaintenanceConfig, error) {
	var (
		c                               ports.MaintenanceConfig
		auto, onExit                    int64
		attempt, success, name, failure sql.NullString
	)
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		"SELECT "+maintenanceColumns+" FROM maintenance_settings WHERE id = 1").
		Scan(&auto, &c.IntervalMinutes, &c.KeepCopies, &onExit,
			&attempt, &success, &name, &failure, &c.LastActivity, &c.SkippedCount)
	if err != nil {
		return ports.MaintenanceConfig{}, err
	}
	c.AutoEnabled = auto != 0
	c.BackupOnExit = onExit != 0
	c.LastName = name.String
	c.LastError = failure.String
	if attempt.Valid && attempt.String != "" {
		if t, err := parseTime(attempt.String); err == nil {
			c.LastAttempt = t
		}
	}
	if success.Valid && success.String != "" {
		if t, err := parseTime(success.String); err == nil {
			c.LastSuccess = t
		}
	}
	return c, nil
}

// SaveConfig guarda solo la política: el resultado del último intento lo escribe
// RecordAttempt, para que guardar ajustes no borre el historial de ejecución.
func (r *MaintenanceRepo) SaveConfig(ctx context.Context, c ports.MaintenanceConfig) error {
	_, err := dbtx(ctx, r.db).ExecContext(ctx, `
		UPDATE maintenance_settings
		SET auto_enabled = ?, interval_minutes = ?, keep_copies = ?, backup_on_exit = ?
		WHERE id = 1`,
		boolInt(c.AutoEnabled), c.IntervalMinutes, c.KeepCopies, boolInt(c.BackupOnExit))
	return mapConstraintError(err)
}

func (r *MaintenanceRepo) RecordAttempt(ctx context.Context, at time.Time, name, failure, activity string) error {
	var err error
	if failure == "" {
		_, err = dbtx(ctx, r.db).ExecContext(ctx, `
			UPDATE maintenance_settings
			SET last_attempt_utc = ?, last_success_utc = ?, last_name = ?, last_error = NULL,
			    last_activity = ?
			WHERE id = 1`, formatTime(at), formatTime(at), name, activity)
	} else {
		_, err = dbtx(ctx, r.db).ExecContext(ctx, `
			UPDATE maintenance_settings
			SET last_attempt_utc = ?, last_error = ?
			WHERE id = 1`, formatTime(at), failure)
	}
	return mapConstraintError(err)
}

func (r *MaintenanceRepo) CountSkipped(ctx context.Context) error {
	_, err := dbtx(ctx, r.db).ExecContext(ctx,
		"UPDATE maintenance_settings SET skipped_count = skipped_count + 1 WHERE id = 1")
	return mapConstraintError(err)
}

// ActivityStamp resume el estado real de los datos. Los cambios financieros
// insertan filas (cobros, anulaciones, retiros, egresos) y los de configuración
// auditan, así que la combinación detecta ambos sin depender de que toda
// escritura recuerde auditar.
func (r *MaintenanceRepo) ActivityStamp(ctx context.Context) (string, error) {
	var stays, staysMax, payments, paymentsMax, expenses, withdrawals, blacklist, versions, audits int64
	err := dbtx(ctx, r.db).QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM stays),
			(SELECT COALESCE(MAX(id), 0) FROM stays),
			(SELECT COUNT(*) FROM payments),
			(SELECT COALESCE(MAX(id), 0) FROM payments),
			(SELECT COUNT(*) FROM expenses),
			(SELECT COUNT(*) FROM withdrawals),
			(SELECT COUNT(*) FROM blacklist),
			(SELECT COUNT(*) FROM tariff_scheme_versions),
			(SELECT COUNT(*) FROM audit_log)`).
		Scan(&stays, &staysMax, &payments, &paymentsMax, &expenses, &withdrawals, &blacklist, &versions, &audits)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d/%d|%d/%d|%d|%d|%d|%d|%d",
		stays, staysMax, payments, paymentsMax, expenses, withdrawals, blacklist, versions, audits), nil
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
