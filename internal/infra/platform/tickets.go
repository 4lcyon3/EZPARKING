package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// El comprobante no se archiva: vive en la carpeta temporal del sistema el
// tiempo justo para que el visor lo entregue a la impresora, y se borra solo.
// El asiento de ticket_prints es la única copia duradera: con él se regenera
// el mismo documento cuando haga falta.
const (
	spoolDirName = "ezparking-tickets"
	// spoolGrace deja tiempo al visor a leer y encolar el archivo antes de
	// borrarlo. Start-Process devuelve el control de inmediato.
	spoolGrace = 90 * time.Second
	// spoolMaxAge limpia restos de un cierre abrupto en la siguiente impresión.
	spoolMaxAge = 10 * time.Minute
)

type TicketSpool struct{}

func spoolDir() string { return filepath.Join(os.TempDir(), spoolDirName) }

// Stage escribe el documento en el área temporal. Nunca en los datos del
// negocio: un ticket no es un reporte y no debe confundirse con el historial.
func (TicketSpool) Stage(name string, data []byte) (string, error) {
	dir := spoolDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	purgeSpool(dir)
	path := filepath.Join(dir, filepath.Base(name))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// Discard programa el borrado. Solo toca archivos del área temporal propia:
// una ruta manipulada no puede borrar nada del negocio.
func (TicketSpool) Discard(path string) {
	if !inSpool(path) {
		return
	}
	time.AfterFunc(spoolGrace, func() { _ = os.Remove(path) })
}

func inSpool(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	return filepath.Dir(abs) == spoolDir()
}

func purgeSpool(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-spoolMaxAge)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		fi, err := e.Info()
		if err != nil || fi.ModTime().After(cutoff) {
			continue
		}
		_ = os.Remove(filepath.Join(dir, e.Name()))
	}
}

func (TicketSpool) Open(path string) error {
	if !inSpool(path) {
		return errors.New("el documento no está en el área temporal")
	}
	return openWithSystem(path)
}

// PrintTo entrega el documento a UNA impresora concreta. Depende de que el
// visor registrado para PDF soporte el verbo "printto"; si no lo soporta se
// devuelve error y quien llama ofrece abrirlo para imprimir a mano. Nunca se
// afirma que el papel salió: solo que el trabajo se entregó.
func (TicketSpool) PrintTo(path, printer string) error {
	printer = strings.TrimSpace(printer)
	if printer == "" {
		return errors.New("no hay impresora seleccionada")
	}
	if !inSpool(path) {
		return errors.New("el documento no está en el área temporal")
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("el documento ya no existe: %w", err)
	}
	// Un nombre con comillas rompería la construcción del comando. Los nombres
	// reales de Windows no las llevan; si apareciera, se rechaza en vez de
	// ejecutar algo distinto de lo que el operador eligió.
	if strings.ContainsAny(printer, `"`) {
		return errors.New("el nombre de la impresora no es válido")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	switch runtime.GOOS {
	case "windows":
		script := fmt.Sprintf(
			`$ErrorActionPreference='Stop'; Start-Process -FilePath '%s' -Verb PrintTo -ArgumentList '"%s"'`,
			psQuote(path), psQuote(printer))
		out, err := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive",
			"-WindowStyle", "Hidden", "-Command", script).CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if msg == "" {
				msg = err.Error()
			}
			return fmt.Errorf("el visor no aceptó imprimir en %s: %s", printer, msg)
		}
		return nil
	case "darwin", "linux":
		out, err := exec.CommandContext(ctx, "lp", "-d", printer, path).CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if msg == "" {
				msg = err.Error()
			}
			return fmt.Errorf("no se pudo enviar a %s: %s", printer, msg)
		}
		return nil
	default:
		return errors.New("la impresión directa no está disponible en este sistema")
	}
}

// psQuote escapa comillas simples para una cadena literal de PowerShell.
func psQuote(s string) string { return strings.ReplaceAll(s, "'", "''") }
