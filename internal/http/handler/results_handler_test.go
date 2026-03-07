package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cbt_apep/internal/auth"
	"cbt_apep/internal/exambanks"
	"cbt_apep/internal/exams"
	"cbt_apep/internal/results"
	"cbt_apep/internal/runtimeexam"

	"github.com/labstack/echo/v4"
)

type resultsRepoStub struct{}

func (resultsRepoStub) GetAttemptContext(ctx context.Context, examID, studentID int64) (*results.AttemptContext, error) {
	now := time.Now().UTC()
	return &results.AttemptContext{
		Attempt: runtimeexam.Attempt{ID: 10, ExamID: examID, StudentID: studentID, Status: runtimeexam.AttemptStatusSubmitted, StartedAt: now, SyncStatus: "synced"},
		Exam: exams.Exam{ID: examID, ExamBankID: 1, ShowResult: true},
		Answers: []runtimeexam.Answer{{QuestionID: 1, AnswerOption: "A"}},
		Questions: []exambanks.Question{{ID: 1, QuestionType: "multiple_choice", CorrectAnswer: "A", Weight: 1}},
	}, nil
}

func (resultsRepoStub) UpsertResult(ctx context.Context, attemptID int64, objectiveScore, essayScore, finalScore float64, publishedAt *time.Time) (*results.ExamResult, error) {
	return &results.ExamResult{ID: 1, ExamAttemptID: attemptID, ObjectiveScore: objectiveScore, EssayScore: essayScore, FinalScore: finalScore, PublishedAt: publishedAt}, nil
}

func (resultsRepoStub) GetResultByAttemptID(ctx context.Context, attemptID int64) (*results.ExamResult, error) {
	now := time.Now().UTC()
	return &results.ExamResult{ID: 1, ExamAttemptID: attemptID, ObjectiveScore: 100, FinalScore: 100, PublishedAt: &now}, nil
}

func (resultsRepoStub) ListResultsByExamID(ctx context.Context, examID int64) ([]results.ScoreSummary, error) {
	return []results.ScoreSummary{{ExamID: examID, AttemptID: 10, StudentID: 2, ObjectiveScore: 100, FinalScore: 100, Published: true}}, nil
}

func (resultsRepoStub) UpdateEssayScore(ctx context.Context, attemptID int64, essayScore, finalScore float64) (*results.ExamResult, error) {
	now := time.Now().UTC()
	return &results.ExamResult{ID: 1, ExamAttemptID: attemptID, ObjectiveScore: 100, EssayScore: essayScore, FinalScore: finalScore, PublishedAt: &now}, nil
}

func TestListExamResultsReturnsOK(t *testing.T) {
	e := echo.New()
	svc := results.NewService(resultsRepoStub{}, nil)
	h := NewResultsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/exams/10/results", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/admin/exams/:id/results")
	c.SetParamNames("id")
	c.SetParamValues("10")
	if err := h.ListExamResults(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Data []results.ScoreSummary `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(payload.Data) != 1 {
		t.Fatalf("expected 1 result, got %d", len(payload.Data))
	}
}

func TestMyResultReturnsOKForPublishedResult(t *testing.T) {
	e := echo.New()
	svc := results.NewService(resultsRepoStub{}, nil)
	h := NewResultsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/exams/10/result", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/me/exams/:examId/result")
	c.SetParamNames("examId")
	c.SetParamValues("10")
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "student"})
	if err := h.MyResult(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Data results.ScoreSummary `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Data.FinalScore != 100 {
		t.Fatalf("expected final score 100, got %v", payload.Data.FinalScore)
	}
	if !payload.Data.Published {
		t.Fatal("expected published result")
	}
}

func TestMyResultRequiresStudentContext(t *testing.T) {
	e := echo.New()
	svc := results.NewService(resultsRepoStub{}, nil)
	h := NewResultsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/exams/10/result", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/me/exams/:examId/result")
	c.SetParamNames("examId")
	c.SetParamValues("10")
	if err := h.MyResult(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestGradeEssayReturnsUpdatedScore(t *testing.T) {
	e := echo.New()
	svc := results.NewService(resultsRepoStub{}, nil)
	h := NewResultsHandler(svc)
	body, _ := json.Marshal(map[string]float64{"score": 25})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/exams/10/students/2/essay-grade", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/admin/exams/:id/students/:studentId/essay-grade")
	c.SetParamNames("id", "studentId")
	c.SetParamValues("10", "2")
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})
	if err := h.GradeEssay(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Data results.ScoreSummary `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Data.EssayScore != 25 {
		t.Fatalf("expected essay score 25, got %v", payload.Data.EssayScore)
	}
}

func TestGradeEssayRejectsInvalidScore(t *testing.T) {
	e := echo.New()
	svc := results.NewService(resultsRepoStub{}, nil)
	h := NewResultsHandler(svc)
	body, _ := json.Marshal(map[string]float64{"score": 150})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/exams/10/students/2/essay-grade", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/admin/exams/:id/students/:studentId/essay-grade")
	c.SetParamNames("id", "studentId")
	c.SetParamValues("10", "2")
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})
	if err := h.GradeEssay(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}