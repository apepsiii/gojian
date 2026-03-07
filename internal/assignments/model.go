package assignments

import "time"

type Assignment struct {
	ID           int64      `json:"id"`
	SubjectID    int64      `json:"subject_id"`
	Title        string     `json:"title"`
	Description  string     `json:"description,omitempty"`
	DueAt        *time.Time `json:"due_at,omitempty"`
	AttachmentID *int64     `json:"attachment_id,omitempty"`
	CreatedBy    int64      `json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type AssignmentSubmission struct {
	ID           int64      `json:"id"`
	AssignmentID int64      `json:"assignment_id"`
	StudentID    int64      `json:"student_id"`
	Content      string     `json:"content,omitempty"`
	AttachmentID *int64     `json:"attachment_id,omitempty"`
	Score        *float64   `json:"score,omitempty"`
	GradedBy     *int64     `json:"graded_by,omitempty"`
	GradedAt     *time.Time `json:"graded_at,omitempty"`
	SubmittedAt  time.Time  `json:"submitted_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type CreateAssignmentInput struct {
	SubjectID    int64      `json:"subject_id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	DueAt        *time.Time `json:"due_at"`
	AttachmentID *int64     `json:"attachment_id"`
}

type UpdateAssignmentInput = CreateAssignmentInput

type SubmitAssignmentInput struct {
	Content      string `json:"content"`
	AttachmentID *int64 `json:"attachment_id"`
}

type GradeSubmissionInput struct {
	Score float64 `json:"score"`
}
