package users

import (
	"context"
	"errors"
	"strings"

	"cbt_apep/internal/audit"
	"cbt_apep/internal/auth"
)

var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	repository Repository
	audit      *audit.Service
}

func NewService(repository Repository, auditService *audit.Service) *Service {
	return &Service{repository: repository, audit: auditService}
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repository.List(ctx)
}

func (s *Service) Get(ctx context.Context, id int64) (*User, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, actorID *int64, requestID string, input CreateUserInput) (*User, error) {
	input.Username = strings.TrimSpace(input.Username)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.Role = strings.TrimSpace(strings.ToLower(input.Role))
	if input.Username == "" || input.Password == "" || input.DisplayName == "" || input.Role == "" {
		return nil, ErrInvalidInput
	}

	passwordHash, err := auth.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.repository.Create(ctx, input, passwordHash)
	if err != nil {
		return nil, err
	}

	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{
			ActorType: "user",
			ActorID:   actorID,
			EventName: "user.created",
			EntityType: "users",
			EntityID:  &user.ID,
			RequestID: requestID,
		}, map[string]interface{}{"username": user.Username, "role": user.Role})
	}

	return user, nil
}

func (s *Service) Update(ctx context.Context, actorID *int64, requestID string, id int64, input UpdateUserInput) (*User, error) {
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.Role = strings.TrimSpace(strings.ToLower(input.Role))
	if input.DisplayName == "" || input.Role == "" {
		return nil, ErrInvalidInput
	}

	user, err := s.repository.Update(ctx, id, input)
	if err != nil {
		return nil, err
	}

	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{
			ActorType: "user",
			ActorID:   actorID,
			EventName: "user.updated",
			EntityType: "users",
			EntityID:  &user.ID,
			RequestID: requestID,
		}, map[string]interface{}{"username": user.Username, "role": user.Role, "is_active": user.IsActive})
	}

	return user, nil
}

func (s *Service) Delete(ctx context.Context, actorID *int64, requestID string, id int64) error {
	if err := s.repository.Delete(ctx, id); err != nil {
		return err
	}

	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{
			ActorType: "user",
			ActorID:   actorID,
			EventName: "user.deleted",
			EntityType: "users",
			EntityID:  &id,
			RequestID: requestID,
		}, nil)
	}

	return nil
}