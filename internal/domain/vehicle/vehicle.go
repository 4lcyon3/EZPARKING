// Package vehicle define los tipos de vehículo y el valor objeto placa.
package vehicle

import (
	"regexp"
	"strings"
)

// Type describe una categoría configurable de vehículo.
type Type struct {
	ID            int64
	Name          string
	IconKey       string
	RequiresPlate bool
	Active        bool
}

// Plate es el valor objeto que representa una matrícula normalizada.
// Vacío ("") equivale a "sin placa" (bicicletas, etc.).
type Plate string

var plateNorm = regexp.MustCompile(`[^A-Z0-9]+`)

// Normalize convierte la matrícula a su forma canónica: mayúsculas,
// sin espacios, guiones ni puntos. Dos placas distintas escritas por
// el trabajador producen la misma cadena normalizada.
func Normalize(raw string) Plate {
	return Plate(plateNorm.ReplaceAllString(strings.ToUpper(raw), ""))
}

// Valid admite placas vacías (vehículos sin matrícula) y placas de 1 a 20
// caracteres normalizados. La longitud máxima evita ataques de entrada.
func (p Plate) Valid() bool {
	if len(p) == 0 {
		return true
	}
	if len(p) > 20 {
		return false
	}
	for _, r := range p {
		if !((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

func (p Plate) String() string { return string(p) }
