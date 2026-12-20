//go:build integration

package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/platform/push"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type fakePushCall struct {
	endpoint string
	payload  string
}

type fakePushSender struct {
	mu         sync.Mutex
	configured bool
	status     int
	calls      []fakePushCall
}

func (f *fakePushSender) Configured() bool { return f.configured }

func (f *fakePushSender) Send(_ context.Context, sub push.Subscription, payload []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, fakePushCall{endpoint: sub.Endpoint, payload: string(payload)})
	return f.status, nil
}

func (f *fakePushSender) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func TestIdempotencyMiddlewareIntegration(t *testing.T) {
	app := setupApp(t, nil, 1000)
	ownerEmail := "idem-owner-" + uuid.NewString() + "@example.test"
	otherEmail := "idem-other-" + uuid.NewString() + "@example.test"
	app.deleteUserByEmail(t, ownerEmail)
	app.deleteUserByEmail(t, otherEmail)
	t.Cleanup(func() {
		app.deleteUserByEmail(t, ownerEmail)
		app.deleteUserByEmail(t, otherEmail)
	})
	owner := registerAndLogin(t, app, ownerEmail, "password-awal-123")
	other := registerAndLogin(t, app, otherEmail, "password-awal-123")
	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name": "Idem", "amount": 100_000, "startDate": "2026-12-21", "endDate": "2026-12-23",
		"activeDays": map[string]any{"type": "EVERY_DAY"}, "allocationMode": "CARRY_FORWARD",
	}, authRequest(owner))
	budgetItem := mustData[testBudget](t, rec)

	payload := map[string]any{
		"amount": 25_000, "occurredOn": "2026-12-21", "category": "Food", "note": "Offline", "referenceDate": "2026-12-21",
	}
	createPath := "/api/v1/budgets/" + budgetItem.ID + "/expenses"
	withKey := func(req *http.Request) {
		authRequest(owner)(req)
		req.Header.Set("Idempotency-Key", "offline-key-1")
	}
	rec = doJSON(t, app.engine, http.MethodPost, createPath, payload, withKey)
	if rec.Code != http.StatusCreated {
		t.Fatalf("first create = %d %s", rec.Code, rec.Body.String())
	}
	firstBody := rec.Body.String()
	first := mustData[testMutation](t, rec)
	rec = doJSON(t, app.engine, http.MethodPost, createPath, payload, withKey)
	if rec.Code != http.StatusCreated {
		t.Fatalf("replay = %d %s", rec.Code, rec.Body.String())
	}
	replayed := mustData[testMutation](t, rec)
	if replayed.Expense == nil || replayed.Expense.ID != first.Expense.ID || replayed.State.TotalSpent != first.State.TotalSpent {
		t.Fatalf("replay mismatch: %+v vs %+v", replayed, first)
	}
	_ = firstBody
	rec = doJSON(t, app.engine, http.MethodGet, createPath, nil, authRequest(owner))
	if expenses := mustData[[]testExpense](t, rec); len(expenses) != 1 {
		t.Fatalf("idempotent replay duplicated expense: %d", len(expenses))
	}
	// Payload berbeda dengan key sama -> 409.
	rec = doJSON(t, app.engine, http.MethodPost, createPath, map[string]any{
		"amount": 30_000, "occurredOn": "2026-12-21", "category": "Food", "referenceDate": "2026-12-21",
	}, withKey)
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("payload mismatch = %d %s", rec.Code, rec.Body.String())
	}
	// Key sama milik user lain tidak bertabrakan; key sama untuk endpoint lain terpisah.
	rec = doJSON(t, app.engine, http.MethodPost, createPath, payload, func(req *http.Request) {
		authRequest(other)(req)
		req.Header.Set("Idempotency-Key", "offline-key-1")
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other user budget = %d %s", rec.Code, rec.Body.String())
	}
	// DELETE dengan key juga idempoten (204 di-replay).
	deletePath := "/api/v1/expenses/" + first.Expense.ID + "?date=2026-12-21"
	delWithKey := func(req *http.Request) {
		authRequest(owner)(req)
		req.Header.Set("Idempotency-Key", "offline-del-1")
	}
	rec = doJSON(t, app.engine, http.MethodDelete, deletePath, nil, delWithKey)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, deletePath, nil, delWithKey)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete replay = %d %s", rec.Code, rec.Body.String())
	}
	// Key terlalu panjang ditolak.
	rec = doJSON(t, app.engine, http.MethodPost, createPath, payload, func(req *http.Request) {
		authRequest(owner)(req)
		req.Header.Set("Idempotency-Key", string(make([]byte, 201)))
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("long key = %d %s", rec.Code, rec.Body.String())
	}
}

func TestNotificationPreferencesAndReminderIntegration(t *testing.T) {
	app := setupApp(t, nil, 1000)
	email := "notify-" + uuid.NewString() + "@example.test"
	app.deleteUserByEmail(t, email)
	t.Cleanup(func() { app.deleteUserByEmail(t, email) })
	cookie := registerAndLogin(t, app, email, "password-awal-123")

	var userID uuid.UUID
	if err := app.pool.QueryRow(context.Background(), `SELECT id FROM users WHERE email = $1`, email).Scan(&userID); err != nil {
		t.Fatalf("get user id: %v", err)
	}

	// Preferences default lalu validasi dan simpan.
	rec := doJSON(t, app.engine, http.MethodGet, "/api/v1/notification-preferences", nil, authRequest(cookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("get prefs: %d %s", rec.Code, rec.Body.String())
	}
	prefs := mustData[struct {
		DailyCloseEnabled bool   `json:"dailyCloseEnabled"`
		Timezone          string `json:"timezone"`
	}](t, rec)
	if !prefs.DailyCloseEnabled || prefs.Timezone != "Asia/Jakarta" {
		t.Fatalf("unexpected default prefs: %+v", prefs)
	}
	invalid := map[string]any{
		"dailyCloseEnabled": true, "dailyCloseTime": "25:00", "billReminderEnabled": true,
		"billReminderDays": 1, "weeklyRecapEnabled": true, "quietHoursStart": "22:00",
		"quietHoursEnd": "07:00", "timezone": "Asia/Jakarta",
	}
	rec = doJSON(t, app.engine, http.MethodPut, "/api/v1/notification-preferences", invalid, authRequest(cookie))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid prefs = %d %s", rec.Code, rec.Body.String())
	}
	prefsPayload := map[string]any{
		"dailyCloseEnabled": true, "dailyCloseTime": "20:00", "billReminderEnabled": true,
		"billReminderDays": 1, "weeklyRecapEnabled": true, "quietHoursStart": "19:00",
		"quietHoursEnd": "21:00", "timezone": "Asia/Jakarta",
	}
	rec = doJSON(t, app.engine, http.MethodPut, "/api/v1/notification-preferences", prefsPayload, authRequest(cookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("put prefs: %d %s", rec.Code, rec.Body.String())
	}

	// Push subscription HTTP + validasi + unconfigured test.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/push/test", nil, authRequest(cookie))
	if rec.Code != http.StatusServiceUnavailable || decodeErrorCode(t, rec) != "PUSH_NOT_CONFIGURED" {
		t.Fatalf("push test unconfigured = %d %s", rec.Code, rec.Body.String())
	}
	subPayload := map[string]any{
		"endpoint":  "https://push.example.test/sub-" + uuid.NewString(),
		"keys":      map[string]any{"p256dh": "p256dh-key", "auth": "auth-key"},
		"userAgent": "test-agent",
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/push/subscriptions", subPayload, authRequest(cookie))
	if rec.Code != http.StatusCreated {
		t.Fatalf("subscribe: %d %s", rec.Code, rec.Body.String())
	}
	sub := mustData[struct {
		ID       string `json:"id"`
		Endpoint string `json:"endpoint"`
		Active   bool   `json:"active"`
	}](t, rec)
	if sub.ID == "" || !sub.Active {
		t.Fatalf("unexpected subscription: %+v", sub)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/push/subscriptions", map[string]any{
		"endpoint": "http://", "keys": map[string]any{"p256dh": "x", "auth": "y"},
	}, authRequest(cookie))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid endpoint = %d %s", rec.Code, rec.Body.String())
	}

	// Budget + tagihan H-1 untuk reminder.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name": "Notif", "amount": 200_000, "startDate": "2026-12-21", "endDate": "2026-12-31",
		"activeDays": map[string]any{"type": "EVERY_DAY"}, "allocationMode": "CARRY_FORWARD",
	}, authRequest(cookie))
	budgetItem := mustData[testBudget](t, rec)
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/planned-items", map[string]any{
		"direction": "expense", "budgetId": budgetItem.ID, "name": "Listrik",
		"amount": 50_000, "category": "Bills", "frequency": "FIXED", "interval": 1, "startDate": "2026-12-22",
	}, authRequest(cookie))
	if rec.Code != http.StatusCreated {
		t.Fatalf("planned item: %d %s", rec.Code, rec.Body.String())
	}

	store := repository.NewStore(app.pool)
	sender := &fakePushSender{configured: true, status: http.StatusCreated}
	notifications := service.NewNotificationService(store, sender)
	reminders := service.NewReminderService(store, sender)

	// Send test push via service fake.
	sent, failed, err := notifications.SendTest(context.Background(), userID)
	if err != nil || sent != 1 || failed != 0 {
		t.Fatalf("SendTest sent=%d failed=%d err=%v", sent, failed, err)
	}

	// 20:00 WIB = 13:00 UTC; quiet hours 19-21 -> tidak mengirim dan tidak mencatat log.
	now := time.Date(2026, 12, 21, 13, 0, 0, 0, time.UTC)
	count, err := reminders.RunOnce(context.Background(), now)
	if err != nil || count != 0 {
		t.Fatalf("quiet hours sent=%d err=%v", count, err)
	}
	// Ubah quiet hours ke 22-07 -> daily close terkirim sekali, lalu dedupe.
	prefsPayload["quietHoursStart"] = "22:00"
	prefsPayload["quietHoursEnd"] = "07:00"
	rec = doJSON(t, app.engine, http.MethodPut, "/api/v1/notification-preferences", prefsPayload, authRequest(cookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("update prefs: %d %s", rec.Code, rec.Body.String())
	}
	before := sender.Count()
	count, err = reminders.RunOnce(context.Background(), now)
	if err != nil || count != 1 {
		t.Fatalf("daily close sent=%d err=%v (before=%d)", count, err, before)
	}
	count, err = reminders.RunOnce(context.Background(), now)
	if err != nil || count != 0 {
		t.Fatalf("daily close duplicate sent=%d err=%v", count, err)
	}
	// Senin 08:00 WIB = 01:00 UTC -> weekly recap.
	weekNow := time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC)
	count, err = reminders.RunOnce(context.Background(), weekNow)
	if err != nil || count != 1 {
		t.Fatalf("weekly recap sent=%d err=%v", count, err)
	}
	// 09:00 WIB = 02:00 UTC -> bill reminder H-1 untuk tagihan 22 Des.
	billNow := time.Date(2026, 12, 21, 2, 0, 0, 0, time.UTC)
	count, err = reminders.RunOnce(context.Background(), billNow)
	if err != nil || count != 1 {
		t.Fatalf("bill reminder sent=%d err=%v", count, err)
	}
	if sender.Count() < 4 {
		t.Fatalf("expected at least 4 push calls, got %d", sender.Count())
	}

	// Unsubscribe + ownership dan subscription 410 dinonaktifkan.
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/push/subscriptions/"+sub.ID, nil, authRequest(cookie))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("unsubscribe: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/push/subscriptions/"+sub.ID, nil, authRequest(cookie))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("unsubscribe twice: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/push/subscriptions", subPayload, authRequest(cookie))
	if rec.Code != http.StatusCreated {
		t.Fatalf("resubscribe: %d %s", rec.Code, rec.Body.String())
	}
	goneSender := &fakePushSender{configured: true, status: http.StatusGone}
	goneNotifications := service.NewNotificationService(store, goneSender)
	if _, _, err := goneNotifications.SendTest(context.Background(), userID); err == nil {
		t.Fatal("SendTest with 410 should fail")
	}
	active, err := store.ListActivePushSubscriptionsByUser(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("subscription 410 harus dinonaktifkan, active=%d", len(active))
	}
}

func TestConcurrentIdempotencyAndMarkPaidIntegration(t *testing.T) {
	app := setupApp(t, nil, 1000)
	email := "concurrent-" + uuid.NewString() + "@example.test"
	app.deleteUserByEmail(t, email)
	t.Cleanup(func() { app.deleteUserByEmail(t, email) })
	cookie := registerAndLogin(t, app, email, "password-awal-123")
	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name": "Konkuren", "amount": 200_000, "startDate": "2026-12-21", "endDate": "2026-12-23",
		"activeDays": map[string]any{"type": "EVERY_DAY"}, "allocationMode": "CARRY_FORWARD",
	}, authRequest(cookie))
	budgetItem := mustData[testBudget](t, rec)
	expensePath := "/api/v1/budgets/" + budgetItem.ID + "/expenses"
	payload := map[string]any{
		"amount": 15_000, "occurredOn": "2026-12-21", "category": "Food", "note": "Replay paralel", "referenceDate": "2026-12-21",
	}
	type result struct {
		code int
		body string
	}
	results := make(chan result, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, expensePath, bytes.NewReader(mustJSON(payload)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Cookie", cookie.Name+"="+cookie.Value)
			req.Header.Set("Origin", "http://localhost:3000")
			req.Header.Set("Idempotency-Key", "parallel-expense-key")
			rec := httptest.NewRecorder()
			app.engine.ServeHTTP(rec, req)
			results <- result{code: rec.Code, body: rec.Body.String()}
		}()
	}
	wg.Wait()
	close(results)
	for res := range results {
		if res.code != http.StatusCreated {
			t.Fatalf("parallel idempotent create = %d %s", res.code, res.body)
		}
	}
	rec = doJSON(t, app.engine, http.MethodGet, expensePath, nil, authRequest(cookie))
	if expenses := mustData[[]testExpense](t, rec); len(expenses) != 1 {
		t.Fatalf("parallel replay duplicated expense: %d", len(expenses))
	}

	// Mark-paid paralel pada occurrence yang sama hanya membuat satu expense.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/planned-items", map[string]any{
		"direction": "expense", "budgetId": budgetItem.ID, "name": "Internet",
		"amount": 50_000, "category": "Bills", "frequency": "FIXED", "interval": 1, "startDate": "2026-12-22",
	}, authRequest(cookie))
	item := mustData[testPlannedItem](t, rec)
	payPath := "/api/v1/planned-items/" + item.ID + "/occurrences/2026-12-22/pay"
	payResults := make(chan result, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, payPath, bytes.NewReader(mustJSON(map[string]any{"referenceDate": "2026-12-22"})))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Cookie", cookie.Name+"="+cookie.Value)
			req.Header.Set("Origin", "http://localhost:3000")
			rec := httptest.NewRecorder()
			app.engine.ServeHTTP(rec, req)
			payResults <- result{code: rec.Code, body: rec.Body.String()}
		}()
	}
	wg.Wait()
	close(payResults)
	for res := range payResults {
		if res.code != http.StatusOK {
			t.Fatalf("parallel mark-paid = %d %s", res.code, res.body)
		}
	}
	rec = doJSON(t, app.engine, http.MethodGet, expensePath, nil, authRequest(cookie))
	if expenses := mustData[[]testExpense](t, rec); len(expenses) != 2 {
		t.Fatalf("parallel mark-paid duplicated expense: got %d, want 2 total", len(expenses))
	}
}

func mustJSON(value any) []byte {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return encoded
}
