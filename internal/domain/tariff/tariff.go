// Package tariff modela las tarifas y sus versiones inmutables.
package tariff

import "time"

type SchemeUnit string

const (
	UnitHour  SchemeUnit = "HORA"
	UnitDay   SchemeUnit = "DIA"
	UnitNight SchemeUnit = "NOCHE"
	UnitBlock SchemeUnit = "BLOQUE"
)

type Scheme struct {
	ID             int64
	Name           string
	VehicleTypeID  int64
	Unit           SchemeUnit
	AllowsQuantity bool
	Active         bool
}

type TierKind string

const TierBlock TierKind = "BLOQUE"
const TierRecurring TierKind = "RECURRENTE"

type LimitMode string

const LimitDuration LimitMode = "DURACION"
const LimitClock LimitMode = "HORA_FIJA"

type FractionPolicy string

const FractionStarted FractionPolicy = "INICIADA_COMPLETA"
const FractionProportional FractionPolicy = "PROPORCIONAL"

type Tier struct {
	ID              int64
	VersionID       int64
	Order           int
	Kind            TierKind
	LimitMode       LimitMode
	LimitMinutes    int
	LimitClockLocal string // "HH:MM"
	ForceNextDay    bool
	Repeat          bool
	UnitMinutes     int
	PriceMinor      int64
	Fraction        FractionPolicy
}

type Version struct {
	ID        int64
	SchemeID  int64
	Version   int
	Published time.Time
	Tiers     []Tier
}
