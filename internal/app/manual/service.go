// Package manual genera el manual del administrador y lo deja donde el
// usuario puede encontrarlo. Comparte el sumidero de los reportes: un solo
// sitio para todo lo que la aplicación produce.
package manual

import (
	"bytes"
	"context"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/manual"
)

type Deps struct {
	Sink    ports.ExportSink
	Audit   ports.AuditWriter
	Clock   ports.Clock
	Version string
	Vendor  string
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

type Result struct {
	Path     string
	Filename string
	Format   string
}

// Create produce el manual en el formato pedido. El texto plano existe para
// quien necesite pegarlo en un correo o leerlo sin visor de PDF.
func (s *Service) Create(ctx context.Context, format, operator string) (Result, error) {
	now := s.now()
	stamp := now.Format("20060102-150405.000")

	var (
		name string
		data []byte
	)
	if strings.EqualFold(format, "txt") {
		name = "ezparking-manual-" + stamp + ".txt"
		data = []byte(manual.Plain(s.d.Version, s.d.Vendor, now))
	} else {
		name = "ezparking-manual-" + stamp + ".pdf"
		var buf bytes.Buffer
		if err := manual.Render(&buf, s.d.Version, s.d.Vendor, now); err != nil {
			return Result{}, err
		}
		data = buf.Bytes()
	}

	path, err := s.d.Sink.Save(name, data)
	if err != nil {
		return Result{}, err
	}
	if s.d.Audit != nil {
		_ = s.d.Audit.Write(ctx, ports.AuditEntry{
			Timestamp: now, Operator: strings.TrimSpace(operator),
			Operation: "MANUAL_DESCARGAR", Entity: "manual",
			Description: "Manual del administrador descargado: " + name,
		})
	}
	return Result{Path: path, Filename: name, Format: strings.ToLower(format)}, nil
}

func (s *Service) Open(ctx context.Context, path string) error { return s.d.Sink.Open(path) }

func (s *Service) now() time.Time {
	if s.d.Clock == nil {
		return time.Now().UTC()
	}
	return s.d.Clock.Now().UTC()
}
