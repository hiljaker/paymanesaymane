//go:build integration

package router_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

type testImportUpload struct {
	ID         string     `json:"id"`
	BudgetID   string     `json:"budgetId"`
	Filename   string     `json:"filename"`
	Status     string     `json:"status"`
	Columns    []string   `json:"columns"`
	RowCount   int        `json:"rowCount"`
	SampleRows [][]string `json:"sampleRows"`
}

type testImportPreviewRow struct {
	RowNumber   int    `json:"rowNumber"`
	Date        string `json:"date"`
	Amount      int64  `json:"amount"`
	Status      string `json:"status"`
	ErrorCode   string `json:"errorCode"`
	Fingerprint string `json:"fingerprint"`
}

type testImportPreview struct {
	BatchID        string                 `json:"batchId"`
	Columns        []string               `json:"columns"`
	Rows           []testImportPreviewRow `json:"rows"`
	ValidCount     int                    `json:"validCount"`
	ErrorCount     int                    `json:"errorCount"`
	DuplicateCount int                    `json:"duplicateCount"`
	IgnoredCount   int                    `json:"ignoredCount"`
}

type testImportCommit struct {
	BatchID       string   `json:"batchId"`
	Status        string   `json:"status"`
	CreatedCount  int      `json:"createdCount"`
	SkippedCount  int      `json:"skippedCount"`
	TotalSelected int      `json:"totalSelected"`
	ExpenseIDs    []string `json:"expenseIds"`
}

type testImportUndo struct {
	BatchID      string `json:"batchId"`
	Status       string `json:"status"`
	DeletedCount int    `json:"deletedCount"`
}

func importFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "imports", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return data
}

func uploadImport(t *testing.T, app testApp, cookie *http.Cookie, budgetID, filename string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("budgetId", budgetID); err != nil {
		t.Fatalf("write budgetId: %v", err)
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/imports", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Cookie", cookie.Name+"="+cookie.Value)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	app.engine.ServeHTTP(rec, req)
	return rec
}

func mandiriMapping() map[string]any {
	return map[string]any{
		"dateColumn": "Tanggal", "descriptionColumn": "Keterangan",
		"amountMode": "SINGLE_AMOUNT", "amountColumn": "Nominal",
		"dateFormat": "DD/MM/YYYY", "numberFormat": "id",
	}
}

func TestImportFlowIntegration(t *testing.T) {
	app := setupApp(t, nil, 1000)
	ownerEmail := "import-owner-" + uuid.NewString() + "@example.test"
	otherEmail := "import-other-" + uuid.NewString() + "@example.test"
	app.deleteUserByEmail(t, ownerEmail)
	app.deleteUserByEmail(t, otherEmail)
	t.Cleanup(func() {
		app.deleteUserByEmail(t, ownerEmail)
		app.deleteUserByEmail(t, otherEmail)
	})
	owner := registerAndLogin(t, app, ownerEmail, "password-awal-123")
	other := registerAndLogin(t, app, otherEmail, "password-awal-123")

	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name": "Impor Desember", "amount": 1_000_000, "startDate": "2026-12-01", "endDate": "2026-12-31",
		"activeDays": map[string]any{"type": "EVERY_DAY"}, "allocationMode": "CARRY_FORWARD",
	}, authRequest(owner))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create budget: %d %s", rec.Code, rec.Body.String())
	}
	budgetItem := mustData[testBudget](t, rec)
	file := importFixture(t, "mandiri_id.csv")

	rec = uploadImport(t, app, owner, budgetItem.ID, "mandiri.csv", file)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
	}
	upload := mustData[testImportUpload](t, rec)
	if upload.RowCount != 3 || len(upload.Columns) != 3 || len(upload.SampleRows) != 3 || upload.Columns[0] != "Tanggal" {
		t.Fatalf("unexpected upload: %+v", upload)
	}
	batchID := upload.ID

	// PDF ditolak, ownership upload ditolak.
	rec = uploadImport(t, app, owner, budgetItem.ID, "file.pdf", importFixture(t, "invalid.pdf"))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "UNSUPPORTED_IMPORT_FILE" {
		t.Fatalf("upload pdf = %d %s", rec.Code, rec.Body.String())
	}
	rec = uploadImport(t, app, other, budgetItem.ID, "mandiri.csv", file)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other upload owner budget = %d %s", rec.Code, rec.Body.String())
	}

	// Preview owner; other user 404.
	previewBody := mandiriMapping()
	previewPath := "/api/v1/imports/" + batchID + "/preview"
	rec = doJSON(t, app.engine, http.MethodPost, previewPath, previewBody, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body.String())
	}
	preview := mustData[testImportPreview](t, rec)
	if preview.ValidCount != 2 || preview.IgnoredCount != 1 || preview.ErrorCount != 0 || len(preview.Rows) != 3 {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	if preview.Rows[0].Amount != 25_000 || preview.Rows[2].Amount != 150_000 || preview.Rows[0].Fingerprint == "" {
		t.Fatalf("unexpected preview rows: %+v", preview.Rows)
	}
	rec = doJSON(t, app.engine, http.MethodPost, previewPath, previewBody, authRequest(other))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other preview = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, previewPath, map[string]any{"dateColumn": "Nope", "descriptionColumn": "Keterangan", "amountMode": "SINGLE_AMOUNT", "amountColumn": "Nominal"}, authRequest(owner))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_IMPORT_MAPPING" {
		t.Fatalf("invalid mapping = %d %s", rec.Code, rec.Body.String())
	}

	// Buang batch yang belum dicatat: hanya pemilik, idempoten 404 setelah dibuang.
	rec = uploadImport(t, app, owner, budgetItem.ID, "buang.csv", file)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload discard candidate: %d %s", rec.Code, rec.Body.String())
	}
	discardID := mustData[testImportUpload](t, rec).ID
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/imports/"+discardID, nil, authRequest(other))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other discard = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/imports/"+discardID, nil, authRequest(owner))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("discard = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/imports/"+discardID, nil, authRequest(owner))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("discard again = %d %s", rec.Code, rec.Body.String())
	}

	// Resume batch previewed: pemilik bisa melanjutkan, pengguna lain 404.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/imports/"+batchID, nil, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("resume previewed = %d %s", rec.Code, rec.Body.String())
	}
	resumed := mustData[testImportUpload](t, rec)
	if resumed.ID != batchID || resumed.Status != "previewed" || len(resumed.SampleRows) != 3 || resumed.Columns[0] != "Tanggal" {
		t.Fatalf("unexpected resumed batch: %+v", resumed)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/imports/"+batchID, nil, authRequest(other))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other resume = %d %s", rec.Code, rec.Body.String())
	}

	// Commit dengan Idempotency-Key; double commit key sama tidak menggandakan.
	commitBody := map[string]any{
		"mapping": mandiriMapping(), "rowNumbers": []int{1, 2, 3}, "category": "Food",
		"referenceDate": "2026-12-21",
	}
	commitPath := "/api/v1/imports/" + batchID + "/commit"
	commitWithKey := func(body map[string]any, key string) *httptest.ResponseRecorder {
		return doJSON(t, app.engine, http.MethodPost, commitPath, body, func(req *http.Request) {
			authRequest(owner)(req)
			if key != "" {
				req.Header.Set("Idempotency-Key", key)
			}
		})
	}
	rec = commitWithKey(commitBody, "import-key-1")
	if rec.Code != http.StatusOK {
		t.Fatalf("commit: %d %s", rec.Code, rec.Body.String())
	}
	committed := mustData[testImportCommit](t, rec)
	if committed.CreatedCount != 2 || committed.SkippedCount != 1 || committed.TotalSelected != 3 || len(committed.ExpenseIDs) != 2 {
		t.Fatalf("unexpected commit summary: %+v", committed)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/expenses", nil, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("list expenses: %d", rec.Code)
	}
	expenses := mustData[[]testExpense](t, rec)
	if len(expenses) != 2 {
		t.Fatalf("expense count = %d, want 2", len(expenses))
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/state?date=2026-12-21", nil, authRequest(owner))
	if state := mustData[testPlanningState](t, rec); state.TotalSpent != 175_000 || state.RemainingBudget != 1_000_000-175_000 {
		t.Fatalf("state after import mismatch: %+v", state)
	}

	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/imports/"+batchID, nil, authRequest(owner))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "IMPORT_NOT_DISCARDABLE" {
		t.Fatalf("discard committed = %d %s", rec.Code, rec.Body.String())
	}
	rec = commitWithKey(commitBody, "import-key-1")
	if rec.Code != http.StatusOK {
		t.Fatalf("idempotent commit: %d %s", rec.Code, rec.Body.String())
	}
	replay := mustData[testImportCommit](t, rec)
	if replay.CreatedCount != 2 || replay.ExpenseIDs[0] != committed.ExpenseIDs[0] {
		t.Fatalf("replay response mismatch: %+v vs %+v", replay, committed)
	}
	// Key sama payload berbeda -> 409.
	rec = commitWithKey(map[string]any{
		"mapping": mandiriMapping(), "rowNumbers": []int{1}, "category": "Food",
	}, "import-key-1")
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("idempotency conflict = %d %s", rec.Code, rec.Body.String())
	}
	// Batch sudah committed -> key baru ditolak; expense hasil impor terkunci.
	rec = commitWithKey(commitBody, "import-key-2")
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "IMPORT_NOT_COMMITTABLE" {
		t.Fatalf("commit committed batch = %d %s", rec.Code, rec.Body.String())
	}
	importedExpenseID := committed.ExpenseIDs[0]
	rec = doJSON(t, app.engine, http.MethodPatch, "/api/v1/expenses/"+importedExpenseID, map[string]any{"amount": 1000}, authRequest(owner))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "IMPORTED_EXPENSE_LOCKED" {
		t.Fatalf("patch imported expense = %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodDelete, "/api/v1/expenses/"+importedExpenseID+"?date=2026-12-21", nil, authRequest(owner))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "IMPORTED_EXPENSE_LOCKED" {
		t.Fatalf("delete imported expense = %d %s", rec.Code, rec.Body.String())
	}

	// Upload ulang file sama -> baris duplikat; commit baris duplikat ditolak NO_ROWS_SELECTED.
	rec = uploadImport(t, app, owner, budgetItem.ID, "mandiri-lagi.csv", file)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload second: %d %s", rec.Code, rec.Body.String())
	}
	secondUpload := mustData[testImportUpload](t, rec)
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/imports/"+secondUpload.ID+"/preview", previewBody, authRequest(owner))
	secondPreview := mustData[testImportPreview](t, rec)
	if secondPreview.DuplicateCount != 2 || secondPreview.ValidCount != 0 || secondPreview.IgnoredCount != 1 {
		t.Fatalf("duplicate preview mismatch: %+v", secondPreview)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/imports/"+secondUpload.ID+"/commit", commitBody, authRequest(owner))
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "NO_ROWS_SELECTED" {
		t.Fatalf("commit duplicates = %d %s", rec.Code, rec.Body.String())
	}

	// Ownership commit/undo/list & riwayat.
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/imports?budgetId="+budgetItem.ID, nil, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("list imports: %d %s", rec.Code, rec.Body.String())
	}
	list := mustData[struct {
		Items []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}](t, rec)
	if len(list.Items) != 2 || list.Items[0].ID != secondUpload.ID {
		t.Fatalf("unexpected import list: %+v", list)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/imports", nil, authRequest(other))
	if otherList := mustData[struct {
		Items []any `json:"items"`
	}](t, rec); len(otherList.Items) != 0 {
		t.Fatalf("other import list should be empty: %+v", otherList)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/imports/"+batchID+"/undo", nil, authRequest(other))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other undo = %d %s", rec.Code, rec.Body.String())
	}

	// Undo batch: hapus hanya expense batch; idempoten; commit ulang ditolak.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/imports/"+batchID+"/undo", nil, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("undo: %d %s", rec.Code, rec.Body.String())
	}
	undone := mustData[testImportUndo](t, rec)
	if undone.DeletedCount != 2 || undone.Status != "undone" {
		t.Fatalf("unexpected undo: %+v", undone)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/expenses", nil, authRequest(owner))
	if len(mustData[[]testExpense](t, rec)) != 0 {
		t.Fatal("expenses should be deleted after undo")
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/imports/"+batchID+"/undo", nil, authRequest(owner))
	if rec.Code != http.StatusOK || mustData[testImportUndo](t, rec).DeletedCount != 0 {
		t.Fatalf("idempotent undo failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = commitWithKey(commitBody, "import-key-3")
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "IMPORT_NOT_COMMITTABLE" {
		t.Fatalf("commit undone batch = %d %s", rec.Code, rec.Body.String())
	}

	// Commit ulang via batch baru setelah undo dimungkinkan, lalu tutup budget:
	// commit/undo setelah closed ditolak BUDGET_ALREADY_CLOSED.
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/imports/"+secondUpload.ID+"/preview", previewBody, authRequest(owner))
	if p := mustData[testImportPreview](t, rec); p.ValidCount != 2 {
		t.Fatalf("preview after undo should be valid again: %+v", p)
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/imports/"+secondUpload.ID+"/commit", commitBody, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("commit after undo: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets/"+budgetItem.ID+"/complete?date=2026-12-20", nil, authRequest(owner))
	if rec.Code != http.StatusOK {
		t.Fatalf("complete budget: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/imports/"+secondUpload.ID+"/undo", nil, authRequest(owner))
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "BUDGET_ALREADY_CLOSED" {
		t.Fatalf("undo closed budget = %d %s", rec.Code, rec.Body.String())
	}
	rec = uploadImport(t, app, owner, budgetItem.ID, "mandiri.csv", file)
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "BUDGET_ALREADY_CLOSED" {
		t.Fatalf("upload closed budget = %d %s", rec.Code, rec.Body.String())
	}
}

func TestImportConcurrentCommitIntegration(t *testing.T) {
	app := setupApp(t, nil, 1000)
	email := "import-race-" + uuid.NewString() + "@example.test"
	app.deleteUserByEmail(t, email)
	t.Cleanup(func() { app.deleteUserByEmail(t, email) })
	cookie := registerAndLogin(t, app, email, "password-awal-123")
	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/budgets", map[string]any{
		"name": "Race Import", "amount": 500_000, "startDate": "2026-12-01", "endDate": "2026-12-31",
		"activeDays": map[string]any{"type": "EVERY_DAY"}, "allocationMode": "CARRY_FORWARD",
	}, authRequest(cookie))
	budgetItem := mustData[testBudget](t, rec)
	file := importFixture(t, "mandiri_id.csv")
	batchIDs := make([]string, 2)
	for i := range batchIDs {
		rec = uploadImport(t, app, cookie, budgetItem.ID, "race.csv", file)
		if rec.Code != http.StatusCreated {
			t.Fatalf("upload %d: %d %s", i, rec.Code, rec.Body.String())
		}
		batchIDs[i] = mustData[testImportUpload](t, rec).ID
		rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/imports/"+batchIDs[i]+"/preview", mandiriMapping(), authRequest(cookie))
		if rec.Code != http.StatusOK {
			t.Fatalf("preview %d: %d", i, rec.Code)
		}
	}
	payload, _ := json.Marshal(map[string]any{
		"mapping": mandiriMapping(), "rowNumbers": []int{1, 3}, "category": "Food", "referenceDate": "2026-12-21",
	})
	type result struct {
		batch string
		code  int
		body  string
	}
	results := make(chan result, 2)
	var wg sync.WaitGroup
	for i, batchID := range batchIDs {
		wg.Add(1)
		go func(index int, id string) {
			defer wg.Done()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/imports/"+id+"/commit", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Cookie", cookie.Name+"="+cookie.Value)
			req.Header.Set("Origin", "http://localhost:3000")
			req.Header.Set("Idempotency-Key", "race-key-"+string(rune('a'+index)))
			rec := httptest.NewRecorder()
			app.engine.ServeHTTP(rec, req)
			results <- result{batch: id, code: rec.Code, body: rec.Body.String()}
		}(i, batchID)
	}
	wg.Wait()
	close(results)
	successes, rejected := 0, 0
	for res := range results {
		switch {
		case res.code == http.StatusOK:
			successes++
		case res.code == http.StatusConflict:
			rejected++
		case res.code == http.StatusBadRequest && strings.Contains(res.body, "NO_ROWS_SELECTED"):
			rejected++
		default:
			t.Fatalf("unexpected concurrent commit result %d: %s", res.code, res.body)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("concurrent commits successes=%d rejected=%d, want 1/1", successes, rejected)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/budgets/"+budgetItem.ID+"/expenses", nil, authRequest(cookie))
	if expenses := mustData[[]testExpense](t, rec); len(expenses) != 2 {
		t.Fatalf("concurrent import must not duplicate expenses: got %d", len(expenses))
	}
}
