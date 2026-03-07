package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cbt_apep/internal/audit"
	"cbt_apep/internal/auth"
	"cbt_apep/internal/config"

	"github.com/labstack/echo/v4"
)

type authNoopAuditRepo struct{}

func (authNoopAuditRepo) Create(ctx context.Context, entry audit.Entry) error { return nil }
func (authNoopAuditRepo) List(ctx context.Context, filter audit.ListFilter) ([]audit.Entry, error) {
	return []audit.Entry{}, nil
}

type authStubRepository struct {
	user *auth.User
	err  error
}

func (s authStubRepository) FindByUsername(ctx context.Context, username string) (*auth.User, error) {
	return s.user, s.err
}

func (s authStubRepository) FindByID(ctx context.Context, id int64) (*auth.User, error) {
	return s.user, s.err
}

func TestAuthHandlerRefreshReturnsToken(t *testing.T) {
	hash, err := auth.HashPassword("admin123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	service := auth.NewService(&config.Config{Auth: config.AuthConfig{Mode: "jwt", JWTSecret: "test-secret", AccessTokenTTL: time.Hour}}, authStubRepository{
		user: &auth.User{ID: 1, Username: "admin", PasswordHash: hash, DisplayName: "Admin", Role: "admin", IsActive: true},
	}, audit.NewService(authNoopAuditRepo{}))

	loginToken, _, err := service.Login(context.Background(), "admin", "admin123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	body, _ := json.Marshal(map[string]string{"access_token": loginToken})
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := NewAuthHandler(service)
	if err := handler.Refresh(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}