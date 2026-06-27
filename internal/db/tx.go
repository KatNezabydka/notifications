package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// txBeginner is the transaction-starting behaviour RunInTx needs. It is
// satisfied by *pgxpool.Pool in production and by pgxmock in tests.
type txBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// RunInTx runs fn inside a single transaction, committing if fn returns nil and
// rolling back otherwise (or on panic). Build tx-scoped repositories from the
// provided pgx.Tx — the repository constructors accept it directly, e.g.
//
//	db.RunInTx(ctx, pool, func(tx pgx.Tx) error {
//	    notifs := notification.NewRepository(tx)
//	    wallets := wallet.NewRepository(tx)
//	    // both share one transaction, so the writes are atomic
//	    return nil
//	})
//
// so flows like placing a bet and debiting a wallet commit or roll back together.
func RunInTx(ctx context.Context, db txBeginner, fn func(pgx.Tx) error) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op once committed

	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
