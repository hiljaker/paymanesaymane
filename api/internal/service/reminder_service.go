package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/planned"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/push"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

const (
	notificationKindDailyClose   = "daily_close"
	notificationKindBillReminder = "bill_reminder"
	notificationKindWeeklyRecap  = "weekly_recap"
)

type ReminderService struct {
	store  *repository.Store
	sender push.Sender
}

func NewReminderService(store *repository.Store, sender push.Sender) *ReminderService {
	return &ReminderService{store: store, sender: sender}
}

// RunOnce mengirim reminder yang jatuh tempo pada menit ini (deterministik terhadap now).
func (s *ReminderService) RunOnce(ctx context.Context, now time.Time) (int, error) {
	if s.sender == nil || !s.sender.Configured() {
		return 0, nil
	}
	prefsList, err := s.store.ListNotificationPreferences(ctx)
	if err != nil {
		return 0, err
	}
	totalSent := 0
	for _, prefs := range prefsList {
		location, err := time.LoadLocation(prefs.Timezone)
		if err != nil {
			continue
		}
		localNow := now.In(location)
		if inQuietHours(prefs, localNow) {
			continue
		}
		day, err := value.NewLocalDate(localNow.Year(), localNow.Month(), localNow.Day())
		if err != nil {
			continue
		}
		clock := localNow.Format("15:04")
		if prefs.DailyCloseEnabled && clock == prefs.DailyCloseTime {
			sent, err := s.deliver(ctx, prefs.UserID, notificationKindDailyClose, day.String(), pushPayload{
				Title: "Tutup Buku", Body: "Waktunya meninjau pengeluaran dan menutup buku hari ini.", Kind: notificationKindDailyClose, URL: "/dashboard",
			})
			if err != nil {
				return totalSent, err
			}
			totalSent += sent
		}
		if prefs.WeeklyRecapEnabled && localNow.Weekday() == time.Monday && clock == "08:00" {
			weekStart := day.AddDays(1 - day.ISOWeekday())
			sent, err := s.deliver(ctx, prefs.UserID, notificationKindWeeklyRecap, weekStart.String(), pushPayload{
				Title: "Rapor Mingguan", Body: "Rapor review minggu lalu sudah siap dilihat.", Kind: notificationKindWeeklyRecap, URL: "/dashboard",
			})
			if err != nil {
				return totalSent, err
			}
			totalSent += sent
		}
		if prefs.BillReminderEnabled && clock == "09:00" {
			sent, err := s.sendBillReminders(ctx, prefs, day)
			if err != nil {
				return totalSent, err
			}
			totalSent += sent
		}
	}
	return totalSent, nil
}

func (s *ReminderService) sendBillReminders(ctx context.Context, prefs repository.NotificationPreferences, today value.LocalDate) (int, error) {
	targetDate := today.AddDays(prefs.BillReminderDays)
	items, err := s.store.ListPlannedItemsByUser(ctx, prefs.UserID)
	if err != nil {
		return 0, err
	}
	exceptions, err := s.store.ListPlannedOccurrencesByUser(ctx, prefs.UserID)
	if err != nil {
		return 0, err
	}
	excluded := make(map[string]struct{}, len(exceptions))
	for _, exception := range exceptions {
		excluded[exception.PlannedItemID().String()+":"+exception.OccurrenceDate().String()] = struct{}{}
	}
	totalSent := 0
	for _, item := range items {
		if item.Direction() != planned.DirectionExpense {
			continue
		}
		if len(planned.OccurrenceDates(item.Schedule(), targetDate, targetDate)) == 0 {
			continue
		}
		if _, skip := excluded[item.ID().String()+":"+targetDate.String()]; skip {
			continue
		}
		budgetItem, err := s.store.GetBudget(ctx, item.BudgetID(), prefs.UserID)
		if err != nil || budgetItem.IsClosed() {
			continue
		}
		occurrenceKey := item.ID().String() + ":" + targetDate.String()
		sent, err := s.deliver(ctx, prefs.UserID, notificationKindBillReminder, occurrenceKey, pushPayload{
			Title: "Pengingat Tagihan",
			Body:  fmt.Sprintf("%s jatuh tempo %s sebesar Rp %d.", item.Name(), targetDate.String(), item.Amount().Int64()),
			Kind:  notificationKindBillReminder, URL: "/commitments",
		})
		if err != nil {
			return totalSent, err
		}
		totalSent += sent
	}
	return totalSent, nil
}

type pushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Kind  string `json:"kind"`
	URL   string `json:"url"`
}

func (s *ReminderService) deliver(
	ctx context.Context,
	userID uuid.UUID,
	kind, occurrenceKey string,
	payload pushPayload,
) (int, error) {
	subs, err := s.store.ListActivePushSubscriptionsByUser(ctx, userID)
	if err != nil {
		return 0, err
	}
	if len(subs) == 0 {
		return 0, nil
	}
	inserted, err := s.store.CreateNotificationLog(ctx, uuid.New(), userID, kind, occurrenceKey, time.Now().UTC())
	if err != nil {
		return 0, err
	}
	if !inserted {
		return 0, nil
	}
	body, _ := json.Marshal(payload)
	sent := 0
	for _, sub := range subs {
		status, err := s.sender.Send(ctx, push.Subscription{Endpoint: sub.Endpoint, P256DH: sub.P256DH, Auth: sub.Auth}, body)
		if err != nil {
			continue
		}
		if status == 404 || status == 410 {
			_ = s.store.DeactivatePushSubscriptionByID(ctx, sub.ID, time.Now().UTC())
			continue
		}
		if status >= 200 && status < 300 {
			sent++
		}
	}
	return sent, nil
}

func inQuietHours(prefs repository.NotificationPreferences, localNow time.Time) bool {
	start, okStart := parseClockMinutes(prefs.QuietHoursStart)
	end, okEnd := parseClockMinutes(prefs.QuietHoursEnd)
	if !okStart || !okEnd || start == end {
		return false
	}
	current := localNow.Hour()*60 + localNow.Minute()
	if start < end {
		return current >= start && current < end
	}
	return current >= start || current < end
}

func parseClockMinutes(value string) (int, bool) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 2 {
		return 0, false
	}
	var hour, minute int
	if _, err := fmt.Sscanf(parts[0], "%d", &hour); err != nil {
		return 0, false
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &minute); err != nil {
		return 0, false
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, false
	}
	return hour*60 + minute, true
}
