package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX is the minimal database executor interface required to run queries,
// matching the shape SQLC generates for the pgx driver. Both *pgxpool.Pool
// and pgx.Tx satisfy it, allowing repositories to run identically whether
// or not they are inside a transaction.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type txKey struct{}

// TxManager implements the Unit of Work pattern, allowing services to run
// multiple repository operations atomically within a single transaction.
type TxManager interface {
	// WithinTx executes fn inside a database transaction. If fn returns an
	// error (or panics), the transaction is rolled back; otherwise it is
	// committed. The context passed to fn carries the active transaction
	// so repository calls made with it automatically participate in it.
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type txManager struct {
	pool *pgxpool.Pool
}

// NewTxManager creates a new Unit of Work transaction manager.
func NewTxManager(pool *pgxpool.Pool) TxManager {
	return &txManager{pool: pool}
}

func (m *txManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) (err error) {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("database: failed to begin transaction: %w", err)
	}

	txCtx := context.WithValue(ctx, txKey{}, tx)

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()

	if err = fn(txCtx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("database: rollback failed: %v (original error: %w)", rbErr, err)
		}
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("database: failed to commit transaction: %w", err)
	}

	return nil
}

// Executor returns the active transaction from ctx if one was started via
// TxManager.WithinTx, otherwise it returns the connection pool. Repositories
// use this to obtain the DBTX to pass into SQLC-generated Queries, so they
// transparently participate in an ambient transaction when present.
func Executor(ctx context.Context, pool *pgxpool.Pool) DBTX {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return pool
}
