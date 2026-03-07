package masterdata

import (
	"context"
	"testing"
)

type stubRepository struct{}

func (stubRepository) List(ctx context.Context, table string) ([]ReferenceItem, error) {
	return []ReferenceItem{{ID: 1, Name: table}}, nil
}

func (stubRepository) Get(ctx context.Context, table string, id int64) (*ReferenceItem, error) {
	return &ReferenceItem{ID: id, Name: table}, nil
}

func (stubRepository) Create(ctx context.Context, table string, input ReferenceInput) (*ReferenceItem, error) {
	return &ReferenceItem{ID: 99, Name: input.Name, Code: input.Code}, nil
}

func (stubRepository) Update(ctx context.Context, table string, id int64, input ReferenceInput) (*ReferenceItem, error) {
	return &ReferenceItem{ID: id, Name: input.Name, Code: input.Code}, nil
}

func (stubRepository) Delete(ctx context.Context, table string, id int64) error { return nil }

func TestServiceCreateRequiresCodeForDepartment(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	_, err := service.Create(context.Background(), nil, "req-1", "departments", ReferenceInput{Name: "RPL"})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestServiceCreateNormalizesCode(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	item, err := service.Create(context.Background(), nil, "req-1", "subjects", ReferenceInput{Name: "Matematika", Code: " mat "})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if item.Code != "MAT" {
		t.Fatalf("expected code MAT, got %s", item.Code)
	}
}
