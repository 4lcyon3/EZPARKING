// Package stay modela una estancia de un vehículo en el estacionamiento.
package stay

import (
	"fmt"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
)

// Ocupación: ¿el vehículo está físicamente dentro?
type Occupancy string

const OccupancyInside Occupancy = "DENTRO"
const OccupancyOut Occupancy = "SALIDO"

// Financial: ¿se cobró la estancia?
type Financial string

const FinancialPending Financial = "PENDIENTE"
const FinancialPaid Financial = "PAGADO"
const FinancialVoid Financial = "ANULADO"

// Incident: situación especial (fuera de horario, fuga, etc.)
type Incident string

const (
	IncidentNone           Incident = "NINGUNA"
	IncidentOffHours       Incident = "FUERA_HORARIO"
	IncidentPeriodExpired  Incident = "PERIODO_VENCIDO"
	IncidentTheft          Incident = "FUGA"
	IncidentAuthorizedExit Incident = "RETIRO_AUTORIZADO"
	IncidentOther          Incident = "OTRO"
)

type Stay struct {
	ID                 int64
	TicketCode         string
	VehicleTypeID      int64
	Plate              vehicle.Plate
	Description        string
	EntryAt            time.Time
	TariffVersionID    int64
	QuantityContracted int
	CoverageUntil      time.Time
	TariffSnapshotJSON string

	Occupancy Occupancy
	Financial Financial
	Incident  Incident

	ExitAt   *time.Time
	ExitMode string
	Operator string
}

type Page struct {
	Items []Stay
	Total int
}

// IsOpen indica si la estancia puede recibir un cobro o un retiro.
func (s *Stay) IsOpen() bool {
	return s.Occupancy == OccupancyInside && s.Financial == FinancialPending
}

// IsCharged indica si la estancia ya fue cobrada sin anulación.
func (s *Stay) IsCharged() bool { return s.Financial == FinancialPaid }

// Filter define los criterios de paginación y filtrado para listados.
type Filter struct {
	PlateQuery    string
	TypeID        int64
	Occupancy     *Occupancy
	From, Until   *time.Time
	Limit, Offset int
	SortBy        string
	SortDesc      bool
	Financial     *Financial
}

// Balance es el agregado para el panel principal (un único establecimiento).
type Balance struct {
	Currency       money.CurrencyCode
	ChargesMinor   money.Amount
	ReversalsMinor money.Amount
	ExpensesMinor  money.Amount
	PenaltiesMinor money.Amount
	ChargesCount   int
	ReversalsCount int
	OpenCount      int
	TheftsCount    int
}

// TicketCode formatea el correlativo visible del ticket. Los vehículos sin
// placa se identifican por este código, no por la matrícula.
func TicketCode(n int64) string { return fmt.Sprintf("T-%06d", n) }
