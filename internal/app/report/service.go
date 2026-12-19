// Package report arma el balance financiero y genera los archivos exportables.
package report

import (
	"context"
	"fmt"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	dmetrics "github.com/4lcyon3/ezparking/internal/domain/metrics"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	dreport "github.com/4lcyon3/ezparking/internal/domain/report"
)

type Deps struct {
	Reports      ports.ReportRepository
	Installation ports.InstallationRepository
	Renderer     ports.ReportRenderer
	Sink         ports.ExportSink
	Clock        ports.Clock
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

// ResolveRange acepta un código rápido o un rango explícito, siempre en la zona
// horaria del establecimiento.
func (s *Service) ResolveRange(ctx context.Context, code, fromRaw, toRaw string) (time.Time, time.Time, error) {
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if code != "" {
		return dmetrics.Resolve(dmetrics.RangeCode(code), s.d.Clock.Now(), prof.Location())
	}
	from, err := time.Parse(time.RFC3339, fromRaw)
	if err != nil {
		return time.Time{}, time.Time{}, domain.ErrInvalidRange
	}
	to, err := time.Parse(time.RFC3339, toRaw)
	if err != nil {
		return time.Time{}, time.Time{}, domain.ErrInvalidRange
	}
	if !to.After(from) {
		return time.Time{}, time.Time{}, domain.ErrInvalidRange
	}
	return from, to, nil
}

func (s *Service) Balance(ctx context.Context, from, to time.Time) (dreport.Balance, error) {
	b, err := s.d.Reports.Balance(ctx, from.UTC(), to.UTC())
	if err != nil {
		return dreport.Balance{}, err
	}
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return dreport.Balance{}, err
	}
	b.Currency, b.Digits, b.From, b.To = string(prof.Currency), prof.MinorDigits, from, to
	return b, nil
}

func (s *Service) Movements(ctx context.Context, f dreport.Filter) (dreport.Page, error) {
	if !f.Kind.Valid() {
		return dreport.Page{}, domain.ErrInvalidRange
	}
	return s.d.Reports.Movements(ctx, f)
}

type ExportResult struct {
	Path     string
	Filename string
	Rows     int
}

func (s *Service) Export(ctx context.Context, f dreport.Filter, format dreport.Format) (ExportResult, error) {
	if !format.Valid() {
		return ExportResult{}, domain.ErrInvalidReportFormat
	}
	b, err := s.Balance(ctx, f.From, f.To)
	if err != nil {
		return ExportResult{}, err
	}
	rows, err := s.d.Reports.AllMovements(ctx, f)
	if err != nil {
		return ExportResult{}, err
	}
	doc := dreport.Document{Title: "ezparking · Reporte financiero", Balance: b, Rows: rows}
	data, err := s.d.Renderer.Render(format, doc)
	if err != nil {
		return ExportResult{}, err
	}
	name := fmt.Sprintf("ezparking-%s-%s.%s",
		f.From.Format("20060102"), f.To.Format("20060102"), string(format))
	path, err := s.d.Sink.Save(name, data)
	if err != nil {
		return ExportResult{}, err
	}
	return ExportResult{Path: path, Filename: name, Rows: len(rows)}, nil
}

func (s *Service) OpenExport(ctx context.Context, path string) error {
	return s.d.Sink.Open(path)
}
