package ports

import (
	"context"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/catalog"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/domain/notify"
)

// Interfaces segregadas por cliente: la pantalla de Configuración consume
// estas; los casos de uso operativos siguen usando sus puertos mínimos.

type ProfileAdmin interface {
	Business(ctx context.Context) (installation.Business, error)
	UpdateBusiness(ctx context.Context, b installation.Business, at time.Time) error
	// HasMovements decide si la divisa ya quedó bloqueada por el trigger.
	HasMovements(ctx context.Context) (bool, error)
}

type VehicleTypeAdmin interface {
	ListAll(ctx context.Context) ([]catalog.VehicleType, error)
	Insert(ctx context.Context, v *catalog.VehicleType) error
	Update(ctx context.Context, v catalog.VehicleType) error
	SetActive(ctx context.Context, id int64, active bool) error
}

type PaymentMethodAdmin interface {
	ListAll(ctx context.Context) ([]catalog.Method, error)
	Insert(ctx context.Context, m *catalog.Method) error
	Update(ctx context.Context, m catalog.Method) error
	SetActive(ctx context.Context, id int64, active bool) error
}

type PenaltyAdmin interface {
	ListAll(ctx context.Context) ([]catalog.Penalty, error)
	Insert(ctx context.Context, p *catalog.Penalty) error
	Update(ctx context.Context, p catalog.Penalty) error
	SetActive(ctx context.Context, id int64, active bool) error
}

type ExpenseCategoryAdmin interface {
	ListAll(ctx context.Context) ([]catalog.Category, error)
	Insert(ctx context.Context, c *catalog.Category) error
	Update(ctx context.Context, c catalog.Category) error
	SetActive(ctx context.Context, id int64, active bool) error
}

type HoursRepository interface {
	List(ctx context.Context) ([]hours.Day, error)
	Update(ctx context.Context, d hours.Day) error
}

type NotificationRepository interface {
	// List devuelve una regla por cada evento del catálogo, aunque no haya
	// fila persistida: la UI siempre muestra el catálogo completo.
	List(ctx context.Context) ([]notify.Rule, error)
	Update(ctx context.Context, code string, active bool, thresholdMinutes int, at time.Time) error
}

// CatalogLifecycle gobierna el retiro de cualquier catálogo con la misma
// semántica que las tarifas: desactivar primero, archivar si tiene historial,
// borrar solo lo que nunca se usó.
type CatalogLifecycle interface {
	Usage(ctx context.Context, kind catalog.Kind, id int64) (usage int, inside int, err error)
	SetArchived(ctx context.Context, kind catalog.Kind, id int64, archived bool) error
	Delete(ctx context.Context, kind catalog.Kind, id int64) error
}
