package tariff

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Snapshot congela las condiciones tarifarias en el instante del ingreso.
// Es la ÚNICA fuente que usa el motor para cobrar: si el administrador cambia
// la tarifa mañana, este documento no se altera (§11.3).
type Snapshot struct {
	SchemeID       int64      `json:"scheme_id"`
	SchemeName     string     `json:"scheme_name"`
	Unit           SchemeUnit `json:"unit"`
	AllowsQuantity bool       `json:"allows_quantity"`
	VersionID      int64      `json:"version_id"`
	Version        int        `json:"version"`
	CapturedAt     time.Time  `json:"captured_at"`
	Tiers          []Tier     `json:"tiers"`
}

func NewSnapshot(s *Scheme, v *Version, at time.Time) Snapshot {
	tiers := make([]Tier, len(v.Tiers))
	copy(tiers, v.Tiers) // copia defensiva: el snapshot no comparte memoria con la versión
	return Snapshot{
		SchemeID: s.ID, SchemeName: s.Name, Unit: s.Unit, AllowsQuantity: s.AllowsQuantity,
		VersionID: v.ID, Version: v.Version, CapturedAt: at.UTC(), Tiers: tiers,
	}
}

func (s Snapshot) JSON() (string, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return "", fmt.Errorf("serializar snapshot de tarifa: %w", err)
	}
	return string(b), nil
}

func ParseSnapshot(raw string) (Snapshot, error) {
	var s Snapshot
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return Snapshot{}, fmt.Errorf("leer snapshot de tarifa: %w", err)
	}
	if len(s.Tiers) == 0 {
		return Snapshot{}, errors.New("el snapshot de tarifa no contiene tramos")
	}
	return s, nil
}
