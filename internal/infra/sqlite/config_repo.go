package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/domain/notify"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// SQL explícito y parametrizado: la configuración son pocos UPDATE y upserts,
// y así el módulo no depende del código generado para escribir.

type ProfileRepo struct{ db *sql.DB }

func NewProfileRepo(db *sql.DB) *ProfileRepo { return &ProfileRepo{db: db} }

var _ ports.ProfileAdmin = (*ProfileRepo)(nil)

func (r *ProfileRepo) Business(ctx context.Context) (installation.Business, error) {
	var b installation.Business
	var name, tz, lang string
	var doc, addr, phone, country sql.NullString
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		`SELECT nombre_negocio, documento, direccion, telefono, pais, idioma, timezone
		 FROM installation_profile WHERE id = 1`).
		Scan(&name, &doc, &addr, &phone, &country, &lang, &tz)
	if errors.Is(err, sql.ErrNoRows) {
		return b, domain.ErrNoInstallationProfile
	}
	if err != nil {
		return b, err
	}
	return installation.Business{
		Name: name, Document: doc.String, Address: addr.String, Phone: phone.String,
		Country: country.String, Language: lang, Timezone: tz,
	}, nil
}

// UpdateBusiness no toca currency_code ni minor_digits: la divisa la protege
// tg_divisa_bloqueada y los decimales no deben cambiar con cobros registrados.
func (r *ProfileRepo) UpdateBusiness(ctx context.Context, b installation.Business, at time.Time) error {
	_, err := dbtx(ctx, r.db).ExecContext(ctx,
		`UPDATE installation_profile
		 SET nombre_negocio = ?, documento = ?, direccion = ?, telefono = ?,
		     pais = ?, idioma = ?, timezone = ?, actualizado_utc = ?
		 WHERE id = 1`,
		b.Name, nullString(b.Document), nullString(b.Address), nullString(b.Phone),
		nullString(b.Country), b.Language, b.Timezone, formatTime(at))
	return mapConstraintError(err)
}

func (r *ProfileRepo) HasMovements(ctx context.Context) (bool, error) {
	var n int
	err := dbtx(ctx, r.db).QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM payments LIMIT 1)").Scan(&n)
	return n != 0, err
}

type HoursRepo struct{ db *sql.DB }

func NewHoursRepo(db *sql.DB) *HoursRepo { return &HoursRepo{db: db} }

var _ ports.HoursRepository = (*HoursRepo)(nil)

func (r *HoursRepo) List(ctx context.Context) ([]hours.Day, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx,
		`SELECT dia_semana, apertura_local, cierre_local, cerrado, abierto_24h
		 FROM business_hours ORDER BY dia_semana`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]hours.Day, 0, 7)
	for rows.Next() {
		var d hours.Day
		var closed, always int64
		if err := rows.Scan(&d.Weekday, &d.OpenLocal, &d.CloseLocal, &closed, &always); err != nil {
			return nil, err
		}
		d.Closed = closed != 0
		d.AlwaysOpen = always != 0
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *HoursRepo) Update(ctx context.Context, d hours.Day) error {
	res, err := dbtx(ctx, r.db).ExecContext(ctx,
		`UPDATE business_hours SET apertura_local = ?, cierre_local = ?, cerrado = ?, abierto_24h = ?
		 WHERE dia_semana = ?`,
		d.OpenLocal, d.CloseLocal, boolToInt(d.Closed), boolToInt(d.AlwaysOpen), d.Weekday)
	if err != nil {
		return mapConstraintError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrHoursInvalid
	}
	return nil
}

type NotificationRepo struct{ db *sql.DB }

func NewNotificationRepo(db *sql.DB) *NotificationRepo { return &NotificationRepo{db: db} }

var _ ports.NotificationRepository = (*NotificationRepo)(nil)

// List recorre el catálogo del dominio y superpone lo persistido. Un evento
// nuevo aparece automáticamente con sus valores por defecto, sin migración.
func (r *NotificationRepo) List(ctx context.Context) ([]notify.Rule, error) {
	rows, err := dbtx(ctx, r.db).QueryContext(ctx,
		"SELECT evento, activo, umbral_minutos FROM notification_rules")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type stored struct {
		active    bool
		threshold int
	}
	saved := make(map[string]stored)
	for rows.Next() {
		var code string
		var active int64
		var th sql.NullInt64
		if err := rows.Scan(&code, &active, &th); err != nil {
			return nil, err
		}
		saved[code] = stored{active: active != 0, threshold: int(th.Int64)}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]notify.Rule, 0, len(notify.Events))
	for _, e := range notify.Events {
		rule := notify.Rule{Event: e, Active: true, ThresholdMinutes: e.DefaultThreshold}
		if s, ok := saved[e.Code]; ok {
			rule.Active = s.active
			if e.RequiresThreshold && s.threshold > 0 {
				rule.ThresholdMinutes = s.threshold
			}
		}
		out = append(out, rule)
	}
	return out, nil
}

func (r *NotificationRepo) Update(ctx context.Context, code string, active bool, thresholdMinutes int, at time.Time) error {
	if _, ok := notify.EventByCode(code); !ok {
		return domain.ErrNotificationUnknown
	}
	_, err := dbtx(ctx, r.db).ExecContext(ctx,
		`INSERT INTO notification_rules(evento, activo, umbral_minutos, actualizado_utc)
		 VALUES(?,?,?,?)
		 ON CONFLICT(evento) DO UPDATE SET
		   activo = excluded.activo,
		   umbral_minutos = excluded.umbral_minutos,
		   actualizado_utc = excluded.actualizado_utc`,
		code, boolToInt(active), nullInt(thresholdMinutes), formatTime(at))
	return mapConstraintError(err)
}
