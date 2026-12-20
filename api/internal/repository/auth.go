package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

type UserRecord struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type SessionRecord struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type PasswordResetRecord struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

func (s *Store) CreateUser(ctx context.Context, id uuid.UUID, email, passwordHash string, now time.Time) error {
	err := s.q.CreateUser(ctx, sqlcgen.CreateUserParams{
		ID:           id,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_unique" {
			return ErrEmailTaken
		}
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (UserRecord, error) {
	row, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserRecord{}, ErrNotFound
		}
		return UserRecord{}, fmt.Errorf("get user by email: %w", err)
	}
	return userRecordFromRow(row), nil
}

func (s *Store) GetUserByID(ctx context.Context, id uuid.UUID) (UserRecord, error) {
	row, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserRecord{}, ErrNotFound
		}
		return UserRecord{}, fmt.Errorf("get user by id: %w", err)
	}
	return userRecordFromRow(row), nil
}

func (s *Store) UpdateUserPassword(ctx context.Context, id uuid.UUID, passwordHash string, now time.Time) error {
	rows, err := s.q.UpdateUserPassword(ctx, sqlcgen.UpdateUserPasswordParams{
		ID:           id,
		PasswordHash: passwordHash,
		UpdatedAt:    now,
	})
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteUser(ctx context.Context, id uuid.UUID) error {
	rows, err := s.q.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CreateSession(ctx context.Context, record SessionRecord) error {
	return s.q.CreateSession(ctx, sqlcgen.CreateSessionParams{
		ID:        record.ID,
		UserID:    record.UserID,
		TokenHash: record.TokenHash,
		ExpiresAt: record.ExpiresAt,
		CreatedAt: record.CreatedAt,
	})
}

func (s *Store) GetSessionByTokenHash(ctx context.Context, tokenHash string) (SessionRecord, error) {
	row, err := s.q.GetSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SessionRecord{}, ErrNotFound
		}
		return SessionRecord{}, fmt.Errorf("get session: %w", err)
	}
	record := SessionRecord{
		ID:        row.ID,
		UserID:    row.UserID,
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt,
		CreatedAt: row.CreatedAt,
	}
	if row.RevokedAt.Valid {
		revokedAt := row.RevokedAt.Time
		record.RevokedAt = &revokedAt
	}
	return record, nil
}

func (s *Store) RevokeSessionByID(ctx context.Context, id uuid.UUID, now time.Time) error {
	_, err := s.q.RevokeSessionByID(ctx, sqlcgen.RevokeSessionByIDParams{
		ID:        id,
		RevokedAt: timestamptz(now),
	})
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

func (s *Store) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID, now time.Time) error {
	err := s.q.RevokeAllUserSessions(ctx, sqlcgen.RevokeAllUserSessionsParams{
		UserID:    userID,
		RevokedAt: timestamptz(now),
	})
	if err != nil {
		return fmt.Errorf("revoke all sessions: %w", err)
	}
	return nil
}

func (s *Store) RevokeUserSessionsExcept(ctx context.Context, userID, keepSessionID uuid.UUID, now time.Time) error {
	err := s.q.RevokeUserSessionsExcept(ctx, sqlcgen.RevokeUserSessionsExceptParams{
		UserID:    userID,
		ID:        keepSessionID,
		RevokedAt: timestamptz(now),
	})
	if err != nil {
		return fmt.Errorf("revoke other sessions: %w", err)
	}
	return nil
}

func (s *Store) CreatePasswordResetToken(ctx context.Context, record PasswordResetRecord) error {
	return s.q.CreatePasswordResetToken(ctx, sqlcgen.CreatePasswordResetTokenParams{
		ID:        record.ID,
		UserID:    record.UserID,
		TokenHash: record.TokenHash,
		ExpiresAt: record.ExpiresAt,
		CreatedAt: record.CreatedAt,
	})
}

func (s *Store) GetPasswordResetTokenByHash(ctx context.Context, tokenHash string) (PasswordResetRecord, error) {
	row, err := s.q.GetPasswordResetTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PasswordResetRecord{}, ErrNotFound
		}
		return PasswordResetRecord{}, fmt.Errorf("get password reset token: %w", err)
	}
	record := PasswordResetRecord{
		ID:        row.ID,
		UserID:    row.UserID,
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt,
		CreatedAt: row.CreatedAt,
	}
	if row.UsedAt.Valid {
		usedAt := row.UsedAt.Time
		record.UsedAt = &usedAt
	}
	return record, nil
}

func (s *Store) MarkPasswordResetTokenUsed(ctx context.Context, id uuid.UUID, now time.Time) error {
	rows, err := s.q.MarkPasswordResetTokenUsed(ctx, sqlcgen.MarkPasswordResetTokenUsedParams{
		ID:     id,
		UsedAt: timestamptz(now),
	})
	if err != nil {
		return fmt.Errorf("mark reset token used: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) InvalidateUserResetTokens(ctx context.Context, userID uuid.UUID, now time.Time) error {
	err := s.q.InvalidateUserResetTokens(ctx, sqlcgen.InvalidateUserResetTokensParams{
		UserID: userID,
		UsedAt: timestamptz(now),
	})
	if err != nil {
		return fmt.Errorf("invalidate reset tokens: %w", err)
	}
	return nil
}

func userRecordFromRow(row sqlcgen.User) UserRecord {
	return UserRecord{
		ID:           row.ID,
		Email:        row.Email,
		PasswordHash: row.PasswordHash,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
