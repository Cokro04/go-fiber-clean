package transactor

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func NewTransactorFromPool(log *zap.Logger, pool *pgxpool.Pool) (*Transactor, DBGetter) {
	pgxTxGetter := func(ctx context.Context) pgxDB {
		if tx := txFromContext(ctx); tx != nil {
			return tx
		}
		return pool
	}
	dbGetter := func(ctx context.Context) DB {
		if tx := txFromContext(ctx); tx != nil {
			return tx
		}
		return pool
	}
	return &Transactor{
		log:         log,
		pgxTxGetter: pgxTxGetter,
	}, dbGetter
}

type pgxTxGetter func(context.Context) pgxDB

type Transactor struct {
	log *zap.Logger
	pgxTxGetter
}

func (t *Transactor) WithinTransaction(ctx context.Context, txFunc func(context.Context) error) error {
	db := t.pgxTxGetter(ctx)

	tx, err := db.Begin(ctx)
	if err != nil {
		t.log.Error("failed to begin transaction", zap.Error(err))
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	txCtx := txToContext(ctx, tx)
	if err := txFunc(txCtx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		t.log.Error("failed to commit transaction", zap.Error(err))
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
