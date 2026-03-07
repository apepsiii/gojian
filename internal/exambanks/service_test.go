package exambanks

import (
	"context"
	"testing"
)

type stubRepository struct{}

func (stubRepository) ListExamBanks(ctx context.Context) ([]ExamBank, error) {
	return []ExamBank{{ID: 1, Title: "Bank 1", SubjectID: 1, CreatedBy: 1}}, nil
}
func (stubRepository) GetExamBank(ctx context.Context, id int64) (*ExamBank, error) {
	return &ExamBank{ID: id, Title: "Bank 1", SubjectID: 1, CreatedBy: 1}, nil
}
func (stubRepository) CreateExamBank(ctx context.Context, input CreateExamBankInput, createdBy int64) (*ExamBank, error) {
	return &ExamBank{ID: 2, Title: input.Title, Description: input.Description, SubjectID: input.SubjectID, CreatedBy: createdBy}, nil
}
func (stubRepository) UpdateExamBank(ctx context.Context, id int64, input UpdateExamBankInput) (*ExamBank, error) {
	return &ExamBank{ID: id, Title: input.Title, Description: input.Description, SubjectID: input.SubjectID, CreatedBy: 1}, nil
}
func (stubRepository) DeleteExamBank(ctx context.Context, id int64) error { return nil }
func (stubRepository) ListQuestions(ctx context.Context, examBankID int64) ([]Question, error) {
	return []Question{{ID: 1, ExamBankID: examBankID, QuestionType: "multiple_choice", Prompt: "2+2?", CorrectAnswer: "C"}}, nil
}
func (stubRepository) GetQuestion(ctx context.Context, id int64) (*Question, error) {
	return &Question{ID: id, ExamBankID: 1, QuestionType: "multiple_choice", Prompt: "2+2?", CorrectAnswer: "C"}, nil
}
func (stubRepository) CreateQuestion(ctx context.Context, examBankID int64, input CreateQuestionInput) (*Question, error) {
	return &Question{ID: 2, ExamBankID: examBankID, QuestionType: input.QuestionType, Prompt: input.Prompt, CorrectAnswer: input.CorrectAnswer}, nil
}
func (stubRepository) UpdateQuestion(ctx context.Context, id int64, input UpdateQuestionInput) (*Question, error) {
	return &Question{ID: id, ExamBankID: 1, QuestionType: input.QuestionType, Prompt: input.Prompt, CorrectAnswer: input.CorrectAnswer}, nil
}
func (stubRepository) DeleteQuestion(ctx context.Context, id int64) error { return nil }

func TestCreateExamBankRequiresActor(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	_, err := service.CreateExamBank(context.Background(), nil, "req-1", CreateExamBankInput{SubjectID: 1, Title: "Bank"})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestCreateQuestionMultipleChoiceSuccess(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	item, err := service.CreateQuestion(context.Background(), &actorID, "req-1", 1, CreateQuestionInput{
		QuestionType:  "multiple_choice",
		Prompt:        "2+2?",
		OptionA:       "1",
		OptionB:       "2",
		OptionC:       "4",
		OptionD:       "5",
		CorrectAnswer: "c",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if item.CorrectAnswer != "C" {
		t.Fatalf("expected normalized answer C, got %s", item.CorrectAnswer)
	}
}