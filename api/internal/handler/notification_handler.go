package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type NotificationHandler struct {
	notifications *service.NotificationService
}

func NewNotificationHandler(notifications *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifications: notifications}
}

type pushKeysRequest struct {
	P256DH string `json:"p256dh"`
	Auth   string `json:"auth"`
}

type pushSubscribeRequest struct {
	Endpoint  string          `json:"endpoint"`
	Keys      pushKeysRequest `json:"keys"`
	UserAgent string          `json:"userAgent"`
}

type pushSubscriptionDTO struct {
	ID        string    `json:"id"`
	Endpoint  string    `json:"endpoint"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func mapPushSubscription(item repository.PushSubscription) pushSubscriptionDTO {
	return pushSubscriptionDTO{
		ID: item.ID.String(), Endpoint: item.Endpoint, Active: item.Active,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

type notificationPreferencesRequest struct {
	DailyCloseEnabled   bool   `json:"dailyCloseEnabled"`
	DailyCloseTime      string `json:"dailyCloseTime"`
	BillReminderEnabled bool   `json:"billReminderEnabled"`
	BillReminderDays    int    `json:"billReminderDays"`
	WeeklyRecapEnabled  bool   `json:"weeklyRecapEnabled"`
	QuietHoursStart     string `json:"quietHoursStart"`
	QuietHoursEnd       string `json:"quietHoursEnd"`
	Timezone            string `json:"timezone"`
}

type notificationPreferencesDTO struct {
	DailyCloseEnabled   bool      `json:"dailyCloseEnabled"`
	DailyCloseTime      string    `json:"dailyCloseTime"`
	BillReminderEnabled bool      `json:"billReminderEnabled"`
	BillReminderDays    int       `json:"billReminderDays"`
	WeeklyRecapEnabled  bool      `json:"weeklyRecapEnabled"`
	QuietHoursStart     string    `json:"quietHoursStart"`
	QuietHoursEnd       string    `json:"quietHoursEnd"`
	Timezone            string    `json:"timezone"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

func mapNotificationPreferences(prefs repository.NotificationPreferences) notificationPreferencesDTO {
	return notificationPreferencesDTO{
		DailyCloseEnabled: prefs.DailyCloseEnabled, DailyCloseTime: prefs.DailyCloseTime,
		BillReminderEnabled: prefs.BillReminderEnabled, BillReminderDays: prefs.BillReminderDays,
		WeeklyRecapEnabled: prefs.WeeklyRecapEnabled, QuietHoursStart: prefs.QuietHoursStart,
		QuietHoursEnd: prefs.QuietHoursEnd, Timezone: prefs.Timezone, UpdatedAt: prefs.UpdatedAt,
	}
}

func (h *NotificationHandler) Subscribe(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var req pushSubscribeRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	item, err := h.notifications.Subscribe(c.Request.Context(), userID, service.PushSubscriptionInput{
		Endpoint: req.Endpoint, P256DH: req.Keys.P256DH, Auth: req.Keys.Auth, UserAgent: req.UserAgent,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusCreated, mapPushSubscription(item))
}

func (h *NotificationHandler) Unsubscribe(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	subscriptionID, err := parseUUIDParam(c, "subscriptionId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.notifications.Unsubscribe(c.Request.Context(), userID, subscriptionID); err != nil {
		httpapi.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type pushTestDTO struct {
	Sent   int `json:"sent"`
	Failed int `json:"failed"`
}

func (h *NotificationHandler) Test(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	sent, failed, err := h.notifications.SendTest(c.Request.Context(), userID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, pushTestDTO{Sent: sent, Failed: failed})
}

func (h *NotificationHandler) VAPIDPublicKey(c *gin.Context) {
	httpapi.Data(c, http.StatusOK, gin.H{"publicKey": h.notifications.VAPIDPublicKey()})
}

func (h *NotificationHandler) GetPreferences(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	prefs, err := h.notifications.GetPreferences(c.Request.Context(), userID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapNotificationPreferences(prefs))
}

func (h *NotificationHandler) UpdatePreferences(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var req notificationPreferencesRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	prefs, err := h.notifications.UpdatePreferences(c.Request.Context(), userID, service.NotificationPreferencesInput{
		DailyCloseEnabled: req.DailyCloseEnabled, DailyCloseTime: req.DailyCloseTime,
		BillReminderEnabled: req.BillReminderEnabled, BillReminderDays: req.BillReminderDays,
		WeeklyRecapEnabled: req.WeeklyRecapEnabled, QuietHoursStart: req.QuietHoursStart,
		QuietHoursEnd: req.QuietHoursEnd, Timezone: req.Timezone,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapNotificationPreferences(prefs))
}
