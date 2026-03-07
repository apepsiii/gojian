package assignments

import (
	"context"
	"errors"
	"strings"

	"cbt_apep/internal/audit"
)

var ErrInvalidInput = errors.New("invalid input")
var ErrInvalidScore = errors.New("score must be between 0 and 100")

type Service struct {
	repository Repository
	audit      *audit.Service
}

func NewService(repository Repository, auditService *audit.Service) *Service {
	return &Service{repository: repository, audit: auditService}
}

func (s *Service) List(ctx context.Context, subjectID int64) ([]Assignment, error) {
	if subjectID > 0 {
		return s.repository.ListBySubject(ctx, subjectID)
	}
	return s.repository.List(ctx)
}

func (s *Service) Get(ctx context.Context, id int64) (*Assignment, error) {
	return s.repository.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, actorID *int64, requestID string, input CreateAssignmentInput) (*Assignment, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if actorID == nil || input.SubjectID <= 0 || input.Title == "" {
		return nil, ErrInvalidInput
	}
	item, err := s.repository.Create(ctx, input, *actorID)
	if err != nil { return nil, err }
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "assignment.created", EntityType: "assignments", EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"subject_id": item.SubjectID, "title": item.Title})
	}
	return item, nil
}

func (s *Service) Update(ctx context.Context, actorID *int64, requestID string, id int64, input UpdateAssignmentInput) (*Assignment, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if input.SubjectID <= 0 || input.Title == "" {
		return nil, ErrInvalidInput
	}
	item, err := s.repository.Update(ctx, id, input)
	if err != nil { return nil, err }
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "assignment.updated", EntityType: "assignments", EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"subject_id": item.SubjectID, "title": item.Title})
	}
	return item, nil
}

func (s *Service) Delete(ctx context.Context, actorID *int64, requestID string, id int64) error {
	if err := s.repository.Delete(ctx, id); err != nil { return err }
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "assignment.deleted", EntityType: "assignments", EntityID: &id, RequestID: requestID}, nil)
	}
	return nil
}

// Submit allows a student to submit (or resubmit) an assignment.
func (s *Service) Submit(ctx context.Context, actorID *int64, requestID string, assignmentID, studentID int64, input SubmitAssignmentInput) (*AssignmentSubmission, error) {
	input.Content = strings.TrimSpace(input.Content)
	if studentID <= 0 || assignmentID <= 0 {
		return nil, ErrInvalidInput
	}
	// Verify assignment exists
	if _, err := s.repository.Get(ctx, assignmentID); err != nil {
		return nil, err
	}
	sub, err := s.repository.UpsertSubmission(ctx, assignmentID, studentID, input)
	if err != nil { return nil, err }
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "assignment.submitted", EntityType: "assignment_submissions", EntityID: &sub.ID, RequestID: requestID}, map[string]interface{}{"assignment_id": assignmentID, "student_id": studentID})
	}
	return sub, nil
}

func (s *Service) ListSubmissions(ctx context.Context, assignmentID int64) ([]AssignmentSubmission, error) {
	return s.repository.ListSubmissions(ctx, assignmentID)
}

// GradeSubmission lets an admin/teacher assign a numeric score to a submission.
func (s *Service) GradeSubmission(ctx context.Context, actorID *int64, requestID string, submissionID int64, score float64) (*AssignmentSubmission, error) {
	if score < 0 || score > 100 {
		return nil, ErrInvalidScore
	}
	if actorID == nil {
		return nil, ErrInvalidInput
	}
	sub, err := s.repository.UpdateGrade(ctx, submissionID, score, *actorID)
	if err != nil { return nil, err }
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "assignment.graded", EntityType: "assignment_submissions", EntityID: &sub.ID, RequestID: requestID}, map[string]interface{}{"submission_id": submissionID, "score": score})
	}
	return sub, nil
}
