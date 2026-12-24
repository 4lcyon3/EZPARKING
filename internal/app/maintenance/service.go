// Package maintenance administra las copias de seguridad, su restauración y la
// política de respaldo automático. La política vive aquí; los archivos y la
// base, en los puertos.
package maintenance

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

var (
	ErrBackupNotFound = errors.New("el respaldo indicado no existe")
	ErrConfirmText    = errors.New("escribe RESTAURAR para confirmar la restauración")
	ErrRestorePending = errors.New("ya hay una restauración preparada; cancélala o reinicia")
	ErrBackupInvalid  = errors.New("el respaldo no superó la verificación de integridad")
	ErrNothingPending = errors.New("no hay ninguna restauración preparada")
	ErrAutoInvalid    = errors.New("la configuración de respaldo automático no es válida")
)

// ConfirmWord es la palabra que el administrador debe escribir. Fricción
// deliberada: restaurar reemplaza todo el historial del negocio.
const ConfirmWord = "RESTAURAR"

const (
	MinIntervalMinutes = 5
	MaxIntervalMinutes = 1440
	MinKeepCopies      = 1
	MaxKeepCopies      = 200
)

type Deps struct {
	Backups  ports.BackupManager
	Repo     ports.MaintenanceRepository // opcional: sin él no hay automatización
	Settings ports.SettingsRepository
	Hasher   ports.SecretHasher
	Audit    ports.AuditWriter
	Clock    ports.Clock
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

func (s *Service) clock() time.Time {
	if s.d.Clock == nil {
		return time.Now().UTC()
	}
	return s.d.Clock.Now().UTC()
}

type Backup struct {
	Name      string
	SizeBytes int64
	CreatedAt time.Time
}

type AutoConfig struct {
	AutoEnabled     bool
	IntervalMinutes int
	KeepCopies      int
	BackupOnExit    bool
	LastAttempt     time.Time
	LastSuccess     time.Time
	LastName        string
	LastError       string
	SkippedCount    int64
	NextRun         time.Time
}

// Outcome informa lo que pasó al aplicar una restauración en el arranque.
type Outcome struct {
	Present    bool
	Applied    bool
	Source     string
	SafetyCopy string
	Error      string
	At         time.Time
}

type Status struct {
	DBPath           string
	DBSizeBytes      int64
	Dir              string
	Keep             int
	Count            int
	NewestName       string
	NewestAt         time.Time
	NewestAgeMinutes int
	PINRequired      bool
	PendingSource    string
	PendingAt        time.Time
	Auto             AutoConfig
	Outcome          Outcome
}

type RestorePlan struct {
	Source     string
	SafetyCopy string
	PreparedAt time.Time
}

func (s *Service) AutoSettings(ctx context.Context) (AutoConfig, error) {
	if s.d.Repo == nil {
		return AutoConfig{}, nil
	}
	c, err := s.d.Repo.Config(ctx)
	if err != nil {
		return AutoConfig{}, err
	}
	out := AutoConfig{
		AutoEnabled: c.AutoEnabled, IntervalMinutes: c.IntervalMinutes,
		KeepCopies: c.KeepCopies, BackupOnExit: c.BackupOnExit,
		LastAttempt: c.LastAttempt, LastSuccess: c.LastSuccess,
		LastName: c.LastName, LastError: c.LastError, SkippedCount: c.SkippedCount,
	}
	if c.AutoEnabled && !c.LastSuccess.IsZero() {
		out.NextRun = c.LastSuccess.Add(time.Duration(c.IntervalMinutes) * time.Minute)
	}
	return out, nil
}

type AutoInput struct {
	AutoEnabled     bool
	IntervalMinutes int
	KeepCopies      int
	BackupOnExit    bool
	Operator        string
}

func (s *Service) SaveAutoSettings(ctx context.Context, in AutoInput) error {
	if s.d.Repo == nil {
		return ErrAutoInvalid
	}
	if in.IntervalMinutes < MinIntervalMinutes || in.IntervalMinutes > MaxIntervalMinutes ||
		in.KeepCopies < MinKeepCopies || in.KeepCopies > MaxKeepCopies {
		return ErrAutoInvalid
	}
	cur, err := s.d.Repo.Config(ctx)
	if err != nil {
		return err
	}
	cur.AutoEnabled = in.AutoEnabled
	cur.IntervalMinutes = in.IntervalMinutes
	cur.KeepCopies = in.KeepCopies
	cur.BackupOnExit = in.BackupOnExit
	if err := s.d.Repo.SaveConfig(ctx, cur); err != nil {
		return err
	}
	return s.d.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.clock(), Operator: strings.TrimSpace(in.Operator),
		Operation: "CONFIG_RESPALDO", Entity: "maintenance_settings",
		AfterJSON: encode(map[string]any{
			"automatico": in.AutoEnabled, "intervalo_min": in.IntervalMinutes,
			"conservar": in.KeepCopies, "al_cerrar": in.BackupOnExit,
		}),
		Description: "Política de respaldo automático actualizada",
	})
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	dbPath, dir, keep := s.d.Backups.Paths()
	size, err := s.d.Backups.DBSize()
	if err != nil {
		return Status{}, err
	}
	list, err := s.d.Backups.List()
	if err != nil {
		return Status{}, err
	}
	hash, err := s.d.Settings.AdminPINHash(ctx)
	if err != nil {
		return Status{}, err
	}
	pending, err := s.d.Backups.Pending()
	if err != nil {
		return Status{}, err
	}
	auto, err := s.AutoSettings(ctx)
	if err != nil {
		return Status{}, err
	}
	res, err := s.d.Backups.Outcome()
	if err != nil {
		return Status{}, err
	}
	if auto.KeepCopies > 0 {
		keep = auto.KeepCopies
	}

	out := Status{
		DBPath: dbPath, DBSizeBytes: size, Dir: dir, Keep: keep, Count: len(list),
		PINRequired: hash != "", PendingSource: pending.Source, PendingAt: pending.PreparedAt,
		Auto: auto,
		Outcome: Outcome{
			Present: !res.At.IsZero(), Applied: res.Applied, Source: res.Source,
			SafetyCopy: res.SafetyCopy, Error: res.Error, At: res.At,
		},
	}
	if len(list) > 0 {
		newest := list[0]
		for _, b := range list {
			if b.CreatedAt.After(newest.CreatedAt) {
				newest = b
			}
		}
		out.NewestName = newest.Name
		out.NewestAt = newest.CreatedAt
		out.NewestAgeMinutes = int(s.clock().Sub(newest.CreatedAt).Minutes())
	}
	return out, nil
}

// AcknowledgeRestore cierra el aviso del resultado ya leído. No toca datos:
// solo retira la notificación persistida del arranque.
func (s *Service) AcknowledgeRestore(ctx context.Context, operator string) error {
	res, err := s.d.Backups.Outcome()
	if err != nil {
		return err
	}
	if err := s.d.Backups.ClearOutcome(); err != nil {
		return err
	}
	if res.At.IsZero() {
		return nil
	}
	return s.d.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.clock(), Operator: strings.TrimSpace(operator),
		Operation: "RESTAURACION_AVISO_VISTO", Entity: "backups",
		AfterJSON: encode(map[string]any{
			"origen": res.Source, "aplicada": res.Applied, "error": res.Error,
		}),
		Description: "Aviso de resultado de restauración revisado",
	})
}

func (s *Service) List(ctx context.Context) ([]Backup, error) {
	rows, err := s.d.Backups.List()
	if err != nil {
		return nil, err
	}
	out := make([]Backup, 0, len(rows))
	for _, b := range rows {
		out = append(out, Backup{Name: b.Name, SizeBytes: b.SizeBytes, CreatedAt: b.CreatedAt})
	}
	return out, nil
}

// CreateNow genera una copia, la verifica y aplica la retención. Una copia que
// no se puede abrir no es una copia: el administrador debe saberlo al momento.
//
// El orden importa: la auditoría del propio respaldo se escribe ANTES de
// capturar la huella de actividad. Si se capturara antes, su propia fila de
// auditoría haría parecer que hubo actividad nueva y el siguiente tick volvería
// a respaldar, indefinidamente.
func (s *Service) CreateNow(ctx context.Context, operator string) (Backup, error) {
	b, err := s.d.Backups.Create(ctx)
	if err != nil {
		s.record(ctx, "", err.Error())
		return Backup{}, err
	}
	if err := s.d.Backups.Verify(ctx, b.Name); err != nil {
		s.record(ctx, b.Name, ErrBackupInvalid.Error())
		return Backup{}, ErrBackupInvalid
	}
	s.keep(ctx)

	auditErr := s.d.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.clock(), Operator: strings.TrimSpace(operator), Operation: "RESPALDO_CREAR",
		Entity: "backups", AfterJSON: encode(map[string]any{"archivo": b.Name, "bytes": b.SizeBytes}),
		Description: "Copia de seguridad creada y verificada: " + b.Name,
	})
	s.record(ctx, b.Name, "")
	if auditErr != nil {
		return Backup{}, auditErr
	}
	return Backup{Name: b.Name, SizeBytes: b.SizeBytes, CreatedAt: b.CreatedAt}, nil
}

func (s *Service) record(ctx context.Context, name, failure string) {
	if s.d.Repo == nil {
		return
	}
	stamp, err := s.d.Repo.ActivityStamp(ctx)
	if err != nil {
		stamp = ""
	}
	_ = s.d.Repo.RecordAttempt(ctx, s.clock(), name, failure, stamp)
}

func (s *Service) keep(ctx context.Context) {
	if s.d.Repo == nil {
		_, _, k := s.d.Backups.Paths()
		_, _ = s.d.Backups.Prune(ctx, k)
		return
	}
	c, err := s.d.Repo.Config(ctx)
	if err != nil {
		return
	}
	_, _ = s.d.Backups.Prune(ctx, c.KeepCopies)
}

func (s *Service) Verify(ctx context.Context, name string) error {
	if err := s.d.Backups.Verify(ctx, name); err != nil {
		return ErrBackupInvalid
	}
	return nil
}

func (s *Service) OpenFolder(ctx context.Context) error { return s.d.Backups.OpenFolder() }

// PrepareRestore deja la restauración lista para el próximo arranque. Exige la
// palabra de confirmación y el PIN si está configurado, y crea antes una copia
// del estado actual para que siempre exista un camino de vuelta.
func (s *Service) PrepareRestore(ctx context.Context, name, confirm, pin, operator string) (RestorePlan, error) {
	if strings.TrimSpace(confirm) != ConfirmWord {
		return RestorePlan{}, ErrConfirmText
	}
	hash, err := s.d.Settings.AdminPINHash(ctx)
	if err != nil {
		return RestorePlan{}, err
	}
	if hash != "" && !s.d.Hasher.Verify(hash, pin) {
		return RestorePlan{}, domain.ErrInvalidPIN
	}
	if cur, err := s.d.Backups.Pending(); err != nil {
		return RestorePlan{}, err
	} else if cur.Source != "" {
		return RestorePlan{}, ErrRestorePending
	}
	if err := s.d.Backups.Verify(ctx, name); err != nil {
		return RestorePlan{}, ErrBackupInvalid
	}

	safety, err := s.d.Backups.Create(ctx)
	if err != nil {
		return RestorePlan{}, err
	}
	if err := s.d.Backups.Verify(ctx, safety.Name); err != nil {
		return RestorePlan{}, ErrBackupInvalid
	}

	p, err := s.d.Backups.Stage(ctx, name)
	if err != nil {
		return RestorePlan{}, err
	}
	if err := s.d.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.clock(), Operator: strings.TrimSpace(operator), Operation: "RESTAURACION_PREPARAR",
		Entity: "backups",
		AfterJSON: encode(map[string]any{
			"origen": p.Source, "previo": safety.Name, "se_aplica": "al reiniciar",
		}),
		Description: "Restauración preparada desde " + p.Source + " (previo: " + safety.Name + ")",
	}); err != nil {
		return RestorePlan{}, err
	}
	return RestorePlan{Source: p.Source, SafetyCopy: safety.Name, PreparedAt: p.PreparedAt}, nil
}

func (s *Service) CancelRestore(ctx context.Context, operator string) error {
	cur, err := s.d.Backups.Pending()
	if err != nil {
		return err
	}
	if cur.Source == "" {
		return ErrNothingPending
	}
	if err := s.d.Backups.CancelPending(); err != nil {
		return err
	}
	return s.d.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.clock(), Operator: strings.TrimSpace(operator),
		Operation: "RESTAURACION_CANCELAR", Entity: "backups",
		BeforeJSON:  encode(map[string]any{"origen": cur.Source}),
		Description: "Restauración preparada cancelada: " + cur.Source,
	})
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
