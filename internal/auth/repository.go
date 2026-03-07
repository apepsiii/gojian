package auth

import (
	"context"
	"database/sql"
	"errors"

	"cbt_apep/internal/db"
	"cbt_apep/internal/repository"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	FindByUsername(ctx context.Context, username string) (*User, error)
	FindByID(ctx context.Context, id int64) (*User, error)
}

type SQLUserRepository struct {
	base *repository.Base
}

func NewUserRepository(client *db.Client) *SQLUserRepository {
	return &SQLUserRepository{base: repository.NewBase(client)}
}

func (r *SQLUserRepository) FindByUsername(ctx context.Context, username string) (*User, error) {
	if r.base == nil || !r.base.Enabled() {
		return seedAdminUser(), nil
	}

	const query = `
		SELECT id, username, password_hash, display_name, role, is_active, created_at, updated_at
		FROM users
		WHERE username = ?
		LIMIT 1`

	var user User
	var isActive bool
	err := r.base.Executor(nil).QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.DisplayName,
		&user.Role,
		&isActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	user.IsActive = isActive
	return &user, nil
}

func (r *SQLUserRepository) FindByID(ctx context.Context, id int64) (*User, error) {
	if r.base == nil || !r.base.Enabled() {
		user := seedAdminUser()
		if user.ID != id {
			return nil, ErrUserNotFound
		}
		return user, nil
	}

	const query = `
		SELECT id, username, password_hash, display_name, role, is_active, created_at, updated_at
		FROM users
		WHERE id = ?
		LIMIT 1`

	var user User
	var isActive bool
	err := r.base.Executor(nil).QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.DisplayName,
		&user.Role,
		&isActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	user.IsActive = isActive
	return &user, nil
}

func (r *SQLUserRepository) WithTransaction(ctx context.Context, fn func(tx *sql.Tx) error) error {
	if r.base == nil {
		return fn(nil)
	}
	return r.base.WithTransaction(ctx, fn)
}