package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt_apep/internal/exams"

	"github.com/labstack/echo/v4"
)

func TestExamsHandlerCreateValidationError(t *testing.T) {
	e := echo.New()
	h := NewExamsHandler(exams.NewService(fakeExamRepository{}, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/exams", strings.NewReader(`{"title":""}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.Create(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestExamsHandlerListSuccess(t *testing.T) {
	e := echo.New()
	h := NewExamsHandler(exams.NewService(fakeExamRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/exams", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.List(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Success bool         `json:"success"`
		Data    []exams.Exam `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(payload.Data) != 1 {
		t.Fatalf("expected 1 exam, got %d", len(payload.Data))
	}
}

type fakeExamRepository struct{}

func (fakeExamRepository) List(ctx context.Context) ([]exams.Exam, error) { return []exams.Exam{seedHandlerExam()}, nil }
func (fakeExamRepository) Get(ctx context.Context, id int64) (*exams.Exam, error) { item := seedHandlerExam(); item.ID = id; return &item, nil }
func (fakeExamRepository) Create(ctx context.Context, exam exams.Exam) (*exams.Exam, error) { exam.ID = 2; return &exam, nil }
func (fakeExamRepository) Update(ctx context.Context, exam exams.Exam) (*exams.Exam, error) { return &exam, nil }
func (fakeExamRepository) Delete(ctx context.Context, id int64) error { return nil }
func (fakeExamRepository) UpsertToken(ctx context.Context, examID int64, tokenValue string, expiresAt time.Time) (*exams.ExamToken, error) {
	return &exams.ExamToken{ID: 1, ExamID: examID, TokenValue: tokenValue, ExpiresAt: expiresAt}, nil
}

func seedHandlerExam() exams.Exam {
	start := time.Date(2026, 3, 10, 7, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 10, 8, 30, 0, 0, time.UTC)
	return exams.Exam{ID: 1, ExamBankID: 1, Title: "UTS Matematika", ExamTypeID: 1, SessionID: 1, DurationMinutes: 90, StartAt: start, EndAt: end, TokenRequired: true, ShowResult: false, Status: exams.StatusScheduled}
}