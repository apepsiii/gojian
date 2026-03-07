package assignments

import (
	"context"
	"errors"
	"testing"
	"time"
)

type stubRepository struct{}

func (stubRepository) List(ctx context.Context) ([]Assignment, error) {
	return []Assignment{seedAssignment()}, nil
}
func (stubRepository) ListBySubject(ctx context.Context, subjectID int64) ([]Assignment, error) {
	return []Assignment{{ID: 1, SubjectID: subjectID, Title: "Tugas A", CreatedBy: 1}}, nil
}
func (stubRepository) Get(ctx context.Context, id int64) (*Assignment, error) {
	return &Assignment{ID: id, SubjectID: 1, Title: "Tugas A", CreatedBy: 1}, nil
}
func (stubRepository) Create(ctx context.Context, input CreateAssignmentInput, createdBy int64) (*Assignment, error) {
	return &Assignment{ID: 2, SubjectID: input.SubjectID, Title: input.Title, Description: input.Description, CreatedBy: createdBy}, nil
}
func (stubRepository) Update(ctx context.Context, id int64, input UpdateAssignmentInput) (*Assignment, error) {
	return &Assignment{ID: id, SubjectID: input.SubjectID, Title: input.Title, Description: input.Description, CreatedBy: 1}, nil
}
func (stubRepository) Delete(ctx context.Context, id int64) error { return nil }
func (stubRepository) UpsertSubmission(ctx context.Context, assignmentID, studentID int64, input SubmitAssignmentInput) (*AssignmentSubmission, error) {
	now := time.Now().UTC()
	return &AssignmentSubmission{ID: 1, AssignmentID: assignmentID, StudentID: studentID, Content: input.Content, SubmittedAt: now}, nil
}
func (stubRepository) GetSubmission(ctx context.Context, id int64) (*AssignmentSubmission, error) {
	now := time.Now().UTC()
	return &AssignmentSubmission{ID: id, AssignmentID: 1, StudentID: 1, Content: "jawaban", SubmittedAt: now}, nil
}
func (stubRepository) ListSubmissions(ctx context.Context, assignmentID int64) ([]AssignmentSubmission, error) {
	now := time.Now().UTC()
	return []AssignmentSubmission{{ID: 1, AssignmentID: assignmentID, StudentID: 1, Content: "jawaban", SubmittedAt: now}}, nil
}
func (stubRepository) UpdateGrade(ctx context.Context, id int64, score float64, gradedBy int64) (*AssignmentSubmission, error) {
	now := time.Now().UTC()
	return &AssignmentSubmission{ID: id, AssignmentID: 1, StudentID: 1, Score: &score, GradedBy: &gradedBy, GradedAt: &now, SubmittedAt: now}, nil
}

func TestCreateNormalizesInput(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	item, err := service.Create(context.Background(), &actorID, "req-1", CreateAssignmentInput{SubjectID: 1, Title: "  Tugas Matematika  ", Description: "  Kerjakan halaman 10  "})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if item.Title != "Tugas Matematika" {
		t.Fatalf("expected trimmed title, got %q", item.Title)
	}
	if item.Description != "Kerjakan halaman 10" {
		t.Fatalf("expected trimmed description, got %q", item.Description)
	}
}

func TestCreateRequiresActorAndTitle(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	_, err := service.Create(context.Background(), nil, "req-1", CreateAssignmentInput{SubjectID: 1, Title: ""})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestSubmitCreatesSubmission(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(5)
	sub, err := service.Submit(context.Background(), &actorID, "req-2", 1, 5, SubmitAssignmentInput{Content: "jawaban saya"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if sub.StudentID != 5 {
		t.Fatalf("expected student_id 5, got %d", sub.StudentID)
	}
	if sub.Content != "jawaban saya" {
		t.Fatalf("expected content 'jawaban saya', got %q", sub.Content)
	}
}

func TestGradeSubmissionRejectsInvalidScore(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	_, err := service.GradeSubmission(context.Background(), &actorID, "req-3", 1, 110)
	if !errors.Is(err, ErrInvalidScore) {
		t.Fatalf("expected ErrInvalidScore, got %v", err)
	}
}

func TestGradeSubmissionUpdatesScore(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	sub, err := service.GradeSubmission(context.Background(), &actorID, "req-4", 1, 85)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if sub.Score == nil || *sub.Score != 85 {
		t.Fatalf("expected score 85, got %v", sub.Score)
	}
}
