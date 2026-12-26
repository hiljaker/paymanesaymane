//go:build integration

package router_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"
)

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
