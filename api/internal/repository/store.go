package repository

import (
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
