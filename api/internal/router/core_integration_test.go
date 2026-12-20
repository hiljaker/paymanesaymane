//go:build integration

package router_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func registerAndLogin(t *testing.T, app testApp, email, password string) *http.Cookie {
	t.Helper()
	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": password,
	}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register %s: status=%d body=%s", email, rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s: status=%d body=%s", email, rec.Code, rec.Body.String())
	}
	cookie := findCookie(rec, "pmsm_session")
	if cookie == nil {
		t.Fatalf("session cookie missing for %s", email)
	}
	return cookie
}

func authRequest(cookie *http.Cookie) func(*http.Request) {
	return func(req *http.Request) {
		req.Header.Set("Cookie", cookie.Name+"="+cookie.Value)
		req.Header.Set("Origin", "http://localhost:3000")
	}
}

func mustData[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var envelope struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response data: %v (body=%s)", err, rec.Body.String())
	}
	return envelope.Data
}

type testBudget struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Amount         int64   `json:"amount"`
	StartDate      string  `json:"startDate"`
	EndDate        string  `json:"endDate"`
	AllocationMode string  `json:"allocationMode"`
	ClosedAt       *string `json:"closedAt"`
}

type testState struct {
	TotalBudget      int64 `json:"totalBudget"`
	TotalSpent       int64 `json:"totalSpent"`
	RemainingBudget  int64 `json:"remainingBudget"`
	TodayAllocation  int64 `json:"todayAllocation"`
	TodaySpent       int64 `json:"todaySpent"`
	SafeToSpendToday int64 `json:"safeToSpendToday"`
	Deficit          int64 `json:"deficit"`
	Timeline         []struct {
		Date       string `json:"date"`
		Allocation int64  `json:"allocation"`
		Spent      int64  `json:"spent"`
	} `json:"timeline"`
}

type testSnapshot struct {
	SafeToSpendToday int64 `json:"safeToSpendToday"`
	TodayAllocation  int64 `json:"todayAllocation"`
	TodaySpent       int64 `json:"todaySpent"`
	RemainingBudget  int64 `json:"remainingBudget"`
	Deficit          int64 `json:"deficit"`
}

type testImpact struct {
	ReferenceDate string       `json:"referenceDate"`
	Before        testSnapshot `json:"before"`
	After         testSnapshot `json:"after"`
	NextActiveDay *struct {
		Date             string `json:"date"`
		AllocationBefore int64  `json:"allocationBefore"`
		AllocationAfter  int64  `json:"allocationAfter"`
	} `json:"nextActiveDay"`
}

type testExpense struct {
	ID         string `json:"id"`
	BudgetID   string `json:"budgetId"`
	Amount     int64  `json:"amount"`
	OccurredOn string `json:"occurredOn"`
	Category   string `json:"category"`
	Note       string `json:"note"`
}

type testMutation struct {
	Expense *testExpense `json:"expense"`
	State   testState    `json:"state"`
	Impact  *testImpact  `json:"impact"`
}

func TestBudgetExpenseRhythmIntegration(t *testing.T) {
	app := setupApp(t, nil, 1000)

	ownerEmail := "core-owner-" + uuid.NewString() + "@example.test"
	otherEmail := "core-other-" + uuid.NewString() + "@example.test"
	app.deleteUserByEmail(t, ownerEmail)
	app.deleteUserByEmail(t, otherEmail)
	t.Cleanup(func() {
		app.deleteUserByEmail(t, ownerEmail)
		app.deleteUserByEmail(t, otherEmail)
	})

	ownerCookie := registerAndLogin(t, app, ownerEmail, "password-awal-123")
	otherCookie := registerAndLogin(t, app, otherEmail, "password-awal-123")

	// Create budget.
	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name":           "Dana Uji",
		"amount":         100000,
		"startDate":      "2026-12-21",
		"endDate":        "2026-12-23",
		"activeDays":     map[string]any{"type": "EVERY_DAY"},
		"allocationMode": "CARRY_FORWARD",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create budget status=%d body=%s", rec.Code, rec.Body.String())
	}
	budgetItem := mustData[testBudget](t, rec)
	if budgetItem.ID == "" || budgetItem.Amount != 100000 || budgetItem.ClosedAt != nil {
		t.Fatalf("unexpected budget: %+v", budgetItem)
	}

	// Validation errors on create.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name":           "Rusak",
		"amount":         100000,
		"startDate":      "2026-12-23",
		"endDate":        "2026-12-21",
		"activeDays":     map[string]any{"type": "EVERY_DAY"},
		"allocationMode": "CARRY_FORWARD",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_PERIOD" {
		t.Fatalf("inverted period = %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name":           "Tanpa Hari Aktif",
		"amount":         100000,
		"startDate":      "2026-12-26",
		"endDate":        "2026-12-27",
		"activeDays":     map[string]any{"type": "WEEKDAYS"},
		"allocationMode": "CARRY_FORWARD",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "NO_ELIGIBLE_DAYS" {
		t.Fatalf("no eligible days = %d %s", rec.Code, rec.Body.String())
	}

	// List + get + isolation.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("list budgets status=%d", rec.Code)
	}
	budgets := mustData[[]testBudget](t, rec)
	if len(budgets) != 1 || budgets[0].ID != budgetItem.ID {
		t.Fatalf("unexpected budgets list: %+v", budgets)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID, nil, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("get budget status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID, nil, authRequest(otherCookie))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other user get budget status=%d, want 404", rec.Code)
	}

	// State initial.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/state?date=2026-12-21", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("state status=%d body=%s", rec.Code, rec.Body.String())
	}
	state := mustData[testState](t, rec)
	if state.TotalBudget != 100000 || state.TodayAllocation != 33334 || state.SafeToSpendToday != 33334 ||
		state.RemainingBudget != 100000 || len(state.Timeline) != 3 {
		t.Fatalf("unexpected initial state: %+v", state)
	}
	if state.Timeline[0].Allocation != 33334 || state.Timeline[1].Allocation != 66667 || state.Timeline[2].Allocation != 100000 {
		t.Fatalf("unexpected carry forward timeline: %+v", state.Timeline)
	}

	// Create expense with impact.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/expenses", map[string]any{
		"amount":        30000,
		"occurredOn":    "2026-12-21",
		"category":      "Food",
		"note":          " Makan siang ",
		"referenceDate": "2026-12-21",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create expense status=%d body=%s", rec.Code, rec.Body.String())
	}
	created := mustData[testMutation](t, rec)
	if created.Expense == nil || created.Expense.ID == "" || created.Expense.Note != "Makan siang" {
		t.Fatalf("unexpected created expense: %+v", created.Expense)
	}
	if created.State.RemainingBudget != 70000 || created.State.SafeToSpendToday != 3334 || created.State.TodaySpent != 30000 {
		t.Fatalf("unexpected state after expense: %+v", created.State)
	}
	if created.Impact == nil {
		t.Fatalf("impact missing")
	}
	if created.Impact.Before.SafeToSpendToday != 33334 || created.Impact.After.SafeToSpendToday != 3334 {
		t.Fatalf("unexpected impact snapshots: %+v", created.Impact)
	}
	if created.Impact.NextActiveDay == nil || created.Impact.NextActiveDay.Date != "2026-12-22" ||
		created.Impact.NextActiveDay.AllocationBefore != 66667 || created.Impact.NextActiveDay.AllocationAfter != 36667 {
		t.Fatalf("unexpected next active day impact: %+v", created.Impact.NextActiveDay)
	}

	// Other user cannot see expenses of owner.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/expenses", nil, authRequest(otherCookie))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other user list expenses status=%d, want 404", rec.Code)
	}
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/expenses/"+created.Expense.ID, map[string]any{
		"amount": 1000,
	}, authRequest(otherCookie))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other user patch expense status=%d, want 404", rec.Code)
	}

	// Expense validation.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/expenses", map[string]any{
		"amount":     10000,
		"occurredOn": "2026-12-24",
		"category":   "Food",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "EXPENSE_OUTSIDE_PERIOD" {
		t.Fatalf("expense outside period = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/expenses", map[string]any{
		"amount":     10000,
		"occurredOn": "2026-12-21",
		"category":   "Groceries",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_EXPENSE_CATEGORY" {
		t.Fatalf("invalid category = %d %s", rec.Code, rec.Body.String())
	}

	// Empty PATCH returns state without impact.
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/expenses/"+created.Expense.ID, map[string]any{
		"referenceDate": "2026-12-21",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("empty patch status=%d body=%s", rec.Code, rec.Body.String())
	}
	emptyPatch := mustData[testMutation](t, rec)
	if emptyPatch.Expense == nil || emptyPatch.Impact != nil {
		t.Fatalf("empty patch should return expense + state without impact: %+v", emptyPatch)
	}

	// PATCH amount updates state and impact.
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/expenses/"+created.Expense.ID, map[string]any{
		"amount":        40000,
		"referenceDate": "2026-12-21",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("patch expense status=%d body=%s", rec.Code, rec.Body.String())
	}
	patched := mustData[testMutation](t, rec)
	if patched.Expense == nil || patched.Expense.Amount != 40000 || patched.Impact == nil || patched.State.TotalSpent != 40000 {
		t.Fatalf("unexpected patched expense: %+v", patched)
	}

	// Budget PATCH excluding recorded expense is rejected.
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/budgets/"+budgetItem.ID, map[string]any{
		"startDate": "2026-12-22",
		"endDate":   "2026-12-23",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "PERIOD_EXCLUDES_EXPENSES" {
		t.Fatalf("period excludes expenses = %d %s", rec.Code, rec.Body.String())
	}

	// Budget PATCH amount works.
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/budgets/"+budgetItem.ID, map[string]any{
		"amount": 200000,
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("patch budget status=%d body=%s", rec.Code, rec.Body.String())
	}
	if updated := mustData[testBudget](t, rec); updated.Amount != 200000 || updated.Name != "Dana Uji" {
		t.Fatalf("unexpected updated budget: %+v", updated)
	}

	// Rhythm: closure idempotent + validation + progress.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/day-closures", map[string]any{
		"date":          "2026-12-21",
		"referenceDate": "2026-12-21",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create closure status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/day-closures", map[string]any{
		"date":          "2026-12-21",
		"referenceDate": "2026-12-21",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("duplicate closure status=%d, want 200", rec.Code)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/day-closures", map[string]any{
		"date":          "2026-12-13",
		"referenceDate": "2026-12-21",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_CLOSURE_DATE" {
		t.Fatalf("closure 8 days back = %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/progress?date=2026-12-21", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("progress status=%d body=%s", rec.Code, rec.Body.String())
	}
	progressData := mustData[struct {
		ReferenceDate       string `json:"referenceDate"`
		CurrentWeeklyStreak int    `json:"currentWeeklyStreak"`
		TotalClosedDays     int    `json:"totalClosedDays"`
		HasActiveBudget     bool   `json:"hasActiveBudget"`
		Week                struct {
			StartDate   string `json:"startDate"`
			EndDate     string `json:"endDate"`
			ClosedCount int    `json:"closedCount"`
			TargetDays  int    `json:"targetDays"`
			Applicable  bool   `json:"applicable"`
		} `json:"week"`
		Badges []struct {
			Code   string `json:"code"`
			Earned bool   `json:"earned"`
		} `json:"badges"`
	}](t, rec)
	if progressData.Week.StartDate != "2026-12-21" || progressData.Week.EndDate != "2026-12-27" ||
		progressData.Week.ClosedCount != 1 || progressData.Week.TargetDays != 3 ||
		!progressData.Week.Applicable || progressData.TotalClosedDays != 1 || !progressData.HasActiveBudget {
		t.Fatalf("unexpected progress: %+v", progressData)
	}
	if len(progressData.Badges) == 0 || progressData.Badges[0].Code != "first_closure" || !progressData.Badges[0].Earned {
		t.Fatalf("unexpected badges: %+v", progressData.Badges)
	}

	// Complete budget, idempotent, then mutations rejected.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/complete?date=2026-12-22", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("complete budget status=%d body=%s", rec.Code, rec.Body.String())
	}
	completed := mustData[testBudget](t, rec)
	if completed.ClosedAt == nil {
		t.Fatalf("closedAt should be set after complete")
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/complete?date=2026-12-22", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("complete budget second time status=%d", rec.Code)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/expenses", map[string]any{
		"amount":     10000,
		"occurredOn": "2026-12-22",
		"category":   "Food",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "BUDGET_ALREADY_CLOSED" {
		t.Fatalf("create expense on closed budget = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/expenses/"+created.Expense.ID, map[string]any{}, authRequest(ownerCookie))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "BUDGET_ALREADY_CLOSED" {
		t.Fatalf("patch expense on closed budget = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/budgets/"+budgetItem.ID, map[string]any{
		"amount": 300000,
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "BUDGET_ALREADY_CLOSED" {
		t.Fatalf("patch budget on closed budget = %d %s", rec.Code, rec.Body.String())
	}

	// Undo closure + delete closure missing.
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/day-closures/2026-12-21", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete closure status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/day-closures/2026-12-21", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusNotFound || decodeErrorCode(t, rec) != "NOT_FOUND" {
		t.Fatalf("delete missing closure = %d %s", rec.Code, rec.Body.String())
	}

	// Delete budget (and cascade expense) and ensure gone.
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/budgets/"+budgetItem.ID, nil, authRequest(ownerCookie))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete budget status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID, nil, authRequest(ownerCookie))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("deleted budget still accessible: %d", rec.Code)
	}
}
