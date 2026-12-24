// Package notify evalúa qué avisos están vigentes ahora mismo.
//
// Es un componente de SOLO LECTURA: no persiste eventos ni altera el estado.
// Los avisos se derivan de datos que ya existen (estancias, retiros, lista
// negra) y de la verificación real del respaldo. Cada aviso lleva una clave
// estable para que verlo o descartarlo no lo haga reaparecer en cada sondeo.
package notify

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	dnotify "github.com/4lcyon3/ezparking/internal/domain/notify"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// recentWindow acota los hechos puntuales. Un ingreso fuera de horario de hace
// tres días ya no es accionable; los avisos de estado (cobertura, permanencia)
// no llevan ventana: siguen vigentes mientras el vehículo esté dentro.
const recentWindow = 24 * time.Hour

// maxBackupAge es la antigüedad máxima tolerada del respaldo más reciente.
const maxBackupAge = 24 * time.Hour

// maxPerEvent evita que un evento masivo sature la bandeja.
const maxPerEvent = 50

// maxCheckedCache acota el caché de verificación: una entrada por archivo
// comprobado. Sin techo crecería una entrada por respaldo para siempre.
const maxCheckedCache = 32

type Severity string

const (
	SeverityCritical Severity = "CRITICO"
	SeverityWarning  Severity = "AVISO"
)

type Alert struct {
	Key       string // estable entre sondeos: es la identidad de visto/descarte
	Code      string
	Label     string
	Severity  Severity
	Message   string
	Reference string
	StayID    int64
	At        time.Time
}

// StayFact es una estancia dentro del establecimiento con los datos que el
// evaluador necesita. La permanencia se calcula con el reloj inyectado.
type StayFact struct {
	ID            int64
	Ticket        string
	Plate         string
	EntryAt       time.Time
	CoverageUntil time.Time
}

// Fact es un hecho puntual ya ocurrido.
type Fact struct {
	ID        int64
	At        time.Time
	Reference string
	Detail    string
	StayID    int64
}

// Feed es el puerto de lectura del evaluador. Deliberadamente pequeño: el
// evaluador no necesita escribir ni conocer el resto de los repositorios.
type Feed interface {
	ExpiredCoverage(ctx context.Context, now time.Time) ([]StayFact, error)
	Prolonged(ctx context.Context, now time.Time, minMinutes int) ([]StayFact, error)
	OutOfHours(ctx context.Context, since time.Time) ([]Fact, error)
	Thefts(ctx context.Context, since time.Time) ([]Fact, error)
	BlacklistHits(ctx context.Context, since time.Time) ([]Fact, error)
}

// RuleSource es el mínimo del repositorio de notificaciones que ya existe.
type RuleSource interface {
	List(ctx context.Context) ([]dnotify.Rule, error)
}

// BackupState comprueba el respaldo real, no un registro de estado que podría
// quedar obsoleto. Latest devuelve ruta vacía cuando no hay ningún respaldo.
type BackupState interface {
	Latest(ctx context.Context) (path string, at time.Time, err error)
	Check(ctx context.Context, path string) error
}

// RestoreSource expone el resultado de la última restauración aplicada en el
// arranque. Ese momento no tiene interfaz, así que el aviso debe salir por el
// canal normal de notificaciones en cuanto la aplicación abre.
type RestoreSource interface {
	Outcome() (ports.RestoreOutcome, error)
}

type Deps struct {
	Rules   RuleSource
	Feed    Feed
	Backup  BackupState
	Restore RestoreSource // opcional
	Clock   ports.Clock
}

type Service struct {
	d Deps

	mu           sync.Mutex
	checked      map[string]string // ruta → error de verificación ("" = sano)
	checkedOrder []string          // orden de inserción para acotar el caché
}

func New(d Deps) *Service {
	return &Service{d: d, checked: make(map[string]string)}
}

// Pending devuelve los avisos vigentes, críticos primero y luego del más
// reciente al más antiguo. El orden es determinista para que la bandeja no
// baile entre sondeos.
func (s *Service) Pending(ctx context.Context) ([]Alert, error) {
	rules, err := s.d.Rules.List(ctx)
	if err != nil {
		return nil, err
	}
	active := make(map[string]dnotify.Rule, len(rules))
	for _, r := range rules {
		if r.Active {
			active[r.Event.Code] = r
		}
	}
	if len(active) == 0 {
		return nil, nil
	}

	now := s.d.Clock.Now().UTC()
	since := now.Add(-recentWindow)
	out := make([]Alert, 0, 16)

	if r, ok := active["PERIODO_VENCIDO"]; ok {
		rows, err := s.d.Feed.ExpiredCoverage(ctx, now)
		if err != nil {
			return nil, err
		}
		for _, f := range limitStays(rows) {
			out = append(out, Alert{
				Key: "PERIODO_VENCIDO:stay:" + itoa(f.ID), Code: r.Event.Code, Label: r.Event.Label,
				Severity: SeverityWarning,
				Message: fmt.Sprintf("Superó la cobertura contratada, que llegaba hasta %s.",
					f.CoverageUntil.UTC().Format("02/01 15:04")),
				Reference: ref(f.Ticket, f.Plate), StayID: f.ID, At: f.CoverageUntil,
			})
		}
	}

	if r, ok := active["PERMANENCIA_PROLONGADA"]; ok {
		minutes := r.ThresholdMinutes
		if minutes <= 0 {
			minutes = r.Event.DefaultThreshold
		}
		if minutes <= 0 {
			minutes = 720
		}
		rows, err := s.d.Feed.Prolonged(ctx, now, minutes)
		if err != nil {
			return nil, err
		}
		for _, f := range limitStays(rows) {
			elapsed := int(now.Sub(f.EntryAt).Minutes())
			out = append(out, Alert{
				// La clave NO incluye la permanencia: si lo hiciera, el aviso
				// cambiaría de identidad cada minuto y el visto no serviría.
				Key: "PERMANENCIA_PROLONGADA:stay:" + itoa(f.ID), Code: r.Event.Code, Label: r.Event.Label,
				Severity:  SeverityWarning,
				Message:   fmt.Sprintf("Lleva %s dentro, por encima del umbral de %d min.", humanMinutes(elapsed), minutes),
				Reference: ref(f.Ticket, f.Plate), StayID: f.ID, At: f.EntryAt,
			})
		}
	}

	if r, ok := active["FUERA_HORARIO"]; ok {
		rows, err := s.d.Feed.OutOfHours(ctx, since)
		if err != nil {
			return nil, err
		}
		for _, f := range limitFacts(rows) {
			out = append(out, Alert{
				Key: "FUERA_HORARIO:stay:" + itoa(f.StayID), Code: r.Event.Code, Label: r.Event.Label,
				Severity:  SeverityWarning,
				Message:   "Se registró fuera del horario laboral del establecimiento.",
				Reference: f.Reference, StayID: f.StayID, At: f.At,
			})
		}
	}

	if r, ok := active["FUGA"]; ok {
		rows, err := s.d.Feed.Thefts(ctx, since)
		if err != nil {
			return nil, err
		}
		for _, f := range limitFacts(rows) {
			out = append(out, Alert{
				Key: "FUGA:withdrawal:" + itoa(f.ID), Code: r.Event.Code, Label: r.Event.Label,
				Severity:  SeverityCritical,
				Message:   "Salió sin pagar. Se registró el retiro por fuga.",
				Reference: f.Reference, StayID: f.StayID, At: f.At,
			})
		}
	}

	if r, ok := active["LISTA_NEGRA"]; ok {
		rows, err := s.d.Feed.BlacklistHits(ctx, since)
		if err != nil {
			return nil, err
		}
		for _, f := range limitFacts(rows) {
			out = append(out, Alert{
				Key: "LISTA_NEGRA:stay:" + itoa(f.StayID), Code: r.Event.Code, Label: r.Event.Label,
				Severity:  SeverityWarning,
				Message:   "Ingresó una placa restringida. Motivo: " + f.Detail,
				Reference: f.Reference, StayID: f.StayID, At: f.At,
			})
		}
	}

	if r, ok := active["RESPALDO_FALLIDO"]; ok {
		a, err := s.backupAlert(ctx, r, now)
		if err != nil {
			return nil, err
		}
		if a.Key != "" {
			out = append(out, a)
		}
	}

	if r, ok := active["RESTAURACION"]; ok && s.d.Restore != nil {
		res, err := s.d.Restore.Outcome()
		if err != nil {
			return nil, err
		}
		if !res.At.IsZero() {
			a := Alert{
				// La marca de tiempo identifica este arranque concreto: el
				// aviso es estable entre sondeos y nuevo si hay otro intento.
				Key:       "RESTAURACION:" + res.At.UTC().Format("20060102150405"),
				Code:      r.Event.Code,
				Label:     r.Event.Label,
				Reference: res.Source,
				At:        res.At,
			}
			if res.Applied {
				a.Severity = SeverityWarning
				a.Message = "La copia se aplicó correctamente al reiniciar."
				if res.SafetyCopy != "" {
					a.Message += " El estado anterior quedó guardado en " + res.SafetyCopy + "."
				}
			} else {
				a.Severity = SeverityCritical
				a.Message = "La restauración no se aplicó: " + res.Error +
					" La aplicación sigue usando los datos actuales."
			}
			out = append(out, a)
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Severity != out[j].Severity {
			return out[i].Severity == SeverityCritical
		}
		if !out[i].At.Equal(out[j].At) {
			return out[i].At.After(out[j].At)
		}
		return out[i].Key < out[j].Key
	})
	return out, nil
}

// backupAlert comprueba el respaldo más reciente. Verificar integridad es
// costoso, así que el resultado se cachea por ruta con un techo fijo: un
// archivo ya verificado no se reabre en cada sondeo, pero uno nuevo sí.
func (s *Service) backupAlert(ctx context.Context, r dnotify.Rule, now time.Time) (Alert, error) {
	if s.d.Backup == nil {
		return Alert{}, nil
	}
	path, at, err := s.d.Backup.Latest(ctx)
	if err != nil {
		return Alert{}, err
	}
	base := Alert{Code: r.Event.Code, Label: r.Event.Label, Severity: SeverityCritical}

	if path == "" {
		base.Key = "RESPALDO_FALLIDO:ausente"
		base.Message = "Todavía no existe ninguna copia de seguridad."
		base.At = now
		return base, nil
	}

	s.mu.Lock()
	cached, seen := s.checked[path]
	s.mu.Unlock()

	if !seen {
		cached = ""
		if verr := s.d.Backup.Check(ctx, path); verr != nil {
			cached = verr.Error()
		}
		s.mu.Lock()
		s.checked[path] = cached
		s.checkedOrder = append(s.checkedOrder, path)
		for len(s.checkedOrder) > maxCheckedCache {
			oldest := s.checkedOrder[0]
			s.checkedOrder = s.checkedOrder[1:]
			delete(s.checked, oldest)
		}
		s.mu.Unlock()
	}

	if cached != "" {
		base.Key = "RESPALDO_FALLIDO:corrupto:" + path
		base.Message = "El respaldo más reciente no superó la verificación de integridad: " + cached
		base.Reference = path
		base.At = at
		return base, nil
	}

	if now.Sub(at) > maxBackupAge {
		base.Key = "RESPALDO_FALLIDO:antiguo"
		base.Message = fmt.Sprintf("El respaldo más reciente tiene %s. Se espera uno al día.", humanMinutes(int(now.Sub(at).Minutes())))
		base.Reference = path
		base.At = at
		return base, nil
	}
	return Alert{}, nil
}

func limitStays(in []StayFact) []StayFact {
	if len(in) > maxPerEvent {
		return in[:maxPerEvent]
	}
	return in
}

func limitFacts(in []Fact) []Fact {
	if len(in) > maxPerEvent {
		return in[:maxPerEvent]
	}
	return in
}

func ref(ticket, plate string) string {
	if plate == "" {
		return ticket
	}
	return ticket + " · " + plate
}

func humanMinutes(m int) string {
	if m < 60 {
		return fmt.Sprintf("%d min", m)
	}
	h, rest := m/60, m%60
	if rest == 0 {
		return fmt.Sprintf("%d h", h)
	}
	return fmt.Sprintf("%d h %d min", h, rest)
}

func itoa(v int64) string { return fmt.Sprintf("%d", v) }
