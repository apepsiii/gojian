package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt_apep/internal/students"

	"github.com/labstack/echo/v4"
)

func TestStudentsHandlerCreateValidationError(t *testing.T) {
	e := echo.New()
	h := NewStudentsHandler(students.NewService(fakeStudentsRepository{}, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/students", strings.NewReader(`{"full_name":"","student_number":""}`))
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

func TestStudentsHandlerListSuccess(t *testing.T) {
	e := echo.New()
	h := NewStudentsHandler(students.NewService(fakeStudentsRepository{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/students", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.List(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Success bool               `json:"success"`
		Data    []students.Student `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(payload.Data) != 1 {
		t.Fatalf("expected 1 student, got %d", len(payload.Data))
	}
}

type fakeStudentsRepository struct{}

func (fakeStudentsRepository) List(ctx context.Context) ([]students.Student, error) {
	return []students.Student{{ID: 1, FullName: "Siswa Test"}}, nil
}

func (fakeStudentsRepository) Get(ctx context.Context, id int64) (*students.Student, error) {
	return &students.Student{ID: id, FullName: "Siswa Test"}, nil
}

func (fakeStudentsRepository) Create(ctx context.Context, input students.CreateStudentInput, passwordHash string) (*students.Student, error) {
	return &students.Student{ID: 1, StudentNumber: input.StudentNumber, FullName: input.FullName, Username: input.Username}, nil
}

func (fakeStudentsRepository) Update(ctx context.Context, id int64, input students.UpdateStudentInput) (*students.Student, error) {
	return &students.Student{ID: id, FullName: input.FullName}, nil
}

func (fakeStudentsRepository) Delete(ctx context.Context, id int64) error { return nil }
