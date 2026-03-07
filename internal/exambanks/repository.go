package exambanks

import (
	"context"
	"database/sql"
	"errors"

	"cbt_apep/internal/db"
	"cbt_apep/internal/repository"
)

var (
	ErrExamBankNotFound = errors.New("exam bank not found")
	ErrQuestionNotFound = errors.New("question not found")
)

type Repository interface {
	ListExamBanks(ctx context.Context) ([]ExamBank, error)
	GetExamBank(ctx context.Context, id int64) (*ExamBank, error)
	CreateExamBank(ctx context.Context, input CreateExamBankInput, createdBy int64) (*ExamBank, error)
	UpdateExamBank(ctx context.Context, id int64, input UpdateExamBankInput) (*ExamBank, error)
	DeleteExamBank(ctx context.Context, id int64) error
	ListQuestions(ctx context.Context, examBankID int64) ([]Question, error)
	GetQuestion(ctx context.Context, id int64) (*Question, error)
	CreateQuestion(ctx context.Context, examBankID int64, input CreateQuestionInput) (*Question, error)
	UpdateQuestion(ctx context.Context, id int64, input UpdateQuestionInput) (*Question, error)
	DeleteQuestion(ctx context.Context, id int64) error
}

type SQLRepository struct { base *repository.Base }

func NewRepository(client *db.Client) *SQLRepository { return &SQLRepository{base: repository.NewBase(client)} }

func (r *SQLRepository) ListExamBanks(ctx context.Context) ([]ExamBank, error) {
	if r.base == nil || !r.base.Enabled() { return []ExamBank{seedExamBank()}, nil }
	const query = `SELECT id, subject_id, title, description, created_by, created_at, updated_at FROM exam_banks ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]ExamBank, 0)
	for rows.Next() {
		var item ExamBank
		if err := rows.Scan(&item.ID, &item.SubjectID, &item.Title, &item.Description, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt); err != nil { return nil, err }
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) GetExamBank(ctx context.Context, id int64) (*ExamBank, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedExamBank()
		if item.ID != id { return nil, ErrExamBankNotFound }
		return &item, nil
	}
	const query = `SELECT id, subject_id, title, description, created_by, created_at, updated_at FROM exam_banks WHERE id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, id)
	var item ExamBank
	if err := row.Scan(&item.ID, &item.SubjectID, &item.Title, &item.Description, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrExamBankNotFound }
		return nil, err
	}
	return &item, nil
}

func (r *SQLRepository) CreateExamBank(ctx context.Context, input CreateExamBankInput, createdBy int64) (*ExamBank, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedExamBank(); item.ID = 2; item.SubjectID = input.SubjectID; item.Title = input.Title; item.Description = input.Description; item.CreatedBy = createdBy; return &item, nil
	}
	const query = `INSERT INTO exam_banks (subject_id, title, description, created_by) VALUES (?, ?, ?, ?)`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.SubjectID, input.Title, nullableString(input.Description), createdBy)
	if err != nil { return nil, err }
	id, err := result.LastInsertId(); if err != nil { return nil, err }
	return r.GetExamBank(ctx, id)
}

func (r *SQLRepository) UpdateExamBank(ctx context.Context, id int64, input UpdateExamBankInput) (*ExamBank, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedExamBank(); item.ID = id; item.SubjectID = input.SubjectID; item.Title = input.Title; item.Description = input.Description; return &item, nil
	}
	const query = `UPDATE exam_banks SET subject_id = ?, title = ?, description = ? WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.SubjectID, input.Title, nullableString(input.Description), id)
	if err != nil { return nil, err }
	affected, err := result.RowsAffected(); if err != nil { return nil, err }
	if affected == 0 { return nil, ErrExamBankNotFound }
	return r.GetExamBank(ctx, id)
}

func (r *SQLRepository) DeleteExamBank(ctx context.Context, id int64) error {
	if r.base == nil || !r.base.Enabled() { return nil }
	const query = `DELETE FROM exam_banks WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, id)
	if err != nil { return err }
	affected, err := result.RowsAffected(); if err != nil { return err }
	if affected == 0 { return ErrExamBankNotFound }
	return nil
}

func (r *SQLRepository) ListQuestions(ctx context.Context, examBankID int64) ([]Question, error) {
	if r.base == nil || !r.base.Enabled() {
		question := seedQuestion(); question.ExamBankID = examBankID; return []Question{question}, nil
	}
	const query = `SELECT id, exam_bank_id, question_type, prompt, option_a, option_b, option_c, option_d, option_e, correct_answer, weight, attachment_id, randomize_options, explanation, created_at, updated_at FROM questions WHERE exam_bank_id = ? ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query, examBankID)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Question, 0)
	for rows.Next() {
		item, err := scanQuestion(rows)
		if err != nil { return nil, err }
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) GetQuestion(ctx context.Context, id int64) (*Question, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedQuestion(); item.ID = id; return &item, nil
	}
	const query = `SELECT id, exam_bank_id, question_type, prompt, option_a, option_b, option_c, option_d, option_e, correct_answer, weight, attachment_id, randomize_options, explanation, created_at, updated_at FROM questions WHERE id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, id)
	item, err := scanQuestionRow(row)
	if err != nil { return nil, err }
	return item, nil
}

func (r *SQLRepository) CreateQuestion(ctx context.Context, examBankID int64, input CreateQuestionInput) (*Question, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedQuestion(); item.ID = 2; item.ExamBankID = examBankID; hydrateQuestion(&item, input); return &item, nil
	}
	const query = `INSERT INTO questions (exam_bank_id, question_type, prompt, option_a, option_b, option_c, option_d, option_e, correct_answer, weight, attachment_id, randomize_options, explanation) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, examBankID, input.QuestionType, input.Prompt, nullableString(input.OptionA), nullableString(input.OptionB), nullableString(input.OptionC), nullableString(input.OptionD), nullableString(input.OptionE), nullableString(input.CorrectAnswer), nullableFloat(input.Weight), nullableInt64(input.AttachmentID), input.RandomizeOptions, nullableString(input.Explanation))
	if err != nil { return nil, err }
	id, err := result.LastInsertId(); if err != nil { return nil, err }
	return r.GetQuestion(ctx, id)
}

func (r *SQLRepository) UpdateQuestion(ctx context.Context, id int64, input UpdateQuestionInput) (*Question, error) {
	if r.base == nil || !r.base.Enabled() {
		item := seedQuestion(); item.ID = id; hydrateQuestion(&item, input); return &item, nil
	}
	const query = `UPDATE questions SET question_type = ?, prompt = ?, option_a = ?, option_b = ?, option_c = ?, option_d = ?, option_e = ?, correct_answer = ?, weight = ?, attachment_id = ?, randomize_options = ?, explanation = ? WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, input.QuestionType, input.Prompt, nullableString(input.OptionA), nullableString(input.OptionB), nullableString(input.OptionC), nullableString(input.OptionD), nullableString(input.OptionE), nullableString(input.CorrectAnswer), nullableFloat(input.Weight), nullableInt64(input.AttachmentID), input.RandomizeOptions, nullableString(input.Explanation), id)
	if err != nil { return nil, err }
	affected, err := result.RowsAffected(); if err != nil { return nil, err }
	if affected == 0 { return nil, ErrQuestionNotFound }
	return r.GetQuestion(ctx, id)
}

func (r *SQLRepository) DeleteQuestion(ctx context.Context, id int64) error {
	if r.base == nil || !r.base.Enabled() { return nil }
	const query = `DELETE FROM questions WHERE id = ?`
	result, err := r.base.Executor(nil).ExecContext(ctx, query, id)
	if err != nil { return err }
	affected, err := result.RowsAffected(); if err != nil { return err }
	if affected == 0 { return ErrQuestionNotFound }
	return nil
}

func scanQuestion(scanner interface{ Scan(dest ...interface{}) error }) (*Question, error) {
	var item Question
	var optionA, optionB, optionC, optionD, optionE, correctAnswer, explanation sql.NullString
	var weight sql.NullFloat64
	var attachmentID sql.NullInt64
	if err := scanner.Scan(&item.ID, &item.ExamBankID, &item.QuestionType, &item.Prompt, &optionA, &optionB, &optionC, &optionD, &optionE, &correctAnswer, &weight, &attachmentID, &item.RandomizeOptions, &explanation, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrQuestionNotFound }
		return nil, err
	}
	item.OptionA = optionA.String; item.OptionB = optionB.String; item.OptionC = optionC.String; item.OptionD = optionD.String; item.OptionE = optionE.String; item.CorrectAnswer = correctAnswer.String; item.Weight = weight.Float64; item.Explanation = explanation.String
	if attachmentID.Valid { item.AttachmentID = &attachmentID.Int64 }
	return &item, nil
}

func scanQuestionRow(row *sql.Row) (*Question, error) { return scanQuestion(row) }

func hydrateQuestion(item *Question, input CreateQuestionInput) {
	item.QuestionType = input.QuestionType
	item.Prompt = input.Prompt
	item.OptionA = input.OptionA
	item.OptionB = input.OptionB
	item.OptionC = input.OptionC
	item.OptionD = input.OptionD
	item.OptionE = input.OptionE
	item.CorrectAnswer = input.CorrectAnswer
	item.Weight = input.Weight
	item.AttachmentID = input.AttachmentID
	item.RandomizeOptions = input.RandomizeOptions
	item.Explanation = input.Explanation
}

func nullableString(value string) sql.NullString { if value == "" { return sql.NullString{} }; return sql.NullString{String: value, Valid: true} }
func nullableFloat(value float64) sql.NullFloat64 { if value == 0 { return sql.NullFloat64{} }; return sql.NullFloat64{Float64: value, Valid: true} }
func nullableInt64(value *int64) sql.NullInt64 { if value == nil { return sql.NullInt64{} }; return sql.NullInt64{Int64: *value, Valid: true} }

func seedExamBank() ExamBank { return ExamBank{ID: 1, SubjectID: 1, Title: "Bank Soal Matematika Dasar", Description: "Bank soal awal", CreatedBy: 1} }
func seedQuestion() Question { return Question{ID: 1, ExamBankID: 1, QuestionType: "multiple_choice", Prompt: "Berapakah 2 + 2?", OptionA: "2", OptionB: "3", OptionC: "4", OptionD: "5", CorrectAnswer: "C", Weight: 1, RandomizeOptions: true, Explanation: "Jawaban benar adalah 4."} }