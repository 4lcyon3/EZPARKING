// Package metrics combina los agregados del repositorio con la serie temporal
// del gráfico. La serie se agrupa aquí, en Go, por día u hora LOCAL: hacerlo en
// SQL por día UTC desplazaría las barras respecto al día real del negocio.
package metrics

import (
	"context"
	"time"

	dmetrics "github.com/4lcyon3/ezparking/internal/domain/metrics"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

type Deps struct {
	Metrics      ports.MetricsRepository
	Installation ports.InstallationRepository
	Clock        ports.Clock
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

func (s *Service) Overview(ctx context.Context, code dmetrics.RangeCode) (dmetrics.Overview, error) {
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return dmetrics.Overview{}, err
	}
	loc := prof.Location()
	now := s.d.Clock.Now()

	from, to, err := dmetrics.Resolve(code, now, loc)
	if err != nil {
		return dmetrics.Overview{}, err
	}
	fromUTC, toUTC := from.UTC(), to.UTC()

	inside, err := s.d.Metrics.InsideNow(ctx)
	if err != nil {
		return dmetrics.Overview{}, err
	}
	exited, err := s.d.Metrics.ExitedBetween(ctx, fromUTC, toUTC)
	if err != nil {
		return dmetrics.Overview{}, err
	}
	thefts, err := s.d.Metrics.TheftsBetween(ctx, fromUTC, toUTC)
	if err != nil {
		return dmetrics.Overview{}, err
	}
	money, err := s.d.Metrics.MoneyBetween(ctx, fromUTC, toUTC)
	if err != nil {
		return dmetrics.Overview{}, err
	}
	samples, err := s.d.Metrics.PaymentsBetween(ctx, fromUTC, toUTC)
	if err != nil {
		return dmetrics.Overview{}, err
	}

	return dmetrics.Overview{
		Summary: dmetrics.Summary{
			InsideNow: inside, Exited: exited, Thefts: thefts,
			Money: money, Currency: string(prof.Currency), Digits: prof.MinorDigits,
			From: from, To: to, RangeCode: code,
		},
		Series: groupSeries(samples, from, to, loc),
	}, nil
}

// groupSeries genera buckets continuos (sin huecos) para que el gráfico no
// salte días u horas sin movimiento: un cero explícito comunica mejor que un vacío.
//
// CONVENCIÓN DE SIGNOS: PaymentSample.TotalMinor llega tal cual está guardado
// en la base, es decir COBRO positivo y ANULACION negativa. Por eso aquí se
// SUMA siempre; restar una anulación ya negativa la convertiría en ingreso.
// La magnitud positiva de las anulaciones solo se calcula en el repositorio,
// para la tarjeta del resumen (MoneyTotals.ReversalsMinor).
func groupSeries(samples []ports.PaymentSample, from, to time.Time, loc *time.Location) []dmetrics.Point {
	hourly := to.Sub(from) <= 48*time.Hour

	keyOf := func(t time.Time) time.Time {
		lt := t.In(loc)
		if hourly {
			return time.Date(lt.Year(), lt.Month(), lt.Day(), lt.Hour(), 0, 0, 0, loc)
		}
		return time.Date(lt.Year(), lt.Month(), lt.Day(), 0, 0, 0, 0, loc)
	}
	labelOf := func(bucket time.Time) string {
		if hourly {
			return bucket.Format("15:00")
		}
		return bucket.Format("02/01")
	}

	sums := make(map[time.Time]*dmetrics.Point)
	counts := make(map[time.Time]int)
	for _, s := range samples {
		b := keyOf(s.At)
		p, ok := sums[b]
		if !ok {
			p = &dmetrics.Point{Label: labelOf(b)}
			sums[b] = p
		}
		p.NetMinor += s.TotalMinor
		if s.Kind == "COBRO" {
			counts[b]++
		}
	}

	out := make([]dmetrics.Point, 0, len(sums)+1)
	start := keyOf(from)
	end := keyOf(to)
	for cur := start; !cur.After(end); cur = cur.Add(bucketStep(hourly)) {
		p, ok := sums[cur]
		if !ok {
			p = &dmetrics.Point{Label: labelOf(cur)}
		}
		p.Charges = counts[cur]
		out = append(out, *p)
	}
	return out
}

func bucketStep(hourly bool) time.Duration {
	if hourly {
		return time.Hour
	}
	return 24 * time.Hour
}
