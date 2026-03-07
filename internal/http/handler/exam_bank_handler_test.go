package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt_apep/internal/exambanks"

	"github.com/labstack/echo/v4"
)

func TestExamBankHandlerCreateValidationError(t *testing.T) {
	e := echo.New()
	h := NewExamBankHandler(exambanks.NewService(fakeExamBankRepository{}, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/exam-banks", strings.NewReader(`{"title":""}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.CreateExamBank(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestExamBankHandlerListSuccess(t *testing.T) {
	e := echo.New()
	h := NewExamBankHandler(exambanks.NewService(fakeExamBankRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/exam-banks", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.ListExamBanks(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Success bool                 `json:"success"`
		Data    []exambanks.ExamBank `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(payload.Data) != 1 {
		t.Fatalf("expected 1 exam bank, got %d", len(payload.Data))
	}
}

type fakeExamBankRepository struct{}

func (fakeExamBankRepository) ListExamBanks(ctx context.Context) ([]exambanks.ExamBank, error) {
	return []exambanks.ExamBank{{ID: 1, Title: "Bank Matematika", SubjectID: 1, CreatedBy: 1}}, nil
}
func (fakeExamBankRepository) GetExamBank(ctx context.Context, id int64) (*exambanks.ExamBank, error) {
	return &exambanks.ExamBank{ID: id, Title: "Bank Matematika", SubjectID: 1, CreatedBy: 1}, nil
}
func (fakeExamBankRepository) CreateExamBank(ctx context.Context, input exambanks.CreateExamBankInput, createdBy int64) (*exambanks.ExamBank, error) {
	return &exambanks.ExamBank{ID: 2, Title: input.Title, SubjectID: input.SubjectID, CreatedBy: createdBy}, nil
}
func (fakeExamBankRepository) UpdateExamBank(ctx context.Context, id int64, input exambanks.UpdateExamBankInput) (*exambanks.ExamBank, error) {
	return &exambanks.ExamBank{ID: id, Title: input.Title, SubjectID: input.SubjectID, CreatedBy: 1}, nil
}
func (fakeExamBankRepository) DeleteExamBank(ctx context.Context, id int64) error { return nil }
func (fakeExamBankRepository) ListQuestions(ctx context.Context, examBankID int64) ([]exambanks.Question, error) {
	return []exambanks.Question{{ID: 1, ExamBankID: examBankID, QuestionType: "essay", Prompt: "Jelaskan...", CorrectAnswer: "rubrik"}}, nil
}
func (fakeExamBankRepository) GetQuestion(ctx context.Context, id int64) (*exambanks.Question, error) {
	return &exambanks.Question{ID: id, ExamBankID: 1, QuestionType: "essay", Prompt: "Jelaskan...", CorrectAnswer: "rubrik"}, nil
}
func (fakeExamBankRepository) CreateQuestion(ctx context.Context, examBankID int64, input exambanks.CreateQuestionInput) (*exambanks.Question, error) {
	return &exambanks.Question{ID: 3, ExamBankID: examBankID, QuestionType: input.QuestionType, Prompt: input.Prompt, CorrectAnswer: input.CorrectAnswer}, nil
}
func (fakeExamBankRepository) UpdateQuestion(ctx context.Context, id int64, input exambanks.UpdateQuestionInput) (*exambanks.Question, error) {
	return &exambanks.Question{ID: id, ExamBankID: 1, QuestionType: input.QuestionType, Prompt: input.Prompt, CorrectAnswer: input.CorrectAnswer}, nil
}
func (fakeExamBankRepository) DeleteQuestion(ctx context.Context, id int64) error { return nil }