package exams

import "time"

const (
	StatusDraft      = "draft"
	StatusScheduled  = "scheduled"
	StatusActive     = "active"
	StatusInactive   = "inactive"
)

type Exam struct {
	ID              int64     `json:"id"`
	ExamBankID      int64     `json:"exam_bank_id"`
	Title           string    `json:"title"`
	ExamTypeID      int64     `json:"exam_type_id"`
	SessionID       int64     `json:"session_id"`
	DurationMinutes int       `json:"duration_minutes"`
	StartAt         time.Time `json:"start_at"`
	EndAt           time.Time `json:"end_at"`
	TokenRequired   bool      `json:"token_required"`
	ShowResult      bool      `json:"show_result"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	Token           *ExamToken `json:"token,omitempty"`
}

type ExamToken struct {
	ID        int64     `json:"id"`
	ExamID    int64     `json:"exam_id"`
	TokenValue string   `json:"token_value"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateExamInput struct {
	ExamBankID      int64  `json:"exam_bank_id"`
	Title           string `json:"title"`
	ExamTypeID      int64  `json:"exam_type_id"`
	SessionID       int64  `json:"session_id"`
	DurationMinutes int    `json:"duration_minutes"`
	StartAt         string `json:"start_at"`
	EndAt           string `json:"end_at"`
	TokenRequired   bool   `json:"token_required"`
	ShowResult      bool   `json:"show_result"`
}

type UpdateExamInput = CreateExamInput