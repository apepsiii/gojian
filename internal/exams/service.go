package exams

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"cbt_apep/internal/audit"
)

var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	repository Repository
	audit      *audit.Service
}

func NewService(repository Repository, auditService *audit.Service) *Service { return &Service{repository: repository, audit: auditService} }

func (s *Service) List(ctx context.Context) ([]Exam, error) { return s.repository.List(ctx) }
func (s *Service) Get(ctx context.Context, id int64) (*Exam, error) { return s.repository.Get(ctx, id) }

func (s *Service) Create(ctx context.Context, actorID *int64, requestID string, input CreateExamInput) (*Exam, error) {
	exam, err := normalizeAndValidate(0, input)
	if err != nil { return nil, err }
	created, err := s.repository.Create(ctx, exam)
	if err != nil { return nil, err }
	if created.TokenRequired {
		token, err := s.refreshToken(ctx, created.ID, created.EndAt)
		if err != nil { return nil, err }
		created.Token = token
	}
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "exam.created", EntityType: "exams", EntityID: &created.ID, RequestID: requestID}, map[string]interface{}{"title": created.Title, "status": created.Status}) }
	return created, nil
}

func (s *Service) Update(ctx context.Context, actorID *int64, requestID string, id int64, input UpdateExamInput) (*Exam, error) {
	exam, err := normalizeAndValidate(id, CreateExamInput(input))
	if err != nil { return nil, err }
	updated, err := s.repository.Update(ctx, exam)
	if err != nil { return nil, err }
	if updated.TokenRequired && updated.Token == nil {
		token, err := s.refreshToken(ctx, updated.ID, updated.EndAt)
		if err != nil { return nil, err }
		updated.Token = token
	}
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "exam.updated", EntityType: "exams", EntityID: &updated.ID, RequestID: requestID}, map[string]interface{}{"title": updated.Title, "status": updated.Status}) }
	return updated, nil
}

func (s *Service) Delete(ctx context.Context, actorID *int64, requestID string, id int64) error {
	if err := s.repository.Delete(ctx, id); err != nil { return err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "exam.deleted", EntityType: "exams", EntityID: &id, RequestID: requestID}, nil) }
	return nil
}

func (s *Service) Activate(ctx context.Context, actorID *int64, requestID string, id int64) (*Exam, error) {
	exam, err := s.repository.Get(ctx, id)
	if err != nil { return nil, err }
	exam.Status = StatusActive
	updated, err := s.repository.Update(ctx, *exam)
	if err != nil { return nil, err }
	if updated.TokenRequired {
		token, err := s.refreshToken(ctx, updated.ID, updated.EndAt)
		if err != nil { return nil, err }
		updated.Token = token
	}
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "exam.activated", EntityType: "exams", EntityID: &updated.ID, RequestID: requestID}, map[string]interface{}{"status": updated.Status}) }
	return updated, nil
}

func (s *Service) Deactivate(ctx context.Context, actorID *int64, requestID string, id int64) (*Exam, error) {
	exam, err := s.repository.Get(ctx, id)
	if err != nil { return nil, err }
	exam.Status = StatusInactive
	updated, err := s.repository.Update(ctx, *exam)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "exam.deactivated", EntityType: "exams", EntityID: &updated.ID, RequestID: requestID}, map[string]interface{}{"status": updated.Status}) }
	return updated, nil
}

func (s *Service) RefreshToken(ctx context.Context, actorID *int64, requestID string, id int64) (*ExamToken, error) {
	exam, err := s.repository.Get(ctx, id)
	if err != nil { return nil, err }
	if !exam.TokenRequired { return nil, ErrInvalidInput }
	token, err := s.refreshToken(ctx, id, exam.EndAt)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "exam.token_refreshed", EntityType: "exam_tokens", EntityID: &token.ID, RequestID: requestID}, map[string]interface{}{"exam_id": id, "expires_at": token.ExpiresAt}) }
	return token, nil
}

func (s *Service) refreshToken(ctx context.Context, examID int64, expiresAt time.Time) (*ExamToken, error) {
	value, err := generateTokenValue()
	if err != nil { return nil, err }
	return s.repository.UpsertToken(ctx, examID, value, expiresAt)
}

func normalizeAndValidate(id int64, input CreateExamInput) (Exam, error) {
	title := strings.TrimSpace(input.Title)
	if input.ExamBankID <= 0 || input.ExamTypeID <= 0 || input.SessionID <= 0 || input.DurationMinutes <= 0 || title == "" { return Exam{}, ErrInvalidInput }
	start, err := time.Parse(time.RFC3339, input.StartAt)
	if err != nil { return Exam{}, ErrInvalidInput }
	end, err := time.Parse(time.RFC3339, input.EndAt)
	if err != nil { return Exam{}, ErrInvalidInput }
	if !end.After(start) { return Exam{}, ErrInvalidInput }
	status := StatusDraft
	if time.Now().Before(start) { status = StatusScheduled }
	return Exam{ID: id, ExamBankID: input.ExamBankID, Title: title, ExamTypeID: input.ExamTypeID, SessionID: input.SessionID, DurationMinutes: input.DurationMinutes, StartAt: start, EndAt: end, TokenRequired: input.TokenRequired, ShowResult: input.ShowResult, Status: status}, nil
}

func generateTokenValue() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil { return "", err }
	return strings.ToUpper(hex.EncodeToString(buf)), nil
}