package students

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

func (s *Service) List(ctx context.Context) ([]Student, error) { return s.repository.List(ctx) }
func (s *Service) Get(ctx context.Context, id int64) (*Student, error) { return s.repository.Get(ctx, id) }

func (s *Service) Create(ctx context.Context, actorID *int64, requestID string, input CreateStudentInput) (*Student, error) {
	input.StudentNumber = strings.TrimSpace(input.StudentNumber)
	input.FullName = strings.TrimSpace(input.FullName)
	input.Username = strings.TrimSpace(input.Username)
	if input.StudentNumber == "" || input.FullName == "" || input.Username == "" || input.Password == "" || input.ClassID <= 0 || input.LevelID <= 0 || input.DepartmentID <= 0 {
		return nil, ErrInvalidInput
	}
	passwordHash, err := auth.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}
	student, err := s.repository.Create(ctx, input, passwordHash)
	if err != nil {
		return nil, err
	}
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "student.created", EntityType: "students", EntityID: &student.ID, RequestID: requestID}, map[string]interface{}{"student_number": student.StudentNumber, "username": student.Username})
	}
	return student, nil
}

func (s *Service) Update(ctx context.Context, actorID *int64, requestID string, id int64, input UpdateStudentInput) (*Student, error) {
	input.FullName = strings.TrimSpace(input.FullName)
	if input.FullName == "" || input.ClassID <= 0 || input.LevelID <= 0 || input.DepartmentID <= 0 {
		return nil, ErrInvalidInput
	}
	student, err := s.repository.Update(ctx, id, input)
	if err != nil {
		return nil, err
	}
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "student.updated", EntityType: "students", EntityID: &student.ID, RequestID: requestID}, map[string]interface{}{"student_number": student.StudentNumber, "is_active": student.IsActive})
	}
	return student, nil
}

func (s *Service) Delete(ctx context.Context, actorID *int64, requestID string, id int64) error {
	if err := s.repository.Delete(ctx, id); err != nil {
		return err
	}
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "student.deleted", EntityType: "students", EntityID: &id, RequestID: requestID}, nil)
	}
	return nil
}