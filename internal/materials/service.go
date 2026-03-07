package materials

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

func NewService(repository Repository, auditService *audit.Service) *Service { return &Service{repository: repository, audit: auditService} }

func (s *Service) List(ctx context.Context) ([]Material, error) { return s.repository.List(ctx) }
func (s *Service) Get(ctx context.Context, id int64) (*Material, error) { return s.repository.Get(ctx, id) }

// ListForStudent returns materials visible to any authenticated user.
// If subjectID > 0, results are filtered to that subject only.
func (s *Service) ListForStudent(ctx context.Context, subjectID int64) ([]Material, error) {
	if subjectID > 0 {
		return s.repository.ListBySubject(ctx, subjectID)
	}
	return s.repository.List(ctx)
}

func (s *Service) Create(ctx context.Context, actorID *int64, requestID string, input CreateMaterialInput) (*Material, error) {
	normalizeInput(&input)
	if actorID == nil || input.SubjectID <= 0 || input.Title == "" { return nil, ErrInvalidInput }
	item, err := s.repository.Create(ctx, input, *actorID)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "material.created", EntityType: "materials", EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"subject_id": item.SubjectID, "title": item.Title}) }
	return item, nil
}

func (s *Service) Update(ctx context.Context, actorID *int64, requestID string, id int64, input UpdateMaterialInput) (*Material, error) {
	normalizeInput((*CreateMaterialInput)(&input))
	if input.SubjectID <= 0 || input.Title == "" { return nil, ErrInvalidInput }
	item, err := s.repository.Update(ctx, id, input)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "material.updated", EntityType: "materials", EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"subject_id": item.SubjectID, "title": item.Title}) }
	return item, nil
}

func (s *Service) Delete(ctx context.Context, actorID *int64, requestID string, id int64) error {
	if err := s.repository.Delete(ctx, id); err != nil { return err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "material.deleted", EntityType: "materials", EntityID: &id, RequestID: requestID}, nil) }
	return nil
}

func normalizeInput(input *CreateMaterialInput) {
	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)
}