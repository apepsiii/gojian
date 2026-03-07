package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cbt_apep/internal/config"

	"github.com/labstack/echo/v4"
)

func newTestRateLimitCfg(max int, window time.Duration) *config.RateLimitConfig {
	return &config.RateLimitConfig{
		LoginMaxAttempts: max,
		LoginWindow:      window,
	}
}

func TestLoginRateLimitAllowsUnderThreshold(t *testing.T) {
	e := echo.New()
	cfg := newTestRateLimitCfg(3, 5*time.Second)
	mw := LoginRateLimit(cfg, nil)
	handler := mw(func(c echo.Context) error { return c.String(http.StatusOK, "ok") })

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		if err := handler(c); err != nil {
			t.Fatalf("request %d: unexpected error: %v", i+1, err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i+1, rec.Code)
		}
	}
}

func TestLoginRateLimitBlocksAtThreshold(t *testing.T) {
	e := echo.New()
	cfg := newTestRateLimitCfg(3, 5*time.Second)
	mw := LoginRateLimit(cfg, nil)
	handler := mw(func(c echo.Context) error { return c.String(http.StatusOK, "ok") })

	// Exhaust the 3 allowed slots.
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		_ = handler(c)
	}

	// 4th request must be blocked.
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if err := handler(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rec.Code)
	}
}

func TestLoginRateLimitResetsAfterWindow(t *testing.T) {
	e := echo.New()
	// Very short window so we can test expiry.
	cfg := newTestRateLimitCfg(2, 50*time.Millisecond)
	mw := LoginRateLimit(cfg, nil)
	handler := mw(func(c echo.Context) error { return c.String(http.StatusOK, "ok") })

	// Fill to threshold.
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		_ = handler(c)
	}

	// Blocked immediately.
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	_ = handler(c)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 before window expiry, got %d", rec.Code)
	}

	// Wait for window to expire.
	time.Sleep(60 * time.Millisecond)

	// Now should be allowed again.
	req = httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	if err := handler(c); err != nil {
		t.Fatalf("unexpected error after window reset: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 after window expiry, got %d", rec.Code)
	}
}

func TestLoginRateLimitDifferentIPsAreIndependent(t *testing.T) {
	e := echo.New()
	cfg := newTestRateLimitCfg(2, 5*time.Second)
	mw := LoginRateLimit(cfg, nil)
	handler := mw(func(c echo.Context) error { return c.String(http.StatusOK, "ok") })

	// Exhaust IP1.
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		req.Header.Set("X-Real-IP", "10.0.0.1")
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		_ = handler(c)
	}

	// IP1 should be blocked.
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.Header.Set("X-Real-IP", "10.0.0.1")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	_ = handler(c)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected IP1 blocked (429), got %d", rec.Code)
	}

	// IP2 should still be allowed.
	req = httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.Header.Set("X-Real-IP", "10.0.0.2")
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	if err := handler(c); err != nil {
		t.Fatalf("unexpected error for IP2: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected IP2 allowed (200), got %d", rec.Code)
	}
}
