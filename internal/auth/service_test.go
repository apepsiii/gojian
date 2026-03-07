package auth

import (
	"context"
	"testing"
	"time"

	"cbt_apep/internal/audit"
	"cbt_apep/internal/config"
)

type stubRepository struct {
	user *User
	err  error
}

type noopAuditRepo struct{}

func (noopAuditRepo) Create(ctx context.Context, entry audit.Entry) error { return nil }
func (noopAuditRepo) List(ctx context.Context, filter audit.ListFilter) ([]audit.Entry, error) {
	return []audit.Entry{}, nil
}

func (s stubRepository) FindByUsername(ctx context.Context, username string) (*User, error) {
	return s.user, s.err
}

func (s stubRepository) FindByID(ctx context.Context, id int64) (*User, error) {
	return s.user, s.err
}

func TestServiceLoginSuccess(t *testing.T) {
	hash, err := HashPassword("admin123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	svc := NewService(&config.Config{Auth: config.AuthConfig{Mode: "jwt", JWTSecret: "test-secret", AccessTokenTTL: time.Hour}}, stubRepository{
		user: &User{ID: 1, Username: "admin", PasswordHash: hash, DisplayName: "Admin", Role: "admin", IsActive: true},
	}, audit.NewService(noopAuditRepo{}))

	token, user, err := svc.Login(context.Background(), "admin", "admin123")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if token == "" {
		t.Fatal("expected token")
	}
	if user == nil || user.Username != "admin" {
		t.Fatal("expected authenticated user")
	}
}

func TestServiceLoginInvalidPassword(t *testing.T) {
	hash, err := HashPassword("admin123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	svc := NewService(&config.Config{Auth: config.AuthConfig{Mode: "jwt", JWTSecret: "test-secret", AccessTokenTTL: time.Hour}}, stubRepository{
		user: &User{ID: 1, Username: "admin", PasswordHash: hash, DisplayName: "Admin", Role: "admin", IsActive: true},
	}, audit.NewService(noopAuditRepo{}))

	if _, _, err := svc.Login(context.Background(), "admin", "wrong-password"); err == nil {
		t.Fatal("expected invalid credentials error")
	}
}

func TestServiceRefreshSuccess(t *testing.T) {
	hash, err := HashPassword("admin123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	svc := NewService(&config.Config{Auth: config.AuthConfig{Mode: "jwt", JWTSecret: "test-secret", AccessTokenTTL: time.Hour}}, stubRepository{
		user: &User{ID: 1, Username: "admin", PasswordHash: hash, DisplayName: "Admin", Role: "admin", IsActive: true},
	}, audit.NewService(noopAuditRepo{}))

	token, _, err := svc.Login(context.Background(), "admin", "admin123")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	newToken, user, err := svc.Refresh(context.Background(), token)
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if newToken == "" {
		t.Fatal("expected refreshed token")
	}
	if user == nil || user.Username != "admin" {
		t.Fatal("expected refreshed user")
	}
}