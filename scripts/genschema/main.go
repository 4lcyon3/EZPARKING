// Comando genschema exporta el esquema migrado para que sqlc lo analice.
// Se ejecuta cada vez que se añade una migración nueva.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

func main() {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "ezparking-schema-")
	must(err)
	defer os.RemoveAll(dir)

	db, err := sqlite.Open(ctx, filepath.Join(dir, "schema.db"))
	must(err)
	defer db.Close()

	// Solo tablas, índices y vistas: los triggers no aportan a sqlc y su
	// sintaxis BEGIN...END rompe el parser.
	rows, err := db.QueryContext(ctx, `
		SELECT type, name, sql FROM sqlite_master
		WHERE sql IS NOT NULL AND name NOT LIKE 'goose_%' AND name NOT LIKE 'sqlite_%'
		  AND type IN ('table','index','view')
		ORDER BY CASE type WHEN 'table' THEN 0 WHEN 'index' THEN 1 ELSE 2 END, name`)
	must(err)
	defer rows.Close()

	var b strings.Builder
	b.WriteString("-- Generado por scripts/genschema. NO editar a mano.\n")
	b.WriteString("-- Fuente de verdad: migrations/*.sql\n\n")
	for rows.Next() {
		var typ, name, ddl string
		must(rows.Scan(&typ, &name, &ddl))
		b.WriteString(ddl)
		b.WriteString(";\n\n")
	}
	must(rows.Err())

	out := filepath.Join("internal", "infra", "sqlite", "schema.sql")
	must(os.WriteFile(out, []byte(b.String()), 0o644))
	fmt.Println("esquema escrito en", out)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
