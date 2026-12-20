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

type PushSubscription struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Endpoint  string
	P256DH    string
	Auth      string
	UserAgent string
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func pushSubscriptionFromRow(row sqlcgen.PushSubscription) PushSubscription {
	return PushSubscription{
		ID: row.ID, UserID: row.UserID, Endpoint: row.Endpoint, P256DH: row.P256dh, Auth: row.Auth,
		UserAgent: row.UserAgent, Active: row.Active, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func (s *Store) UpsertPushSubscription(ctx context.Context, sub PushSubscription) error {
	return s.q.UpsertPushSubscription(ctx, sqlcgen.UpsertPushSubscriptionParams{
		ID: sub.ID, UserID: sub.UserID, Endpoint: sub.Endpoint, P256dh: sub.P256DH,
		Auth: sub.Auth, UserAgent: sub.UserAgent, CreatedAt: sub.CreatedAt,
	})
}

func (s *Store) GetPushSubscriptionByEndpoint(ctx context.Context, userID uuid.UUID, endpoint string) (PushSubscription, error) {
	row, err := s.q.GetPushSubscriptionByEndpoint(ctx, sqlcgen.GetPushSubscriptionByEndpointParams{
		UserID: userID, Endpoint: endpoint,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PushSubscription{}, ErrNotFound
		}
		return PushSubscription{}, fmt.Errorf("get push subscription: %w", err)
	}
	return pushSubscriptionFromRow(row), nil
}

func (s *Store) ListActivePushSubscriptionsByUser(ctx context.Context, userID uuid.UUID) ([]PushSubscription, error) {
	rows, err := s.q.ListActivePushSubscriptionsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list push subscriptions: %w", err)
	}
	items := make([]PushSubscription, 0, len(rows))
	for _, row := range rows {
		items = append(items, pushSubscriptionFromRow(row))
	}
	return items, nil
}

func (s *Store) DeactivatePushSubscription(ctx context.Context, id, userID uuid.UUID, updatedAt time.Time) error {
	rows, err := s.q.DeactivatePushSubscription(ctx, sqlcgen.DeactivatePushSubscriptionParams{
		ID: id, UserID: userID, UpdatedAt: updatedAt,
	})
	if err != nil {
		return fmt.Errorf("deactivate push subscription: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeactivatePushSubscriptionByID(ctx context.Context, id uuid.UUID, updatedAt time.Time) error {
	if _, err := s.q.DeactivatePushSubscriptionByID(ctx, sqlcgen.DeactivatePushSubscriptionByIDParams{
		ID: id, UpdatedAt: updatedAt,
	}); err != nil {
		return fmt.Errorf("deactivate push subscription by id: %w", err)
	}
	return nil
}

type NotificationPreferences struct {
	UserID              uuid.UUID
	DailyCloseEnabled   bool
	DailyCloseTime      string
	BillReminderEnabled bool
	BillReminderDays    int
	WeeklyRecapEnabled  bool
	QuietHoursStart     string
	QuietHoursEnd       string
	Timezone            string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func notificationPreferencesFromRow(row sqlcgen.NotificationPreference) NotificationPreferences {
	return NotificationPreferences{
		UserID: row.UserID, DailyCloseEnabled: row.DailyCloseEnabled, DailyCloseTime: row.DailyCloseTime,
		BillReminderEnabled: row.BillReminderEnabled, BillReminderDays: row.BillReminderDays,
		WeeklyRecapEnabled: row.WeeklyRecapEnabled, QuietHoursStart: row.QuietHoursStart,
		QuietHoursEnd: row.QuietHoursEnd, Timezone: row.Timezone, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func (s *Store) GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (NotificationPreferences, error) {
	row, err := s.q.GetNotificationPreferences(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NotificationPreferences{}, ErrNotFound
		}
		return NotificationPreferences{}, fmt.Errorf("get notification preferences: %w", err)
	}
	return notificationPreferencesFromRow(row), nil
}

func (s *Store) UpsertNotificationPreferences(ctx context.Context, pref NotificationPreferences) error {
	return s.q.UpsertNotificationPreferences(ctx, sqlcgen.UpsertNotificationPreferencesParams{
		UserID: pref.UserID, DailyCloseEnabled: pref.DailyCloseEnabled, DailyCloseTime: pref.DailyCloseTime,
		BillReminderEnabled: pref.BillReminderEnabled, BillReminderDays: pref.BillReminderDays,
		WeeklyRecapEnabled: pref.WeeklyRecapEnabled, QuietHoursStart: pref.QuietHoursStart,
		QuietHoursEnd: pref.QuietHoursEnd, Timezone: pref.Timezone,
		CreatedAt: pref.CreatedAt, UpdatedAt: pref.UpdatedAt,
	})
}

func (s *Store) ListNotificationPreferences(ctx context.Context) ([]NotificationPreferences, error) {
	rows, err := s.q.ListNotificationPreferences(ctx)
	if err != nil {
		return nil, fmt.Errorf("list notification preferences: %w", err)
	}
	items := make([]NotificationPreferences, 0, len(rows))
	for _, row := range rows {
		items = append(items, notificationPreferencesFromRow(row))
	}
	return items, nil
}

// CreateNotificationLog mengembalikan true bila log baru dibuat (belum pernah dikirim).
func (s *Store) CreateNotificationLog(
	ctx context.Context,
	id, userID uuid.UUID,
	kind, occurrenceKey string,
	sentAt time.Time,
) (bool, error) {
	rows, err := s.q.CreateNotificationLog(ctx, sqlcgen.CreateNotificationLogParams{
		ID: id, UserID: userID, Kind: kind, OccurrenceKey: occurrenceKey, SentAt: sentAt,
	})
	if err != nil {
		return false, fmt.Errorf("create notification log: %w", err)
	}
	return rows > 0, nil
}

// WithAdvisoryLock menjalankan fn hanya bila advisory lock berhasil diambil pada koneksi khusus.
func (s *Store) WithAdvisoryLock(ctx context.Context, key int64, fn func() error) (bool, error) {
	if s.pool == nil {
		return false, errors.New("store tidak memiliki pool database")
	}
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return false, fmt.Errorf("acquire connection: %w", err)
	}
	defer conn.Release()
	var locked bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, key).Scan(&locked); err != nil {
		return false, fmt.Errorf("advisory lock: %w", err)
	}
	if !locked {
		return false, nil
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, key)
	}()
	if err := fn(); err != nil {
		return true, err
	}
	return true, nil
}
