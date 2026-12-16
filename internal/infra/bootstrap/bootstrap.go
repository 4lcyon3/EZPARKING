// Package bootstrap arma la infraestructura al iniciar y la cierra ordenadamente.
package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
	_ "time/tzdata"

	"github.com/4lcyon3/ezparking/internal/infra/backup"
	"github.com/4lcyon3/ezparking/internal/infra/platform"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

const (
	dbFileName   = "ezparking.db"
	keepBackups  = 14
	backupPeriod = 24 * time.Hour
)

type Runtime struct {
	DB        *sql.DB
	Logger    *slog.Logger
	DataDir   string
	BackupDir string
	DBPath    string
	closeLog  func()
}

// Start abre la base de datos, aplica migraciones y respalda si toca.
func Start(ctx context.Context) (*Runtime, error) {
	dataDir, err := platform.DataDir()
	if err != nil {
		return nil, fmt.Errorf("carpeta de datos: %w", err)
	}
	logDir, err := platform.SubDir("logs")
	if err != nil {
		return nil, fmt.Errorf("carpeta de logs: %w", err)
	}
	backupDir, err := platform.SubDir("backups")
	if err != nil {
		return nil, fmt.Errorf("carpeta de respaldos: %w", err)
	}

	logger, closeLog := newLogger(logDir)

	dbPath := filepath.Join(dataDir, dbFileName)
	db, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		closeLog()
		return nil, fmt.Errorf("base de datos: %w", err)
	}

	rt := &Runtime{DB: db, Logger: logger, DataDir: dataDir,
		BackupDir: backupDir, DBPath: dbPath, closeLog: closeLog}
	logger.Info("base de datos lista", "ruta", dbPath)

	_, when, err := backup.Newest(backupDir)
	if err != nil {
		logger.Error("listar respaldos", "error", err)
	}
	if when.IsZero() || time.Since(when) >= backupPeriod {
		rt.backupNow(ctx)
	}
	return rt, nil
}

// Shutdown respalda y cierra. Wails bloquea el cierre hasta que esta función retorna.
func (r *Runtime) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r.backupNow(ctx)
	if err := r.DB.Close(); err != nil {
		r.Logger.Error("cerrar base de datos", "error", err)
	}
	r.Logger.Info("aplicación cerrada")
	r.closeLog()
}

func (r *Runtime) backupNow(ctx context.Context) {
	path, err := backup.Create(ctx, r.DB, r.BackupDir, time.Now())
	if err != nil {
		r.Logger.Error("respaldo fallido", "error", err)
		return
	}
	r.Logger.Info("respaldo creado", "archivo", filepath.Base(path))
	if n, err := backup.Prune(r.BackupDir, keepBackups); err != nil {
		r.Logger.Error("retención de respaldos", "error", err)
	} else if n > 0 {
		r.Logger.Info("respaldos antiguos eliminados", "cantidad", n)
	}
}

func newLogger(dir string) (*slog.Logger, func()) {
	f, err := os.OpenFile(filepath.Join(dir, "ezparking.log"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return slog.New(slog.NewTextHandler(os.Stderr, nil)), func() {}
	}
	w := io.MultiWriter(os.Stderr, f)
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo})),
		func() { f.Close() }
}
