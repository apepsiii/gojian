package results

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt_apep/internal/exambanks"
	"cbt_apep/internal/exams"
	"cbt_apep/internal/runtimeexam"
)

type stubRepository struct{}

func (stubRepository) GetAttemptContext(ctx context.Context, examID, studentID int64) (*AttemptContext, error) {
	return &AttemptContext{
		Attempt: runtimeexam.Attempt{ID: 1, ExamID: examID, StudentID: studentID, Status: runtimeexam.AttemptStatusSubmitted, SyncStatus: "synced"},
		Exam: exams.Exam{ID: examID, ExamBankID: 1, Title: "UTS", ShowResult: true},
		Answers: []runtimeexam.Answer{{QuestionID: 1, AnswerOption: "C"}, {QuestionID: 2, AnswerOption: "A"}},
		Questions: []exambanks.Question{{ID: 1, QuestionType: "multiple_choice", CorrectAnswer: "C", Weight: 1}, {ID: 2, QuestionType: "multiple_choice", CorrectAnswer: "B", Weight: 1}},
	}, nil
}
func (stubRepository) UpsertResult(ctx context.Context, attemptID int64, objectiveScore, essayScore, finalScore float64, publishedAt *time.Time) (*ExamResult, error) {
	return &ExamResult{ID: 1, ExamAttemptID: attemptID, ObjectiveScore: objectiveScore, EssayScore: essayScore, FinalScore: finalScore, PublishedAt: publishedAt}, nil
}
func (stubRepository) UpdateEssayScore(ctx context.Context, attemptID int64, essayScore, finalScore float64) (*ExamResult, error) {
	now := time.Now().UTC()
	return &ExamResult{ID: 1, ExamAttemptID: attemptID, ObjectiveScore: 50, EssayScore: essayScore, FinalScore: finalScore, PublishedAt: &now}, nil
}
func (stubRepository) GetResultByAttemptID(ctx context.Context, attemptID int64) (*ExamResult, error) {
	now := time.Now().UTC()
	return &ExamResult{ID: 1, ExamAttemptID: attemptID, ObjectiveScore: 50, FinalScore: 50, PublishedAt: &now}, nil
}
func (stubRepository) ListResultsByExamID(ctx context.Context, examID int64) ([]ScoreSummary, error) {
	return []ScoreSummary{{ExamID: examID, AttemptID: 1, StudentID: 1, ObjectiveScore: 50, FinalScore: 50, Published: true}}, nil
}

func TestScoreAttemptCalculatesObjectiveScore(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	summary, err := service.ScoreAttempt(context.Background(), &actorID, "req-1", 1, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if summary.ObjectiveScore != 50 {
		t.Fatalf("expected objective score 50, got %v", summary.ObjectiveScore)
	}
}

func TestGetMyResultRequiresPublishedResult(t *testing.T) {
	service := NewService(hiddenResultRepository{}, nil)
	_, err := service.GetMyResult(context.Background(), 1, 1)
	if !errors.Is(err, ErrResultHidden) {
		t.Fatalf("expected ErrResultHidden, got %v", err)
	}
}

func TestGetMyResultReturnsPublishedSummary(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	result, err := service.GetMyResult(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected result summary, got nil")
	}
	if !result.Published {
		t.Fatal("expected published result")
	}
	if result.FinalScore != 50 {
		t.Fatalf("expected final score 50, got %v", result.FinalScore)
	}
}

func TestScoreAttemptKeepsResultUnpublishedWhenSyncIncomplete(t *testing.T) {
	service := NewService(unpublishedScoreRepository{}, nil)
	actorID := int64(1)
	result, err := service.ScoreAttempt(context.Background(), &actorID, "req-2", 1, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Published {
		t.Fatal("expected unpublished result when sync is incomplete")
	}
	if result.PublishedAt != nil {
		t.Fatalf("expected nil published time, got %v", result.PublishedAt)
	}
}

type hiddenResultRepository struct{ stubRepository }

func (hiddenResultRepository) GetAttemptContext(ctx context.Context, examID, studentID int64) (*AttemptContext, error) {
	return &AttemptContext{Attempt: runtimeexam.Attempt{ID: 1, ExamID: examID, StudentID: studentID}, Exam: exams.Exam{ID: examID, ShowResult: false}}, nil
}

type unpublishedScoreRepository struct{ stubRepository }

func (unpublishedScoreRepository) GetAttemptContext(ctx context.Context, examID, studentID int64) (*AttemptContext, error) {
	return &AttemptContext{
		Attempt: runtimeexam.Attempt{ID: 1, ExamID: examID, StudentID: studentID, Status: runtimeexam.AttemptStatusSubmitted, SyncStatus: "pending"},
		Exam: exams.Exam{ID: examID, ExamBankID: 1, Title: "UTS", ShowResult: true},
		Answers: []runtimeexam.Answer{{QuestionID: 1, AnswerOption: "C"}},
		Questions: []exambanks.Question{{ID: 1, QuestionType: "multiple_choice", CorrectAnswer: "C", Weight: 1}},
	}, nil
}

func TestGradeEssayUpdatesEssayScore(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	summary, err := service.GradeEssay(context.Background(), &actorID, "req-3", 1, 1, 30)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if summary.EssayScore != 30 {
		t.Fatalf("expected essay score 30, got %v", summary.EssayScore)
	}
	if summary.FinalScore != 80 {
		t.Fatalf("expected final score 80 (50 objective + 30 essay), got %v", summary.FinalScore)
	}
}

func TestGradeEssayRejectsScoreAbove100(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	_, err := service.GradeEssay(context.Background(), &actorID, "req-4", 1, 1, 101)
	if !errors.Is(err, ErrInvalidScore) {
		t.Fatalf("expected ErrInvalidScore, got %v", err)
	}
}

func TestGradeEssayRejectsNegativeScore(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	_, err := service.GradeEssay(context.Background(), &actorID, "req-5", 1, 1, -1)
	if !errors.Is(err, ErrInvalidScore) {
		t.Fatalf("expected ErrInvalidScore, got %v", err)
	}
}