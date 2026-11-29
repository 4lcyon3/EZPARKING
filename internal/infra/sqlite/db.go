// Package sqlite implementa la persistencia sobre SQLite.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"

	"github.com/4lcyon3/ezparking/migrations"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

// Open abre o crea la base de datos, configura los PRAGMA y aplica migraciones.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	// Los PRAGMA van en el DSN porque se aplican POR CONEXIÓN: si se ejecutaran
	// una sola vez con Exec, solo afectarían a una conexión del pool y las
	// claves foráneas quedarían desactivadas en el resto.
	dsn := "file:" + filepath.ToSlash(path) +
		"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=synchronous(FULL)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir sqlite: %w", err)
	}

	// SQLite admite un único escritor. Serializar el pool elimina SQLITE_BUSY
	// en una app de un solo operador; se revisará si algún día hay más carga.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("conectar sqlite: %w", err)
	}

	var mode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&mode); err != nil {
		db.Close()
		return nil, fmt.Errorf("activar WAL: %w", err)
	}

	if err := Migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Migrate aplica las migraciones pendientes embebidas en el binario.
func Migrate(ctx context.Context, db *sql.DB) error {
	p, err := goose.NewProvider(goose.DialectSQLite3, db, migrations.FS)
	if err != nil {
		return fmt.Errorf("preparar migraciones: %w", err)
	}
	if _, err := p.Up(ctx); err != nil {
		return fmt.Errorf("aplicar migraciones: %w", err)
	}
	return nil
}
