package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

// Store menyatukan pool PostgreSQL dan query sqlc yang dipakai repository.
type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		pool: pool,
		q:    sqlcgen.New(pool),
	}
}

func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

// InTx menjalankan fn dalam satu transaksi. Store yang diberikan ke fn hanya
// boleh dipakai di dalam callback dan tidak boleh disimpan.
func (s *Store) InTx(ctx context.Context, fn func(tx *Store) error) error {
	if s.pool == nil {
		return fmt.Errorf("store tidak memiliki pool untuk transaksi")
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	txStore := &Store{q: sqlcgen.New(tx)}
	if err := fn(txStore); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// DeleteUserInTx menghapus user memakai store transaksi.
func (s *Store) DeleteUserInTx(ctx context.Context, id uuid.UUID) error {
	return s.DeleteUser(ctx, id)
}
