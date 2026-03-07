package users

import (
	"context"
	"database/sql"
	"errors"

	"cbt_apep/internal/db"
	"cbt_apep/internal/repository"
)

var ErrNotFound = errors.New("user not found")

type Repository interface {
	List(ctx context.Context) ([]User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	Create(ctx context.Context, input CreateUserInput, passwordHash string) (*User, error)
	Update(ctx context.Context, id int64, input UpdateUserInput) (*User, error)
	Delete(ctx context.Context, id int64) error
}

type SQLRepository struct {
	base *repository.Base
}

func NewRepository(client *db.Client) *SQLRepository {
	return &SQLRepository{base: repository.NewBase(client)}
}

func (r *SQLRepository) List(ctx context.Context) ([]User, error) {
	if r.base == nil || !r.base.Enabled() {
		return []User{seedUser()}, nil
	}

	const query = `
		SELECT id, username, display_name, role, is_active, created_at, updated_at
		FROM users
		ORDER BY id ASC`

	rows, err := r.base.Executor(nil).QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []User
	for rows.Next() {
		var user User
		var isActive bool
		if err := rows.Scan(&user.ID, &user.Username, &user.DisplayName, &user.Role, &isActive, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, err
		}
		user.IsActive = isActive
		result = append(result, user)
	}
	return result, rows.Err()
}

func (r *SQLRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	if r.base == nil || !r.base.Enabled() {
		user := seedUser()
		if user.ID != id {
			return nil, ErrNotFound
		}
		return &user, nil
	}

	const query = `
		SELECT id, username, display_name, role, is_active, created_at, updated_at
		FROM users
		WHERE id = ?
		LIMIT 1`

	return scanSingle(ctx, r.base.Executor(nil), query, id)
}

func (r *SQLRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
	if r.base == nil || !r.base.Enabled() {
		user := seedUser()
		if user.Username != username {
			return nil, ErrNotFound
		}
		return &user, nil
	}

	const query = `
		SELECT id, username, display_name, role, is_active, created_at, updated_at
		FROM users
		WHERE username = ?
		LIMIT 1`

	return scanSingle(ctx, r.base.Executor(nil), query, username)
}

func (r *SQLRepository) Create(ctx context.Context, input CreateUserInput, passwordHash string) (*User, error) {
	if r.base == nil || !r.base.Enabled() {
		user := seedUser()
		user.ID = 2
		user.Username = input.Username
		user.DisplayName = input.DisplayName
		user.Role = input.Role
		user.IsActive = input.IsActive
		return &user, nil
	}

	const query = `
		INSERT INTO users (username, password_hash, display_name, role, is_active)
		VALUES (?, ?, ?, ?, ?)`

	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.Username, passwordHash, input.DisplayName, input.Role, input.IsActive)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *SQLRepository) Update(ctx context.Context, id int64, input UpdateUserInput) (*User, error) {
	if r.base == nil || !r.base.Enabled() {
		user := seedUser()
		user.ID = id
		user.DisplayName = input.DisplayName
		user.Role = input.Role
		user.IsActive = input.IsActive
		return &user, nil
	}

	const query = `
		UPDATE users
		SET display_name = ?, role = ?, is_active = ?
		WHERE id = ?`

	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.DisplayName, input.Role, input.IsActive, id)
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *SQLRepository) Delete(ctx context.Context, id int64) error {
	if r.base == nil || !r.base.Enabled() {
		if id != seedUser().ID {
			return ErrNotFound
		}
		return nil
	}

	const query = `DELETE FROM users WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func scanSingle(ctx context.Context, executor db.QueryExecutor, query string, arg interface{}) (*User, error) {
	var user User
	var isActive bool
	err := executor.QueryRowContext(ctx, query, arg).Scan(&user.ID, &user.Username, &user.DisplayName, &user.Role, &isActive, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	user.IsActive = isActive
	return &user, nil
}

func seedUser() User {
	return User{
		ID:          1,
		Username:    "admin",
		DisplayName: "System Administrator",
		Role:        "admin",
		IsActive:    true,
	}
}