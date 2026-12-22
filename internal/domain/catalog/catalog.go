// Package catalog define las entidades tal como las ve el administrador:
// con estado, uso e historial. Las proyecciones operativas siguen mínimas.
package catalog

import (
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/money"
)

type VehicleType struct {
	ID            int64
	Name          string
	IconKey       string
	RequiresPlate bool
	Active        bool
	Archived      bool
	UsageCount    int
	InsideCount   int
	CreatedAt     time.Time
}

type Method struct {
	ID         int64
	Name       string
	IconKey    string
	Active     bool
	Archived   bool
	UsageCount int
}

type Penalty struct {
	ID          int64
	Name        string
	Description string
	AmountMinor money.Amount
	Active      bool
	Archived    bool
	UsageCount  int
}

type Category struct {
	ID         int64
	Name       string
	Active     bool
	Archived   bool
	UsageCount int
}

// Row es la vista unificada que consume la pantalla de configuración: los cuatro
// catálogos comparten ciclo de vida y la interfaz usa un solo panel.
type Row struct {
	ID            int64
	Name          string
	IconKey       string
	RequiresPlate bool
	Description   string
	AmountMinor   int64
	Active        bool
	Archived      bool
	UsageCount    int
	InsideCount   int
}

type Kind string

const (
	KindTypes      Kind = "types"
	KindMethods    Kind = "methods"
	KindPenalties  Kind = "penalties"
	KindCategories Kind = "categories"
)

func (k Kind) Valid() bool {
	return k == KindTypes || k == KindMethods || k == KindPenalties || k == KindCategories
}

func ValidateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return domain.ErrCatalogNameRequired
	}
	return nil
}

func ValidateAmount(minor int64) error {
	if minor < 0 {
		return domain.ErrCatalogAmountInvalid
	}
	return nil
}

// Catálogo cerrado de iconos. La interfaz dibuja cada clave como SVG propio:
// una clave inventada llegaría a la base y el operador vería un hueco.
var vehicleIcons = []string{
	"car", "suv", "pickup", "van", "minibus", "bus", "truck", "trailer",
	"motorcycle", "scooter", "bicycle", "tricycle", "quad",
	"taxi", "ambulance", "police", "tow", "tractor", "forklift",
}

var methodIcons = []string{
	"cash", "coins", "bank", "transfer", "card", "credit",
	"wallet", "qr", "mobile", "pos", "check", "voucher",
}

func VehicleIcons() []string { return append([]string(nil), vehicleIcons...) }
func MethodIcons() []string  { return append([]string(nil), methodIcons...) }

func ValidateVehicleIcon(key string) error {
	for _, k := range vehicleIcons {
		if k == key {
			return nil
		}
	}
	return domain.ErrCatalogIconInvalid
}

func ValidateMethodIcon(key string) error {
	for _, k := range methodIcons {
		if k == key {
			return nil
		}
	}
	return domain.ErrCatalogIconInvalid
}
