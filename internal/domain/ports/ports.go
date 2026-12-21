// Package ports define los contratos que el dominio necesita.
// Nada aquí importa SQLite, Wails ni librerías externas.
package ports

import (
	"context"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/blacklist"
	"github.com/4lcyon3/ezparking/internal/domain/expense"
	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/domain/metrics"
	"github.com/4lcyon3/ezparking/internal/domain/payment"
	"github.com/4lcyon3/ezparking/internal/domain/report"
	"github.com/4lcyon3/ezparking/internal/domain/settings"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
	"github.com/4lcyon3/ezparking/internal/domain/withdrawal"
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
	MarkWithdrawn(ctx context.Context, id int64, at time.Time, incident string) error
	ReopenAfterWithdrawal(ctx context.Context, id int64) error
}

type TariffRepository interface {
	VersionByID(ctx context.Context, id int64) (*tariff.Version, error)
	ListSchemes(ctx context.Context) ([]tariff.Scheme, error)
	SchemeByID(ctx context.Context, id int64) (*tariff.Scheme, error)
	LatestVersion(ctx context.Context, schemeID int64) (*tariff.Version, error)

	// Escritura. PublishVersion siempre crea una versión nueva: las publicadas
	// son inmutables porque los snapshots de las estancias apuntan a ellas.
	ListAllSchemes(ctx context.Context) ([]tariff.Scheme, error)
	InsertScheme(ctx context.Context, s *tariff.Scheme) error
	UpdateScheme(ctx context.Context, s *tariff.Scheme) error
	SetSchemeActive(ctx context.Context, id int64, active bool) error
	PublishVersion(ctx context.Context, schemeID int64, tiers []tariff.Tier, at time.Time) (*tariff.Version, error)

	CountSchemeUsage(ctx context.Context, schemeID int64) (int, error)
	CountSchemeInside(ctx context.Context, schemeID int64) (int, error)
	DeleteScheme(ctx context.Context, schemeID int64) error
	SetSchemeArchived(ctx context.Context, id int64, archived bool) error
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

type BlacklistRepository interface {
	// Lookup es el contrato que usa el caso de uso de ingreso.
	// Devuelve (motivo, true, nil) si la placa está activa; (vacío, false, nil) si no lo está.
	Lookup(ctx context.Context, plate vehicle.Plate) (string, bool, error)

	// Add crea un registro activo o reactiva uno previamente desactivado.
	Add(ctx context.Context, plate vehicle.Plate, reason string, at time.Time) error
	// Remove desactiva el registro sin borrarlo: el historial se conserva.
	Remove(ctx context.Context, plate vehicle.Plate) error

	List(ctx context.Context, active bool, query string, limit, offset int) ([]blacklist.Entry, int, error)
	Get(ctx context.Context, plate vehicle.Plate) (*blacklist.Entry, error)
}

type PenaltyRepository interface {
	List(ctx context.Context) ([]payment.Penalty, error)
}

type PaymentMethodRepository interface {
	List(ctx context.Context) ([]payment.Method, error)
}

type SettingsRepository interface {
	ExitMode(ctx context.Context) (settings.ExitMode, error)
	SetExitMode(ctx context.Context, mode settings.ExitMode) error

	// AdminPINHash devuelve cadena vacía cuando no hay PIN configurado.
	AdminPINHash(ctx context.Context) (string, error)
	SetAdminPINHash(ctx context.Context, hash string) error
}

// SecretHasher protege credenciales locales. El dominio nunca ve el algoritmo.
type SecretHasher interface {
	Hash(secret string) (string, error)
	Verify(hash, secret string) bool
}
type WithdrawalRepository interface {
	Insert(ctx context.Context, w *withdrawal.Withdrawal) error
	GetActiveByStay(ctx context.Context, stayID int64) (*withdrawal.Withdrawal, error)
	Revert(ctx context.Context, id int64, reason string, at time.Time) error
}

type BlacklistChecker interface {
	Lookup(ctx context.Context, plate vehicle.Plate) (string, bool, error)
}

// PaymentSample es una fila mínima para construir la serie temporal.
type PaymentSample struct {
	At         time.Time
	Kind       string // "COBRO" o "ANULACION"
	TotalMinor int64
}

type MetricsRepository interface {
	InsideNow(ctx context.Context) (int, error)
	ExitedBetween(ctx context.Context, from, to time.Time) (int, error)
	TheftsBetween(ctx context.Context, from, to time.Time) (int, error)
	MoneyBetween(ctx context.Context, from, to time.Time) (metrics.MoneyTotals, error)
	PaymentsBetween(ctx context.Context, from, to time.Time) ([]PaymentSample, error)
}

type ExpenseRepository interface {
	Insert(ctx context.Context, e *expense.Expense) error
	Get(ctx context.Context, id int64) (*expense.Expense, error)
	Void(ctx context.Context, id int64, reason string, at time.Time) error
	List(ctx context.Context, f expense.Filter) (expense.Page, error)
	Categories(ctx context.Context) ([]expense.Category, error)
}

type ReportRepository interface {
	Balance(ctx context.Context, from, to time.Time) (report.Balance, error)
	Movements(ctx context.Context, f report.Filter) (report.Page, error)
	// AllMovements ignora la paginación: la exportación necesita el conjunto completo.
	AllMovements(ctx context.Context, f report.Filter) ([]report.Movement, error)
}

type ReportRenderer interface {
	Render(format report.Format, doc report.Document) ([]byte, error)
}

// ExportSink guarda el archivo generado y lo abre con el programa del sistema.
type ExportSink interface {
	Save(name string, data []byte) (string, error)
	Open(path string) error
}
