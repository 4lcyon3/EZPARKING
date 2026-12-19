package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

type ExportSink struct{}

var _ ports.ExportSink = ExportSink{}

func (ExportSink) Save(name string, data []byte) (string, error) {
	dir, err := SubDir("exports")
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

func (ExportSink) Open(path string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}
