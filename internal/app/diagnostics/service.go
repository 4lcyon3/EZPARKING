// Package diagnostics prepara los reportes de soporte y expone el registro
// técnico. El operador solo ve lo primero; el registro queda para quien
// desarrolla, cuando necesita entender un fallo en detalle.
package diagnostics

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// redactedCodes son los códigos cuyo mensaje puede contener un identificador
// del cliente (una placa, un motivo de lista negra). Se sustituyen por un texto
// neutro: el diagnóstico no necesita el dato para entender el fallo.
var redactedCodes = map[string]string{
	"BLACKLIST": "Se detectó una placa restringida (identificador omitido).",
}

const MaxNoteLen = 1000

// reportTimeLayout imprime la hora con su desplazamiento respecto a UTC, para
// que quien recibe el reporte pueda leerla sin换算 mental.
const reportTimeLayout = "2006-01-02 15:04:05 -07:00"

type Deps struct {
	Logs         ports.LogSink
	Support      ports.SupportStore
	Installation ports.InstallationRepository // opcional: solo aporta la zona
	Audit        ports.AuditWriter
	Clock        ports.Clock
	Version      string
	Vendor       string
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

type Overview struct {
	Version    string
	Vendor     string
	Timezone   string
	Dir        string
	Files      []ports.LogFile
	TotalBytes int64
	Counts     map[string]int
	LastAt     time.Time
}

func (s *Service) Overview(ctx context.Context) (Overview, error) {
	st, err := s.d.Logs.Stats()
	if err != nil {
		return Overview{}, err
	}
	out := Overview{
		Version: s.d.Version, Vendor: s.d.Vendor, Dir: st.Dir, Files: st.Files,
		TotalBytes: st.TotalBytes, Counts: st.Counts, LastAt: st.LastAt,
	}
	if out.Counts == nil {
		out.Counts = map[string]int{}
	}
	if s.d.Installation != nil {
		if prof, err := s.d.Installation.Get(ctx); err == nil {
			out.Timezone = prof.Timezone
		}
	}
	return out, nil
}

func (s *Service) Contact(ctx context.Context) Contact { return s.contactInfo(ctx) }

func (s *Service) Packages(ctx context.Context) ([]ports.SupportPackage, error) {
	return s.d.Support.List()
}

func (s *Service) Entries(ctx context.Context, level, query string, limit int) ([]ports.LogEntry, error) {
	rows, err := s.d.Logs.Read(ports.LogFilter{Level: level, Query: query, Limit: limit})
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if alt, ok := redactedCodes[rows[i].Code]; ok {
			rows[i].Message = alt
		}
	}
	return rows, nil
}

// ReportClient registra un fallo ocurrido en la interfaz. La interfaz no puede
// escribir en disco: pasa por aquí para que todo quede en el mismo registro.
func (s *Service) ReportClient(ctx context.Context, level, source, code, message string) {
	s.d.Logs.Write(ports.LogEntry{
		At: s.now(), Level: normalizeLevel(level), Source: orDefault(source, "ui"),
		Code: strings.TrimSpace(code), Message: strings.TrimSpace(message),
	})
}

type ExportResult struct {
	Path     string
	Filename string
	Entries  int
}

// Export arma el reporte de soporte. La nota del operador va primero: sin ella
// quien recibe el archivo tiene mensajes técnicos pero no sabe qué se intentaba
// hacer. Texto plano a propósito: se abre sin herramientas.
//
// Las horas se imprimen en la zona del negocio con su desplazamiento, y el
// nombre lleva milisegundos para que dos reportes del mismo segundo no se pisen.
func (s *Service) Export(ctx context.Context, note string, limit int, operator string) (ExportResult, error) {
	ov, err := s.Overview(ctx)
	if err != nil {
		return ExportResult{}, err
	}
	rows, err := s.Entries(ctx, "", "", limit)
	if err != nil {
		return ExportResult{}, err
	}

	note = strings.TrimSpace(note)
	if len(note) > MaxNoteLen {
		note = note[:MaxNoteLen]
	}

	loc, zoneLabel := s.reportLocation(ov.Timezone)
	now := s.now().In(loc)

	var b strings.Builder
	b.WriteString("ezparking · reporte de soporte\n")
	b.WriteString("==============================\n\n")
	b.WriteString("Adjunta este archivo tal cual al correo de soporte.\n\n")

	b.WriteString("QUÉ REPORTA LA PERSONA QUE USA LA APLICACIÓN\n")
	b.WriteString("--------------------------------------------\n")
	if note == "" {
		b.WriteString("(no se escribió una descripción)\n")
	} else {
		b.WriteString(note + "\n")
	}
	b.WriteString("\n")

	b.WriteString("DATOS DEL EQUIPO\n")
	b.WriteString("----------------\n")
	fmt.Fprintf(&b, "Generado:  %s\n", now.Format(reportTimeLayout))
	fmt.Fprintf(&b, "Versión:   %s\n", ov.Version)
	fmt.Fprintf(&b, "Proveedor: %s\n", ov.Vendor)
	fmt.Fprintf(&b, "Zona:      %s\n", zoneLabel)
	fmt.Fprintf(&b, "Mensajes:  %d (fallos %d · avisos %d · eventos %d)\n",
		len(rows), ov.Counts["ERROR"], ov.Counts["WARN"], ov.Counts["INFO"])
	b.WriteString("\nLas horas de este reporte están en la zona del negocio, con su\n")
	b.WriteString("desplazamiento respecto a UTC al final de cada línea.\n")
	b.WriteString("Este reporte no incluye cobros, importes ni reportes financieros.\n\n")

	b.WriteString("REGISTRO TÉCNICO (de lo más reciente a lo más antiguo)\n")
	b.WriteString("----------------------------------------------------\n")
	if len(rows) == 0 {
		b.WriteString("(sin mensajes registrados)\n")
	}
	for _, e := range rows {
		fmt.Fprintf(&b, "%s  %-5s  %-8s  %s",
			e.At.In(loc).Format(reportTimeLayout), e.Level, e.Source, e.Message)
		if e.Code != "" {
			fmt.Fprintf(&b, "  [%s]", e.Code)
		}
		b.WriteString("\n")
		for k, v := range e.Fields {
			fmt.Fprintf(&b, "    %s=%s\n", k, v)
		}
	}

	name := "ezparking-soporte-" + now.Format("20060102-150405.000") + ".txt"
	path, err := s.d.Support.Save(name, []byte(b.String()))
	if err != nil {
		return ExportResult{}, err
	}
	s.d.Logs.Write(ports.LogEntry{
		At: s.now(), Level: "INFO", Source: "backend",
		Message: "Reporte de soporte generado", Fields: map[string]string{"archivo": name},
	})
	if s.d.Audit != nil {
		_ = s.d.Audit.Write(ctx, ports.AuditEntry{
			Timestamp: s.now(), Operator: strings.TrimSpace(operator),
			Operation: "SOPORTE_REPORTE", Entity: "support",
			Description: "Reporte de soporte generado: " + name,
		})
	}
	return ExportResult{Path: path, Filename: name, Entries: len(rows)}, nil
}

// reportLocation resuelve la zona del negocio para imprimir las horas. Si no
// hay perfil o la zona es inválida, cae a UTC: el reporte nunca deja de
// generarse por una zona mal configurada.
func (s *Service) reportLocation(tz string) (*time.Location, string) {
	if tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			return loc, tz
		}
	}
	return time.UTC, "UTC"
}

func (s *Service) RemovePackage(ctx context.Context, name, operator string) error {
	if err := s.d.Support.Remove(name); err != nil {
		return err
	}
	if s.d.Audit != nil {
		_ = s.d.Audit.Write(ctx, ports.AuditEntry{
			Timestamp: s.now(), Operator: strings.TrimSpace(operator),
			Operation: "SOPORTE_REPORTE_ELIMINAR", Entity: "support",
			Description: "Reporte de soporte eliminado: " + name,
		})
	}
	return nil
}

func (s *Service) OpenPackage(ctx context.Context, path string) error { return s.d.Support.Open(path) }

func (s *Service) OpenFolder(ctx context.Context) error { return s.d.Support.OpenDir() }

func (s *Service) OpenLogsFolder(ctx context.Context) error {
	dir := s.d.Logs.Dir()
	if dir == "" {
		return nil
	}
	return s.d.Support.Open(dir)
}

func (s *Service) now() time.Time {
	if s.d.Clock == nil {
		return time.Now().UTC()
	}
	return s.d.Clock.Now().UTC()
}

func normalizeLevel(v string) string {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "DEBUG", "INFO", "WARN", "ERROR":
		return strings.ToUpper(strings.TrimSpace(v))
	default:
		return "ERROR"
	}
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return strings.TrimSpace(v)
}
