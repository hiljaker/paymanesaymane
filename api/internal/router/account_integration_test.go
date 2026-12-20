//go:build integration

package router_test

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestExportDeleteAccountAndIDORIntegration(t *testing.T) {
	app := setupApp(t, nil, 1000)
	ownerEmail := "account-owner-" + uuid.NewString() + "@example.test"
	otherEmail := "account-other-" + uuid.NewString() + "@example.test"
	app.deleteUserByEmail(t, ownerEmail)
	app.deleteUserByEmail(t, otherEmail)
	t.Cleanup(func() {
		app.deleteUserByEmail(t, ownerEmail)
		app.deleteUserByEmail(t, otherEmail)
	})

	ownerCookie := registerAndLogin(t, app, ownerEmail, "password-awal-123")
	otherCookie := registerAndLogin(t, app, otherEmail, "password-awal-123")

	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name":           "Dana Ekspor",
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

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/expenses", map[string]any{
		"amount":     30000,
		"occurredOn": "2026-12-21",
		"category":   "Food",
		"note":       "Makan, \"enak\"",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create expense status=%d body=%s", rec.Code, rec.Body.String())
	}
	created := mustData[testMutation](t, rec)
	if created.Expense == nil {
		t.Fatalf("expense missing in response")
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/day-closures", map[string]any{
		"date":          "2026-12-21",
		"referenceDate": "2026-12-21",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create closure status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Ekspor user lain kosong dan tidak membocorkan data owner.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/export", nil, authRequest(otherCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("other export status=%d body=%s", rec.Code, rec.Body.String())
	}
	otherExport := mustData[struct {
		User struct {
			Email string `json:"email"`
		} `json:"user"`
		Budgets     []testBudget  `json:"budgets"`
		Expenses    []testExpense `json:"expenses"`
		DayClosures []struct {
			Date string `json:"date"`
		} `json:"dayClosures"`
		PlannedItems            []json.RawMessage `json:"plannedItems"`
		Goals                   []json.RawMessage `json:"goals"`
		GoalContributions       []json.RawMessage `json:"goalContributions"`
		ImportBatches           []json.RawMessage `json:"importBatches"`
		NotificationPreferences []json.RawMessage `json:"notificationPreferences"`
	}](t, rec)
	if otherExport.User.Email != otherEmail || len(otherExport.Budgets) != 0 || len(otherExport.Expenses) != 0 || len(otherExport.DayClosures) != 0 {
		t.Fatalf("other export should be empty: %+v", otherExport)
	}

	// IDOR: user lain tidak boleh mengakses/menghapus sumber owner.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/export.csv", nil, authRequest(otherCookie))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other export csv status=%d, want 404", rec.Code)
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/budgets/"+budgetItem.ID, nil, authRequest(otherCookie))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other delete budget status=%d, want 404", rec.Code)
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/expenses/"+created.Expense.ID, nil, authRequest(otherCookie))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other delete expense status=%d, want 404", rec.Code)
	}

	// Ekspor owner lengkap dan tidak memuat hash password.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/export", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("owner export status=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(strings.ToLower(rec.Body.String()), "password") {
		t.Fatalf("export must not contain password fields: %s", rec.Body.String())
	}
	ownerExport := mustData[struct {
		ExportedAt string `json:"exportedAt"`
		User       struct {
			Email string `json:"email"`
		} `json:"user"`
		Budgets     []testBudget  `json:"budgets"`
		Expenses    []testExpense `json:"expenses"`
		DayClosures []struct {
			Date string `json:"date"`
		} `json:"dayClosures"`
		PlannedItems            []json.RawMessage `json:"plannedItems"`
		Goals                   []json.RawMessage `json:"goals"`
		GoalContributions       []json.RawMessage `json:"goalContributions"`
		ImportBatches           []json.RawMessage `json:"importBatches"`
		NotificationPreferences []json.RawMessage `json:"notificationPreferences"`
	}](t, rec)
	if ownerExport.ExportedAt == "" || ownerExport.User.Email != ownerEmail {
		t.Fatalf("unexpected export header: %+v", ownerExport)
	}
	if len(ownerExport.Budgets) != 1 || len(ownerExport.Expenses) != 1 || len(ownerExport.DayClosures) != 1 {
		t.Fatalf("unexpected export counts: %+v", ownerExport)
	}
	if ownerExport.DayClosures[0].Date != "2026-12-21" || ownerExport.Expenses[0].Note != "Makan, \"enak\"" {
		t.Fatalf("unexpected export content: %+v", ownerExport)
	}
	if ownerExport.PlannedItems == nil || ownerExport.Goals == nil || ownerExport.GoalContributions == nil ||
		ownerExport.ImportBatches == nil || ownerExport.NotificationPreferences == nil {
		t.Fatalf("export must include all collection fields: %s", rec.Body.String())
	}

	// CSV per budget.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/export.csv", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("export csv status=%d body=%s", rec.Code, rec.Body.String())
	}
	if contentType := rec.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/csv") {
		t.Fatalf("csv content-type = %q", contentType)
	}
	if disposition := rec.Header().Get("Content-Disposition"); !strings.Contains(disposition, "attachment") || !strings.Contains(disposition, budgetItem.ID) {
		t.Fatalf("csv disposition = %q", disposition)
	}
	rows, err := csv.NewReader(strings.NewReader(rec.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("csv rows = %d, want 2: %v", len(rows), rows)
	}
	wantHeader := []string{"occurredOn", "category", "amount", "note"}
	for i := range wantHeader {
		if rows[0][i] != wantHeader[i] {
			t.Fatalf("csv header = %v, want %v", rows[0], wantHeader)
		}
	}
	wantRow := []string{"2026-12-21", "Food", "30000", "Makan, \"enak\""}
	for i := range wantRow {
		if rows[1][i] != wantRow[i] {
			t.Fatalf("csv row = %v, want %v", rows[1], wantRow)
		}
	}

	// Ekspor tanpa sesi ditolak.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/export", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("export without cookie status=%d, want 401", rec.Code)
	}

	// Hapus akun: validasi password lalu cascade.
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/me", map[string]string{
		"password": "password-salah-999",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_CURRENT_PASSWORD" {
		t.Fatalf("delete account wrong password = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/me", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_REQUEST" {
		t.Fatalf("delete account without body = %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/me", map[string]string{
		"password": "password-awal-123",
	}, authRequest(ownerCookie))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete account status=%d body=%s", rec.Code, rec.Body.String())
	}
	cleared := findCookie(rec, "pmsm_session")
	if cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("delete account should clear cookie: %+v", cleared)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/me", nil, authRequest(ownerCookie))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("deleted account session still accepted: %d", rec.Code)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    ownerEmail,
		"password": "password-awal-123",
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("deleted account login status=%d, want 401", rec.Code)
	}

	// Akun lain tidak terpengaruh.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/me", nil, authRequest(otherCookie))
	if rec.Code != http.StatusOK {
		t.Fatalf("other account should remain active: %d", rec.Code)
	}

	// Pastikan baris user benar-benar terhapus (cascade).
	var remaining int
	if err := app.pool.QueryRow(t.Context(), `SELECT count(*) FROM users WHERE email = $1`, ownerEmail).Scan(&remaining); err != nil {
		t.Fatalf("count deleted user: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("user still exists after delete: %d", remaining)
	}
}
