package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/push"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

type PushSubscriptionInput struct {
	Endpoint  string
	P256DH    string
	Auth      string
	UserAgent string
}

type NotificationPreferencesInput struct {
	DailyCloseEnabled   bool
	DailyCloseTime      string
	BillReminderEnabled bool
	BillReminderDays    int
	WeeklyRecapEnabled  bool
	QuietHoursStart     string
	QuietHoursEnd       string
	Timezone            string
}

type NotificationService struct {
	store  *repository.Store
	sender push.Sender
	now    func() time.Time
}

func NewNotificationService(store *repository.Store, sender push.Sender) *NotificationService {
	return &NotificationService{store: store, sender: sender, now: func() time.Time { return time.Now().UTC() }}
}

func (s *NotificationService) VAPIDPublicKey() string {
	webpush, ok := s.sender.(*push.WebPushSender)
	if !ok || webpush == nil {
		return ""
	}
	return webpush.PublicKey()
}

func (s *NotificationService) Subscribe(ctx context.Context, userID uuid.UUID, input PushSubscriptionInput) (repository.PushSubscription, error) {
	endpoint := strings.TrimSpace(input.Endpoint)
	p256dh := strings.TrimSpace(input.P256DH)
	auth := strings.TrimSpace(input.Auth)
	if len(endpoint) == 0 || len(endpoint) > 2048 {
		return repository.PushSubscription{}, apperror.BadRequest("INVALID_PUSH_SUBSCRIPTION", "Endpoint subscription tidak valid.")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return repository.PushSubscription{}, apperror.BadRequest("INVALID_PUSH_SUBSCRIPTION", "Endpoint subscription tidak valid.")
	}
	if p256dh == "" || len(p256dh) > 512 || auth == "" || len(auth) > 512 {
		return repository.PushSubscription{}, apperror.BadRequest("INVALID_PUSH_SUBSCRIPTION", "Kunci subscription tidak valid.")
	}
	userAgent := strings.TrimSpace(input.UserAgent)
	if len(userAgent) > 300 {
		userAgent = userAgent[:300]
	}
	now := s.now().UTC()
	item := repository.PushSubscription{
		ID: uuid.New(), UserID: userID, Endpoint: endpoint, P256DH: p256dh, Auth: auth,
		UserAgent: userAgent, Active: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.store.UpsertPushSubscription(ctx, item); err != nil {
		return repository.PushSubscription{}, apperror.Internal(err)
	}
	saved, err := s.store.GetPushSubscriptionByEndpoint(ctx, userID, endpoint)
	if err != nil {
		return repository.PushSubscription{}, apperror.Internal(err)
	}
	return saved, nil
}

func (s *NotificationService) Unsubscribe(ctx context.Context, userID, subscriptionID uuid.UUID) error {
	if err := s.store.DeactivatePushSubscription(ctx, subscriptionID, userID, s.now().UTC()); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("Subscription tidak ditemukan.")
		}
		return apperror.Internal(err)
	}
	return nil
}

func defaultNotificationPreferences(userID uuid.UUID, now time.Time) repository.NotificationPreferences {
	return repository.NotificationPreferences{
		UserID: userID, DailyCloseEnabled: true, DailyCloseTime: "20:00",
		BillReminderEnabled: true, BillReminderDays: 1, WeeklyRecapEnabled: true,
		QuietHoursStart: "22:00", QuietHoursEnd: "07:00", Timezone: "Asia/Jakarta",
		CreatedAt: now, UpdatedAt: now,
	}
}

func (s *NotificationService) GetPreferences(ctx context.Context, userID uuid.UUID) (repository.NotificationPreferences, error) {
	prefs, err := s.store.GetNotificationPreferences(ctx, userID)
	if err == nil {
		return prefs, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return repository.NotificationPreferences{}, apperror.Internal(err)
	}
	return defaultNotificationPreferences(userID, s.now().UTC()), nil
}

func (s *NotificationService) UpdatePreferences(
	ctx context.Context,
	userID uuid.UUID,
	input NotificationPreferencesInput,
) (repository.NotificationPreferences, error) {
	if input.BillReminderDays < 1 || input.BillReminderDays > 7 {
		return repository.NotificationPreferences{}, apperror.BadRequest("INVALID_NOTIFICATION_PREFERENCES", "billReminderDays harus 1-7.")
	}
	if err := validateClock(input.DailyCloseTime); err != nil {
		return repository.NotificationPreferences{}, apperror.BadRequest("INVALID_NOTIFICATION_PREFERENCES", "dailyCloseTime harus format HH:MM.")
	}
	if err := validateClock(input.QuietHoursStart); err != nil {
		return repository.NotificationPreferences{}, apperror.BadRequest("INVALID_NOTIFICATION_PREFERENCES", "quietHoursStart harus format HH:MM.")
	}
	if err := validateClock(input.QuietHoursEnd); err != nil {
		return repository.NotificationPreferences{}, apperror.BadRequest("INVALID_NOTIFICATION_PREFERENCES", "quietHoursEnd harus format HH:MM.")
	}
	timezone := strings.TrimSpace(input.Timezone)
	if timezone == "" {
		return repository.NotificationPreferences{}, apperror.BadRequest("INVALID_NOTIFICATION_PREFERENCES", "timezone wajib diisi.")
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return repository.NotificationPreferences{}, apperror.BadRequest("INVALID_NOTIFICATION_PREFERENCES", "timezone tidak dikenal.")
	}
	now := s.now().UTC()
	createdAt := now
	if existing, err := s.store.GetNotificationPreferences(ctx, userID); err == nil {
		createdAt = existing.CreatedAt
	} else if !errors.Is(err, repository.ErrNotFound) {
		return repository.NotificationPreferences{}, apperror.Internal(err)
	}
	prefs := repository.NotificationPreferences{
		UserID: userID, DailyCloseEnabled: input.DailyCloseEnabled, DailyCloseTime: strings.TrimSpace(input.DailyCloseTime),
		BillReminderEnabled: input.BillReminderEnabled, BillReminderDays: input.BillReminderDays,
		WeeklyRecapEnabled: input.WeeklyRecapEnabled, QuietHoursStart: strings.TrimSpace(input.QuietHoursStart),
		QuietHoursEnd: strings.TrimSpace(input.QuietHoursEnd), Timezone: timezone,
		CreatedAt: createdAt, UpdatedAt: now,
	}
	if err := s.store.UpsertNotificationPreferences(ctx, prefs); err != nil {
		return repository.NotificationPreferences{}, apperror.Internal(err)
	}
	saved, err := s.store.GetNotificationPreferences(ctx, userID)
	if err != nil {
		return repository.NotificationPreferences{}, apperror.Internal(err)
	}
	return saved, nil
}

func (s *NotificationService) SendTest(ctx context.Context, userID uuid.UUID) (int, int, error) {
	if s.sender == nil || !s.sender.Configured() {
		return 0, 0, apperror.New(503, "PUSH_NOT_CONFIGURED", "Web Push belum dikonfigurasi di server.")
	}
	subs, err := s.store.ListActivePushSubscriptionsByUser(ctx, userID)
	if err != nil {
		return 0, 0, apperror.Internal(err)
	}
	if len(subs) == 0 {
		return 0, 0, apperror.BadRequest("NO_PUSH_SUBSCRIPTION", "Belum ada subscription push aktif. Aktifkan notifikasi terlebih dahulu.")
	}
	payload, _ := json.Marshal(map[string]any{
		"title": "PayManeSayMane", "body": "Notifikasi uji berhasil dikirim.", "kind": "test", "url": "/settings",
	})
	sent, failed := 0, 0
	for _, sub := range subs {
		status, err := s.sender.Send(ctx, push.Subscription{Endpoint: sub.Endpoint, P256DH: sub.P256DH, Auth: sub.Auth}, payload)
		if err != nil {
			failed++
			continue
		}
		if status == 404 || status == 410 {
			_ = s.store.DeactivatePushSubscriptionByID(ctx, sub.ID, s.now().UTC())
			failed++
			continue
		}
		if status >= 200 && status < 300 {
			sent++
		} else {
			failed++
		}
	}
	if sent == 0 {
		return sent, failed, apperror.New(502, "PUSH_SEND_FAILED", "Notifikasi uji gagal dikirim ke semua subscription.")
	}
	return sent, failed, nil
}

func validateClock(value string) error {
	value = strings.TrimSpace(value)
	if len(value) != 5 {
		return fmt.Errorf("format jam tidak valid")
	}
	parsed, err := time.Parse("15:04", value)
	if err != nil || parsed.Format("15:04") != value {
		return fmt.Errorf("format jam tidak valid")
	}
	return nil
}
