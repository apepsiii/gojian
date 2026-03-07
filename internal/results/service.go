package results

import (
	"context"
	"errors"
	"strings"
	"time"

	"cbt_apep/internal/audit"
)

var ErrResultHidden = errors.New("result is hidden by exam policy")
var ErrInvalidScore = errors.New("essay score must be between 0 and 100")

type Service struct {
	repository Repository
	audit      *audit.Service
}

func NewService(repository Repository, auditService *audit.Service) *Service { return &Service{repository: repository, audit: auditService} }

func (s *Service) ScoreAttempt(ctx context.Context, actorID *int64, requestID string, examID, studentID int64) (*ScoreSummary, error) {
	ctxData, err := s.repository.GetAttemptContext(ctx, examID, studentID)
	if err != nil { return nil, err }
	questionByID := make(map[int64]float64)
	correctByID := make(map[int64]string)
	for _, q := range ctxData.Questions {
		questionByID[q.ID] = q.Weight
		correctByID[q.ID] = strings.ToUpper(strings.TrimSpace(q.CorrectAnswer))
	}
	objectiveScore := 0.0
	essayScore := 0.0
	maxObjectiveWeight := 0.0
	for _, q := range ctxData.Questions {
		if q.QuestionType == "multiple_choice" {
			weight := q.Weight
			if weight <= 0 { weight = 1 }
			maxObjectiveWeight += weight
		}
	}
	for _, answer := range ctxData.Answers {
		correct, ok := correctByID[answer.QuestionID]
		if !ok { continue }
		weight := questionByID[answer.QuestionID]
		if weight <= 0 { weight = 1 }
		if correct != "" && strings.ToUpper(strings.TrimSpace(answer.AnswerOption)) == correct {
			objectiveScore += weight
		}
	}
	if maxObjectiveWeight > 0 {
		objectiveScore = (objectiveScore / maxObjectiveWeight) * 100
	}
	finalScore := objectiveScore + essayScore
	if essayScore == 0 { finalScore = objectiveScore }
	var publishedAt *time.Time
	if ctxData.Exam.ShowResult && ctxData.Attempt.Status == "submitted" && ctxData.Attempt.SyncStatus == "synced" {
		now := time.Now().UTC()
		publishedAt = &now
	}
	result, err := s.repository.UpsertResult(ctx, ctxData.Attempt.ID, objectiveScore, essayScore, finalScore, publishedAt)
	if err != nil { return nil, err }
	summary := &ScoreSummary{ExamID: examID, AttemptID: ctxData.Attempt.ID, StudentID: studentID, ObjectiveScore: result.ObjectiveScore, EssayScore: result.EssayScore, FinalScore: result.FinalScore, Published: result.PublishedAt != nil, PublishedAt: result.PublishedAt}
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "system", ActorID: actorID, EventName: "exam_result.scored", EntityType: "exam_results", EntityID: &result.ID, RequestID: requestID}, map[string]interface{}{"exam_id": examID, "student_id": studentID, "final_score": summary.FinalScore})
	}
	return summary, nil
}

func (s *Service) GetMyResult(ctx context.Context, studentID, examID int64) (*ScoreSummary, error) {
	ctxData, err := s.repository.GetAttemptContext(ctx, examID, studentID)
	if err != nil { return nil, err }
	result, err := s.repository.GetResultByAttemptID(ctx, ctxData.Attempt.ID)
	if err != nil { return nil, err }
	if !ctxData.Exam.ShowResult || result.PublishedAt == nil {
		return nil, ErrResultHidden
	}
	return &ScoreSummary{ExamID: examID, AttemptID: ctxData.Attempt.ID, StudentID: studentID, ObjectiveScore: result.ObjectiveScore, EssayScore: result.EssayScore, FinalScore: result.FinalScore, Published: true, PublishedAt: result.PublishedAt}, nil
}

func (s *Service) ListExamResults(ctx context.Context, examID int64) ([]ScoreSummary, error) {
	return s.repository.ListResultsByExamID(ctx, examID)
}

// GradeEssay allows an admin/teacher to set the essay score for a student's exam attempt.
// The final score is recalculated as objective + essay. If the result was not yet published
// but the exam's show_result is true and the attempt is synced, it will be published now.
func (s *Service) GradeEssay(ctx context.Context, actorID *int64, requestID string, examID, studentID int64, essayScore float64) (*ScoreSummary, error) {
	if essayScore < 0 || essayScore > 100 {
		return nil, ErrInvalidScore
	}
	ctxData, err := s.repository.GetAttemptContext(ctx, examID, studentID)
	if err != nil {
		return nil, err
	}
	existing, err := s.repository.GetResultByAttemptID(ctx, ctxData.Attempt.ID)
	if err != nil {
		return nil, err
	}
	finalScore := existing.ObjectiveScore + essayScore
	result, err := s.repository.UpdateEssayScore(ctx, ctxData.Attempt.ID, essayScore, finalScore)
	if err != nil {
		return nil, err
	}
	published := result.PublishedAt != nil
	summary := &ScoreSummary{
		ExamID:         examID,
		AttemptID:      ctxData.Attempt.ID,
		StudentID:      studentID,
		ObjectiveScore: result.ObjectiveScore,
		EssayScore:     result.EssayScore,
		FinalScore:     result.FinalScore,
		Published:      published,
		PublishedAt:    result.PublishedAt,
	}
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "admin", ActorID: actorID, EventName: "exam_result.essay_graded", EntityType: "exam_results", EntityID: &result.ID, RequestID: requestID}, map[string]interface{}{"exam_id": examID, "student_id": studentID, "essay_score": essayScore, "final_score": finalScore})
	}
	return summary, nil
}