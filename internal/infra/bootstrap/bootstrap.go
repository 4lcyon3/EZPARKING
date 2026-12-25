// Package bootstrap arma la infraestructura al iniciar y la cierra ordenadamente.
package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	_ "time/tzdata"

	"github.com/4lcyon3/ezparking/internal/infra/backup"
	"github.com/4lcyon3/ezparking/internal/infra/logging"
	"github.com/4lcyon3/ezparking/internal/infra/platform"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

const (
	dbFileName = "ezparking.db"
	// Valores de reserva: solo se usan si la política configurada no se puede
	// leer. En operación normal manda maintenance_settings.
	defaultKeepBackups  = 14
	defaultBackupPeriod = 24 * time.Hour
)

type Runtime struct {
	DB        *sql.DB
	Logger    *slog.Logger
	DataDir   string
	BackupDir string
	DBPath    string
	closeLog  func()
	Logs      *logging.Logger

	// ExitBackup lo instala main con el respaldo de cierre que respeta la
	// política. Se ejecuta con la base AÚN ABIERTA: el planificador no puede
	// hacerlo desde un defer de main, porque entonces la base ya está cerrada.
	ExitBackup func(context.Context)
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

	logger, logs, closeLog := newLogger(logDir)

	dbPath := filepath.Join(dataDir, dbFileName)
	db, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		closeLog()
		return nil, fmt.Errorf("base de datos: %w", err)
	}
	if err := sqlite.Seed(ctx, db); err != nil {
		closeLog()
		db.Close()
		return nil, fmt.Errorf("catálogo inicial: %w", err)
	}

	rt := &Runtime{
		DB: db, Logger: logger, Logs: logs, DataDir: dataDir,
		BackupDir: backupDir, DBPath: dbPath, closeLog: closeLog,
	}
	logger.Info("base de datos lista", "ruta", dbPath)
	if err := logCatalog(ctx, db, logger); err != nil {
		logger.Error("verificar catálogo", "error", err)
	}

	_, interval, auto, _ := rt.backupPolicy(ctx)
	if auto {
		_, when, err := backup.Newest(backupDir)
		if err != nil {
			logger.Error("listar respaldos", "error", err)
		}
		if when.IsZero() || time.Since(when) >= interval {
			rt.backupNow(ctx)
		}
	}
	return rt, nil
}

// Shutdown respalda y cierra. Wails bloquea el cierre hasta que esta función retorna.
func (r *Runtime) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	if r.ExitBackup != nil {
		r.ExitBackup(ctx)
	} else {
		r.backupNow(ctx)
	}

	if err := r.DB.Close(); err != nil {
		r.Logger.Error("cerrar base de datos", "error", err)
	}
	r.Logger.Info("aplicación cerrada")
	r.closeLog()
}

// backupPolicy lee la política que el administrador configuró. Antes se usaban
// constantes aquí: si alguien pedía conservar 50 copias, el arranque las podaba
// a 14 y borraba 26 que él había decidido mantener.
func (r *Runtime) backupPolicy(ctx context.Context) (keep int, interval time.Duration, auto, onExit bool) {
	keep, interval, auto, onExit = defaultKeepBackups, defaultBackupPeriod, true, true
	cfg, err := sqlite.NewMaintenanceRepo(r.DB).Config(ctx)
	if err != nil {
		return
	}
	if cfg.KeepCopies > 0 {
		keep = cfg.KeepCopies
	}
	if cfg.IntervalMinutes > 0 {
		interval = time.Duration(cfg.IntervalMinutes) * time.Minute
	}
	auto, onExit = cfg.AutoEnabled, cfg.BackupOnExit
	return
}

func (r *Runtime) backupNow(ctx context.Context) {
	path, err := backup.Create(ctx, r.DB, r.BackupDir, time.Now())
	if err != nil {
		r.Logger.Error("respaldo fallido", "error", err)
		return
	}
	r.Logger.Info("respaldo creado", "archivo", filepath.Base(path))

	keep, _, _, _ := r.backupPolicy(ctx)
	if n, err := backup.Prune(r.BackupDir, keep); err != nil {
		r.Logger.Error("retención de respaldos", "error", err)
	} else if n > 0 {
		r.Logger.Info("respaldos antiguos eliminados", "cantidad", n)
	}
}

// newLogger crea UN solo registro para toda la aplicación: el de la aplicación,
// el de Wails y el de los casos de uso escriben en latest.log con la misma
// rotación y el mismo tope. El espejo en consola es para el desarrollo.
func newLogger(dir string) (*slog.Logger, *logging.Logger, func()) {
	l, err := logging.New(dir, logging.Options{})
	if err != nil {
		return slog.New(slog.NewTextHandler(os.Stderr, nil)), nil, func() {}
	}
	h := logging.NewSlogHandler(l, slog.LevelInfo, "app", os.Stderr)
	return slog.New(h), l, func() { _ = l.Close() }
}

// logCatalog deja constancia del estado del catálogo en cada arranque.
// Un catálogo vacío es un fallo silencioso costoso de diagnosticar sin esto.
func logCatalog(ctx context.Context, db *sql.DB, logger *slog.Logger) error {
	counts := map[string]int{}
	for _, table := range []string{"vehicle_types", "tariff_schemes", "payment_methods", "installation_profile"} {
		var n int
		// Nombres de tabla fijos del código, nunca entrada del usuario.
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil {
			return err
		}
		counts[table] = n
	}
	logger.Info("catálogo verificado",
		"tipos", counts["vehicle_types"],
		"tarifas", counts["tariff_schemes"],
		"metodos_pago", counts["payment_methods"],
		"perfil", counts["installation_profile"])
	return nil
}
