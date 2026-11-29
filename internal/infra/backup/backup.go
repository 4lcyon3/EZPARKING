// Package backup crea, verifica y retiene copias de seguridad de la base de datos.
package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	prefix     = "ezparking-"
	suffix     = ".db"
	timeLayout = "20060102-150405.000" // milisegundos: evita colisiones de nombre
)

// Create genera una copia consistente con VACUUM INTO y la verifica.
// Jamás se copia el .db a mano: con WAL activo la copia puede quedar vacía.
func Create(ctx context.Context, db *sql.DB, dir string, now time.Time) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("crear carpeta de respaldos: %w", err)
	}
	target := filepath.Join(dir, prefix+now.UTC().Format(timeLayout)+suffix)
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", target); err != nil {
		return "", fmt.Errorf("generar respaldo: %w", err)
	}
	if err := Verify(ctx, target); err != nil {
		return target, err
	}
	return target, nil
}

// Verify abre el respaldo en solo lectura y comprueba integridad y esquema.
func Verify(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return fmt.Errorf("abrir respaldo: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	var status string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&status); err != nil {
		return fmt.Errorf("comprobar integridad: %w", err)
	}
	if status != "ok" {
		return fmt.Errorf("respaldo corrupto: %s", status)
	}

	var tables int
	q := `SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('stays','payments','audit_log')`
	if err := db.QueryRowContext(ctx, q).Scan(&tables); err != nil {
		return fmt.Errorf("leer esquema del respaldo: %w", err)
	}
	if tables != 3 {
		return errors.New("el respaldo no contiene el esquema completo")
	}
	return nil
}

// List devuelve los respaldos válidos, del más antiguo al más reciente.
// Ignora cualquier archivo cuyo nombre no sea una marca de tiempo válida.
func List(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	type snap struct {
		name string
		when time.Time
	}
	snaps := make([]snap, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		stamp, ok := stampOf(e.Name())
		if !ok {
			continue
		}
		when, err := time.Parse(timeLayout, stamp)
		if err != nil {
			continue
		}
		snaps = append(snaps, snap{name: e.Name(), when: when})
	}
	sort.Slice(snaps, func(i, j int) bool { return snaps[i].when.Before(snaps[j].when) })

	out := make([]string, len(snaps))
	for i, s := range snaps {
		out[i] = s.name
	}
	return out, nil
}

// Newest devuelve la ruta y fecha del respaldo más reciente; fecha cero si no hay.
func Newest(dir string) (string, time.Time, error) {
	names, err := List(dir)
	if err != nil || len(names) == 0 {
		return "", time.Time{}, err
	}
	last := names[len(names)-1]
	stamp, _ := stampOf(last)
	when, err := time.Parse(timeLayout, stamp)
	if err != nil {
		return "", time.Time{}, err
	}
	return filepath.Join(dir, last), when, nil
}

// Prune conserva los keep respaldos más recientes y borra el resto.
func Prune(dir string, keep int) (int, error) {
	names, err := List(dir)
	if err != nil {
		return 0, err
	}
	removed := 0
	for i := 0; i < len(names)-keep; i++ {
		if err := os.Remove(filepath.Join(dir, names[i])); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

func stampOf(name string) (string, bool) {
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return "", false
	}
	return strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix), true
}
