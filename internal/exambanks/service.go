package exambanks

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

func (s *Service) ListExamBanks(ctx context.Context) ([]ExamBank, error) { return s.repository.ListExamBanks(ctx) }
func (s *Service) GetExamBank(ctx context.Context, id int64) (*ExamBank, error) { return s.repository.GetExamBank(ctx, id) }
func (s *Service) ListQuestions(ctx context.Context, examBankID int64) ([]Question, error) { return s.repository.ListQuestions(ctx, examBankID) }
func (s *Service) GetQuestion(ctx context.Context, id int64) (*Question, error) { return s.repository.GetQuestion(ctx, id) }

func (s *Service) CreateExamBank(ctx context.Context, actorID *int64, requestID string, input CreateExamBankInput) (*ExamBank, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if actorID == nil || input.SubjectID <= 0 || input.Title == "" { return nil, ErrInvalidInput }
	item, err := s.repository.CreateExamBank(ctx, input, *actorID)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "exam_bank.created", EntityType: "exam_banks", EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"title": item.Title, "subject_id": item.SubjectID}) }
	return item, nil
}

func (s *Service) UpdateExamBank(ctx context.Context, actorID *int64, requestID string, id int64, input UpdateExamBankInput) (*ExamBank, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if input.SubjectID <= 0 || input.Title == "" { return nil, ErrInvalidInput }
	item, err := s.repository.UpdateExamBank(ctx, id, input)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "exam_bank.updated", EntityType: "exam_banks", EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"title": item.Title, "subject_id": item.SubjectID}) }
	return item, nil
}

func (s *Service) DeleteExamBank(ctx context.Context, actorID *int64, requestID string, id int64) error {
	if err := s.repository.DeleteExamBank(ctx, id); err != nil { return err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "exam_bank.deleted", EntityType: "exam_banks", EntityID: &id, RequestID: requestID}, nil) }
	return nil
}

func (s *Service) CreateQuestion(ctx context.Context, actorID *int64, requestID string, examBankID int64, input CreateQuestionInput) (*Question, error) {
	normalizeQuestion(&input)
	if err := validateQuestion(input, examBankID); err != nil { return nil, err }
	item, err := s.repository.CreateQuestion(ctx, examBankID, input)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "question.created", EntityType: "questions", EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"exam_bank_id": item.ExamBankID, "question_type": item.QuestionType}) }
	return item, nil
}

func (s *Service) UpdateQuestion(ctx context.Context, actorID *int64, requestID string, id int64, input UpdateQuestionInput) (*Question, error) {
	normalizeQuestion((*CreateQuestionInput)(&input))
	if err := validateQuestion(CreateQuestionInput(input), 1); err != nil { return nil, err }
	item, err := s.repository.UpdateQuestion(ctx, id, input)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "question.updated", EntityType: "questions", EntityID: &item.ID, RequestID: requestID}, map[string]interface{}{"question_type": item.QuestionType, "exam_bank_id": item.ExamBankID}) }
	return item, nil
}

func (s *Service) DeleteQuestion(ctx context.Context, actorID *int64, requestID string, id int64) error {
	if err := s.repository.DeleteQuestion(ctx, id); err != nil { return err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "user", ActorID: actorID, EventName: "question.deleted", EntityType: "questions", EntityID: &id, RequestID: requestID}, nil) }
	return nil
}

func normalizeQuestion(input *CreateQuestionInput) {
	input.QuestionType = strings.TrimSpace(strings.ToLower(input.QuestionType))
	input.Prompt = strings.TrimSpace(input.Prompt)
	input.CorrectAnswer = strings.TrimSpace(strings.ToUpper(input.CorrectAnswer))
	input.Explanation = strings.TrimSpace(input.Explanation)
}

func validateQuestion(input CreateQuestionInput, examBankID int64) error {
	if examBankID <= 0 || input.QuestionType == "" || input.Prompt == "" { return ErrInvalidInput }
	switch input.QuestionType {
	case "multiple_choice":
		if input.OptionA == "" || input.OptionB == "" || input.OptionC == "" || input.OptionD == "" || input.CorrectAnswer == "" { return ErrInvalidInput }
	case "essay":
		if input.CorrectAnswer == "" { return ErrInvalidInput }
	default:
		return ErrInvalidInput
	}
	return nil
}