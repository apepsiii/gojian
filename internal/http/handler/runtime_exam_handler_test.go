package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"cbt_apep/internal/auth"
	"cbt_apep/internal/exambanks"
	"cbt_apep/internal/exams"
	"cbt_apep/internal/runtimeexam"

	"github.com/labstack/echo/v4"
)

func TestRuntimeExamHandlerListActiveSuccess(t *testing.T) {
	e := echo.New()
	h := NewRuntimeExamHandler(runtimeexam.NewService(fakeRuntimeRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/exams/active", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "student"})

	if err := h.ListActive(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Success bool                     `json:"success"`
		Data    []runtimeexam.ActiveExam `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(payload.Data) != 1 {
		t.Fatalf("expected 1 active exam, got %d", len(payload.Data))
	}
}

func TestRuntimeExamHandlerRecoverySuccess(t *testing.T) {
	e := echo.New()
	h := NewRuntimeExamHandler(runtimeexam.NewService(fakeRuntimeRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/exams/1/recovery", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "student"})
	c.SetPath("/api/v1/me/exams/:examId/recovery")
	c.SetParamNames("examId")
	c.SetParamValues("1")

	if err := h.Recovery(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

type fakeRuntimeRepository struct{}

func (fakeRuntimeRepository) ListActiveExams(ctx context.Context, studentID int64) ([]runtimeexam.ActiveExam, error) {
	return []runtimeexam.ActiveExam{{ExamID: 1, Title: "UTS", Status: "active"}}, nil
}
func (fakeRuntimeRepository) GetExam(ctx context.Context, examID int64) (*exams.Exam, error) { ex := runtimeexamSeedExam(); ex.ID = examID; return &ex, nil }
func (fakeRuntimeRepository) ListQuestionsByExamBank(ctx context.Context, examBankID int64) ([]exambanks.Question, error) { return []exambanks.Question{runtimeexamSeedQuestion()}, nil }
func (fakeRuntimeRepository) GetOrCreateAttempt(ctx context.Context, examID, studentID int64, snapshot []runtimeexam.AttemptQuestion) (*runtimeexam.Attempt, error) { at := runtimeexamSeedAttempt(); at.ExamID = examID; at.StudentID = studentID; return &at, nil }
func (fakeRuntimeRepository) GetAttempt(ctx context.Context, examID, studentID int64) (*runtimeexam.Attempt, error) { at := runtimeexamSeedAttempt(); at.ExamID = examID; at.StudentID = studentID; return &at, nil }
func (fakeRuntimeRepository) UpsertAnswer(ctx context.Context, attemptID, questionID int64, input runtimeexam.SaveAnswerInput) (*runtimeexam.Answer, error) { ans := runtimeexamSeedAnswer(); ans.QuestionID = questionID; return &ans, nil }
func (fakeRuntimeRepository) MarkDoubtful(ctx context.Context, attemptID, questionID int64, doubtful bool) (*runtimeexam.Answer, error) { ans := runtimeexamSeedAnswer(); ans.QuestionID = questionID; ans.IsDoubtful = doubtful; return &ans, nil }
func (fakeRuntimeRepository) ListAnswers(ctx context.Context, attemptID int64) ([]runtimeexam.Answer, error) { return []runtimeexam.Answer{runtimeexamSeedAnswer()}, nil }
func (fakeRuntimeRepository) SubmitAttempt(ctx context.Context, attemptID int64) (*runtimeexam.Attempt, error) { at := runtimeexamSeedAttempt(); at.Status = runtimeexam.AttemptStatusSubmitted; return &at, nil }
func (fakeRuntimeRepository) ListParticipantStatuses(ctx context.Context, examID int64) ([]runtimeexam.ParticipantStatus, error) {
	return []runtimeexam.ParticipantStatus{
		{StudentID: 1, StudentName: "Budi", StudentNumber: "2024001", AttemptStatus: runtimeexam.AttemptStatusInProgress, AnsweredCount: 2, TotalQuestions: 5},
	}, nil
}

func runtimeexamSeedExam() exams.Exam { return exams.Exam{ID: 1, ExamBankID: 1, Title: "UTS", Status: exams.StatusActive} }
func runtimeexamSeedQuestion() exambanks.Question { return exambanks.Question{ID: 1, ExamBankID: 1, QuestionType: "multiple_choice", Prompt: "2+2?", OptionA: "2", OptionB: "3", OptionC: "4", OptionD: "5"} }
func runtimeexamSeedAttempt() runtimeexam.Attempt { return runtimeexam.Attempt{ID: 1, ExamID: 1, StudentID: 1, Status: runtimeexam.AttemptStatusInProgress, QuestionSnapshot: []runtimeexam.AttemptQuestion{{QuestionID: 1, QuestionType: "multiple_choice", Prompt: "2+2?", OptionA: "2", OptionB: "3", OptionC: "4", OptionD: "5"}}} }
func runtimeexamSeedAnswer() runtimeexam.Answer { return runtimeexam.Answer{ID: 1, ExamAttemptID: 1, QuestionID: 1, AnswerOption: "C", SyncStatus: "synced"} }

// ── N6: handler edge-case tests ─────────────────────────────────────────────

func TestRuntimeListActiveUnauthorizedWithoutClaims(t *testing.T) {
	e := echo.New()
	h := NewRuntimeExamHandler(runtimeexam.NewService(fakeRuntimeRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/exams/active", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	// no auth_claims set
	if err := h.ListActive(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestRuntimeListActiveUnauthorizedForAdmin(t *testing.T) {
	e := echo.New()
	h := NewRuntimeExamHandler(runtimeexam.NewService(fakeRuntimeRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/exams/active", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})
	if err := h.ListActive(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for admin role on student endpoint, got %d", rec.Code)
	}
}

func TestRuntimeStartRejectsInvalidExamID(t *testing.T) {
	e := echo.New()
	h := NewRuntimeExamHandler(runtimeexam.NewService(fakeRuntimeRepository{}, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/me/exams/abc/start", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "student"})
	c.SetParamNames("examId")
	c.SetParamValues("abc")
	if err := h.Start(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRuntimeGetQuestionRejectsInvalidQuestionID(t *testing.T) {
	e := echo.New()
	h := NewRuntimeExamHandler(runtimeexam.NewService(fakeRuntimeRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/exams/1/questions/xyz", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "student"})
	c.SetParamNames("examId", "questionId")
	c.SetParamValues("1", "xyz")
	if err := h.GetQuestion(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRuntimeGetQuestionReturns404WhenNotInSnapshot(t *testing.T) {
	e := echo.New()
	h := NewRuntimeExamHandler(runtimeexam.NewService(fakeRuntimeRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/exams/1/questions/999", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "student"})
	c.SetParamNames("examId", "questionId")
	c.SetParamValues("1", "999")
	if err := h.GetQuestion(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestParticipantStatusesHandlerSuccess(t *testing.T) {
	e := echo.New()
	h := NewRuntimeExamHandler(runtimeexam.NewService(fakeRuntimeRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/exams/1/participants/status", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("examId")
	c.SetParamValues("1")
	if err := h.ParticipantStatuses(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Data []runtimeexam.ParticipantStatus `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(payload.Data) != 1 {
		t.Fatalf("expected 1 participant, got %d", len(payload.Data))
	}
}

func TestParticipantStatusesHandlerRejectsInvalidExamID(t *testing.T) {
	e := echo.New()
	h := NewRuntimeExamHandler(runtimeexam.NewService(fakeRuntimeRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/exams/abc/participants/status", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("examId")
	c.SetParamValues("abc")
	if err := h.ParticipantStatuses(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
