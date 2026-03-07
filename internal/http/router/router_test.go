package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cbt_apep/internal/config"
	"cbt_apep/internal/logger"
)

func TestHealthRouteReturnsSuccessEnvelope(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Name: "cbt-apep-api", Env: "test"},
		HTTP: config.HTTPConfig{
			Address:        ":8080",
			ReadTimeout:    10 * time.Second,
			WriteTimeout:   10 * time.Second,
			RequestTimeout: 5 * time.Second,
		},
		Auth:   config.AuthConfig{Mode: "jwt", JWTSecret: "test-secret", AccessTokenTTL: time.Hour},
		Limits: config.LimitsConfig{RequestBodyBytes: 1024},
	}

	e := New(cfg, logger.New("cbt-apep-api", "test"), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var payload struct {
		Success bool                   `json:"success"`
		Message string                 `json:"message"`
		Data    map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !payload.Success {
		t.Fatal("expected success=true")
	}
	if payload.Message != "ok" {
		t.Fatalf("expected message ok, got %s", payload.Message)
	}
	if payload.Data["status"] != "up" {
		t.Fatalf("expected data.status=up, got %v", payload.Data["status"])
	}
}