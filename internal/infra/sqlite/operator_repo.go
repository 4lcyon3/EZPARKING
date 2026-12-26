package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

type OperatorRepo struct{ db *sql.DB }

func NewOperatorRepo(db *sql.DB) *OperatorRepo { return &OperatorRepo{db: db} }

var _ ports.OperatorRepository = (*OperatorRepo)(nil)

func (r *OperatorRepo) Name(ctx context.Context) (string, error) {
	var name string
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		"SELECT name FROM operator_settings WHERE id = 1").Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return name, nil
}

func (r *OperatorRepo) SetName(ctx context.Context, name string, at time.Time) error {
	_, err := dbtx(ctx, r.db).ExecContext(ctx, `
		INSERT INTO operator_settings(id, name, updated_utc) VALUES(1, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name = excluded.name, updated_utc = excluded.updated_utc`,
		name, formatTime(at))
	return mapConstraintError(err)
}
