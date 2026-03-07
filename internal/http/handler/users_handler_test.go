package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"cbt_apep/internal/audit"
	"cbt_apep/internal/auth"
	"cbt_apep/internal/users"

	"github.com/labstack/echo/v4"
)

type noopAuditRepo struct{}

func (noopAuditRepo) Create(ctx context.Context, entry audit.Entry) error { return nil }
func (noopAuditRepo) List(ctx context.Context, filter audit.ListFilter) ([]audit.Entry, error) {
	return []audit.Entry{}, nil
}

func TestUsersHandlerCreateReturnsCreated(t *testing.T) {
	service := users.NewService(users.NewRepository(nil), audit.NewService(noopAuditRepo{}))
	handler := NewUsersHandler(service)

	body, _ := json.Marshal(users.CreateUserInput{
		Username:    "teacher1",
		Password:    "secret123",
		DisplayName: "Teacher One",
		Role:        "teacher",
		IsActive:    true,
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/admin/users", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("request_id", "req-123")
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})

	if err := handler.Create(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestUsersHandlerCreateReturnsValidationError(t *testing.T) {
	service := users.NewService(users.NewRepository(nil), audit.NewService(noopAuditRepo{}))
	handler := NewUsersHandler(service)

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/admin/users", bytes.NewReader([]byte(`{"username":""}`)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("request_id", "req-124")
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})

	if err := handler.Create(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}