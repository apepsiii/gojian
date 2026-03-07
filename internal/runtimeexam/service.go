package runtimeexam

import (
	"context"
	"errors"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"cbt_apep/internal/audit"
	"cbt_apep/internal/exambanks"
	"cbt_apep/internal/exams"
)

var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	repository Repository
	audit      *audit.Service
}

func NewService(repository Repository, auditService *audit.Service) *Service { return &Service{repository: repository, audit: auditService} }

func (s *Service) ListActiveExams(ctx context.Context, studentID int64) ([]ActiveExam, error) {
	if studentID <= 0 { return nil, ErrInvalidInput }
	return s.repository.ListActiveExams(ctx, studentID)
}

func (s *Service) GetParticipantStatuses(ctx context.Context, examID int64) ([]ParticipantStatus, error) {
	if examID <= 0 { return nil, ErrInvalidInput }
	return s.repository.ListParticipantStatuses(ctx, examID)
}

func (s *Service) StartOrResume(ctx context.Context, actorID *int64, requestID string, studentID, examID int64) (*Attempt, error) {
	if studentID <= 0 || examID <= 0 { return nil, ErrInvalidInput }
	exam, err := s.repository.GetExam(ctx, examID)
	if err != nil { return nil, err }
	if exam.Status != exams.StatusActive { return nil, ErrInvalidInput }
	questions, err := s.repository.ListQuestionsByExamBank(ctx, exam.ExamBankID)
	if err != nil { return nil, err }
	if len(questions) == 0 { return nil, ErrInvalidInput }

	// Acak urutan soal (Fisher-Yates) menggunakan seed unik per siswa+exam+waktu.
	// Snapshot yang sudah tersimpan (resume) tidak diubah — hanya saat GetOrCreateAttempt
	// akan menyimpan snapshot baru.
	rng := rand.New(rand.NewSource(time.Now().UnixNano() ^ (studentID*31 + examID)))
	shuffledQuestions := shuffleQuestions(questions, rng)

	snapshot := make([]AttemptQuestion, 0, len(shuffledQuestions))
	for _, q := range shuffledQuestions {
		aq := AttemptQuestion{
			QuestionID:       q.ID,
			QuestionType:     q.QuestionType,
			Prompt:           q.Prompt,
			OptionA:          q.OptionA,
			OptionB:          q.OptionB,
			OptionC:          q.OptionC,
			OptionD:          q.OptionD,
			OptionE:          q.OptionE,
			RandomizeOptions: q.RandomizeOptions,
		}
		if q.RandomizeOptions {
			aq.OptionOrder, aq.OptionMap = shuffleOptions(q, rng)
		}
		snapshot = append(snapshot, aq)
	}

	attempt, err := s.repository.GetOrCreateAttempt(ctx, examID, studentID, snapshot)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "student", ActorID: actorID, EventName: "exam_attempt.started", EntityType: "exam_attempts", EntityID: &attempt.ID, RequestID: requestID}, map[string]interface{}{"exam_id": examID, "student_id": studentID, "status": attempt.Status}) }
	return attempt, nil
}

func (s *Service) ListQuestions(ctx context.Context, studentID, examID int64) ([]map[string]interface{}, error) {
	attempt, err := s.repository.GetAttempt(ctx, examID, studentID)
	if err != nil { return nil, err }
	answers, err := s.repository.ListAnswers(ctx, attempt.ID)
	if err != nil { return nil, err }
	answerByQuestion := make(map[int64]Answer)
	for _, ans := range answers { answerByQuestion[ans.QuestionID] = ans }
	items := make([]map[string]interface{}, 0, len(attempt.QuestionSnapshot))
	for index, q := range attempt.QuestionSnapshot {
		ans, ok := answerByQuestion[q.QuestionID]
		items = append(items, map[string]interface{}{"number": index + 1, "question_id": q.QuestionID, "question_type": q.QuestionType, "is_answered": ok && (ans.AnswerOption != "" || ans.AnswerText != ""), "is_doubtful": ok && ans.IsDoubtful})
	}
	return items, nil
}

func (s *Service) GetQuestion(ctx context.Context, studentID, examID, questionID int64) (*AttemptQuestion, error) {
	attempt, err := s.repository.GetAttempt(ctx, examID, studentID)
	if err != nil { return nil, err }
	for _, q := range attempt.QuestionSnapshot {
		if q.QuestionID == questionID { copyQ := q; return &copyQ, nil }
	}
	return nil, ErrQuestionNotFound
}

func (s *Service) SaveAnswer(ctx context.Context, actorID *int64, requestID string, studentID, examID, questionID int64, input SaveAnswerInput) (*Answer, error) {
	attempt, err := s.repository.GetAttempt(ctx, examID, studentID)
	if err != nil { return nil, err }
	if attempt.Status != AttemptStatusInProgress { return nil, ErrInvalidInput }
	if _, err := s.GetQuestion(ctx, studentID, examID, questionID); err != nil { return nil, err }
	input.AnswerText = strings.TrimSpace(input.AnswerText)
	input.AnswerOption = strings.TrimSpace(strings.ToUpper(input.AnswerOption))
	if input.AnswerText == "" && input.AnswerOption == "" { return nil, ErrInvalidInput }
	answer, err := s.repository.UpsertAnswer(ctx, attempt.ID, questionID, input)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "student", ActorID: actorID, EventName: "student_answer.saved", EntityType: "student_answers", EntityID: &answer.ID, RequestID: requestID}, map[string]interface{}{"exam_id": examID, "question_id": questionID}) }
	return answer, nil
}

func (s *Service) MarkDoubtful(ctx context.Context, actorID *int64, requestID string, studentID, examID, questionID int64, doubtful bool) (*Answer, error) {
	attempt, err := s.repository.GetAttempt(ctx, examID, studentID)
	if err != nil { return nil, err }
	if attempt.Status != AttemptStatusInProgress { return nil, ErrInvalidInput }
	if _, err := s.GetQuestion(ctx, studentID, examID, questionID); err != nil { return nil, err }
	answer, err := s.repository.MarkDoubtful(ctx, attempt.ID, questionID, doubtful)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "student", ActorID: actorID, EventName: "student_answer.doubtful_changed", EntityType: "student_answers", EntityID: &answer.ID, RequestID: requestID}, map[string]interface{}{"exam_id": examID, "question_id": questionID, "is_doubtful": doubtful}) }
	return answer, nil
}

func (s *Service) Submit(ctx context.Context, actorID *int64, requestID string, studentID, examID int64) (*Attempt, error) {
	attempt, err := s.repository.GetAttempt(ctx, examID, studentID)
	if err != nil { return nil, err }
	if attempt.Status == AttemptStatusSubmitted || attempt.Status == AttemptStatusFinalized { return attempt, nil }
	updated, err := s.repository.SubmitAttempt(ctx, attempt.ID)
	if err != nil { return nil, err }
	if s.audit != nil { _ = s.audit.Log(ctx, audit.Entry{ActorType: "student", ActorID: actorID, EventName: "exam_attempt.submitted", EntityType: "exam_attempts", EntityID: &updated.ID, RequestID: requestID}, map[string]interface{}{"exam_id": examID, "status": updated.Status}) }
	return updated, nil
}

func (s *Service) RecoveryState(ctx context.Context, studentID, examID int64) (*RecoveryState, error) {
	if studentID <= 0 || examID <= 0 { return nil, ErrInvalidInput }
	exam, err := s.repository.GetExam(ctx, examID)
	if err != nil { return nil, err }
	attempt, err := s.repository.GetAttempt(ctx, examID, studentID)
	if err != nil { return nil, err }
	answers, err := s.repository.ListAnswers(ctx, attempt.ID)
	if err != nil { return nil, err }
	return &RecoveryState{
		Exam: ActiveExam{ExamID: exam.ID, Title: exam.Title, StartAt: exam.StartAt, EndAt: exam.EndAt, DurationMinutes: exam.DurationMinutes, TokenRequired: exam.TokenRequired, Status: exam.Status},
		Attempt: *attempt,
		Questions: attempt.QuestionSnapshot,
		Answers: answers,
		SubmitStatus: map[string]any{"is_submitted": attempt.Status == AttemptStatusSubmitted || attempt.Status == AttemptStatusFinalized, "submitted_at": attempt.SubmittedAt},
	}, nil
}

func (s *Service) Sync(ctx context.Context, actorID *int64, requestID string, studentID, examID int64, req SyncRequest) (*SyncResult, error) {
	if studentID <= 0 || examID <= 0 || req.AttemptID <= 0 { return nil, ErrInvalidInput }
	attempt, err := s.repository.GetAttempt(ctx, examID, studentID)
	if err != nil { return nil, err }
	if attempt.ID != req.AttemptID { return nil, ErrInvalidInput }
	if attempt.Status == AttemptStatusSubmitted || attempt.Status == AttemptStatusFinalized {
		answers, _ := s.repository.ListAnswers(ctx, attempt.ID)
		return buildSyncResult(attempt, answers), nil
	}
	for _, item := range req.Answers {
		if _, err := s.GetQuestion(ctx, studentID, examID, item.QuestionID); err != nil { return nil, err }
		answer, err := s.repository.UpsertAnswer(ctx, attempt.ID, item.QuestionID, SaveAnswerInput{AnswerText: item.AnswerText, AnswerOption: item.AnswerOption})
		if err != nil { return nil, err }
		if item.IsDoubtful != answer.IsDoubtful {
			if _, err := s.repository.MarkDoubtful(ctx, attempt.ID, item.QuestionID, item.IsDoubtful); err != nil { return nil, err }
		}
	}
	if req.SubmitRequest {
		attempt, err = s.Submit(ctx, actorID, requestID, studentID, examID)
		if err != nil { return nil, err }
	} else {
		attempt, err = s.repository.GetAttempt(ctx, examID, studentID)
		if err != nil { return nil, err }
	}
	answers, err := s.repository.ListAnswers(ctx, attempt.ID)
	if err != nil { return nil, err }
	if s.audit != nil {
		_ = s.audit.Log(ctx, audit.Entry{ActorType: "student", ActorID: actorID, EventName: "exam_attempt.synced", EntityType: "exam_attempts", EntityID: &attempt.ID, RequestID: requestID}, map[string]interface{}{"exam_id": examID, "answer_count": len(req.Answers), "submit_request": req.SubmitRequest, "synced_at": time.Now().UTC()})
	}
	return buildSyncResult(attempt, answers), nil
}

func buildSyncResult(attempt *Attempt, answers []Answer) *SyncResult {
	items := make([]map[string]any, 0, len(answers))
	for _, answer := range answers {
		items = append(items, map[string]any{"question_id": answer.QuestionID, "sync_status": answer.SyncStatus, "answered_at": answer.AnsweredAt, "is_doubtful": answer.IsDoubtful})
	}
	return &SyncResult{AttemptID: attempt.ID, SyncStatus: attempt.SyncStatus, Answers: items, SubmitStatus: map[string]any{"is_submitted": attempt.Status == AttemptStatusSubmitted || attempt.Status == AttemptStatusFinalized, "submitted_at": attempt.SubmittedAt}}
}

// newRng membuat *rand.Rand baru dengan seed yang diberikan.
// Diekspor sebagai helper internal agar dapat dipakai oleh test.
func newRng(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }

// shuffleQuestions mengacak urutan soal menggunakan Fisher-Yates.
// Menerima rng agar deterministik dalam test.
func shuffleQuestions(questions []exambanks.Question, rng *rand.Rand) []exambanks.Question {
	result := make([]exambanks.Question, len(questions))
	copy(result, questions)
	for i := len(result) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		result[i], result[j] = result[j], result[i]
	}
	return result
}

// shuffleOptions mengacak urutan opsi A/B/C/D(/E) untuk satu soal.
// Mengembalikan:
//   - optionOrder: slice kunci asli dalam urutan tampilan (e.g. ["C","A","D","B"])
//   - optionMap: map dari kunci tampilan ("0","1",...) ke kunci asli ("A","B",...)
//     sehingga dapat diaudit kembali tanpa kehilangan informasi jawaban benar.
func shuffleOptions(q exambanks.Question, rng *rand.Rand) (optionOrder []string, optionMap map[string]string) {
	type kv struct{ key, val string }
	pairs := []kv{}
	if q.OptionA != "" { pairs = append(pairs, kv{"A", q.OptionA}) }
	if q.OptionB != "" { pairs = append(pairs, kv{"B", q.OptionB}) }
	if q.OptionC != "" { pairs = append(pairs, kv{"C", q.OptionC}) }
	if q.OptionD != "" { pairs = append(pairs, kv{"D", q.OptionD}) }
	if q.OptionE != "" { pairs = append(pairs, kv{"E", q.OptionE}) }

	for i := len(pairs) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		pairs[i], pairs[j] = pairs[j], pairs[i]
	}

	optionOrder = make([]string, len(pairs))
	optionMap = make(map[string]string, len(pairs))
	for i, p := range pairs {
		optionOrder[i] = p.key
		optionMap[strconv.Itoa(i)] = p.key
	}
	return optionOrder, optionMap
}