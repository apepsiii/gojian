package assignments

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"cbt_apep/internal/db"
	"cbt_apep/internal/repository"
)

var ErrNotFound = errors.New("assignment not found")
var ErrSubmissionNotFound = errors.New("submission not found")

type Repository interface {
	List(ctx context.Context) ([]Assignment, error)
	ListBySubject(ctx context.Context, subjectID int64) ([]Assignment, error)
	Get(ctx context.Context, id int64) (*Assignment, error)
	Create(ctx context.Context, input CreateAssignmentInput, createdBy int64) (*Assignment, error)
	Update(ctx context.Context, id int64, input UpdateAssignmentInput) (*Assignment, error)
	Delete(ctx context.Context, id int64) error
	UpsertSubmission(ctx context.Context, assignmentID, studentID int64, input SubmitAssignmentInput) (*AssignmentSubmission, error)
	GetSubmission(ctx context.Context, id int64) (*AssignmentSubmission, error)
	ListSubmissions(ctx context.Context, assignmentID int64) ([]AssignmentSubmission, error)
	UpdateGrade(ctx context.Context, id int64, score float64, gradedBy int64) (*AssignmentSubmission, error)
}

type SQLRepository struct{ base *repository.Base }

func NewRepository(client *db.Client) *SQLRepository { return &SQLRepository{base: repository.NewBase(client)} }

func (r *SQLRepository) List(ctx context.Context) ([]Assignment, error) {
	if r.base == nil || !r.base.Enabled() { return []Assignment{seedAssignment()}, nil }
	const query = `SELECT id, subject_id, title, description, due_at, attachment_id, created_by, created_at, updated_at FROM assignments ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Assignment, 0)
	for rows.Next() {
		item, err := scanAssignment(rows)
		if err != nil { return nil, err }
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) ListBySubject(ctx context.Context, subjectID int64) ([]Assignment, error) {
	if r.base == nil || !r.base.Enabled() {
		seed := seedAssignment()
		if seed.SubjectID != subjectID { return []Assignment{}, nil }
		return []Assignment{seed}, nil
	}
	const query = `SELECT id, subject_id, title, description, due_at, attachment_id, created_by, created_at, updated_at FROM assignments WHERE subject_id = ? ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query, subjectID)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Assignment, 0)
	for rows.Next() {
		item, err := scanAssignment(rows)
		if err != nil { return nil, err }
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) Get(ctx context.Context, id int64) (*Assignment, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedAssignment()
		if item.ID != id { return nil, ErrNotFound }
		return &item, nil
	}
	const query = `SELECT id, subject_id, title, description, due_at, attachment_id, created_by, created_at, updated_at FROM assignments WHERE id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, id)
	return scanAssignment(row)
}

func (r *SQLRepository) Create(ctx context.Context, input CreateAssignmentInput, createdBy int64) (*Assignment, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedAssignment()
		item.ID = 2
		item.SubjectID = input.SubjectID
		item.Title = input.Title
		item.Description = input.Description
		item.DueAt = input.DueAt
		item.AttachmentID = input.AttachmentID
		item.CreatedBy = createdBy
		return &item, nil
	}
	const query = `INSERT INTO assignments (subject_id, title, description, due_at, attachment_id, created_by) VALUES (?, ?, ?, ?, ?, ?)`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.SubjectID, input.Title, nullableString(input.Description), nullableTime(input.DueAt), nullableInt64(input.AttachmentID), createdBy)
	if err != nil { return nil, err }
	id, err := result.LastInsertId()
	if err != nil { return nil, err }
	return r.Get(ctx, id)
}

func (r *SQLRepository) Update(ctx context.Context, id int64, input UpdateAssignmentInput) (*Assignment, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedAssignment()
		item.ID = id
		item.SubjectID = input.SubjectID
		item.Title = input.Title
		item.Description = input.Description
		item.DueAt = input.DueAt
		item.AttachmentID = input.AttachmentID
		return &item, nil
	}
	const query = `UPDATE assignments SET subject_id = ?, title = ?, description = ?, due_at = ?, attachment_id = ? WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.SubjectID, input.Title, nullableString(input.Description), nullableTime(input.DueAt), nullableInt64(input.AttachmentID), id)
	if err != nil { return nil, err }
	affected, err := result.RowsAffected()
	if err != nil { return nil, err }
	if affected == 0 { return nil, ErrNotFound }
	return r.Get(ctx, id)
}

func (r *SQLRepository) Delete(ctx context.Context, id int64) error {
	if r.base == nil || !r.base.Enabled() { return nil }
	const query = `DELETE FROM assignments WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, id)
	if err != nil { return err }
	affected, err := result.RowsAffected()
	if err != nil { return err }
	if affected == 0 { return ErrNotFound }
	return nil
}

func (r *SQLRepository) UpsertSubmission(ctx context.Context, assignmentID, studentID int64, input SubmitAssignmentInput) (*AssignmentSubmission, error) {
	if r.base == nil || !r.base.Enabled() {
		now := time.Now().UTC()
		return &AssignmentSubmission{ID: 1, AssignmentID: assignmentID, StudentID: studentID, Content: input.Content, AttachmentID: input.AttachmentID, SubmittedAt: now}, nil
	}
	const query = `INSERT INTO assignment_submissions (assignment_id, student_id, content, attachment_id, submitted_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP) ON DUPLICATE KEY UPDATE content = VALUES(content), attachment_id = VALUES(attachment_id), submitted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP`
	if _, err := r.base.Executor(nil).ExecContext(ctx, query, assignmentID, studentID, nullableString(input.Content), nullableInt64(input.AttachmentID)); err != nil { return nil, err }
	const selectQuery = `SELECT id, assignment_id, student_id, content, attachment_id, score, graded_by, graded_at, submitted_at, created_at, updated_at FROM assignment_submissions WHERE assignment_id = ? AND student_id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, selectQuery, assignmentID, studentID)
	return scanSubmission(row)
}

func (r *SQLRepository) GetSubmission(ctx context.Context, id int64) (*AssignmentSubmission, error) {
	if r.base == nil || !r.base.Enabled() {
		now := time.Now().UTC()
		return &AssignmentSubmission{ID: id, AssignmentID: 1, StudentID: 1, Content: "jawaban siswa", SubmittedAt: now}, nil
	}
	const query = `SELECT id, assignment_id, student_id, content, attachment_id, score, graded_by, graded_at, submitted_at, created_at, updated_at FROM assignment_submissions WHERE id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, id)
	return scanSubmission(row)
}

func (r *SQLRepository) ListSubmissions(ctx context.Context, assignmentID int64) ([]AssignmentSubmission, error) {
	if r.base == nil || !r.base.Enabled() {
		now := time.Now().UTC()
		return []AssignmentSubmission{{ID: 1, AssignmentID: assignmentID, StudentID: 1, Content: "jawaban siswa", SubmittedAt: now}}, nil
	}
	const query = `SELECT id, assignment_id, student_id, content, attachment_id, score, graded_by, graded_at, submitted_at, created_at, updated_at FROM assignment_submissions WHERE assignment_id = ? ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query, assignmentID)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]AssignmentSubmission, 0)
	for rows.Next() {
		item, err := scanSubmission(rows)
		if err != nil { return nil, err }
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) UpdateGrade(ctx context.Context, id int64, score float64, gradedBy int64) (*AssignmentSubmission, error) {
	if r.base == nil || !r.base.Enabled() {
		now := time.Now().UTC()
		return &AssignmentSubmission{ID: id, AssignmentID: 1, StudentID: 1, Score: &score, GradedBy: &gradedBy, GradedAt: &now, SubmittedAt: now}, nil
	}
	const query = `UPDATE assignment_submissions SET score = ?, graded_by = ?, graded_at = CURRENT_TIMESTAMP WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, score, gradedBy, id)
	if err != nil { return nil, err }
	affected, err := result.RowsAffected()
	if err != nil { return nil, err }
	if affected == 0 { return nil, ErrSubmissionNotFound }
	return r.GetSubmission(ctx, id)
}

func scanAssignment(scanner interface{ Scan(dest ...interface{}) error }) (*Assignment, error) {
	var item Assignment
	var description sql.NullString
	var dueAt sql.NullTime
	var attachmentID sql.NullInt64
	if err := scanner.Scan(&item.ID, &item.SubjectID, &item.Title, &description, &dueAt, &attachmentID, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrNotFound }
		return nil, err
	}
	item.Description = description.String
	if dueAt.Valid { item.DueAt = &dueAt.Time }
	if attachmentID.Valid { item.AttachmentID = &attachmentID.Int64 }
	return &item, nil
}

func scanSubmission(scanner interface{ Scan(dest ...interface{}) error }) (*AssignmentSubmission, error) {
	var item AssignmentSubmission
	var content sql.NullString
	var attachmentID sql.NullInt64
	var score sql.NullFloat64
	var gradedBy sql.NullInt64
	var gradedAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.AssignmentID, &item.StudentID, &content, &attachmentID, &score, &gradedBy, &gradedAt, &item.SubmittedAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrSubmissionNotFound }
		return nil, err
	}
	item.Content = content.String
	if attachmentID.Valid { item.AttachmentID = &attachmentID.Int64 }
	if score.Valid { item.Score = &score.Float64 }
	if gradedBy.Valid { item.GradedBy = &gradedBy.Int64 }
	if gradedAt.Valid { item.GradedAt = &gradedAt.Time }
	return &item, nil
}

func nullableString(value string) sql.NullString {
	if value == "" { return sql.NullString{} }
	return sql.NullString{String: value, Valid: true}
}
func nullableInt64(value *int64) sql.NullInt64 {
	if value == nil { return sql.NullInt64{} }
	return sql.NullInt64{Int64: *value, Valid: true}
}
func nullableTime(value *time.Time) sql.NullTime {
	if value == nil { return sql.NullTime{} }
	return sql.NullTime{Time: *value, Valid: true}
}
func seedAssignment() Assignment {
	return Assignment{ID: 1, SubjectID: 1, Title: "Tugas Persamaan Linear", Description: "Kerjakan soal latihan halaman 20", CreatedBy: 1}
}
