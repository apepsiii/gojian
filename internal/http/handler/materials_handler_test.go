package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"cbt_apep/internal/auth"
	"cbt_apep/internal/materials"

	"github.com/labstack/echo/v4"
)

type materialsRepoStub struct{}

func (materialsRepoStub) List(ctx context.Context) ([]materials.Material, error) {
	return []materials.Material{{ID: 1, SubjectID: 1, Title: "Materi A", CreatedBy: 1}}, nil
}

func (materialsRepoStub) Get(ctx context.Context, id int64) (*materials.Material, error) {
	return &materials.Material{ID: id, SubjectID: 1, Title: "Materi A", CreatedBy: 1}, nil
}

func (materialsRepoStub) Create(ctx context.Context, input materials.CreateMaterialInput, createdBy int64) (*materials.Material, error) {
	return &materials.Material{ID: 2, SubjectID: input.SubjectID, Title: input.Title, Content: input.Content, CreatedBy: createdBy}, nil
}

func (materialsRepoStub) Update(ctx context.Context, id int64, input materials.UpdateMaterialInput) (*materials.Material, error) {
	return &materials.Material{ID: id, SubjectID: input.SubjectID, Title: input.Title, Content: input.Content, CreatedBy: 1}, nil
}

func (materialsRepoStub) Delete(ctx context.Context, id int64) error { return nil }
func (materialsRepoStub) ListBySubject(ctx context.Context, subjectID int64) ([]materials.Material, error) {
	return []materials.Material{{ID: 1, SubjectID: subjectID, Title: "Materi A", CreatedBy: 1}}, nil
}

func TestCreateMaterialReturnsCreated(t *testing.T) {
	e := echo.New()
	svc := materials.NewService(materialsRepoStub{}, nil)
	h := NewMaterialsHandler(svc)
	body, _ := json.Marshal(map[string]interface{}{"subject_id": 1, "title": "Materi Baru", "content": "Isi"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/materials", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("auth_claims", &auth.Claims{UserID: 1, Role: "admin"})
	if err := h.Create(c); err != nil { t.Fatalf("expected no error, got %v", err) }
	if rec.Code != http.StatusCreated { t.Fatalf("expected 201, got %d", rec.Code) }
}

func TestListMaterialsReturnsOK(t *testing.T) {
	e := echo.New()
	svc := materials.NewService(materialsRepoStub{}, nil)
	h := NewMaterialsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/materials", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if err := h.List(c); err != nil { t.Fatalf("expected no error, got %v", err) }
	if rec.Code != http.StatusOK { t.Fatalf("expected 200, got %d", rec.Code) }
}

func TestStudentListMaterialsReturnsOK(t *testing.T) {
	e := echo.New()
	svc := materials.NewService(materialsRepoStub{}, nil)
	h := NewMaterialsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/materials", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if err := h.StudentList(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestStudentListMaterialsFiltersBySubjectID(t *testing.T) {
	e := echo.New()
	svc := materials.NewService(materialsRepoStub{}, nil)
	h := NewMaterialsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/materials?subject_id=2", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if err := h.StudentList(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestStudentListMaterialsRejectsBadSubjectID(t *testing.T) {
	e := echo.New()
	svc := materials.NewService(materialsRepoStub{}, nil)
	h := NewMaterialsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/materials?subject_id=abc", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if err := h.StudentList(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestStudentGetMaterialReturnsOK(t *testing.T) {
	e := echo.New()
	svc := materials.NewService(materialsRepoStub{}, nil)
	h := NewMaterialsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/materials/1", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("1")
	if err := h.StudentGet(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestStudentGetMaterialRejectsBadID(t *testing.T) {
	e := echo.New()
	svc := materials.NewService(materialsRepoStub{}, nil)
	h := NewMaterialsHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/materials/xyz", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("xyz")
	if err := h.StudentGet(c); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}