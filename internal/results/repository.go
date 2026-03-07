package results

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"cbt_apep/internal/db"
	"cbt_apep/internal/exambanks"
	"cbt_apep/internal/exams"
	"cbt_apep/internal/repository"
	"cbt_apep/internal/runtimeexam"
)

var ErrNotFound = errors.New("result not found")

type AttemptContext struct {
	Attempt   runtimeexam.Attempt
	Exam      exams.Exam
	Answers   []runtimeexam.Answer
	Questions []exambanks.Question
}

type Repository interface {
	GetAttemptContext(ctx context.Context, examID, studentID int64) (*AttemptContext, error)
	UpsertResult(ctx context.Context, attemptID int64, objectiveScore, essayScore, finalScore float64, publishedAt *time.Time) (*ExamResult, error)
	UpdateEssayScore(ctx context.Context, attemptID int64, essayScore, finalScore float64) (*ExamResult, error)
	GetResultByAttemptID(ctx context.Context, attemptID int64) (*ExamResult, error)
	ListResultsByExamID(ctx context.Context, examID int64) ([]ScoreSummary, error)
}

type SQLRepository struct { base *repository.Base }

func NewRepository(client *db.Client) *SQLRepository { return &SQLRepository{base: repository.NewBase(client)} }

func (r *SQLRepository) GetAttemptContext(ctx context.Context, examID, studentID int64) (*AttemptContext, error) {
	if r.base == nil || !r.base.Enabled() {
		attempt := runtimeexam.Attempt{ID: 1, ExamID: examID, StudentID: studentID, Status: runtimeexam.AttemptStatusSubmitted, SyncStatus: "synced"}
		exam := exams.Exam{ID: examID, ExamBankID: 1, Title: "UTS", ShowResult: true}
		answers := []runtimeexam.Answer{{ID: 1, ExamAttemptID: 1, QuestionID: 1, AnswerOption: "C"}}
		questions := []exambanks.Question{{ID: 1, ExamBankID: 1, QuestionType: "multiple_choice", CorrectAnswer: "C", Weight: 1}}
		return &AttemptContext{Attempt: attempt, Exam: exam, Answers: answers, Questions: questions}, nil
	}
	const attemptQuery = `SELECT id, exam_id, student_id, status, started_at, submitted_at, finalized_at, question_snapshot, sync_status, created_at, updated_at FROM exam_attempts WHERE exam_id = ? AND student_id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, attemptQuery, examID, studentID)
	var attempt runtimeexam.Attempt
	var submittedAt, finalizedAt sql.NullTime
	var snapshotBytes []byte
	if err := row.Scan(&attempt.ID, &attempt.ExamID, &attempt.StudentID, &attempt.Status, &attempt.StartedAt, &submittedAt, &finalizedAt, &snapshotBytes, &attempt.SyncStatus, &attempt.CreatedAt, &attempt.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrNotFound }
		return nil, err
	}
	if submittedAt.Valid { attempt.SubmittedAt = &submittedAt.Time }
	if finalizedAt.Valid { attempt.FinalizedAt = &finalizedAt.Time }
	const examQuery = `SELECT id, exam_bank_id, title, exam_type_id, session_id, duration_minutes, start_at, end_at, token_required, show_result, status, created_at, updated_at FROM exams WHERE id = ? LIMIT 1`
	examRow := r.base.Executor(nil).QueryRowContext(ctx, examQuery, examID)
	var exam exams.Exam
	if err := examRow.Scan(&exam.ID, &exam.ExamBankID, &exam.Title, &exam.ExamTypeID, &exam.SessionID, &exam.DurationMinutes, &exam.StartAt, &exam.EndAt, &exam.TokenRequired, &exam.ShowResult, &exam.Status, &exam.CreatedAt, &exam.UpdatedAt); err != nil { return nil, err }
	const answerQuery = `SELECT id, exam_attempt_id, question_id, answer_text, answer_option, is_doubtful, sync_status, answered_at, created_at, updated_at FROM student_answers WHERE exam_attempt_id = ? ORDER BY id ASC`
	answerRows, err := r.base.Executor(nil).QueryContext(ctx, answerQuery, attempt.ID)
	if err != nil { return nil, err }
	defer answerRows.Close()
	answers := make([]runtimeexam.Answer, 0)
	for answerRows.Next() {
		var item runtimeexam.Answer
		var answerText, answerOption sql.NullString
		var answeredAt sql.NullTime
		if err := answerRows.Scan(&item.ID, &item.ExamAttemptID, &item.QuestionID, &answerText, &answerOption, &item.IsDoubtful, &item.SyncStatus, &answeredAt, &item.CreatedAt, &item.UpdatedAt); err != nil { return nil, err }
		item.AnswerText = answerText.String
		item.AnswerOption = answerOption.String
		if answeredAt.Valid { item.AnsweredAt = &answeredAt.Time }
		answers = append(answers, item)
	}
	const questionQuery = `SELECT id, exam_bank_id, question_type, prompt, option_a, option_b, option_c, option_d, option_e, correct_answer, weight, attachment_id, randomize_options, explanation, created_at, updated_at FROM questions WHERE exam_bank_id = ? ORDER BY id ASC`
	questionRows, err := r.base.Executor(nil).QueryContext(ctx, questionQuery, exam.ExamBankID)
	if err != nil { return nil, err }
	defer questionRows.Close()
	questions := make([]exambanks.Question, 0)
	for questionRows.Next() {
		var item exambanks.Question
		var optionA, optionB, optionC, optionD, optionE, correctAnswer, explanation sql.NullString
		var weight sql.NullFloat64
		var attachmentID sql.NullInt64
		if err := questionRows.Scan(&item.ID, &item.ExamBankID, &item.QuestionType, &item.Prompt, &optionA, &optionB, &optionC, &optionD, &optionE, &correctAnswer, &weight, &attachmentID, &item.RandomizeOptions, &explanation, &item.CreatedAt, &item.UpdatedAt); err != nil { return nil, err }
		item.OptionA = optionA.String; item.OptionB = optionB.String; item.OptionC = optionC.String; item.OptionD = optionD.String; item.OptionE = optionE.String; item.CorrectAnswer = correctAnswer.String; item.Weight = weight.Float64; item.Explanation = explanation.String
		if attachmentID.Valid { item.AttachmentID = &attachmentID.Int64 }
		questions = append(questions, item)
	}
	return &AttemptContext{Attempt: attempt, Exam: exam, Answers: answers, Questions: questions}, nil
}

func (r *SQLRepository) UpsertResult(ctx context.Context, attemptID int64, objectiveScore, essayScore, finalScore float64, publishedAt *time.Time) (*ExamResult, error) {
	if r.base == nil || !r.base.Enabled() { return &ExamResult{ID: 1, ExamAttemptID: attemptID, ObjectiveScore: objectiveScore, EssayScore: essayScore, FinalScore: finalScore, PublishedAt: publishedAt}, nil }
	const query = `INSERT INTO exam_results (exam_attempt_id, objective_score, essay_score, final_score, published_at) VALUES (?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE objective_score = VALUES(objective_score), essay_score = VALUES(essay_score), final_score = VALUES(final_score), published_at = VALUES(published_at), updated_at = CURRENT_TIMESTAMP`
	if _, err := r.base.Executor(nil).ExecContext(ctx, query, attemptID, objectiveScore, essayScore, finalScore, publishedAt); err != nil { return nil, err }
	return r.GetResultByAttemptID(ctx, attemptID)
}

func (r *SQLRepository) UpdateEssayScore(ctx context.Context, attemptID int64, essayScore, finalScore float64) (*ExamResult, error) {
	if r.base == nil || !r.base.Enabled() {
		now := time.Now().UTC()
		return &ExamResult{ID: 1, ExamAttemptID: attemptID, EssayScore: essayScore, FinalScore: finalScore, PublishedAt: &now}, nil
	}
	const query = `UPDATE exam_results SET essay_score = ?, final_score = ?, updated_at = CURRENT_TIMESTAMP WHERE exam_attempt_id = ?`
	res, err := r.base.Executor(nil).ExecContext(ctx, query, essayScore, finalScore, attemptID)
	if err != nil { return nil, err }
	rows, err := res.RowsAffected()
	if err != nil { return nil, err }
	if rows == 0 { return nil, ErrNotFound }
	return r.GetResultByAttemptID(ctx, attemptID)
}

func (r *SQLRepository) GetResultByAttemptID(ctx context.Context, attemptID int64) (*ExamResult, error) {
	if r.base == nil || !r.base.Enabled() { now := time.Now().UTC(); return &ExamResult{ID: 1, ExamAttemptID: attemptID, ObjectiveScore: 100, FinalScore: 100, PublishedAt: &now}, nil }
	const query = `SELECT id, exam_attempt_id, objective_score, essay_score, final_score, published_at, created_at, updated_at FROM exam_results WHERE exam_attempt_id = ? LIMIT 1`
	row := r.base.Executor(nil).QueryRowContext(ctx, query, attemptID)
	var item ExamResult
	var objective, essay, final sql.NullFloat64
	var published sql.NullTime
	if err := row.Scan(&item.ID, &item.ExamAttemptID, &objective, &essay, &final, &published, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return nil, ErrNotFound }
		return nil, err
	}
	item.ObjectiveScore = objective.Float64
	item.EssayScore = essay.Float64
	item.FinalScore = final.Float64
	if published.Valid { item.PublishedAt = &published.Time }
	return &item, nil
}

func (r *SQLRepository) ListResultsByExamID(ctx context.Context, examID int64) ([]ScoreSummary, error) {
	if r.base == nil || !r.base.Enabled() { return []ScoreSummary{{ExamID: examID, AttemptID: 1, StudentID: 1, ObjectiveScore: 100, FinalScore: 100, Published: true}}, nil }
	const query = `SELECT ea.exam_id, ea.id, ea.student_id, er.objective_score, er.essay_score, er.final_score, er.published_at FROM exam_attempts ea JOIN exam_results er ON er.exam_attempt_id = ea.id WHERE ea.exam_id = ? ORDER BY ea.id ASC`
	rows, err := r.base.Executor(nil).QueryContext(ctx, query, examID)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]ScoreSummary, 0)
	for rows.Next() {
		var item ScoreSummary
		var objective, essay, final sql.NullFloat64
		var published sql.NullTime
		if err := rows.Scan(&item.ExamID, &item.AttemptID, &item.StudentID, &objective, &essay, &final, &published); err != nil { return nil, err }
		item.ObjectiveScore = objective.Float64
		item.EssayScore = essay.Float64
		item.FinalScore = final.Float64
		item.Published = published.Valid
		if published.Valid { item.PublishedAt = &published.Time }
		items = append(items, item)
	}
	return items, rows.Err()
}