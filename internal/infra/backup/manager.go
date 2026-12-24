package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/infra/platform"
)

// DefaultKeep es la retención aplicada al arrancar. Se muestra en la interfaz
// para que el administrador sepa cuántas copias se conservan.
const DefaultKeep = 14

const (
	dbFileName    = "ezparking.db"
	backupDirName = "backups" // si tu carpeta real se llama distinto, cambia solo esta línea
	markerName    = "restore-pending.json"
	outcomeName   = "restore-result.json"
	stagedSuffix  = ".pending-restore"
)

type Manager struct {
	DB     *sql.DB
	DBPath string
	Dir    string
	Keep   int
}

// NewManager construye la fachada con las rutas reales del entorno.
func NewManager(db *sql.DB) (*Manager, error) {
	dataDir, err := platform.DataDir()
	if err != nil {
		return nil, err
	}
	dir, err := platform.SubDir(backupDirName)
	if err != nil {
		return nil, err
	}
	return &Manager{
		DB:     db,
		DBPath: filepath.Join(dataDir, dbFileName),
		Dir:    dir,
		Keep:   DefaultKeep,
	}, nil
}

var _ ports.BackupManager = (*Manager)(nil)

func (m *Manager) Paths() (string, string, int) { return m.DBPath, m.Dir, m.Keep }

func (m *Manager) DBSize() (int64, error) {
	var total int64
	for _, p := range []string{m.DBPath, m.DBPath + "-wal", m.DBPath + "-shm"} {
		if fi, err := os.Stat(p); err == nil {
			total += fi.Size()
		}
	}
	return total, nil
}

func (m *Manager) resolve(name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(m.Dir, name)
}

func (m *Manager) info(path string) (ports.BackupInfo, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return ports.BackupInfo{}, err
	}
	return ports.BackupInfo{
		Name: filepath.Base(path), Path: path,
		SizeBytes: fi.Size(), CreatedAt: fi.ModTime().UTC(),
	}, nil
}

func (m *Manager) List() ([]ports.BackupInfo, error) {
	names, err := List(m.Dir)
	if err != nil {
		return nil, err
	}
	out := make([]ports.BackupInfo, 0, len(names))
	for _, n := range names {
		bi, err := m.info(m.resolve(n))
		if err != nil {
			continue // una copia borrada a mano no debe romper el listado
		}
		out = append(out, bi)
	}
	return out, nil
}

func (m *Manager) Create(ctx context.Context) (ports.BackupInfo, error) {
	path, err := Create(ctx, m.DB, m.Dir, time.Now().UTC())
	if err != nil {
		return ports.BackupInfo{}, err
	}
	return m.info(path)
}

func (m *Manager) Verify(ctx context.Context, name string) error {
	path := m.resolve(name)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("abrir respaldo: %w", err)
	}
	return Verify(ctx, path)
}

func (m *Manager) Prune(ctx context.Context, keep int) (int, error) {
	if keep <= 0 {
		keep = m.Keep
	}
	return Prune(m.Dir, keep)
}

func (m *Manager) OpenFolder() error {
	if err := os.MkdirAll(m.Dir, 0o755); err != nil {
		return err
	}
	switch runtime.GOOS {
	case "windows":
		return exec.Command("explorer", m.Dir).Start()
	case "darwin":
		return exec.Command("open", m.Dir).Start()
	default:
		return exec.Command("xdg-open", m.Dir).Start()
	}
}

func (m *Manager) dataDir() string { return filepath.Dir(m.DBPath) }

func (m *Manager) markerPath() string { return filepath.Join(m.dataDir(), markerName) }

func (m *Manager) Pending() (ports.PendingRestore, error) {
	return readMarker(m.markerPath())
}

// Stage deja la copia elegida junto a la base y escribe el marcador. No toca
// la base viva: el intercambio lo hace ApplyPending en el próximo arranque.
func (m *Manager) Stage(ctx context.Context, name string) (ports.PendingRestore, error) {
	if cur, err := m.Pending(); err == nil && cur.Source != "" {
		return ports.PendingRestore{}, fmt.Errorf("ya hay una restauración preparada: %s", cur.Source)
	}
	src := m.resolve(name)
	if err := Verify(ctx, src); err != nil {
		return ports.PendingRestore{}, err
	}
	staged := m.DBPath + stagedSuffix
	if err := copyFile(src, staged); err != nil {
		return ports.PendingRestore{}, err
	}
	p := ports.PendingRestore{
		Source: filepath.Base(src), DBPath: m.DBPath, StagedPath: staged,
		SafetyDir: m.Dir, PreparedAt: time.Now().UTC(),
	}
	if err := writeMarker(m.markerPath(), p); err != nil {
		_ = os.Remove(staged)
		return ports.PendingRestore{}, err
	}
	return p, nil
}

func (m *Manager) CancelPending() error {
	p, err := m.Pending()
	if err != nil || p.Source == "" {
		return err
	}
	if err := os.Remove(p.StagedPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	err = os.Remove(m.markerPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (m *Manager) Outcome() (ports.RestoreOutcome, error) {
	return readOutcome(filepath.Join(m.dataDir(), outcomeName))
}

func (m *Manager) ClearOutcome() error {
	err := os.Remove(filepath.Join(m.dataDir(), outcomeName))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// ============ aplicación en el arranque ============

type ApplyResult struct {
	Applied    bool
	Source     string
	SafetyCopy string
}

// ApplyPending debe llamarse ANTES de abrir la base. Sin marcador no hace nada.
func ApplyPending() (ApplyResult, error) {
	dir, err := platform.DataDir()
	if err != nil {
		return ApplyResult{}, err
	}
	return ApplyPendingAt(dir)
}

// ApplyPendingAt es la variante testeable: recibe la carpeta de datos.
// Deja el resultado escrito en disco, tanto si aplica como si falla, porque en
// ese momento todavía no hay interfaz que pueda avisar al administrador.
func ApplyPendingAt(dataDir string) (ApplyResult, error) {
	marker := filepath.Join(dataDir, markerName)
	p, err := readMarker(marker)
	if err != nil {
		writeOutcome(dataDir, ports.RestoreOutcome{Error: err.Error(), At: time.Now().UTC()})
		return ApplyResult{}, err
	}
	if p.Source == "" {
		return ApplyResult{}, nil // arranque normal: sin ruido
	}

	fail := func(e error) (ApplyResult, error) {
		writeOutcome(dataDir, ports.RestoreOutcome{
			Source: p.Source, Error: e.Error(), At: time.Now().UTC(),
		})
		return ApplyResult{}, e
	}

	// La copia preparada se vuelve a verificar: pudo dañarse entre preparación
	// y arranque, y aplicar un archivo corrupto sería peor que no restaurar.
	if err := Verify(context.Background(), p.StagedPath); err != nil {
		return fail(fmt.Errorf("la copia preparada no es válida: %w", err))
	}

	safety := ""
	if _, err := os.Stat(p.DBPath); err == nil {
		if err := os.MkdirAll(p.SafetyDir, 0o755); err != nil {
			return fail(err)
		}
		safety = filepath.Join(p.SafetyDir,
			"previo-restauracion-"+time.Now().UTC().Format("20060102-150405")+".db")
		if err := copyFile(p.DBPath, safety); err != nil {
			return fail(fmt.Errorf("copiar estado previo: %w", err))
		}
	}

	// WAL y SHM pertenecen a la base anterior: si sobrevivieran, SQLite podría
	// reaplicar páginas viejas sobre el archivo restaurado.
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.Remove(p.DBPath + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fail(err)
		}
	}
	if err := os.Remove(p.DBPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fail(err)
	}
	if err := os.Rename(p.StagedPath, p.DBPath); err != nil {
		return fail(fmt.Errorf("instalar copia restaurada: %w", err))
	}
	if err := os.Remove(marker); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fail(err)
	}

	writeOutcome(dataDir, ports.RestoreOutcome{
		Applied: true, Source: p.Source, SafetyCopy: filepath.Base(safety), At: time.Now().UTC(),
	})
	return ApplyResult{Applied: true, Source: p.Source, SafetyCopy: safety}, nil
}

func writeMarker(path string, p ports.PendingRestore) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

func readMarker(path string) (ports.PendingRestore, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ports.PendingRestore{}, nil
	}
	if err != nil {
		return ports.PendingRestore{}, err
	}
	var p ports.PendingRestore
	if err := json.Unmarshal(b, &p); err != nil {
		return ports.PendingRestore{}, fmt.Errorf("marcador de restauración ilegible: %w", err)
	}
	return p, nil
}

func writeOutcome(dataDir string, o ports.RestoreOutcome) {
	b, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dataDir, outcomeName), b, 0o600)
}

func readOutcome(path string) (ports.RestoreOutcome, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ports.RestoreOutcome{}, nil
	}
	if err != nil {
		return ports.RestoreOutcome{}, err
	}
	var o ports.RestoreOutcome
	if err := json.Unmarshal(b, &o); err != nil {
		return ports.RestoreOutcome{}, fmt.Errorf("resultado de restauración ilegible: %w", err)
	}
	return o, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
