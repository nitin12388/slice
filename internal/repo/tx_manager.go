package repo

import (
	"context"
	"database/sql"
	"fmt"
)

// ctxKey is a custom type for context keys to avoid collisions.
type ctxKey string

// txKey is the context key for storing the transaction.
const txKey ctxKey = "db_transaction"

// DBTX is an interface that both *sql.DB and *sql.Tx implement.
// This allows repositories to work with either a database connection
// or a transaction, enabling transaction support across multiple repos.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
}

// TxManager handles database transactions using context.
type TxManager struct {
	db *sql.DB
}

// NewTxManager creates a new transaction manager.
func NewTxManager(db *sql.DB) *TxManager {
	return &TxManager{db: db}
}

// WithTransaction executes the given function within a database transaction.
// The transaction is stored in the context, so any repository that uses
// GetDBFromContext will automatically use the transaction.
//
// If the function returns an error, the transaction is rolled back.
// If the function returns nil, the transaction is committed.
func (tm *TxManager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := tm.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Store transaction in context
	txCtx := context.WithValue(ctx, txKey, tx)

	// Execute the function with transaction context
	err = fn(txCtx)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx error: %v, rollback error: %w", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// WithTransactionResult executes the given function within a database transaction
// and returns a result. Uses generics for type-safe return values.
func WithTransactionResult[T any](tm *TxManager, ctx context.Context, fn func(ctx context.Context) (T, error)) (T, error) {
	var result T

	tx, err := tm.db.BeginTx(ctx, nil)
	if err != nil {
		return result, fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Store transaction in context
	txCtx := context.WithValue(ctx, txKey, tx)

	// Execute the function with transaction context
	result, err = fn(txCtx)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return result, fmt.Errorf("tx error: %v, rollback error: %w", err, rbErr)
		}
		return result, err
	}

	if err := tx.Commit(); err != nil {
		return result, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return result, nil
}

// GetTxFromContext retrieves the transaction from context if present.
// Returns nil if no transaction is in the context.
func GetTxFromContext(ctx context.Context) *sql.Tx {
	tx, ok := ctx.Value(txKey).(*sql.Tx)
	if !ok {
		return nil
	}
	return tx
}

// DB returns the underlying database connection.
func (tm *TxManager) DB() *sql.DB {
	return tm.db
}
