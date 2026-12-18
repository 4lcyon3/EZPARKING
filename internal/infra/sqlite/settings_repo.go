package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/settings"
)

// SettingsRepo guarda pares clave/valor con sentencias explícitas y parametrizadas.
type SettingsRepo struct{ db *sql.DB }

func NewSettingsRepo(db *sql.DB) *SettingsRepo { return &SettingsRepo{db: db} }

var _ ports.SettingsRepository = (*SettingsRepo)(nil)

const (
	keyExitMode = "modo_salida"
	keyAdminPIN = "pin_admin_hash"
)

func (r *SettingsRepo) read(ctx context.Context, key string, dst any) (bool, error) {
	var raw string
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		"SELECT valor_json FROM settings WHERE clave = ?", key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal([]byte(raw), dst); err != nil {
		return false, nil // valor corrupto: se usa el valor por defecto
	}
	return true, nil
}

func (r *SettingsRepo) write(ctx context.Context, key string, value any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = dbtx(ctx, r.db).ExecContext(ctx, `
		INSERT INTO settings(clave, valor_json, version, actualizado_utc) VALUES(?,?,1,?)
		ON CONFLICT(clave) DO UPDATE SET
			valor_json = excluded.valor_json,
			version = settings.version + 1,
			actualizado_utc = excluded.actualizado_utc`,
		key, string(b), formatTime(time.Now()))
	return err
}

func (r *SettingsRepo) ExitMode(ctx context.Context) (settings.ExitMode, error) {
	var v string
	if _, err := r.read(ctx, keyExitMode, &v); err != nil {
		return settings.ExitManual, err
	}
	return settings.ParseExitMode(v), nil
}

func (r *SettingsRepo) SetExitMode(ctx context.Context, mode settings.ExitMode) error {
	if !mode.Valid() {
		return errors.New("modo de salida inválido")
	}
	return r.write(ctx, keyExitMode, string(mode))
}

func (r *SettingsRepo) AdminPINHash(ctx context.Context) (string, error) {
	var v string
	if _, err := r.read(ctx, keyAdminPIN, &v); err != nil {
		return "", err
	}
	return v, nil
}

func (r *SettingsRepo) SetAdminPINHash(ctx context.Context, hash string) error {
	return r.write(ctx, keyAdminPIN, hash)
}
