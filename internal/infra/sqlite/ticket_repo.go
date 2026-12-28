package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ticket"
)

type TicketRepo struct{ db *sql.DB }

func NewTicketRepo(db *sql.DB) *TicketRepo { return &TicketRepo{db: db} }

func (r *TicketRepo) Count(ctx context.Context, stayID int64) (int, error) {
	var n int
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		"SELECT COUNT(*) FROM ticket_prints WHERE stay_id = ?", stayID).Scan(&n)
	return n, err
}

func (r *TicketRepo) Insert(ctx context.Context, p *ticket.Print) error {
	ex := dbtx(ctx, r.db)
	when := p.PrintedAt
	if when.IsZero() {
		when = time.Now()
	}
	res, err := ex.ExecContext(ctx, `
		INSERT INTO ticket_prints(stay_id, numero, formato, motivo, operador, impreso_utc)
		SELECT ?, COALESCE(MAX(numero),0)+1, ?, ?, ?, ?
		FROM ticket_prints WHERE stay_id = ?`,
		p.StayID, string(p.Format), nullString(p.Reason), nullString(p.Operator),
		formatTime(when), p.StayID)
	if err != nil {
		return mapConstraintError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	p.ID = id
	return ex.QueryRowContext(ctx,
		"SELECT numero FROM ticket_prints WHERE id = ?", id).Scan(&p.Number)
}

func (r *TicketRepo) List(ctx context.Context, stayID int64) ([]ticket.Print, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT id, stay_id, numero, formato, motivo, operador, impreso_utc
		FROM ticket_prints WHERE stay_id = ? ORDER BY numero DESC`, stayID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ticket.Print, 0, 4)
	for rows.Next() {
		var p ticket.Print
		var formato, when string
		var motivo, operador sql.NullString
		if err := rows.Scan(&p.ID, &p.StayID, &p.Number, &formato, &motivo, &operador, &when); err != nil {
			return nil, err
		}
		at, err := parseTime(when)
		if err != nil {
			return nil, err
		}
		p.Format = ticket.Format(formato)
		p.Reason = motivo.String
		p.Operator = operador.String
		p.PrintedAt = at
		out = append(out, p)
	}
	return out, rows.Err()
}
