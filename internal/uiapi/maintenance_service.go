package uiapi

import (
	"context"
	"time"

	appmaintenance "github.com/4lcyon3/ezparking/internal/app/maintenance"
)

type MaintenanceService struct {
	svc  *appmaintenance.Service
	auto *appmaintenance.Auto
}

func NewMaintenanceService(s *appmaintenance.Service, a *appmaintenance.Auto) *MaintenanceService {
	return &MaintenanceService{svc: s, auto: a}
}

// Los códigos se registran aquí para no tocar el mapa existente de errors.go.
func init() {
	errorCodes[appmaintenance.ErrBackupNotFound] = "BACKUP_NOT_FOUND"
	errorCodes[appmaintenance.ErrConfirmText] = "RESTORE_CONFIRM_REQUIRED"
	errorCodes[appmaintenance.ErrRestorePending] = "RESTORE_PENDING"
	errorCodes[appmaintenance.ErrBackupInvalid] = "BACKUP_INVALID"
	errorCodes[appmaintenance.ErrNothingPending] = "RESTORE_NOTHING_PENDING"
	errorCodes[appmaintenance.ErrAutoInvalid] = "AUTO_BACKUP_INVALID"
}

type BackupDTO struct {
	Name      string `json:"name"`
	SizeBytes int64  `json:"sizeBytes"`
	CreatedAt string `json:"createdAt"`
}

type AutoConfigDTO struct {
	AutoEnabled     bool   `json:"autoEnabled"`
	IntervalMinutes int    `json:"intervalMinutes"`
	KeepCopies      int    `json:"keepCopies"`
	BackupOnExit    bool   `json:"backupOnExit"`
	LastAttempt     string `json:"lastAttempt"`
	LastSuccess     string `json:"lastSuccess"`
	LastName        string `json:"lastName"`
	LastError       string `json:"lastError"`
	SkippedCount    int64  `json:"skippedCount"`
	NextRun         string `json:"nextRun"`
	MinInterval     int    `json:"minInterval"`
	MaxInterval     int    `json:"maxInterval"`
	MinKeep         int    `json:"minKeep"`
	MaxKeep         int    `json:"maxKeep"`
}

type RestoreOutcomeDTO struct {
	Present    bool   `json:"present"`
	Applied    bool   `json:"applied"`
	Source     string `json:"source"`
	SafetyCopy string `json:"safetyCopy"`
	Error      string `json:"error"`
	At         string `json:"at"`
}

type MaintenanceStatusDTO struct {
	DBPath           string            `json:"dbPath"`
	DBSizeBytes      int64             `json:"dbSizeBytes"`
	Dir              string            `json:"dir"`
	Keep             int               `json:"keep"`
	Count            int               `json:"count"`
	NewestName       string            `json:"newestName"`
	NewestAt         string            `json:"newestAt"`
	NewestAgeMinutes int               `json:"newestAgeMinutes"`
	PINRequired      bool              `json:"pinRequired"`
	PendingSource    string            `json:"pendingSource"`
	PendingAt        string            `json:"pendingAt"`
	ConfirmWord      string            `json:"confirmWord"`
	Auto             AutoConfigDTO     `json:"auto"`
	Outcome          RestoreOutcomeDTO `json:"outcome"`
}

type AutoConfigRequest struct {
	AutoEnabled     bool   `json:"autoEnabled"`
	IntervalMinutes int    `json:"intervalMinutes"`
	KeepCopies      int    `json:"keepCopies"`
	BackupOnExit    bool   `json:"backupOnExit"`
	Operator        string `json:"operator"`
}

type RestorePlanDTO struct {
	Source     string `json:"source"`
	SafetyCopy string `json:"safetyCopy"`
	PreparedAt string `json:"preparedAt"`
}

type RestoreRequest struct {
	Name     string `json:"name"`
	Confirm  string `json:"confirm"`
	PIN      string `json:"pin"`
	Operator string `json:"operator"`
}

type RunResultDTO struct {
	Created bool   `json:"created"`
	Skipped bool   `json:"skipped"`
	Name    string `json:"name"`
	Error   string `json:"error"`
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func toAutoDTO(a appmaintenance.AutoConfig) AutoConfigDTO {
	return AutoConfigDTO{
		AutoEnabled: a.AutoEnabled, IntervalMinutes: a.IntervalMinutes,
		KeepCopies: a.KeepCopies, BackupOnExit: a.BackupOnExit,
		LastAttempt: fmtTime(a.LastAttempt), LastSuccess: fmtTime(a.LastSuccess),
		LastName: a.LastName, LastError: a.LastError, SkippedCount: a.SkippedCount,
		NextRun:     fmtTime(a.NextRun),
		MinInterval: appmaintenance.MinIntervalMinutes, MaxInterval: appmaintenance.MaxIntervalMinutes,
		MinKeep: appmaintenance.MinKeepCopies, MaxKeep: appmaintenance.MaxKeepCopies,
	}
}

func (s *MaintenanceService) Status() (MaintenanceStatusDTO, error) {
	st, err := s.svc.Status(context.Background())
	if err != nil {
		return MaintenanceStatusDTO{}, err
	}
	return MaintenanceStatusDTO{
		DBPath: st.DBPath, DBSizeBytes: st.DBSizeBytes, Dir: st.Dir, Keep: st.Keep,
		Count: st.Count, NewestName: st.NewestName, NewestAt: fmtTime(st.NewestAt),
		NewestAgeMinutes: st.NewestAgeMinutes, PINRequired: st.PINRequired,
		PendingSource: st.PendingSource, PendingAt: fmtTime(st.PendingAt),
		ConfirmWord: appmaintenance.ConfirmWord, Auto: toAutoDTO(st.Auto),
		Outcome: RestoreOutcomeDTO{
			Present: st.Outcome.Present, Applied: st.Outcome.Applied,
			Source: st.Outcome.Source, SafetyCopy: st.Outcome.SafetyCopy,
			Error: st.Outcome.Error, At: fmtTime(st.Outcome.At),
		},
	}, nil
}

func (s *MaintenanceService) List() ([]BackupDTO, error) {
	rows, err := s.svc.List(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]BackupDTO, 0, len(rows))
	for _, b := range rows {
		out = append(out, BackupDTO{Name: b.Name, SizeBytes: b.SizeBytes, CreatedAt: fmtTime(b.CreatedAt)})
	}
	return out, nil
}

func (s *MaintenanceService) SaveAuto(r AutoConfigRequest) error {
	return s.svc.SaveAutoSettings(context.Background(), appmaintenance.AutoInput{
		AutoEnabled: r.AutoEnabled, IntervalMinutes: r.IntervalMinutes,
		KeepCopies: r.KeepCopies, BackupOnExit: r.BackupOnExit, Operator: r.Operator,
	})
}

// RunNow fuerza una copia desde la interfaz y devuelve si se omitió por no
// haber actividad, para que el botón explique lo que pasó en lugar de callar.
func (s *MaintenanceService) RunNow(operator string) (RunResultDTO, error) {
	if s.auto == nil {
		b, err := s.svc.CreateNow(context.Background(), operator)
		if err != nil {
			return RunResultDTO{}, err
		}
		return RunResultDTO{Created: true, Name: b.Name}, nil
	}
	r := s.auto.RunOnce(context.Background(), "manual", true)
	if r.Error != "" {
		return RunResultDTO{Error: r.Error}, nil
	}
	return RunResultDTO{Created: r.Created, Skipped: r.Skipped, Name: r.Name}, nil
}

func (s *MaintenanceService) Verify(name string) error {
	return s.svc.Verify(context.Background(), name)
}

func (s *MaintenanceService) OpenFolder() error {
	return s.svc.OpenFolder(context.Background())
}

func (s *MaintenanceService) PrepareRestore(r RestoreRequest) (RestorePlanDTO, error) {
	p, err := s.svc.PrepareRestore(context.Background(), r.Name, r.Confirm, r.PIN, r.Operator)
	if err != nil {
		return RestorePlanDTO{}, err
	}
	return RestorePlanDTO{Source: p.Source, SafetyCopy: p.SafetyCopy, PreparedAt: fmtTime(p.PreparedAt)}, nil
}

func (s *MaintenanceService) CancelRestore(operator string) error {
	return s.svc.CancelRestore(context.Background(), operator)
}

func (s *MaintenanceService) AcknowledgeRestore(operator string) error {
	return s.svc.AcknowledgeRestore(context.Background(), operator)
}
