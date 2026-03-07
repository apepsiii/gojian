package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"cbt_apep/internal/audit"
	"cbt_apep/internal/auth"

	"github.com/labstack/echo/v4"
)

// stubAuditRepo is a full implementation of audit.Repository for handler tests.
type stubAuditRepo struct {
	entries []audit.Entry
	err     error
}

func (s *stubAuditRepo) Create(_ context.Context, _ audit.Entry) error { return s.err }
func (s *stubAuditRepo) List(_ context.Context, _ audit.ListFilter) ([]audit.Entry, error) {
	return s.entries, s.err
}

func TestAuditHandlerListReturnsOK(t *testing.T) {
	entries := []audit.Entry{
		{ID: 1, ActorType: "user", EventName: "user.created", EntityType: "user"},
		{ID: 2, ActorType: "user", EventName: "exam.created", EntityType: "exam"},
	}
	repo := &stubAuditRepo{entries: entries}
	svc := audit.NewService(repo)
	h := NewAuditHandler(svc)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/admin/audit-logs", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("request_id", "req-test-1")
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})

	if err := h.List(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", rec.Code, rec.Body.String())
	}
}

func TestAuditHandlerListRejectsInvalidActorID(t *testing.T) {
	repo := &stubAuditRepo{}
	svc := audit.NewService(repo)
	h := NewAuditHandler(svc)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/admin/audit-logs?actor_id=notanumber", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("request_id", "req-test-2")
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})

	if err := h.List(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d — body: %s", rec.Code, rec.Body.String())
	}
}

func TestAuditHandlerListWithFilters(t *testing.T) {
	entries := []audit.Entry{
		{ID: 5, ActorType: "user", EventName: "exam.created", EntityType: "exam"},
	}
	repo := &stubAuditRepo{entries: entries}
	svc := audit.NewService(repo)
	h := NewAuditHandler(svc)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/admin/audit-logs?event_name=exam.created&entity_type=exam&limit=10&offset=0", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("request_id", "req-test-3")
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})

	if err := h.List(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", rec.Code, rec.Body.String())
	}
}
