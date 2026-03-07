package exams

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"cbt_apep/internal/db"
	"cbt_apep/internal/repository"
)

var ErrNotFound = errors.New("exam not found")

type Repository interface {
	List(ctx context.Context) ([]Exam, error)
	Get(ctx context.Context, id int64) (*Exam, error)
	Create(ctx context.Context, exam Exam) (*Exam, error)
	Update(ctx context.Context, exam Exam) (*Exam, error)
	Delete(ctx context.Context, id int64) error
	UpsertToken(ctx context.Context, examID int64, tokenValue string, expiresAt time.Time) (*ExamToken, error)
}

type SQLRepository struct { base *repository.Base }

func NewRepository(client *db.Client) *SQLRepository { return &SQLRepository{base: repository.NewBase(client)} }

func (r *SQLRepository) List(ctx context.Context) ([]Exam, error) {
	if r.base == nil || !r.base.Enabled() { return []Exam{seedExam()}, nil }
	const query = `SELECT id, exam_bank_id, title, exam_type_id, session_id, duration_minutes, start_at, end_at, token_required, show_result, status, created_at, updated_at FROM exams ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Exam, 0)
	for rows.Next() {
		item, err := scanExam(rows)
		if err != nil { return nil, err }
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) Get(ctx context.Context, id int64) (*Exam, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedExam()
		if item.ID != id { return nil, ErrNotFound }
		return &item, nil
	}
	const query = `SELECT id, exam_bank_id, title, exam_type_id, session_id, duration_minutes, start_at, end_at, token_required, show_result, status, created_at, updated_at FROM exams WHERE id = ? LIMIT 1`
	item, err := scanExamRow(r.base.Executor(nil).QueryRowContext(ctx, query, id))
	if err != nil { return nil, err }
	if token, err := r.getToken(ctx, id); err == nil { item.Token = token }
	return item, nil
}

func (r *SQLRepository) Create(ctx context.Context, exam Exam) (*Exam, error) {
	if r.base == nil || !r.base.Enabled() { exam.ID = 2; return &exam, nil }
	const query = `INSERT INTO exams (exam_bank_id, title, exam_type_id, session_id, duration_minutes, start_at, end_at, token_required, show_result, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, exam.ExamBankID, exam.Title, exam.ExamTypeID, exam.SessionID, exam.DurationMinutes, exam.StartAt, exam.EndAt, exam.TokenRequired, exam.ShowResult, exam.Status)
	if err != nil { return nil, err }
	id, err := result.LastInsertId(); if err != nil { return nil, err }
	return r.Get(ctx, id)
}

func (r *SQLRepository) Update(ctx context.Context, exam Exam) (*Exam, error) {
	if r.base == nil || !r.base.Enabled() { return &exam, nil }
	const query = `UPDATE exams SET exam_bank_id = ?, title = ?, exam_type_id = ?, session_id = ?, duration_minutes = ?, start_at = ?, end_at = ?, token_required = ?, show_result = ? WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, exam.ExamBankID, exam.Title, exam.ExamTypeID, exam.SessionID, exam.DurationMinutes, exam.StartAt, exam.EndAt, exam.TokenRequired, exam.ShowResult, exam.ID)
	if err != nil { return nil, err }
	affected, err := result.RowsAffected(); if err != nil { return nil, err }
	if affected == 0 { return nil, ErrNotFound }
	return r.Get(ctx, exam.ID)
}

func (r *SQLRepository) Delete(ctx context.Context, id int64) error {
	if r.base == nil || !r.base.Enabled() { return nil }
	const query = `DELETE FROM exams WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, id)
	if err != nil { return err }
	affected, err := result.RowsAffected(); if err != nil { return err }
	if affected == 0 { return ErrNotFound }
	return nil
}

func (r *SQLRepository) UpsertToken(ctx context.Context, examID int64, tokenValue string, expiresAt time.Time) (*ExamToken, error) {
	if r.base == nil || !r.base.Enabled() {
		token := seedToken(); token.ExamID = examID; token.TokenValue = tokenValue; token.ExpiresAt = expiresAt; return &token, nil
	}
	const query = `INSERT INTO exam_tokens (exam_id, token_value, expires_at) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE token_value = VALUES(token_value), expires_at = VALUES(expires_at), updated_at = CURRENT_TIMESTAMP`
	if _, err := r.base.Executor(nil).ExecContext(ctx, query, examID, tokenValue, expiresAt); err != nil { return nil, err }
	return r.getToken(ctx, examID)
}

func (r *SQLRepository) getToken(ctx context.Context, examID int64) (*ExamToken, error) {
	if r.base == nil || !r.base.Enabled() { token := seedToken(); token.ExamID = examID; return &token, nil }
	const query = `SELECT id, exam_id, token_value, expires_at, created_at, updated_at FROM exam_tokens WHERE exam_id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, examID)
	var item ExamToken
	if err := row.Scan(&item.ID, &item.ExamID, &item.TokenValue, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrNotFound }
		return nil, err
	}
	return &item, nil
}

func scanExam(scanner interface{ Scan(dest ...interface{}) error }) (*Exam, error) {
	var item Exam
	if err := scanner.Scan(&item.ID, &item.ExamBankID, &item.Title, &item.ExamTypeID, &item.SessionID, &item.DurationMinutes, &item.StartAt, &item.EndAt, &item.TokenRequired, &item.ShowResult, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrNotFound }
		return nil, err
	}
	return &item, nil
}

func scanExamRow(row *sql.Row) (*Exam, error) { return scanExam(row) }

func seedExam() Exam {
	start := time.Date(2026, 3, 10, 7, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 10, 8, 30, 0, 0, time.UTC)
	return Exam{ID: 1, ExamBankID: 1, Title: "UTS Matematika Semester Genap", ExamTypeID: 1, SessionID: 1, DurationMinutes: 90, StartAt: start, EndAt: end, TokenRequired: true, ShowResult: false, Status: StatusDraft, Token: &ExamToken{ID: 1, ExamID: 1, TokenValue: "UTS-MAT-2026", ExpiresAt: end}}
}

func seedToken() ExamToken {
	expires := time.Date(2026, 3, 10, 8, 30, 0, 0, time.UTC)
	return ExamToken{ID: 1, ExamID: 1, TokenValue: "UTS-MAT-2026", ExpiresAt: expires}
}