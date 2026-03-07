package results

import "time"

type ExamResult struct {
	ID             int64      `json:"id"`
	ExamAttemptID  int64      `json:"exam_attempt_id"`
	ObjectiveScore float64    `json:"objective_score,omitempty"`
	EssayScore     float64    `json:"essay_score,omitempty"`
	FinalScore     float64    `json:"final_score,omitempty"`
	PublishedAt    *time.Time `json:"published_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type ScoreSummary struct {
	ExamID         int64      `json:"exam_id"`
	AttemptID      int64      `json:"attempt_id"`
	StudentID      int64      `json:"student_id"`
	ObjectiveScore float64    `json:"objective_score"`
	EssayScore     float64    `json:"essay_score"`
	FinalScore     float64    `json:"final_score"`
	Published      bool       `json:"published"`
	PublishedAt    *time.Time `json:"published_at,omitempty"`
}