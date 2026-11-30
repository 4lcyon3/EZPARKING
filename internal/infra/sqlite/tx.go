package sqlite

import (
	"context"
	"database/sql"
)

// DBTX es la superficie común de *sql.DB y *sql.Tx. Es estructuralmente
// idéntica a la que genera sqlc, por eso sirve para ambos sin acoplarnos.
type DBTX interface {
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
	PrepareContext(context.Context, string) (*sql.Stmt, error)
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
}

type txKey struct{}

type TxManager struct{ db *sql.DB }

func NewTxManager(db *sql.DB) *TxManager { return &TxManager{db: db} }

// Within ejecuta fn dentro de una transacción. Si fn devuelve error, se revierte
// todo: pago, penalidades, estado y auditoría desaparecen juntos.
func (m *TxManager) Within(ctx context.Context, fn func(context.Context) error) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op si Commit ya se ejecutó

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}
	return tx.Commit()
}

// dbtx usa la transacción del contexto si existe; si no, la conexión normal.
func dbtx(ctx context.Context, db *sql.DB) DBTX {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}
	return db
}
