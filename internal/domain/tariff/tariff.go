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
	VehicleTypeID  int64 // 0 = aplica a todos los tipos
	Unit           SchemeUnit
	AllowsQuantity bool
	Active         bool
	Archived       bool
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
	ID              int64          `json:"id"`
	VersionID       int64          `json:"version_id"`
	Order           int            `json:"order"`
	Kind            TierKind       `json:"kind"`
	LimitMode       LimitMode      `json:"limit_mode,omitempty"`
	LimitMinutes    int            `json:"limit_minutes,omitempty"`
	LimitClockLocal string         `json:"limit_clock_local,omitempty"`
	ForceNextDay    bool           `json:"force_next_day,omitempty"`
	Repeat          bool           `json:"repeat,omitempty"`
	UnitMinutes     int            `json:"unit_minutes,omitempty"`
	PriceMinor      int64          `json:"price_minor"`
	Fraction        FractionPolicy `json:"fraction"`
}

type Version struct {
	ID        int64
	SchemeID  int64
	Version   int
	Published time.Time
	Tiers     []Tier
}
