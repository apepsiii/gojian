package exambanks

import "time"

type ExamBank struct {
	ID          int64     `json:"id"`
	SubjectID   int64     `json:"subject_id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateExamBankInput struct {
	SubjectID   int64  `json:"subject_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateExamBankInput struct {
	SubjectID   int64  `json:"subject_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Attachment struct {
	ID           int64     `json:"id"`
	StorageDriver string   `json:"storage_driver"`
	OriginalName string    `json:"original_name"`
	StoredName   string    `json:"stored_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Path         string    `json:"path"`
	Visibility   string    `json:"visibility"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Question struct {
	ID               int64       `json:"id"`
	ExamBankID       int64       `json:"exam_bank_id"`
	QuestionType     string      `json:"question_type"`
	Prompt           string      `json:"prompt"`
	OptionA          string      `json:"option_a,omitempty"`
	OptionB          string      `json:"option_b,omitempty"`
	OptionC          string      `json:"option_c,omitempty"`
	OptionD          string      `json:"option_d,omitempty"`
	OptionE          string      `json:"option_e,omitempty"`
	CorrectAnswer    string      `json:"correct_answer,omitempty"`
	Weight           float64     `json:"weight,omitempty"`
	AttachmentID     *int64      `json:"attachment_id,omitempty"`
	RandomizeOptions bool        `json:"randomize_options"`
	Explanation      string      `json:"explanation,omitempty"`
	Attachment       *Attachment `json:"attachment,omitempty"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

type CreateQuestionInput struct {
	QuestionType     string `json:"question_type"`
	Prompt           string `json:"prompt"`
	OptionA          string `json:"option_a"`
	OptionB          string `json:"option_b"`
	OptionC          string `json:"option_c"`
	OptionD          string `json:"option_d"`
	OptionE          string `json:"option_e"`
	CorrectAnswer    string `json:"correct_answer"`
	Weight           float64 `json:"weight"`
	AttachmentID     *int64 `json:"attachment_id"`
	RandomizeOptions bool   `json:"randomize_options"`
	Explanation      string `json:"explanation"`
}

type UpdateQuestionInput = CreateQuestionInput