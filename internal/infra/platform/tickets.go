package platform

import (
	"os"
	"path/filepath"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// TicketSink guarda los comprobantes en su propia carpeta. Un ticket no es un
// reporte de balance: mezclarlos obligaría al operador a distinguir a mano
// cuál es el archivo oficial del periodo.
type TicketSink struct{}

var _ ports.ExportSink = TicketSink{}

func (TicketSink) Save(name string, data []byte) (string, error) {
	dir, err := SubDir("tickets")
	if err != nil {
		return "", err
	}
	// filepath.Base evita que un nombre manipulado escape de la carpeta.
	path := filepath.Join(dir, filepath.Base(name))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func (TicketSink) Open(path string) error { return openWithSystem(path) }

func (TicketSink) OpenDir() error {
	dir, err := SubDir("tickets")
	if err != nil {
		return err
	}
	return openWithSystem(dir)
}
