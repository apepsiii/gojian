package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cbt_apep/internal/assignments"
	"cbt_apep/internal/auth"

	"github.com/labstack/echo/v4"
)

type assignmentsRepoStub struct{}

func (assignmentsRepoStub) List(ctx context.Context) ([]assignments.Assignment, error) {
	return []assignments.Assignment{{ID: 1, SubjectID: 1, Title: "Tugas A", CreatedBy: 1}}, nil
}
func (assignmentsRepoStub) ListBySubject(ctx context.Context, subjectID int64) ([]assignments.Assignment, error) {
	return []assignments.Assignment{{ID: 1, SubjectID: subjectID, Title: "Tugas A", CreatedBy: 1}}, nil
}
func (assignmentsRepoStub) Get(ctx context.Context, id int64) (*assignments.Assignment, error) {
	return &assignments.Assignment{ID: id, SubjectID: 1, Title: "Tugas A", CreatedBy: 1}, nil
}
func (assignmentsRepoStub) Create(ctx context.Context, input assignments.CreateAssignmentInput, createdBy int64) (*assignments.Assignment, error) {
	return &assignments.Assignment{ID: 2, SubjectID: input.SubjectID, Title: input.Title, CreatedBy: createdBy}, nil
}
func (assignmentsRepoStub) Update(ctx context.Context, id int64, input assignments.UpdateAssignmentInput) (*assignments.Assignment, error) {
	return &assignments.Assignment{ID: id, SubjectID: input.SubjectID, Title: input.Title, CreatedBy: 1}, nil
}
func (assignmentsRepoStub) Delete(ctx context.Context, id int64) error { return nil }
func (assignmentsRepoStub) UpsertSubmission(ctx context.Context, assignmentID, studentID int64, input assignments.SubmitAssignmentInput) (*assignments.AssignmentSubmission, error) {
	now := time.Now().UTC()
	return &assignments.AssignmentSubmission{ID: 1, AssignmentID: assignmentID, StudentID: studentID, Content: input.Content, SubmittedAt: now}, nil
}
func (assignmentsRepoStub) GetSubmission(ctx context.Context, id int64) (*assignments.AssignmentSubmission, error) {
	now := time.Now().UTC()
	return &assignments.AssignmentSubmission{ID: id, AssignmentID: 1, StudentID: 1, Content: "jawaban", SubmittedAt: now}, nil
}
func (assignmentsRepoStub) ListSubmissions(ctx context.Context, assignmentID int64) ([]assignments.AssignmentSubmission, error) {
	now := time.Now().UTC()
	return []assignments.AssignmentSubmission{{ID: 1, AssignmentID: assignmentID, StudentID: 2, Content: "jawaban", SubmittedAt: now}}, nil
}
func (assignmentsRepoStub) UpdateGrade(ctx context.Context, id int64, score float64, gradedBy int64) (*assignments.AssignmentSubmission, error) {
	now := time.Now().UTC()
	return &assignments.AssignmentSubmission{ID: id, AssignmentID: 1, StudentID: 2, Score: &score, GradedBy: &gradedBy, GradedAt: &now, SubmittedAt: now}, nil
}

func TestListAssignmentsReturnsOK(t *testing.T) {
	e := echo.New()
	svc := assignments.NewService(assignmentsRepoStub{}, nil)
	h := NewAssignmentsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/assignments", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if err := h.List(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Data []assignments.Assignment `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(payload.Data) != 1 {
		t.Fatalf("expected 1 assignment, got %d", len(payload.Data))
	}
}

func TestSubmitAssignmentRequiresStudentContext(t *testing.T) {
	e := echo.New()
	svc := assignments.NewService(assignmentsRepoStub{}, nil)
	h := NewAssignmentsHandler(svc)
	body, _ := json.Marshal(map[string]string{"content": "jawaban"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/me/assignments/1/submissions", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("1")
	// No auth claims — should return 401
	if err := h.Submit(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestSubmitAssignmentCreatesSubmission(t *testing.T) {
	e := echo.New()
	svc := assignments.NewService(assignmentsRepoStub{}, nil)
	h := NewAssignmentsHandler(svc)
	body, _ := json.Marshal(map[string]string{"content": "jawaban saya"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/me/assignments/1/submissions", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("1")
	c.Set("auth_claims", &auth.Claims{UserID: 5, Role: "student"})
	if err := h.Submit(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var payload struct {
		Data assignments.AssignmentSubmission `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Data.Content != "jawaban saya" {
		t.Fatalf("expected content 'jawaban saya', got %q", payload.Data.Content)
	}
}

func TestGradeSubmissionRejectsInvalidScore(t *testing.T) {
	e := echo.New()
	svc := assignments.NewService(assignmentsRepoStub{}, nil)
	h := NewAssignmentsHandler(svc)
	body, _ := json.Marshal(map[string]float64{"score": 200})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/submissions/1/grade", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("1")
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})
	if err := h.GradeSubmission(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}
