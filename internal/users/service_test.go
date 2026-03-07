package users

import (
	"context"
	"errors"
	"testing"

	"cbt_apep/internal/audit"
)

type stubRepository struct {
	list   []User
	user   *User
	err    error
	create func(ctx context.Context, input CreateUserInput, passwordHash string) (*User, error)
}

func (s stubRepository) List(ctx context.Context) ([]User, error) { return s.list, s.err }
func (s stubRepository) GetByID(ctx context.Context, id int64) (*User, error) { return s.user, s.err }
func (s stubRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
	return s.user, s.err
}
func (s stubRepository) Create(ctx context.Context, input CreateUserInput, passwordHash string) (*User, error) {
	if s.create != nil {
		return s.create(ctx, input, passwordHash)
	}
	return s.user, s.err
}
func (s stubRepository) Update(ctx context.Context, id int64, input UpdateUserInput) (*User, error) {
	return s.user, s.err
}
func (s stubRepository) Delete(ctx context.Context, id int64) error { return s.err }

type noopAuditRepo struct{}

func (noopAuditRepo) Create(ctx context.Context, entry audit.Entry) error { return nil }
func (noopAuditRepo) List(ctx context.Context, filter audit.ListFilter) ([]audit.Entry, error) {
	return []audit.Entry{}, nil
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	service := NewService(stubRepository{}, audit.NewService(noopAuditRepo{}))
	if _, err := service.Create(context.Background(), nil, "req-1", CreateUserInput{}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateHashesPasswordAndReturnsUser(t *testing.T) {
	service := NewService(stubRepository{
		create: func(ctx context.Context, input CreateUserInput, passwordHash string) (*User, error) {
			if passwordHash == "" || passwordHash == input.Password {
				t.Fatal("expected hashed password")
			}
			return &User{ID: 2, Username: input.Username, DisplayName: input.DisplayName, Role: input.Role, IsActive: input.IsActive}, nil
		},
	}, audit.NewService(noopAuditRepo{}))

	user, err := service.Create(context.Background(), nil, "req-1", CreateUserInput{
		Username:    "teacher1",
		Password:    "secret123",
		DisplayName: "Teacher One",
		Role:        "teacher",
		IsActive:    true,
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user == nil || user.Username != "teacher1" {
		t.Fatal("expected created user")
	}
}