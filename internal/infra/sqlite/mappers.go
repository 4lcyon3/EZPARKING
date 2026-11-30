package sqlite

import (
	"database/sql"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
)

// Las fechas se guardan como texto UTC con formato fijo. Al tener siempre la
// misma longitud, el orden lexicográfico coincide con el cronológico y los
// filtros por rango funcionan con simples comparaciones de cadena.
func formatTime(t time.Time) string {
	return t.UTC().Truncate(time.Second).Format(time.RFC3339)
}

func parseTime(s string) (time.Time, error) { return time.Parse(time.RFC3339, s) }

func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// nullPlate convierte la placa vacía en NULL, nunca en cadena vacía.
// El índice único parcial ignora los NULL: por eso pueden coexistir varias
// bicicletas sin placa. Si guardáramos ”, la segunda se rechazaría.
func nullPlate(p vehicle.Plate) sql.NullString {
	return nullString(string(p))
}
