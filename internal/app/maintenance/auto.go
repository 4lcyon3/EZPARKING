package maintenance

import (
	"context"
	"sync"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// tickResolution es la frecuencia del latido interno. El intervalo configurado
// se comprueba en cada latido, así cambiarlo surte efecto sin reiniciar la app.
const tickResolution = time.Minute

// exitTimeout acota el respaldo final. Usa un contexto propio: el de la
// aplicación ya está cancelado cuando se cierra la ventana.
const exitTimeout = 30 * time.Second

type RunResult struct {
	Created bool
	Skipped bool
	Name    string
	Reason  string
	Error   string
}

// Auto ejecuta la política de respaldo: periódico mientras la app está abierta
// y uno final al cerrar. Vive en el backend a propósito: un temporizador de la
// interfaz moriría justo cuando hay que respaldar.
type Auto struct {
	svc  *Service
	repo ports.MaintenanceRepository

	mu      sync.Mutex // serializa tick y cierre: nunca dos VACUUM INTO a la vez
	stop    chan struct{}
	done    chan struct{}
	running bool
}

func NewAuto(svc *Service, repo ports.MaintenanceRepository) *Auto {
	return &Auto{svc: svc, repo: repo}
}

// RunOnce crea una copia si el estado de los datos cambió desde la última copia
// exitosa. Sin cambios se omite: dejar la aplicación abierta un fin de semana
// no debe producir decenas de archivos idénticos.
func (a *Auto) RunOnce(ctx context.Context, reason string, force bool) RunResult {
	a.mu.Lock()
	defer a.mu.Unlock()

	res := RunResult{Reason: reason}
	if a.repo == nil {
		res.Error = "sin repositorio de mantenimiento"
		return res
	}
	cfg, err := a.repo.Config(ctx)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	stamp, err := a.repo.ActivityStamp(ctx)
	if err != nil {
		res.Error = err.Error()
		return res
	}

	if !cfg.LastSuccess.IsZero() && cfg.LastActivity != "" && stamp == cfg.LastActivity {
		_ = a.repo.CountSkipped(ctx)
		res.Skipped = true
		return res
	}

	b, err := a.svc.CreateNow(ctx, "sistema:"+reason)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	_ = force // manual y cierre entran por aquí; la omisión ya se decidió arriba
	res.Created = true
	res.Name = b.Name
	return res
}

// Start arranca el latido. Es idempotente: llamarse dos veces no duplica goroutines.
func (a *Auto) Start() {
	a.mu.Lock()
	if a.running || a.repo == nil {
		a.mu.Unlock()
		return
	}
	a.stop = make(chan struct{})
	a.done = make(chan struct{})
	a.running = true
	stop, done := a.stop, a.done
	a.mu.Unlock()

	go func() {
		defer close(done)
		t := time.NewTicker(tickResolution)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
				cfg, err := a.repo.Config(ctx)
				if err == nil && cfg.AutoEnabled && due(cfg, a.svc.clock()) {
					_ = a.RunOnce(ctx, "intervalo", false)
				}
				cancel()
			}
		}
	}()
}

func due(c ports.MaintenanceConfig, now time.Time) bool {
	if c.LastSuccess.IsZero() {
		return true
	}
	return now.Sub(c.LastSuccess) >= time.Duration(c.IntervalMinutes)*time.Minute
}

// Stop detiene el latido y, si la política lo pide, hace la copia final. Debe
// llamarse con defer en main, después de que Run devuelva el control.
func (a *Auto) Stop() RunResult {
	a.mu.Lock()
	if !a.running {
		a.mu.Unlock()
		return RunResult{Reason: "cierre", Skipped: true}
	}
	close(a.stop)
	done := a.done
	a.running = false
	a.mu.Unlock()

	<-done

	ctx, cancel := context.WithTimeout(context.Background(), exitTimeout)
	defer cancel()

	cfg, err := a.repo.Config(ctx)
	if err != nil || !cfg.BackupOnExit {
		return RunResult{Reason: "cierre", Skipped: true}
	}
	return a.RunOnce(ctx, "cierre", true)
}
