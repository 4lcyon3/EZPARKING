package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// AuditWriter escribe el registro de auditoría. Es un único INSERT append-only
// que debe funcionar dentro de cualquier transacción, por eso se mantiene
// explícito y no depende del código generado.
type AuditWriter struct{ db *sql.DB }

func NewAuditWriter(db *sql.DB) *AuditWriter { return &AuditWriter{db: db} }

const insertAuditSQL = `INSERT INTO audit_log
(hora_utc, operador, tipo_op, entidad, entidad_id, antes_json, despues_json, descripcion)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

func (w *AuditWriter) Write(ctx context.Context, e ports.AuditEntry) error {
	if e.Operation == "" {
		return errors.New("auditoría: el tipo de operación es obligatorio")
	}
	when := e.Timestamp
	if when.IsZero() {
		when = time.Now()
	}
	_, err := dbtx(ctx, w.db).ExecContext(ctx, insertAuditSQL,
		formatTime(when), nullString(e.Operator), e.Operation, nullString(e.Entity),
		e.EntityID, nullString(e.BeforeJSON), nullString(e.AfterJSON), nullString(e.Description))
	if err != nil {
		return fmt.Errorf("escribir auditoría: %w", err)
	}
	return nil
}

// JSON serializa los valores antes/después de una modificación.
func JSON(v any) string {
	if v == nil {
		return ""
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
