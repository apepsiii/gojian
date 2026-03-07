package students

import (
	"context"
	"testing"
)

type stubRepository struct{}

func (stubRepository) List(ctx context.Context) ([]Student, error) { return []Student{{ID: 1, FullName: "Siswa"}}, nil }
func (stubRepository) Get(ctx context.Context, id int64) (*Student, error) {
	return &Student{ID: id, FullName: "Siswa"}, nil
}
func (stubRepository) Create(ctx context.Context, input CreateStudentInput, passwordHash string) (*Student, error) {
	return &Student{ID: 2, StudentNumber: input.StudentNumber, FullName: input.FullName, Username: input.Username, ClassID: input.ClassID, LevelID: input.LevelID, DepartmentID: input.DepartmentID, IsActive: input.IsActive}, nil
}
func (stubRepository) Update(ctx context.Context, id int64, input UpdateStudentInput) (*Student, error) {
	return &Student{ID: id, FullName: input.FullName, ClassID: input.ClassID, LevelID: input.LevelID, DepartmentID: input.DepartmentID, IsActive: input.IsActive}, nil
}
func (stubRepository) Delete(ctx context.Context, id int64) error { return nil }

func TestServiceCreateRequiresMandatoryFields(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	_, err := service.Create(context.Background(), nil, "req-1", CreateStudentInput{})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestServiceCreateSuccess(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	student, err := service.Create(context.Background(), nil, "req-1", CreateStudentInput{
		StudentNumber: "S-2",
		FullName:      "Siswa Dua",
		ClassID:       1,
		LevelID:       1,
		DepartmentID:  1,
		Username:      "student2",
		Password:      "secret123",
		IsActive:      true,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if student.Username != "student2" {
		t.Fatalf("unexpected username: %s", student.Username)
	}
}
