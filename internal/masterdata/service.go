package masterdata

import (
	"context"
	"errors"
	"strings"

	"cbt_apep/internal/audit"
)

var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	repository Repository
	audit      *audit.Service
}

func NewService(repository Repository, auditService *audit.Service) *Service {
	return &Service{repository: repository, audit: auditService}
}

func (s *Service) List(ctx context.Context, table string) ([]ReferenceItem, error) {
	return s.repository.List(ctx, table)
}

func (s *Service) Get(ctx context.Context, table string, id int64) (*ReferenceItem, error) {
	return s.repository.Get(ctx, table, id)
}

func (s *Service) Create(ctx context.Context, actorID *int64, requestID, table string, input ReferenceInput) (*ReferenceItem, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Code = strings.TrimSpace(strings.ToUpper(input.Code))
	if input.Name == "" {
		return nil, ErrInvalidInput
	}
	if (table == "departments" || table == "subjects") && input.Code == "" {
		return nil, ErrInvalidInput
	}
	item, err := s.repository.Create(ctx, table, input)
	if err != nil {
		return nil, err
	}
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: table + ".created", EntityType: table, EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"name": item.Name, "code": item.Code})
	}
	return item, nil
}

func (s *Service) Update(ctx context.Context, actorID *int64, requestID, table string, id int64, input ReferenceInput) (*ReferenceItem, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Code = strings.TrimSpace(strings.ToUpper(input.Code))
	if input.Name == "" {
		return nil, ErrInvalidInput
	}
	if (table == "departments" || table == "subjects") && input.Code == "" {
		return nil, ErrInvalidInput
	}
	item, err := s.repository.Update(ctx, table, id, input)
	if err != nil {
		return nil, err
	}
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: table + ".updated", EntityType: table, EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"name": item.Name, "code": item.Code})
	}
	return item, nil
}

func (s *Service) Delete(ctx context.Context, actorID *int64, requestID, table string, id int64) error {
	if err := s.repository.Delete(ctx, table, id); err != nil {
		return err
	}
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: table + ".deleted", EntityType: table, EntityID: &id, RequestID: requestID}, nil)
	}
	return nil
}