package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// SlogHandler dirige el logger de la aplicación y de Wails al mismo registro
// JSON que todo lo demás. Sin esto habría dos archivos en la carpeta de logs:
// uno con rotación y tope, y otro creciendo para siempre.
type SlogHandler struct {
	sink   ports.LogSink
	min    slog.Level
	source string
	mirror io.Writer // opcional: consola durante el desarrollo
	attrs  []slog.Attr
	groups []string
}

func NewSlogHandler(sink ports.LogSink, min slog.Level, source string, mirror io.Writer) *SlogHandler {
	return &SlogHandler{sink: sink, min: min, source: source, mirror: mirror}
}

var _ slog.Handler = (*SlogHandler)(nil)

func (h *SlogHandler) Enabled(_ context.Context, l slog.Level) bool { return l >= h.min }

func (h *SlogHandler) Handle(_ context.Context, r slog.Record) error {
	fields := make(map[string]string, len(h.attrs)+4)
	for _, a := range h.attrs {
		fields[h.key(a.Key)] = a.Value.String()
	}
	r.Attrs(func(a slog.Attr) bool {
		fields[h.key(a.Key)] = a.Value.String()
		return true
	})
	if len(fields) == 0 {
		fields = nil
	}
	h.sink.Write(ports.LogEntry{
		At: r.Time, Level: levelName(r.Level), Source: h.source, Message: r.Message, Fields: fields,
	})
	if h.mirror != nil {
		fmt.Fprintf(h.mirror, "%s %-5s %s\n", r.Time.Format("15:04:05"), levelName(r.Level), r.Message)
	}
	return nil
}

func (h *SlogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append(append([]slog.Attr{}, h.attrs...), attrs...)
	return &clone
}

func (h *SlogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.groups = append(append([]string{}, h.groups...), name)
	return &clone
}

func (h *SlogHandler) key(k string) string {
	if len(h.groups) == 0 {
		return k
	}
	return strings.Join(h.groups, ".") + "." + k
}

func levelName(l slog.Level) string {
	switch {
	case l >= slog.LevelError:
		return "ERROR"
	case l >= slog.LevelWarn:
		return "WARN"
	case l >= slog.LevelInfo:
		return "INFO"
	default:
		return "DEBUG"
	}
}
