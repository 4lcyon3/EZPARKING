package backup

import (
	"context"
	"time"
)

// State adapta las funciones del paquete al puerto que consume el evaluador
// de notificaciones. No añade estado: comprueba los archivos reales.
type State struct{ Dir string }

func (s State) Latest(context.Context) (string, time.Time, error) {
	path, at, err := Newest(s.Dir)
	if err != nil {
		// Carpeta inexistente o vacía no es un fallo del evaluador: significa
		// que aún no hay respaldo, y el evaluador lo reporta como tal.
		return "", time.Time{}, nil
	}
	return path, at, nil
}

func (s State) Check(ctx context.Context, path string) error {
	return Verify(ctx, path)
}
