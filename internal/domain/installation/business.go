package installation

import "strings"

// Business son los datos identificativos del establecimiento. No incluye la
// divisa: esa queda protegida por el trigger de la base en cuanto hay un
// movimiento financiero, y se lee desde Profile.
type Business struct {
	Name     string
	Document string
	Address  string
	Phone    string
	Country  string
	Language string
	Timezone string
}

func (b Business) Normalized() Business {
	return Business{
		Name:     strings.TrimSpace(b.Name),
		Document: strings.TrimSpace(b.Document),
		Address:  strings.TrimSpace(b.Address),
		Phone:    strings.TrimSpace(b.Phone),
		Country:  strings.TrimSpace(b.Country),
		Language: strings.TrimSpace(b.Language),
		Timezone: strings.TrimSpace(b.Timezone),
	}
}
