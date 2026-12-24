package platform

import (
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

const (
	supportDir    = "soporte"
	supportPrefix = "ezparking-soporte-"
	supportSuffix = ".txt"
)

type SupportStore struct{}

var _ ports.SupportStore = SupportStore{}

func (SupportStore) Dir() string {
	dir, err := SubDir(supportDir)
	if err != nil {
		return ""
	}
	return dir
}

func (s SupportStore) Save(name string, data []byte) (string, error) {
	dir, err := SubDir(supportDir)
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

func (s SupportStore) List() ([]ports.SupportPackage, error) {
	dir, err := SubDir(supportDir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []ports.SupportPackage{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]ports.SupportPackage, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !isSupportName(e.Name()) {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, ports.SupportPackage{
			Name: e.Name(), Path: filepath.Join(dir, e.Name()),
			SizeBytes: fi.Size(), CreatedAt: fi.ModTime().UTC(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// Remove solo acepta nombres con la forma de un reporte generado: nunca un
// archivo cualquiera de la carpeta.
func (s SupportStore) Remove(name string) error {
	base := filepath.Base(name)
	if !isSupportName(base) {
		return errors.New("ese archivo no es un reporte de soporte")
	}
	dir, err := SubDir(supportDir)
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(dir, base))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (SupportStore) Open(path string) error { return openWithSystem(path) }

func (s SupportStore) OpenDir() error {
	dir, err := SubDir(supportDir)
	if err != nil {
		return err
	}
	return openWithSystem(dir)
}

// OpenURL solo acepta https: una página de soporte secuestrada por http podría
// inyectar un correo de phishing en la interfaz de la aplicación.
func (SupportStore) OpenURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return errors.New("la dirección de soporte no es válida")
	}
	return openWithSystem(u.String())
}

func isSupportName(name string) bool {
	return strings.HasPrefix(name, supportPrefix) && strings.HasSuffix(name, supportSuffix)
}

func openWithSystem(path string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}

func SupportDirName() string { return supportDir }
