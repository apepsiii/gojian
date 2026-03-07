package materials

import "time"

type Material struct {
	ID           int64     `json:"id"`
	SubjectID    int64     `json:"subject_id"`
	Title        string    `json:"title"`
	Content      string    `json:"content,omitempty"`
	AttachmentID *int64    `json:"attachment_id,omitempty"`
	CreatedBy    int64     `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateMaterialInput struct {
	SubjectID    int64  `json:"subject_id"`
	Title        string `json:"title"`
	Content      string `json:"content"`
	AttachmentID *int64 `json:"attachment_id"`
}

type UpdateMaterialInput = CreateMaterialInput