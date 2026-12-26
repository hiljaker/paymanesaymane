package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

type IdempotencyRecord struct {
	RequestHash    string
	ResponseStatus int
	ResponseBody   []byte
}

func (s *Store) GetIdempotencyRecord(
	ctx context.Context,
	userID uuid.UUID,
	endpoint, key string,
) (IdempotencyRecord, error) {
	row, err := s.q.GetIdempotencyRecord(ctx, sqlcgen.GetIdempotencyRecordParams{
		UserID: userID, Endpoint: endpoint, IdempotencyKey: key,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return IdempotencyRecord{}, ErrNotFound
		}
		return IdempotencyRecord{}, fmt.Errorf("get idempotency record: %w", err)
	}
	return IdempotencyRecord{
		RequestHash: row.RequestHash, ResponseStatus: row.ResponseStatus, ResponseBody: row.ResponseBody,
	}, nil
}

func (s *Store) CreateIdempotencyRecord(
	ctx context.Context,
	userID uuid.UUID,
	endpoint, key, requestHash string,
	status int,
	body []byte,
	createdAt time.Time,
) error {
	if _, err := s.q.CreateIdempotencyRecord(ctx, sqlcgen.CreateIdempotencyRecordParams{
		UserID: userID, Endpoint: endpoint, IdempotencyKey: key, RequestHash: requestHash,
		ResponseStatus: status, ResponseBody: body, CreatedAt: createdAt,
	}); err != nil {
		return fmt.Errorf("create idempotency record: %w", err)
	}
	return nil
}
