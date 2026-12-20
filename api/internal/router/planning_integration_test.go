//go:build integration

package router_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

type testPlannedItem struct {
	ID        string  `json:"id"`
	BudgetID  *string `json:"budgetId"`
	Direction string  `json:"direction"`
	Name      string  `json:"name"`
	Amount    int64   `json:"amount"`
	Category  string  `json:"category"`
	Note      string  `json:"note"`
	Frequency string  `json:"frequency"`
	Interval  int     `json:"interval"`
	StartDate string  `json:"startDate"`
	EndDate   *string `json:"endDate"`
}

type testOccurrence struct {
	PlannedItemID string  `json:"plannedItemId"`
	Direction     string  `json:"direction"`
	Name          string  `json:"name"`
	Date          string  `json:"date"`
	Status        string  `json:"status"`
	ExpenseID     *string `json:"expenseId"`
}

type testGoal struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Status   string  `json:"status"`
	BudgetID *string `json:"budgetId"`
	Progress struct {
		SavedAmount     int64 `json:"savedAmount"`
		RemainingAmount int64 `json:"remainingAmount"`
		ProgressBps     int   `json:"progressBps"`
		Achieved        bool  `json:"achieved"`
		Overdue         bool  `json:"overdue"`
		ShortfallAmount int64 `json:"shortfallAmount"`
	} `json:"progress"`
}

type testContribution struct {
	ID         string `json:"id"`
	GoalID     string `json:"goalId"`
	Amount     int64  `json:"amount"`
	OccurredOn string `json:"occurredOn"`
	Note       string `json:"note"`
}

type testContributionMutation struct {
	Contribution testContribution `json:"contribution"`
	Progress     struct {
		SavedAmount int64 `json:"savedAmount"`
		ProgressBps int   `json:"progressBps"`
	} `json:"progress"`
}

type testPlanningState struct {
	ReservedAmount   int64 `json:"reservedAmount"`
	DisposablePool   int64 `json:"disposablePool"`
	AllocatablePool  int64 `json:"allocatablePool"`
	TotalSpent       int64 `json:"totalSpent"`
	RemainingBudget  int64 `json:"remainingBudget"`
	SafeToSpendToday int64 `json:"safeToSpendToday"`
}

type testPreview struct {
	ReferenceDate string       `json:"referenceDate"`
	Before        testSnapshot `json:"before"`
	After         testSnapshot `json:"after"`
	Pace          string       `json:"pace"`
	NextActiveDay *struct {
		Date string `json:"date"`
	} `json:"nextActiveDay"`
}

func TestCommitmentsGoalsPreviewIntegration(t *testing.T) {
	app := setupApp(t, nil, 1000)
	ownerEmail := "planning-owner-" + uuid.NewString() + "@example.test"
	otherEmail := "planning-other-" + uuid.NewString() + "@example.test"
	app.deleteUserByEmail(t, ownerEmail)
	app.deleteUserByEmail(t, otherEmail)
	t.Cleanup(func() {
		app.deleteUserByEmail(t, ownerEmail)
		app.deleteUserByEmail(t, otherEmail)
	})
	owner := registerAndLogin(t, app, ownerEmail, "password-awal-123")
	other := registerAndLogin(t, app, otherEmail, "password-awal-123")

	// Budget periode 1-31 Des 2026.
	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name": "Desember", "amount": 1_000_000,
		"startDate": "2026-12-01", "endDate": "2026-12-31",
		"activeDays": map[string]any{"type": "EVERY_DAY"}, "allocationMode": "CARRY_FORWARD",
	}, authRequest(owner))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create budget: %d %s", rec.Code, rec.Body.String())
	}
	budgetItem := mustData[testBudget](t, rec)

	// Item expense FIXED 5 Des 200rb + item income 5 Des 500rb.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/planned-items", map[string]any{
		"direction": "expense", "budgetId": budgetItem.ID, "name": "Tagihan Listrik",
		"amount": 200_000, "category": "Bills", "note": "Token", "frequency": "FIXED",
		"interval": 1, "startDate": "2026-12-05",
	}, authRequest(owner))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create planned expense: %d %s", rec.Code, rec.Body.String())
	}
	expenseItem := mustData[testPlannedItem](t, rec)
	if expenseItem.Direction != "expense" || expenseItem.BudgetID == nil || *expenseItem.BudgetID != budgetItem.ID {
		t.Fatalf("unexpected expense item: %+v", expenseItem)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/planned-items", map[string]any{
		"direction": "income", "name": "Freelance", "amount": 500_000, "category": "Other",
		"frequency": "MONTHLY", "interval": 1, "startDate": "2026-12-05",
	}, authRequest(owner))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create income item: %d %s", rec.Code, rec.Body.String())
	}
	incomeItem := mustData[testPlannedItem](t, rec)
	if incomeItem.Direction != "income" || incomeItem.BudgetID != nil {
		t.Fatalf("unexpected income item: %+v", incomeItem)
	}
	// Validasi: income dengan budget ditolak; expense tanpa budget ditolak.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/planned-items", map[string]any{
		"direction": "income", "budgetId": budgetItem.ID, "name": "Salah", "amount": 1000,
		"frequency": "FIXED", "interval": 1, "startDate": "2026-12-05",
	}, authRequest(owner))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("income with budget = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/planned-items", map[string]any{
		"direction": "expense", "name": "Tanpa budget", "amount": 1000, "category": "Other",
		"frequency": "FIXED", "interval": 1, "startDate": "2026-12-05",
	}, authRequest(owner))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expense without budget = %d %s", rec.Code, rec.Body.String())
	}
	// Other user tidak boleh membuat item pada budget owner.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/planned-items", map[string]any{
		"direction": "expense", "budgetId": budgetItem.ID, "name": "IDOR", "amount": 1000,
		"category": "Other", "frequency": "FIXED", "interval": 1, "startDate": "2026-12-05",
	}, authRequest(other))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other create item on owner budget = %d %s", rec.Code, rec.Body.String())
	}

	// Goal tertaut budget: target 300rb, setoran per periode 100rb, target 2027-01-31 -> reserve 100rb.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/goals", map[string]any{
		"name": "Dana Darurat", "targetAmount": 300_000, "targetDate": "2027-01-31",
		"contributionPerPeriod": 100_000, "budgetId": budgetItem.ID,
	}, authRequest(owner))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create goal: %d %s", rec.Code, rec.Body.String())
	}
	goalItem := mustData[testGoal](t, rec)
	if goalItem.BudgetID == nil || goalItem.Status != "ACTIVE" {
		t.Fatalf("unexpected goal: %+v", goalItem)
	}
	// Other user tidak boleh membuat goal dengan budget owner.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/goals", map[string]any{
		"name": "IDOR", "targetAmount": 100_000, "targetDate": "2027-01-31", "budgetId": budgetItem.ID,
	}, authRequest(other))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other goal with owner budget = %d %s", rec.Code, rec.Body.String())
	}

	// State: reserve = 200rb komitmen + 100rb goal.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/state?date=2026-12-05", nil, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("state: %d %s", rec.Code, rec.Body.String())
	}
	state := mustData[testPlanningState](t, rec)
	if state.ReservedAmount != 300_000 || state.DisposablePool != 700_000 || state.AllocatablePool != 700_000 {
		t.Fatalf("unexpected reserved state: %+v", state)
	}

	// Occurrences: expense PLANNED, income PLANNED.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/planned-items/occurrences?from=2026-12-01&to=2026-12-10&date=2026-12-05", nil, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("occurrences: %d %s", rec.Code, rec.Body.String())
	}
	occurrences := mustData[[]testOccurrence](t, rec)
	if len(occurrences) != 2 {
		t.Fatalf("occurrences = %+v, want 2", occurrences)
	}
	for _, occ := range occurrences {
		if occ.Date != "2026-12-05" || occ.Status != "PLANNED" {
			t.Fatalf("unexpected occurrence: %+v", occ)
		}
	}
	// Other user tidak melihat occurrence/item owner.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/planned-items/occurrences?from=2026-12-01&to=2026-12-10&date=2026-12-05", nil, authRequest(other))
	if rec.Code != http.StatusOK || len(mustData[[]testOccurrence](t, rec)) != 0 {
		t.Fatalf("other occurrences: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/planned-items/"+expenseItem.ID, map[string]any{"name": "Bajak"}, authRequest(other))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other patch item = %d %s", rec.Code, rec.Body.String())
	}

	// Preview tanpa side effect.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/preview", map[string]any{
		"amount": 50_000, "date": "2026-12-05",
	}, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body.String())
	}
	preview := mustData[testPreview](t, rec)
	if preview.ReferenceDate != "2026-12-05" || preview.Pace == "" {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	if preview.After.RemainingBudget != preview.Before.RemainingBudget-50_000 {
		t.Fatalf("preview remaining mismatch: %+v", preview)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/state?date=2026-12-05", nil, authRequest(owner))
	if afterPreview := mustData[testPlanningState](t, rec); afterPreview.TotalSpent != 0 {
		t.Fatalf("preview menulis side effect: %+v", afterPreview)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/preview", map[string]any{"amount": 0}, authRequest(owner))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("preview amount 0 = %d %s", rec.Code, rec.Body.String())
	}

	// Goal contribution + idempotency.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/goals/"+goalItem.ID+"/contributions", map[string]any{
		"amount": 150_000, "occurredOn": "2026-12-02", "note": "Setoran awal", "referenceDate": "2026-12-05",
	}, func(req *http.Request) {
		authRequest(owner)(req)
		req.Header.Set("Idempotency-Key", "goal-idem-1")
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create contribution: %d %s", rec.Code, rec.Body.String())
	}
	first := mustData[testContributionMutation](t, rec)
	if first.Contribution.Amount != 150_000 || first.Progress.SavedAmount != 150_000 {
		t.Fatalf("unexpected contribution: %+v", first)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/goals/"+goalItem.ID+"/contributions", map[string]any{
		"amount": 150_000, "occurredOn": "2026-12-02", "note": "Setoran awal", "referenceDate": "2026-12-05",
	}, func(req *http.Request) {
		authRequest(owner)(req)
		req.Header.Set("Idempotency-Key", "goal-idem-1")
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("replay contribution: %d %s", rec.Code, rec.Body.String())
	}
	replay := mustData[testContributionMutation](t, rec)
	if replay.Contribution.ID != first.Contribution.ID || replay.Progress.SavedAmount != 150_000 {
		t.Fatalf("idempotent replay mismatch: %+v vs %+v", replay, first)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/goals/"+goalItem.ID+"/contributions", map[string]any{
		"amount": 10_000, "occurredOn": "2026-12-06", "referenceDate": "2026-12-05",
	}, authRequest(owner))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "CONTRIBUTION_IN_FUTURE" {
		t.Fatalf("future contribution = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/goals?date=2026-12-05", nil, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("list goals: %d %s", rec.Code, rec.Body.String())
	}
	goals := mustData[[]testGoal](t, rec)
	if len(goals) != 1 || goals[0].Progress.SavedAmount != 150_000 || goals[0].Progress.ProgressBps != 5000 {
		t.Fatalf("unexpected goals list: %+v", goals)
	}
	// Setoran dalam periode tidak menurunkan reserve periode berjalan.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/state?date=2026-12-05", nil, authRequest(owner))
	if reserveState := mustData[testPlanningState](t, rec); reserveState.ReservedAmount != 300_000 {
		t.Fatalf("reserve berubah setelah kontribusi dalam periode: %+v", reserveState)
	}

	// Skip -> pay ditolak; unskip; pay membuat expense + exception paid.
	skipPath := "/api/v1/planned-items/" + expenseItem.ID + "/occurrences/2026-12-05/skip"
	rec = doJSON(t, app.engine, http.MethodPost, skipPath, nil, authRequest(owner))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("skip: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, skipPath, nil, authRequest(owner))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("skip idempotent: %d %s", rec.Code, rec.Body.String())
	}
	payPath := "/api/v1/planned-items/" + expenseItem.ID + "/occurrences/2026-12-05/pay"
	rec = doJSON(t, app.engine, http.MethodPost, payPath, map[string]any{"referenceDate": "2026-12-05"}, authRequest(owner))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "OCCURRENCE_SKIPPED" {
		t.Fatalf("pay skipped: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, skipPath, nil, authRequest(owner))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("unskip: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, payPath, map[string]any{"referenceDate": "2026-12-05"}, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("pay: %d %s", rec.Code, rec.Body.String())
	}
	paid := mustData[testMutation](t, rec)
	if paid.Expense == nil || paid.Expense.Amount != 200_000 || paid.Expense.Category != "Bills" {
		t.Fatalf("unexpected paid expense: %+v", paid)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/state?date=2026-12-05", nil, authRequest(owner))
	afterPay := mustData[testPlanningState](t, rec)
	if afterPay.ReservedAmount != 100_000 || afterPay.TotalSpent != 200_000 || afterPay.RemainingBudget != 800_000 {
		t.Fatalf("unexpected state after pay: %+v", afterPay)
	}
	// Double pay idempotent: expense sama, tidak menggandakan.
	rec = doJSON(t, app.engine, http.MethodPost, payPath, map[string]any{"referenceDate": "2026-12-05"}, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("double pay: %d %s", rec.Code, rec.Body.String())
	}
	again := mustData[testMutation](t, rec)
	if again.Expense == nil || again.Expense.ID != paid.Expense.ID {
		t.Fatalf("double pay expense mismatch: %+v", again)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/expenses", nil, authRequest(owner))
	if rec.Code != http.StatusOK || len(mustData[[]testExpense](t, rec)) != 1 {
		t.Fatalf("expense count after double pay: %d %s", rec.Code, rec.Body.String())
	}
	// Setelah paid, ubah jadwal ditolak.
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/planned-items/"+expenseItem.ID, map[string]any{
		"startDate": "2026-12-06",
	}, authRequest(owner))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "SCHEDULE_HAS_PAID_OCCURRENCES" {
		t.Fatalf("schedule change after paid = %d %s", rec.Code, rec.Body.String())
	}
	// Ubah nama tetap boleh.
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/planned-items/"+expenseItem.ID, map[string]any{"name": "Listrik Desember"}, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("rename item: %d %s", rec.Code, rec.Body.String())
	}

	// Hapus expense hasil pay -> exception paid hilang, occurrence kembali, reserve naik.
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/expenses/"+paid.Expense.ID+"?date=2026-12-05", nil, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("delete paid expense: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/state?date=2026-12-06", nil, authRequest(owner))
	afterDelete := mustData[testPlanningState](t, rec)
	if afterDelete.ReservedAmount != 300_000 || afterDelete.TotalSpent != 0 {
		t.Fatalf("state after delete paid expense: %+v", afterDelete)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/planned-items/occurrences?from=2026-12-05&to=2026-12-05&date=2026-12-06", nil, authRequest(owner))
	occAfter := mustData[[]testOccurrence](t, rec)
	foundOverdue := false
	for _, occ := range occAfter {
		if occ.PlannedItemID == expenseItem.ID && occ.Status == "OVERDUE" && occ.ExpenseID == nil {
			foundOverdue = true
		}
	}
	if !foundOverdue {
		t.Fatalf("expected occurrence OVERDUE after deleting expense: %+v", occAfter)
	}

	// Goal archive -> reserve turun; aktif kembali -> reserve naik.
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/goals/"+goalItem.ID, map[string]any{"status": "ARCHIVED"}, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("archive goal: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/goals/"+goalItem.ID+"/contributions", map[string]any{
		"amount": 10_000, "occurredOn": "2026-12-06", "referenceDate": "2026-12-06",
	}, authRequest(owner))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "GOAL_ARCHIVED" {
		t.Fatalf("contribution archived goal = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/state?date=2026-12-06", nil, authRequest(owner))
	if archivedState := mustData[testPlanningState](t, rec); archivedState.ReservedAmount != 200_000 {
		t.Fatalf("reserve setelah goal archived: %+v", archivedState)
	}
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/goals/"+goalItem.ID, map[string]any{"status": "ACTIVE"}, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("reactivate goal: %d %s", rec.Code, rec.Body.String())
	}
	// Delete contribution & ownership isolation.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/goals/"+goalItem.ID+"/contributions", nil, authRequest(owner))
	if rec.Code != http.StatusOK || len(mustData[[]testContribution](t, rec)) != 1 {
		t.Fatalf("list contributions: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/goals/"+goalItem.ID+"/contributions", nil, authRequest(other))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other list contributions = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/goals/"+goalItem.ID+"/contributions/"+first.Contribution.ID, nil, authRequest(other))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other delete contribution = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/goals/"+goalItem.ID+"/contributions/"+first.Contribution.ID, nil, authRequest(owner))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete contribution: %d %s", rec.Code, rec.Body.String())
	}
	// Hapus goal.
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/goals/"+goalItem.ID, nil, authRequest(owner))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete goal: %d %s", rec.Code, rec.Body.String())
	}
	// Hapus item planned.
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/planned-items/"+expenseItem.ID, nil, authRequest(owner))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete item: %d %s", rec.Code, rec.Body.String())
	}
	_ = incomeItem
}
