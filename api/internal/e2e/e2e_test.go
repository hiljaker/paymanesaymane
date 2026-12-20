//go:build e2e

package e2e_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

func baseURL(t *testing.T) string {
	t.Helper()
	base := os.Getenv("E2E_BASE_URL")
	if base == "" {
		t.Fatal("E2E_BASE_URL wajib diisi untuk test e2e")
	}
	return base
}

func newClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	return &http.Client{Jar: jar, Timeout: 15 * time.Second}
}

func call(t *testing.T, client *http.Client, method, url string, body any, wantStatus int) []byte {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", "http://localhost:3000")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, url, resp.StatusCode, wantStatus, content)
	}
	return content
}

func TestCoreFlowAgainstLiveAPI(t *testing.T) {
	base := baseURL(t)
	client := newClient(t)
	email := "e2e-" + uuid.NewString() + "@example.test"
	password := "password-e2e-123"

	call(t, client, http.MethodPost, base+"/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": password,
	}, http.StatusCreated)
	call(t, client, http.MethodPost, base+"/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, http.StatusOK)

	meBody := call(t, client, http.MethodGet, base+"/api/v1/me", nil, http.StatusOK)
	var me struct {
		Data struct {
			User struct {
				Email string `json:"email"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(meBody, &me); err != nil {
		t.Fatalf("decode me: %v", err)
	}
	if me.Data.User.Email != email {
		t.Fatalf("me email = %q, want %q", me.Data.User.Email, email)
	}

	budgetBody := call(t, client, http.MethodPost, base+"/api/v1/budgets", map[string]any{
		"name":           "E2E Budget",
		"amount":         100000,
		"startDate":      "2026-12-21",
		"endDate":        "2026-12-23",
		"activeDays":     map[string]any{"type": "EVERY_DAY"},
		"allocationMode": "CARRY_FORWARD",
	}, http.StatusCreated)
	var budget struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(budgetBody, &budget); err != nil {
		t.Fatalf("decode budget: %v", err)
	}
	if budget.Data.ID == "" {
		t.Fatalf("budget id empty")
	}
	budgetID := budget.Data.ID

	stateBody := call(t, client, http.MethodGet, base+"/api/v1/budgets/"+budgetID+"/state?date=2026-12-21", nil, http.StatusOK)
	var state struct {
		Data struct {
			SafeToSpendToday int64 `json:"safeToSpendToday"`
			TotalSpent       int64 `json:"totalSpent"`
		} `json:"data"`
	}
	if err := json.Unmarshal(stateBody, &state); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	if state.Data.SafeToSpendToday != 33334 || state.Data.TotalSpent != 0 {
		t.Fatalf("unexpected initial state: %+v", state.Data)
	}

	expenseBody := call(t, client, http.MethodPost, base+"/api/v1/budgets/"+budgetID+"/expenses", map[string]any{
		"amount":        30000,
		"occurredOn":    "2026-12-21",
		"category":      "Food",
		"note":          "Makan siang E2E",
		"referenceDate": "2026-12-21",
	}, http.StatusCreated)
	var mutation struct {
		Data struct {
			State struct {
				SafeToSpendToday int64 `json:"safeToSpendToday"`
				TotalSpent       int64 `json:"totalSpent"`
			} `json:"state"`
			Impact struct {
				Before struct {
					SafeToSpendToday int64 `json:"safeToSpendToday"`
				} `json:"before"`
				After struct {
					SafeToSpendToday int64 `json:"safeToSpendToday"`
				} `json:"after"`
			} `json:"impact"`
		} `json:"data"`
	}
	if err := json.Unmarshal(expenseBody, &mutation); err != nil {
		t.Fatalf("decode mutation: %v", err)
	}
	if mutation.Data.State.TotalSpent != 30000 || mutation.Data.State.SafeToSpendToday != 3334 ||
		mutation.Data.Impact.Before.SafeToSpendToday != 33334 || mutation.Data.Impact.After.SafeToSpendToday != 3334 {
		t.Fatalf("unexpected expense mutation: %+v", mutation.Data)
	}

	call(t, client, http.MethodPost, base+"/api/v1/day-closures", map[string]any{
		"date":          "2026-12-21",
		"referenceDate": "2026-12-21",
	}, http.StatusCreated)
	call(t, client, http.MethodPost, base+"/api/v1/day-closures", map[string]any{
		"date":          "2026-12-21",
		"referenceDate": "2026-12-21",
	}, http.StatusOK)

	progressBody := call(t, client, http.MethodGet, base+"/api/v1/progress?date=2026-12-21", nil, http.StatusOK)
	var progress struct {
		Data struct {
			Week struct {
				ClosedCount int `json:"closedCount"`
				TargetDays  int `json:"targetDays"`
			} `json:"week"`
			Badges []struct {
				Code   string `json:"code"`
				Earned bool   `json:"earned"`
			} `json:"badges"`
		} `json:"data"`
	}
	if err := json.Unmarshal(progressBody, &progress); err != nil {
		t.Fatalf("decode progress: %v", err)
	}
	if progress.Data.Week.ClosedCount != 1 || progress.Data.Week.TargetDays != 3 {
		t.Fatalf("unexpected progress week: %+v", progress.Data.Week)
	}
	if len(progress.Data.Badges) == 0 || progress.Data.Badges[0].Code != "first_closure" || !progress.Data.Badges[0].Earned {
		t.Fatalf("unexpected badges: %+v", progress.Data.Badges)
	}

	// Bersihkan akun E2E (cascade) agar database tetap rapi.
	call(t, client, http.MethodDelete, base+"/api/v1/me", map[string]string{
		"password": password,
	}, http.StatusNoContent)
}

func TestPlanningFlowAgainstLiveAPI(t *testing.T) {
	base := baseURL(t)
	client := newClient(t)
	email := "e2e-plan-" + uuid.NewString() + "@example.test"
	password := "password-e2e-123"

	call(t, client, http.MethodPost, base+"/api/v1/auth/register", map[string]string{
		"email": email, "password": password,
	}, http.StatusCreated)
	call(t, client, http.MethodPost, base+"/api/v1/auth/login", map[string]string{
		"email": email, "password": password,
	}, http.StatusOK)

	budgetBody := call(t, client, http.MethodPost, base+"/api/v1/budgets", map[string]any{
		"name": "E2E Planning", "amount": 100000,
		"startDate": "2026-12-21", "endDate": "2026-12-23",
		"activeDays": map[string]any{"type": "EVERY_DAY"}, "allocationMode": "CARRY_FORWARD",
	}, http.StatusCreated)
	var budget struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(budgetBody, &budget); err != nil {
		t.Fatalf("decode budget: %v", err)
	}

	itemBody := call(t, client, http.MethodPost, base+"/api/v1/planned-items", map[string]any{
		"direction": "expense", "budgetId": budget.Data.ID, "name": "Internet E2E",
		"amount": 20000, "category": "Bills", "frequency": "FIXED",
		"interval": 1, "startDate": "2026-12-22",
	}, http.StatusCreated)
	var item struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(itemBody, &item); err != nil {
		t.Fatalf("decode item: %v", err)
	}

	goalBody := call(t, client, http.MethodPost, base+"/api/v1/goals", map[string]any{
		"name": "Dana E2E", "targetAmount": 50000, "targetDate": "2027-01-31",
		"contributionPerPeriod": 10000, "budgetId": budget.Data.ID,
	}, http.StatusCreated)
	var goal struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(goalBody, &goal); err != nil {
		t.Fatalf("decode goal: %v", err)
	}
	contributionBody := call(t, client, http.MethodPost, base+"/api/v1/goals/"+goal.Data.ID+"/contributions", map[string]any{
		"amount": 15000, "occurredOn": "2026-12-21", "referenceDate": "2026-12-21",
	}, http.StatusCreated)
	var contribution struct {
		Data struct {
			Progress struct {
				SavedAmount int64 `json:"savedAmount"`
			} `json:"progress"`
		} `json:"data"`
	}
	if err := json.Unmarshal(contributionBody, &contribution); err != nil {
		t.Fatalf("decode contribution: %v", err)
	}
	if contribution.Data.Progress.SavedAmount != 15000 {
		t.Fatalf("unexpected goal progress: %+v", contribution.Data.Progress)
	}

	previewBody := call(t, client, http.MethodPost, base+"/api/v1/budgets/"+budget.Data.ID+"/preview", map[string]any{
		"amount": 10000, "date": "2026-12-21",
	}, http.StatusOK)
	var preview struct {
		Data struct {
			Pace  string `json:"pace"`
			After struct {
				SafeToSpendToday int64 `json:"safeToSpendToday"`
			} `json:"after"`
		} `json:"data"`
	}
	if err := json.Unmarshal(previewBody, &preview); err != nil {
		t.Fatalf("decode preview: %v", err)
	}
	if preview.Data.Pace == "" || preview.Data.After.SafeToSpendToday < 0 {
		t.Fatalf("unexpected preview: %+v", preview.Data)
	}

	call(t, client, http.MethodPost, base+"/api/v1/planned-items/"+item.Data.ID+"/occurrences/2026-12-22/pay", map[string]any{
		"referenceDate": "2026-12-22",
	}, http.StatusOK)
	call(t, client, http.MethodPost, base+"/api/v1/planned-items/"+item.Data.ID+"/occurrences/2026-12-22/pay", map[string]any{
		"referenceDate": "2026-12-22",
	}, http.StatusOK)
	stateBody := call(t, client, http.MethodGet, base+"/api/v1/budgets/"+budget.Data.ID+"/state?date=2026-12-22", nil, http.StatusOK)
	var state struct {
		Data struct {
			ReservedAmount int64 `json:"reservedAmount"`
			TotalSpent     int64 `json:"totalSpent"`
		} `json:"data"`
	}
	if err := json.Unmarshal(stateBody, &state); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	// Reserve komitmen hilang setelah paid, tersisa reserve goal 10.000; expense 20.000 tercatat sekali.
	if state.Data.ReservedAmount != 10000 || state.Data.TotalSpent != 20000 {
		t.Fatalf("unexpected planning state: %+v", state.Data)
	}

	call(t, client, http.MethodDelete, base+"/api/v1/me", map[string]string{"password": password}, http.StatusNoContent)
}
