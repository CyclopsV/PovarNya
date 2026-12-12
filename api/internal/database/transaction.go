package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TransactionManager - Интерфейс для подмены транзаций в базе
type TransactionManager interface {
	// ExecInTransaction - Обертка для функций требующих транзакций
	ExecInTransaction(ctx context.Context, work func(pgx.Tx) error) error
}

// PGXTransactionManager - Реализация TransactionManager для PGX
type PGXTransactionManager struct {
	pool *pgxpool.Pool
}

func NewPGXTransactionManager(p *pgxpool.Pool) *PGXTransactionManager {
	return &PGXTransactionManager{pool: p}
}

func (tm *PGXTransactionManager) ExecInTransaction(ctx context.Context, work func(pgx.Tx) error) error {
	tx, err := tm.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err = work(tx); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}
