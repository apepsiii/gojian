package runtimeexam

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"cbt_apep/internal/db"
	"cbt_apep/internal/exambanks"
	"cbt_apep/internal/exams"
	"cbt_apep/internal/repository"
)

var (
	ErrAttemptNotFound  = errors.New("attempt not found")
	ErrQuestionNotFound = errors.New("question not found in attempt")
)

type Repository interface {
	ListActiveExams(ctx context.Context, studentID int64) ([]ActiveExam, error)
	GetExam(ctx context.Context, examID int64) (*exams.Exam, error)
	ListQuestionsByExamBank(ctx context.Context, examBankID int64) ([]exambanks.Question, error)
	GetOrCreateAttempt(ctx context.Context, examID, studentID int64, snapshot []AttemptQuestion) (*Attempt, error)
	GetAttempt(ctx context.Context, examID, studentID int64) (*Attempt, error)
	UpsertAnswer(ctx context.Context, attemptID, questionID int64, input SaveAnswerInput) (*Answer, error)
	MarkDoubtful(ctx context.Context, attemptID, questionID int64, doubtful bool) (*Answer, error)
	ListAnswers(ctx context.Context, attemptID int64) ([]Answer, error)
	SubmitAttempt(ctx context.Context, attemptID int64) (*Attempt, error)
	ListParticipantStatuses(ctx context.Context, examID int64) ([]ParticipantStatus, error)
}

type SQLRepository struct { base *repository.Base }

func NewRepository(client *db.Client) *SQLRepository { return &SQLRepository{base: repository.NewBase(client)} }

func (r *SQLRepository) ListActiveExams(ctx context.Context, studentID int64) ([]ActiveExam, error) {
	if r.base == nil || !r.base.Enabled() {
		ex := seedExam()
		return []ActiveExam{{ExamID: ex.ID, Title: ex.Title, StartAt: ex.StartAt, EndAt: ex.EndAt, DurationMinutes: ex.DurationMinutes, TokenRequired: ex.TokenRequired, Status: ex.Status}}, nil
	}
	const query = `SELECT id, title, start_at, end_at, duration_minutes, token_required, status FROM exams WHERE status = ? ORDER BY start_at ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query, exams.StatusActive)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]ActiveExam, 0)
	for rows.Next() {
		var item ActiveExam
		if err := rows.Scan(&item.ExamID, &item.Title, &item.StartAt, &item.EndAt, &item.DurationMinutes, &item.TokenRequired, &item.Status); err != nil { return nil, err }
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) GetExam(ctx context.Context, examID int64) (*exams.Exam, error) {
	if r.base == nil || !r.base.Enabled() { ex := seedExam(); ex.ID = examID; return &ex, nil }
	const query = `SELECT id, exam_bank_id, title, exam_type_id, session_id, duration_minutes, start_at, end_at, token_required, show_result, status, created_at, updated_at FROM exams WHERE id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, examID)
	var item exams.Exam
	if err := row.Scan(&item.ID, &item.ExamBankID, &item.Title, &item.ExamTypeID, &item.SessionID, &item.DurationMinutes, &item.StartAt, &item.EndAt, &item.TokenRequired, &item.ShowResult, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrAttemptNotFound }
		return nil, err
	}
	return &item, nil
}

func (r *SQLRepository) ListQuestionsByExamBank(ctx context.Context, examBankID int64) ([]exambanks.Question, error) {
	if r.base == nil || !r.base.Enabled() { q := seedQuestion(); q.ExamBankID = examBankID; return []exambanks.Question{q}, nil }
	const query = `SELECT id, exam_bank_id, question_type, prompt, option_a, option_b, option_c, option_d, option_e, correct_answer, weight, attachment_id, randomize_options, explanation, created_at, updated_at FROM questions WHERE exam_bank_id = ? ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query, examBankID)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]exambanks.Question, 0)
	for rows.Next() {
		item, err := scanQuestion(rows)
		if err != nil { return nil, err }
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) GetOrCreateAttempt(ctx context.Context, examID, studentID int64, snapshot []AttemptQuestion) (*Attempt, error) {
	if existing, err := r.GetAttempt(ctx, examID, studentID); err == nil { return existing, nil }
	if r.base == nil || !r.base.Enabled() { attempt := seedAttempt(); attempt.ExamID = examID; attempt.StudentID = studentID; attempt.QuestionSnapshot = snapshot; return &attempt, nil }
	payload, err := json.Marshal(snapshot)
	if err != nil { return nil, err }
	now := time.Now().UTC()
	const query = `INSERT INTO exam_attempts (exam_id, student_id, status, started_at, question_snapshot, sync_status) VALUES (?, ?, ?, ?, ?, ?)`
	if _, err := r.base.Executor(nil).ExecContext(ctx, query, examID, studentID, AttemptStatusInProgress, now, payload, "synced"); err != nil { return nil, err }
	return r.GetAttempt(ctx, examID, studentID)
}

func (r *SQLRepository) GetAttempt(ctx context.Context, examID, studentID int64) (*Attempt, error) {
	if r.base == nil || !r.base.Enabled() { attempt := seedAttempt(); attempt.ExamID = examID; attempt.StudentID = studentID; return &attempt, nil }
	const query = `SELECT id, exam_id, student_id, status, started_at, submitted_at, finalized_at, question_snapshot, sync_status, created_at, updated_at FROM exam_attempts WHERE exam_id = ? AND student_id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, examID, studentID)
	var item Attempt
	var submittedAt, finalizedAt sql.NullTime
	var snapshotBytes []byte
	if err := row.Scan(&item.ID, &item.ExamID, &item.StudentID, &item.Status, &item.StartedAt, &submittedAt, &finalizedAt, &snapshotBytes, &item.SyncStatus, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrAttemptNotFound }
		return nil, err
	}
	if submittedAt.Valid { item.SubmittedAt = &submittedAt.Time }
	if finalizedAt.Valid { item.FinalizedAt = &finalizedAt.Time }
	if len(snapshotBytes) > 0 { _ = json.Unmarshal(snapshotBytes, &item.QuestionSnapshot) }
	return &item, nil
}

func (r *SQLRepository) UpsertAnswer(ctx context.Context, attemptID, questionID int64, input SaveAnswerInput) (*Answer, error) {
	if r.base == nil || !r.base.Enabled() {
		answer := seedAnswer(); answer.ExamAttemptID = attemptID; answer.QuestionID = questionID; answer.AnswerText = input.AnswerText; answer.AnswerOption = input.AnswerOption; now := time.Now().UTC(); answer.AnsweredAt = &now; return &answer, nil
	}
	now := time.Now().UTC()
	const query = `INSERT INTO student_answers (exam_attempt_id, question_id, answer_text, answer_option, is_doubtful, sync_status, answered_at) VALUES (?, ?, ?, ?, 0, 'synced', ?) ON DUPLICATE KEY UPDATE answer_text = VALUES(answer_text), answer_option = VALUES(answer_option), answered_at = VALUES(answered_at), updated_at = CURRENT_TIMESTAMP`
	if _, err := r.base.Executor(nil).ExecContext(ctx, query, attemptID, questionID, nullableString(input.AnswerText), nullableString(input.AnswerOption), now); err != nil { return nil, err }
	return r.getAnswer(ctx, attemptID, questionID)
}

func (r *SQLRepository) MarkDoubtful(ctx context.Context, attemptID, questionID int64, doubtful bool) (*Answer, error) {
	if r.base == nil || !r.base.Enabled() { answer := seedAnswer(); answer.ExamAttemptID = attemptID; answer.QuestionID = questionID; answer.IsDoubtful = doubtful; return &answer, nil }
	const query = `INSERT INTO student_answers (exam_attempt_id, question_id, is_doubtful, sync_status) VALUES (?, ?, ?, 'synced') ON DUPLICATE KEY UPDATE is_doubtful = VALUES(is_doubtful), updated_at = CURRENT_TIMESTAMP`
	if _, err := r.base.Executor(nil).ExecContext(ctx, query, attemptID, questionID, doubtful); err != nil { return nil, err }
	return r.getAnswer(ctx, attemptID, questionID)
}

func (r *SQLRepository) ListAnswers(ctx context.Context, attemptID int64) ([]Answer, error) {
	if r.base == nil || !r.base.Enabled() { return []Answer{seedAnswer()}, nil }
	const query = `SELECT id, exam_attempt_id, question_id, answer_text, answer_option, is_doubtful, sync_status, answered_at, created_at, updated_at FROM student_answers WHERE exam_attempt_id = ? ORDER BY id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query, attemptID)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Answer, 0)
	for rows.Next() {
		item, err := scanAnswer(rows)
		if err != nil { return nil, err }
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *SQLRepository) SubmitAttempt(ctx context.Context, attemptID int64) (*Attempt, error) {
	if r.base == nil || !r.base.Enabled() { attempt := seedAttempt(); now := time.Now().UTC(); attempt.SubmittedAt = &now; attempt.Status = AttemptStatusSubmitted; return &attempt, nil }
	now := time.Now().UTC()
	const query = `UPDATE exam_attempts SET status = CASE WHEN status = 'finalized' THEN status ELSE 'submitted' END, submitted_at = COALESCE(submitted_at, ?), updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	if _, err := r.base.Executor(nil).ExecContext(ctx, query, now, attemptID); err != nil { return nil, err }
	const querySelect = `SELECT id, exam_id, student_id, status, started_at, submitted_at, finalized_at, question_snapshot, sync_status, created_at, updated_at FROM exam_attempts WHERE id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, querySelect, attemptID)
	var item Attempt
	var submittedAt, finalizedAt sql.NullTime
	var snapshotBytes []byte
	if err := row.Scan(&item.ID, &item.ExamID, &item.StudentID, &item.Status, &item.StartedAt, &submittedAt, &finalizedAt, &snapshotBytes, &item.SyncStatus, &item.CreatedAt, &item.UpdatedAt); err != nil { return nil, err }
	if submittedAt.Valid { item.SubmittedAt = &submittedAt.Time }
	if finalizedAt.Valid { item.FinalizedAt = &finalizedAt.Time }
	if len(snapshotBytes) > 0 { _ = json.Unmarshal(snapshotBytes, &item.QuestionSnapshot) }
	return &item, nil
}

func (r *SQLRepository) getAnswer(ctx context.Context, attemptID, questionID int64) (*Answer, error) {
	const query = `SELECT id, exam_attempt_id, question_id, answer_text, answer_option, is_doubtful, sync_status, answered_at, created_at, updated_at FROM student_answers WHERE exam_attempt_id = ? AND question_id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, attemptID, questionID)
	return scanAnswer(row)
}

func scanQuestion(scanner interface{ Scan(dest ...interface{}) error }) (*exambanks.Question, error) {
	var item exambanks.Question
	var optionA, optionB, optionC, optionD, optionE, correctAnswer, explanation sql.NullString
	var weight sql.NullFloat64
	var attachmentID sql.NullInt64
	if err := scanner.Scan(&item.ID, &item.ExamBankID, &item.QuestionType, &item.Prompt, &optionA, &optionB, &optionC, &optionD, &optionE, &correctAnswer, &weight, &attachmentID, &item.RandomizeOptions, &explanation, &item.CreatedAt, &item.UpdatedAt); err != nil { return nil, err }
	item.OptionA = optionA.String; item.OptionB = optionB.String; item.OptionC = optionC.String; item.OptionD = optionD.String; item.OptionE = optionE.String; item.CorrectAnswer = correctAnswer.String; item.Weight = weight.Float64; item.Explanation = explanation.String
	if attachmentID.Valid { item.AttachmentID = &attachmentID.Int64 }
	return &item, nil
}

func scanAnswer(scanner interface{ Scan(dest ...interface{}) error }) (*Answer, error) {
	var item Answer
	var answerText, answerOption sql.NullString
	var answeredAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.ExamAttemptID, &item.QuestionID, &answerText, &answerOption, &item.IsDoubtful, &item.SyncStatus, &answeredAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrQuestionNotFound }
		return nil, err
	}
	item.AnswerText = answerText.String
	item.AnswerOption = answerOption.String
	if answeredAt.Valid { item.AnsweredAt = &answeredAt.Time }
	return &item, nil
}

func nullableString(value string) sql.NullString { if value == "" { return sql.NullString{} }; return sql.NullString{String: value, Valid: true} }

func (r *SQLRepository) ListParticipantStatuses(ctx context.Context, examID int64) ([]ParticipantStatus, error) {
	if r.base == nil || !r.base.Enabled() {
		started := seedAttempt().StartedAt
		return []ParticipantStatus{{StudentID: 1, StudentName: "Siswa Demo", StudentNumber: "2024001", AttemptStatus: AttemptStatusInProgress, AnsweredCount: 1, TotalQuestions: 1, StartedAt: &started}}, nil
	}
	// Ambil semua attempt untuk exam ini, join ke students untuk nama dan NIS.
	// answered_count dihitung dari student_answers yang answer_text/option tidak kosong.
	const query = `
SELECT
    s.id,
    s.full_name,
    s.student_number,
    ea.status,
    JSON_LENGTH(ea.question_snapshot) AS total_questions,
    COUNT(sa.id) AS answered_count,
    ea.started_at,
    ea.submitted_at,
    MAX(sa.updated_at) AS last_activity_at
FROM exam_attempts ea
JOIN students s ON s.id = ea.student_id
LEFT JOIN student_answers sa
    ON sa.exam_attempt_id = ea.id
    AND (sa.answer_option != '' OR sa.answer_text != '')
WHERE ea.exam_id = ?
GROUP BY ea.id, s.id, s.full_name, s.student_number, ea.status, ea.question_snapshot, ea.started_at, ea.submitted_at
ORDER BY s.full_name ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query, examID)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]ParticipantStatus, 0)
	for rows.Next() {
		var item ParticipantStatus
		var submittedAt, lastActivityAt sql.NullTime
		var startedAt sql.NullTime
		if err := rows.Scan(&item.StudentID, &item.StudentName, &item.StudentNumber, &item.AttemptStatus, &item.TotalQuestions, &item.AnsweredCount, &startedAt, &submittedAt, &lastActivityAt); err != nil { return nil, err }
		if startedAt.Valid { item.StartedAt = &startedAt.Time }
		if submittedAt.Valid { item.SubmittedAt = &submittedAt.Time }
		if lastActivityAt.Valid { item.LastActivityAt = &lastActivityAt.Time }
		items = append(items, item)
	}
	return items, rows.Err()
}

func seedExam() exams.Exam { start := time.Date(2026, 3, 10, 7, 0, 0, 0, time.UTC); end := time.Date(2026, 3, 10, 8, 30, 0, 0, time.UTC); return exams.Exam{ID: 1, ExamBankID: 1, Title: "UTS Matematika Semester Genap", DurationMinutes: 90, StartAt: start, EndAt: end, TokenRequired: true, Status: exams.StatusActive} }
func seedQuestion() exambanks.Question { return exambanks.Question{ID: 1, ExamBankID: 1, QuestionType: "multiple_choice", Prompt: "Berapakah 2 + 2?", OptionA: "2", OptionB: "3", OptionC: "4", OptionD: "5", CorrectAnswer: "C", RandomizeOptions: true} }
func seedAttempt() Attempt { return Attempt{ID: 1, ExamID: 1, StudentID: 1, Status: AttemptStatusInProgress, StartedAt: time.Date(2026, 3, 10, 7, 0, 0, 0, time.UTC), QuestionSnapshot: []AttemptQuestion{{QuestionID: 1, QuestionType: "multiple_choice", Prompt: "Berapakah 2 + 2?", OptionA: "2", OptionB: "3", OptionC: "4", OptionD: "5", RandomizeOptions: true}}, SyncStatus: "synced"} }
func seedAnswer() Answer { now := time.Date(2026, 3, 10, 7, 5, 0, 0, time.UTC); return Answer{ID: 1, ExamAttemptID: 1, QuestionID: 1, AnswerOption: "C", IsDoubtful: false, SyncStatus: "synced", AnsweredAt: &now} }