package exams

import (
	"context"
	"testing"
	"time"
)

type stubRepository struct{}

func (stubRepository) List(ctx context.Context) ([]Exam, error) { return []Exam{seedExam()}, nil }
func (stubRepository) Get(ctx context.Context, id int64) (*Exam, error) {
	exam := seedExam()
	exam.ID = id
	return &exam, nil
}
func (stubRepository) Create(ctx context.Context, exam Exam) (*Exam, error) {
	exam.ID = 2
	return &exam, nil
}
func (stubRepository) Update(ctx context.Context, exam Exam) (*Exam, error) { return &exam, nil }
func (stubRepository) Delete(ctx context.Context, id int64) error { return nil }
func (stubRepository) UpsertToken(ctx context.Context, examID int64, tokenValue string, expiresAt time.Time) (*ExamToken, error) {
	return &ExamToken{ID: 1, ExamID: examID, TokenValue: tokenValue, ExpiresAt: expiresAt}, nil
}

func TestCreateRejectsInvalidSchedule(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	_, err := service.Create(context.Background(), &actorID, "req-1", CreateExamInput{
		ExamBankID:      1,
		Title:           "UTS",
		ExamTypeID:      1,
		SessionID:       1,
		DurationMinutes: 90,
		StartAt:         "2026-03-10T08:30:00Z",
		EndAt:           "2026-03-10T07:00:00Z",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestActivateExamChangesStatus(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	exam, err := service.Activate(context.Background(), &actorID, "req-1", 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if exam.Status != StatusActive {
		t.Fatalf("expected status active, got %s", exam.Status)
	}
}