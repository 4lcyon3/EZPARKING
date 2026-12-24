package sqlite

import (
	"context"
	"database/sql"
	"time"

	appnotify "github.com/4lcyon3/ezparking/internal/app/notify"
)

// AlertFeed es la lectura del evaluador de notificaciones. Todas las
// sentencias son SELECT parametrizados con LIMIT: el evaluador nunca escribe
// y nunca trae un conjunto sin acotar.
type AlertFeed struct{ db *sql.DB }

func NewAlertFeed(db *sql.DB) *AlertFeed { return &AlertFeed{db: db} }

var _ appnotify.Feed = (*AlertFeed)(nil)

const feedLimit = 200

// ExpiredCoverage: dentro del local y con la cobertura contratada ya vencida.
// cobertura > entrada distingue las tarifas con bloque de las de sola unidad,
// que no tienen periodo contratado y por tanto nunca vencen.
func (r *AlertFeed) ExpiredCoverage(ctx context.Context, now time.Time) ([]appnotify.StayFact, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT id, ticket_code, COALESCE(placa_norm,''), entrada_utc, cobertura_hasta_utc
		FROM stays
		WHERE ocupacion = 'DENTRO'
		  AND cobertura_hasta_utc > entrada_utc
		  AND cobertura_hasta_utc < ?
		ORDER BY cobertura_hasta_utc ASC
		LIMIT ?`, formatTime(now), feedLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]appnotify.StayFact, 0, 16)
	for rows.Next() {
		var f appnotify.StayFact
		var entryRaw, coverRaw string
		if err := rows.Scan(&f.ID, &f.Ticket, &f.Plate, &entryRaw, &coverRaw); err != nil {
			return nil, err
		}
		if f.EntryAt, err = parseTime(entryRaw); err != nil {
			return nil, err
		}
		if f.CoverageUntil, err = parseTime(coverRaw); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *AlertFeed) Prolonged(ctx context.Context, now time.Time, minMinutes int) ([]appnotify.StayFact, error) {
	cutoff := now.Add(-time.Duration(minMinutes) * time.Minute)
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT id, ticket_code, COALESCE(placa_norm,''), entrada_utc, cobertura_hasta_utc
		FROM stays
		WHERE ocupacion = 'DENTRO' AND entrada_utc <= ?
		ORDER BY entrada_utc ASC
		LIMIT ?`, formatTime(cutoff), feedLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]appnotify.StayFact, 0, 16)
	for rows.Next() {
		var f appnotify.StayFact
		var entryRaw, coverRaw string
		if err := rows.Scan(&f.ID, &f.Ticket, &f.Plate, &entryRaw, &coverRaw); err != nil {
			return nil, err
		}
		if f.EntryAt, err = parseTime(entryRaw); err != nil {
			return nil, err
		}
		if f.CoverageUntil, err = parseTime(coverRaw); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *AlertFeed) OutOfHours(ctx context.Context, since time.Time) ([]appnotify.Fact, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT id, entrada_utc, ticket_code, COALESCE(placa_norm,'')
		FROM stays
		WHERE incidencia = 'FUERA_HORARIO' AND entrada_utc >= ?
		ORDER BY entrada_utc DESC
		LIMIT ?`, formatTime(since), feedLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFacts(rows, true)
}

func (r *AlertFeed) Thefts(ctx context.Context, since time.Time) ([]appnotify.Fact, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT w.id, w.hora_utc, s.ticket_code, COALESCE(s.placa_norm,''), w.stay_id
		FROM withdrawals w JOIN stays s ON s.id = w.stay_id
		WHERE w.motivo = 'FUGA' AND w.revertido = 0 AND w.hora_utc >= ?
		ORDER BY w.hora_utc DESC
		LIMIT ?`, formatTime(since), feedLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFacts(rows, false)
}

// BlacklistHits cruza ingresos recientes con la lista negra vigente. No
// necesita un registro de auditoría adicional: el hecho es derivable, y así
// también se detecta una placa añadida a la lista después del ingreso.
func (r *AlertFeed) BlacklistHits(ctx context.Context, since time.Time) ([]appnotify.Fact, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx, `
		SELECT s.id, s.entrada_utc, s.ticket_code, s.placa_norm, b.motivo
		FROM stays s JOIN blacklist b ON b.placa_norm = s.placa_norm
		WHERE b.activo = 1 AND s.entrada_utc >= ?
		ORDER BY s.entrada_utc DESC
		LIMIT ?`, formatTime(since), feedLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]appnotify.Fact, 0, 8)
	for rows.Next() {
		var f appnotify.Fact
		var atRaw, ticket, plate, reason string
		if err := rows.Scan(&f.StayID, &atRaw, &ticket, &plate, &reason); err != nil {
			return nil, err
		}
		if f.At, err = parseTime(atRaw); err != nil {
			return nil, err
		}
		f.ID = f.StayID
		f.Reference = ticket
		if plate != "" {
			f.Reference = ticket + " · " + plate
		}
		f.Detail = reason
		out = append(out, f)
	}
	return out, rows.Err()
}

// scanFacts unifica el escaneo de las consultas de hechos. withStayID indica
// si la cuarta columna es la placa (estancias) o el id de estancia (retiros).
func scanFacts(rows *sql.Rows, withStayID bool) ([]appnotify.Fact, error) {
	out := make([]appnotify.Fact, 0, 8)
	for rows.Next() {
		var f appnotify.Fact
		var atRaw, ticket, plate string
		if withStayID {
			if err := rows.Scan(&f.StayID, &atRaw, &ticket, &plate); err != nil {
				return nil, err
			}
			f.ID = f.StayID
		} else {
			var stayID int64
			if err := rows.Scan(&f.ID, &atRaw, &ticket, &plate, &stayID); err != nil {
				return nil, err
			}
			f.StayID = stayID
		}
		var err error
		if f.At, err = parseTime(atRaw); err != nil {
			return nil, err
		}
		f.Reference = ticket
		if plate != "" {
			f.Reference = ticket + " · " + plate
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
