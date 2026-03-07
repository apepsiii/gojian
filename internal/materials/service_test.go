package materials

import (
	"context"
	"errors"
	"testing"
)

type stubRepository struct{}

func (stubRepository) List(ctx context.Context) ([]Material, error) { return []Material{{ID: 1, SubjectID: 1, Title: "Materi A", CreatedBy: 1}}, nil }
func (stubRepository) Get(ctx context.Context, id int64) (*Material, error) { return &Material{ID: id, SubjectID: 1, Title: "Materi A", CreatedBy: 1}, nil }
func (stubRepository) Create(ctx context.Context, input CreateMaterialInput, createdBy int64) (*Material, error) {
	return &Material{ID: 2, SubjectID: input.SubjectID, Title: input.Title, Content: input.Content, CreatedBy: createdBy}, nil
}
func (stubRepository) Update(ctx context.Context, id int64, input UpdateMaterialInput) (*Material, error) {
	return &Material{ID: id, SubjectID: input.SubjectID, Title: input.Title, Content: input.Content, CreatedBy: 1}, nil
}
func (stubRepository) Delete(ctx context.Context, id int64) error { return nil }
func (stubRepository) ListBySubject(ctx context.Context, subjectID int64) ([]Material, error) {
	return []Material{{ID: 1, SubjectID: subjectID, Title: "Materi A", CreatedBy: 1}}, nil
}

func TestCreateNormalizesInput(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(7)
	item, err := service.Create(context.Background(), &actorID, "req-1", CreateMaterialInput{SubjectID: 2, Title: "  Materi Trigonometri  ", Content: "  isi materi  "})
	if err != nil { t.Fatalf("expected no error, got %v", err) }
	if item.Title != "Materi Trigonometri" { t.Fatalf("expected trimmed title, got %q", item.Title) }
	if item.Content != "isi materi" { t.Fatalf("expected trimmed content, got %q", item.Content) }
}

func TestCreateRequiresActorAndTitle(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	_, err := service.Create(context.Background(), nil, "req-1", CreateMaterialInput{SubjectID: 1, Title: ""})
	if !errors.Is(err, ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v", err) }
}

func TestListForStudentNoFilter(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	items, err := service.ListForStudent(context.Background(), 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected at least one material")
	}
}

func TestListForStudentWithSubjectFilter(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	items, err := service.ListForStudent(context.Background(), 3)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected at least one material")
	}
	if items[0].SubjectID != 3 {
		t.Fatalf("expected subjectID 3, got %d", items[0].SubjectID)
	}
}