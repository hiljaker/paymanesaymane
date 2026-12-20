package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/router"
)

func testConfig() config.Config {
	return config.Config{
		Env:                    "test",
		AllowedOrigins:         []string{"http://localhost:3000"},
		BodyLimitBytes:         1 << 20,
		SessionTTL:             24 * time.Hour,
		AuthRateLimitPerMinute: 100,
	}
}

func TestHealthz(t *testing.T) {
	t.Parallel()

	engine, err := router.New(testConfig(), nil, nil, nil)
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status field = %q, want ok", body["status"])
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatalf("X-Request-ID header missing")
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("security headers missing")
	}
}

func TestUnknownRouteReturnsErrorEnvelope(t *testing.T) {
	t.Parallel()

	engine, err := router.New(testConfig(), nil, nil, nil)
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/tidak-ada", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	var body struct {
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			RequestID string `json:"requestId"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code != "NOT_FOUND" || body.Error.RequestID == "" {
		t.Fatalf("unexpected error envelope: %+v", body.Error)
	}
}

func TestReadyzWithoutDatabaseReturns503(t *testing.T) {
	t.Parallel()

	engine, err := router.New(testConfig(), nil, nil, nil)
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz status = %d, want 503", rec.Code)
	}
}

func TestMetricsEndpointExposesPrometheusText(t *testing.T) {
	t.Parallel()

	engine, err := router.New(testConfig(), nil, nil, nil)
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/plain; version=0.0.4; charset=utf-8; escaping=underscores" && !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("metrics content-type = %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "go_goroutines") {
		t.Fatalf("metrics body missing go_goroutines")
	}
}
