// Package ports define los contratos que el dominio necesita.
// Nada aquí importa SQLite, Wails ni librerías externas.
package ports

import (
	"context"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/domain/payment"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
)

type StayRepository interface {
	Insert(ctx context.Context, s *stay.Stay) error
	GetActiveByPlate(ctx context.Context, plate vehicle.Plate) (*stay.Stay, error)
	GetByID(ctx context.Context, id int64) (*stay.Stay, error)
	List(ctx context.Context, f stay.Filter) (stay.Page, error)
	MarkPaid(ctx context.Context, id int64, exitMode string, exitAt time.Time) error
	MarkOut(ctx context.Context, id int64, exitAt time.Time) error
	MarkReopened(ctx context.Context, id int64) error
	CountInside(ctx context.Context) (int, error)
	NextTicketNumber(ctx context.Context) (int64, error)
	UpdateDetails(ctx context.Context, s *stay.Stay) error
}

type TariffRepository interface {
	VersionByID(ctx context.Context, id int64) (*tariff.Version, error)
	ListSchemes(ctx context.Context) ([]tariff.Scheme, error)
	SchemeByID(ctx context.Context, id int64) (*tariff.Scheme, error)
	LatestVersion(ctx context.Context, schemeID int64) (*tariff.Version, error)
}

type PaymentRepository interface {
	InsertCharge(ctx context.Context, c *payment.Charge) (int64, error)
	InsertReversal(ctx context.Context, r *payment.Reversal) error
	GetActiveCharge(ctx context.Context, stayID int64) (*payment.Charge, int64, error)
	IsIdempotencyUsed(ctx context.Context, key string) (bool, error)
	MarkVoided(ctx context.Context, chargeID int64) error
}

type AuditEntry struct {
	Timestamp   time.Time
	Operator    string
	Operation   string
	Entity      string
	EntityID    int64
	BeforeJSON  string
	AfterJSON   string
	Description string
}

type AuditWriter interface {
	Write(ctx context.Context, entry AuditEntry) error
}

// Tx agrupa varias operaciones en una unidad atómica.
type Tx interface {
	Within(ctx context.Context, fn func(ctx context.Context) error) error
}

type Clock interface {
	Now() time.Time
}

type VehicleTypeRepository interface {
	List(ctx context.Context) ([]vehicle.Type, error)
	Get(ctx context.Context, id int64) (*vehicle.Type, error)
}

type InstallationRepository interface {
	Get(ctx context.Context) (installation.Profile, error)
}

type BlacklistChecker interface {
	Lookup(ctx context.Context, plate vehicle.Plate) (reason string, found bool, err error)
}
