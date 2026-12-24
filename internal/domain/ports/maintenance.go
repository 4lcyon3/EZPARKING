package ports

import (
	"context"
	"time"
)

// BackupInfo describe una copia existente en disco.
type BackupInfo struct {
	Name      string
	Path      string
	SizeBytes int64
	CreatedAt time.Time
}

// PendingRestore es una restauración preparada que se aplicará al arrancar,
// antes de que ninguna conexión abra la base.
type PendingRestore struct {
	Source     string
	DBPath     string
	StagedPath string
	SafetyDir  string
	PreparedAt time.Time
}

// RestoreOutcome es el resultado de aplicar una restauración en el arranque.
// Se persiste porque ocurre antes de que exista interfaz: sin esto, un fallo
// al restaurar sería invisible y el administrador creería que se aplicó.
type RestoreOutcome struct {
	Applied    bool
	Source     string
	SafetyCopy string
	Error      string
	At         time.Time
}

// BackupManager es la fachada de infraestructura: archivos y base. La política
// (confirmación, PIN, auditoría, copia previa) vive en el caso de uso.
type BackupManager interface {
	Paths() (dbPath, dir string, keep int)
	DBSize() (int64, error)
	List() ([]BackupInfo, error)
	Create(ctx context.Context) (BackupInfo, error)
	Verify(ctx context.Context, name string) error
	Prune(ctx context.Context, keep int) (int, error)
	OpenFolder() error
	Pending() (PendingRestore, error)
	Stage(ctx context.Context, name string) (PendingRestore, error)
	CancelPending() error
	Outcome() (RestoreOutcome, error)
	ClearOutcome() error
}

// MaintenanceConfig es la política de respaldo automático persistida, junto al
// resultado del último intento para que la interfaz pueda mostrarlo.
type MaintenanceConfig struct {
	AutoEnabled     bool
	IntervalMinutes int
	KeepCopies      int
	BackupOnExit    bool
	LastAttempt     time.Time
	LastSuccess     time.Time
	LastName        string
	LastError       string
	// LastActivity es la huella del estado que tenía la base en la última copia
	// exitosa. Si no cambió, no hay nada nuevo que proteger.
	LastActivity string
	SkippedCount int64
}

type MaintenanceRepository interface {
	Config(ctx context.Context) (MaintenanceConfig, error)
	SaveConfig(ctx context.Context, c MaintenanceConfig) error
	// RecordAttempt deja constancia del resultado, éxito o fallo, y de la huella
	// de actividad que tenía la base en ese momento.
	RecordAttempt(ctx context.Context, at time.Time, name, failure, activity string) error
	CountSkipped(ctx context.Context) error
	// ActivityStamp resume el estado de los datos: conteos y máximos de las
	// tablas que la operación modifica, más el registro de auditoría.
	ActivityStamp(ctx context.Context) (string, error)
}
