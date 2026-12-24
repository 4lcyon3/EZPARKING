package ports

import "time"

// LogEntry es una línea del registro técnico. Nunca contiene entidades ni
// importes: solo lo necesario para diagnosticar un fallo.
type LogEntry struct {
	At      time.Time
	Level   string // DEBUG | INFO | WARN | ERROR
	Source  string // backend | ui | sql | backup …
	Code    string // código estable del error, si lo hay
	Message string
	Fields  map[string]string
}

type LogFilter struct {
	Level string
	Query string
	Limit int
}

type LogFile struct {
	Name      string
	SizeBytes int64
	Modified  time.Time
}

type LogStats struct {
	Dir        string
	Files      []LogFile
	TotalBytes int64
	Counts     map[string]int
	LastAt     time.Time
}

// LogSink escribe y lee el registro. Write no devuelve error a propósito:
// un fallo al registrar no debe propagarse a la operación del usuario.
type LogSink interface {
	Write(e LogEntry)
	Read(f LogFilter) ([]LogEntry, error)
	Stats() (LogStats, error)
	Dir() string
}
