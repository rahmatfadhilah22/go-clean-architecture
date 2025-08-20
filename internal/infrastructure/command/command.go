package command

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Commander adalah kontrak minimal yang dipakai di repository.
type Commander interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)

	// WithinTx menjalankan fn dalam transaksi.
	// fn menerima Commander yang terikat pada tx (bukan pool).
	WithinTx(ctx context.Context, fn func(tx Commander) error) error
}

// pgCommander: implementasi Commander berbasis *pgxpool.Pool
type pgCommander struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) Commander {
	return &pgCommander{pool: pool}
}

func (c *pgCommander) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return c.pool.Query(ctx, sql, args...)
}

func (c *pgCommander) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return c.pool.QueryRow(ctx, sql, args...)
}

func (c *pgCommander) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return c.pool.Exec(ctx, sql, args...)
}

func (c *pgCommander) WithinTx(ctx context.Context, fn func(tx Commander) error) error {
	tx, err := c.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	txc := &txCommander{tx: tx}

	if err := fn(txc); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

// txCommander: Commander yang terikat pada pgx.Tx (dipakai di dalam transaksi)
