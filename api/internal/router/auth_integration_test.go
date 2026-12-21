//go:build integration

package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/database"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/mailer"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/router"
)

const testSessionSecret = "test-session-secret-yang-panjang-32-byte"

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

type captureNotifier struct {
	mu       sync.Mutex
	messages []mailer.PasswordReset
}

func (n *captureNotifier) SendPasswordReset(_ context.Context, message mailer.PasswordReset) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.messages = append(n.messages, message)
	return nil
}

func (n *captureNotifier) Messages() []mailer.PasswordReset {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]mailer.PasswordReset(nil), n.messages...)
}

type testApp struct {
	engine *gin.Engine
	pool   *pgxpool.Pool
}

func setupApp(t *testing.T, notifier mailer.Sender, authLimit int) testApp {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; integration test dilewati")
	}
	if err := database.MigrateUp(databaseURL); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	pool, err := database.Open(context.Background(), databaseURL, 5)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(pool.Close)

	store := repository.NewStore(pool)
	cfg := config.Config{
		Env:                    "test",
		AllowedOrigins:         []string{"http://localhost:3000"},
		TrustedProxies:         []string{},
		BodyLimitBytes:         1 << 20,
		SessionSecret:          []byte(testSessionSecret),
		SessionTTL:             2 * time.Hour,
		AuthRateLimitPerMinute: authLimit,
		AppBaseURL:             "http://localhost:3000",
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	engine, err := router.New(cfg, store, notifier, logger)
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}
	return testApp{engine: engine, pool: pool}
}

func (a testApp) deleteUserByEmail(t *testing.T, email string) {
	t.Helper()
	if _, err := a.pool.Exec(context.Background(), `DELETE FROM users WHERE email = $1`, email); err != nil {
		t.Fatalf("cleanup user: %v", err)
	}
}

func doJSON(t *testing.T, engine http.Handler, method, path string, body any, mutate func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if mutate != nil {
		mutate(req)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func findCookie(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

func decodeErrorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error envelope: %v (body=%s)", err, rec.Body.String())
	}
	return body.Error.Code
}

func TestAuthFlowIntegration(t *testing.T) {
	notifier := &captureNotifier{}
	app := setupApp(t, notifier, 1000)
	email := "auth-flow-" + uuid.NewString() + "@example.test"
	app.deleteUserByEmail(t, email)
	t.Cleanup(func() { app.deleteUserByEmail(t, email) })

	const (
		initialPassword = "password-awal-123"
		changedPassword = "password-baru-456"
		resetPassword   = "password-reset-789"
	)

	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": initialPassword,
	}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body=%s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": initialPassword,
	}, nil)
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "EMAIL_TAKEN" {
		t.Fatalf("duplicate register = %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "auth-invalid-" + uuid.NewString() + "@example.test",
		"password": "pendek1",
	}, nil)
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_PASSWORD" {
		t.Fatalf("weak password = %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": "password-salah-999",
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong login status = %d", rec.Code)
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": initialPassword,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body=%s", rec.Code, rec.Body.String())
	}
	sessionCookie := findCookie(rec, "pmsm_session")
	if sessionCookie == nil {
		t.Fatalf("session cookie missing")
	}
	if !sessionCookie.HttpOnly || sessionCookie.SameSite != http.SameSiteLaxMode || sessionCookie.Secure || sessionCookie.Path != "/" {
		t.Fatalf("unexpected cookie flags: %+v", sessionCookie)
	}
	if sessionCookie.MaxAge <= 0 {
		t.Fatalf("cookie MaxAge = %d, want positive", sessionCookie.MaxAge)
	}
	cookieHeader := sessionCookie.Name + "=" + sessionCookie.Value

	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/me", nil, func(req *http.Request) {
		req.Header.Set("Cookie", cookieHeader)
	})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), email) {
		t.Fatalf("me status = %d, body=%s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/me", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("me without cookie status = %d, want 401", rec.Code)
	}

	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/auth/session", nil, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"authenticated":false`) {
		t.Fatalf("guest session status = %d, body=%s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/auth/session", nil, func(req *http.Request) {
		req.Header.Set("Cookie", cookieHeader)
	})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"authenticated":true`) || !strings.Contains(rec.Body.String(), email) {
		t.Fatalf("authenticated session status = %d, body=%s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/logout", nil, func(req *http.Request) {
		req.Header.Set("Cookie", cookieHeader)
		req.Header.Set("Origin", "https://evil.example")
	})
	if rec.Code != http.StatusForbidden || decodeErrorCode(t, rec) != "FORBIDDEN_ORIGIN" {
		t.Fatalf("logout bad origin = %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/logout", nil, func(req *http.Request) {
		req.Header.Set("Cookie", cookieHeader)
		req.Header.Set("Origin", "http://localhost:3000")
	})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, body=%s", rec.Code, rec.Body.String())
	}
	cleared := findCookie(rec, "pmsm_session")
	if cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("logout harus mengosongkan cookie: %+v", cleared)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/me", nil, func(req *http.Request) {
		req.Header.Set("Cookie", cookieHeader)
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session still accepted: %d", rec.Code)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/auth/session", nil, func(req *http.Request) {
		req.Header.Set("Cookie", cookieHeader)
	})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"authenticated":false`) {
		t.Fatalf("revoked session should be guest: %d body=%s", rec.Code, rec.Body.String())
	}

	login := func(password string) *http.Cookie {
		t.Helper()
		rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    email,
			"password": password,
		}, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("login status = %d, body=%s", rec.Code, rec.Body.String())
		}
		cookie := findCookie(rec, "pmsm_session")
		if cookie == nil {
			t.Fatalf("login cookie missing")
		}
		return cookie
	}
	first := login(initialPassword)
	second := login(initialPassword)

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/change-password", map[string]string{
		"currentPassword": "password-salah-999",
		"newPassword":     changedPassword,
	}, func(req *http.Request) {
		req.Header.Set("Cookie", first.Name+"="+first.Value)
	})
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_CURRENT_PASSWORD" {
		t.Fatalf("change password wrong current = %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/change-password", map[string]string{
		"currentPassword": initialPassword,
		"newPassword":     changedPassword,
	}, func(req *http.Request) {
		req.Header.Set("Cookie", first.Name+"="+first.Value)
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("change password status = %d, body=%s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/me", nil, func(req *http.Request) {
		req.Header.Set("Cookie", second.Name+"="+second.Value)
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("other session should be revoked after password change: %d", rec.Code)
	}
	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/me", nil, func(req *http.Request) {
		req.Header.Set("Cookie", first.Name+"="+first.Value)
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("current session should stay active after password change: %d", rec.Code)
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": initialPassword,
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("old password still works: %d", rec.Code)
	}
	active := login(changedPassword)

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/password-reset/request", map[string]string{
		"email": "tidak-ada-" + uuid.NewString() + "@example.test",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("reset request unknown email = %d, want generic 200", rec.Code)
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/password-reset/request", map[string]string{
		"email": email,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("reset request = %d, body=%s", rec.Code, rec.Body.String())
	}
	messages := notifier.Messages()
	if len(messages) != 1 || messages[0].To != email {
		t.Fatalf("notifier messages = %+v, want one message to %s", messages, email)
	}
	resetURL, err := url.Parse(messages[0].ResetURL)
	if err != nil {
		t.Fatalf("parse reset url: %v", err)
	}
	token := resetURL.Query().Get("token")
	if token == "" {
		t.Fatalf("reset token empty in %q", messages[0].ResetURL)
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/password-reset/confirm", map[string]string{
		"token":       token,
		"newPassword": "pendek1",
	}, nil)
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_PASSWORD" {
		t.Fatalf("reset short password = %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/password-reset/confirm", map[string]string{
		"token":       token,
		"newPassword": resetPassword,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("reset confirm = %d, body=%s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/password-reset/confirm", map[string]string{
		"token":       token,
		"newPassword": "password-lain-456",
	}, nil)
	if rec.Code != http.StatusBadRequest || decodeErrorCode(t, rec) != "INVALID_RESET_TOKEN" {
		t.Fatalf("reset token reuse = %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app.engine, http.MethodGet, "/api/v1/me", nil, func(req *http.Request) {
		req.Header.Set("Cookie", active.Name+"="+active.Value)
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("session should be revoked after reset: %d", rec.Code)
	}
	login(resetPassword)
}

func TestAuthRateLimitIntegration(t *testing.T) {
	app := setupApp(t, nil, 2)

	for i := range 2 {
		rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    "rl-" + uuid.NewString() + "@example.test",
			"password": "password-awal-123",
		}, func(req *http.Request) {
			req.RemoteAddr = "198.51.100.20:1234"
		})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("request %d status = %d, want 401", i+1, rec.Code)
		}
	}

	rec := doJSON(t, app.engine, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "rl-" + uuid.NewString() + "@example.test",
		"password": "password-awal-123",
	}, func(req *http.Request) {
		req.RemoteAddr = "198.51.100.20:1234"
	})
	if rec.Code != http.StatusTooManyRequests || decodeErrorCode(t, rec) != "TOO_MANY_REQUESTS" {
		t.Fatalf("rate limit status = %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatalf("Retry-After header missing")
	}
}
