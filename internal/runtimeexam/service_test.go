package runtimeexam

import (
	"context"
	"errors"
	"testing"

	"cbt_apep/internal/exambanks"
	"cbt_apep/internal/exams"
)

type stubRepository struct{}

func (stubRepository) ListActiveExams(ctx context.Context, studentID int64) ([]ActiveExam, error) {
	return []ActiveExam{{ExamID: 1, Title: "UTS", Status: exams.StatusActive}}, nil
}
func (stubRepository) GetExam(ctx context.Context, examID int64) (*exams.Exam, error) {
	ex := seedExam(); ex.ID = examID; return &ex, nil
}
func (stubRepository) ListQuestionsByExamBank(ctx context.Context, examBankID int64) ([]exambanks.Question, error) {
	q := seedQuestion(); q.ExamBankID = examBankID; return []exambanks.Question{q}, nil
}
func (stubRepository) GetOrCreateAttempt(ctx context.Context, examID, studentID int64, snapshot []AttemptQuestion) (*Attempt, error) {
	attempt := seedAttempt(); attempt.ExamID = examID; attempt.StudentID = studentID; attempt.QuestionSnapshot = snapshot; return &attempt, nil
}
func (stubRepository) GetAttempt(ctx context.Context, examID, studentID int64) (*Attempt, error) {
	attempt := seedAttempt(); attempt.ExamID = examID; attempt.StudentID = studentID; return &attempt, nil
}
func (stubRepository) UpsertAnswer(ctx context.Context, attemptID, questionID int64, input SaveAnswerInput) (*Answer, error) {
	answer := seedAnswer(); answer.ExamAttemptID = attemptID; answer.QuestionID = questionID; answer.AnswerOption = input.AnswerOption; answer.AnswerText = input.AnswerText; return &answer, nil
}
func (stubRepository) MarkDoubtful(ctx context.Context, attemptID, questionID int64, doubtful bool) (*Answer, error) {
	answer := seedAnswer(); answer.ExamAttemptID = attemptID; answer.QuestionID = questionID; answer.IsDoubtful = doubtful; return &answer, nil
}
func (stubRepository) ListAnswers(ctx context.Context, attemptID int64) ([]Answer, error) { return []Answer{seedAnswer()}, nil }
func (stubRepository) SubmitAttempt(ctx context.Context, attemptID int64) (*Attempt, error) {
	attempt := seedAttempt(); attempt.ID = attemptID; attempt.Status = AttemptStatusSubmitted; return &attempt, nil
}
func (stubRepository) ListParticipantStatuses(ctx context.Context, examID int64) ([]ParticipantStatus, error) {
	started := seedAttempt().StartedAt
	return []ParticipantStatus{
		{StudentID: 1, StudentName: "Budi Santoso", StudentNumber: "2024001", AttemptStatus: AttemptStatusInProgress, AnsweredCount: 3, TotalQuestions: 5, StartedAt: &started},
		{StudentID: 2, StudentName: "Ani Rahayu", StudentNumber: "2024002", AttemptStatus: AttemptStatusSubmitted, AnsweredCount: 5, TotalQuestions: 5, StartedAt: &started},
	}, nil
}

func TestStartOrResumeCreatesSnapshot(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	attempt, err := service.StartOrResume(context.Background(), &actorID, "req-1", 1, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(attempt.QuestionSnapshot) != 1 {
		t.Fatalf("expected 1 question snapshot, got %d", len(attempt.QuestionSnapshot))
	}
}

func TestSubmitIdempotent(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	attempt, err := service.Submit(context.Background(), &actorID, "req-1", 1, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if attempt.Status != AttemptStatusSubmitted {
		t.Fatalf("expected submitted status, got %s", attempt.Status)
	}
}

func TestRecoveryStateReturnsAttemptAndAnswers(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	state, err := service.RecoveryState(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if state.Attempt.ID == 0 || len(state.Questions) == 0 {
		t.Fatal("expected populated recovery state")
	}
}

func TestSyncReturnsSyncedResult(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	result, err := service.Sync(context.Background(), &actorID, "req-1", 1, 1, SyncRequest{AttemptID: 1, Answers: []SyncAnswerItem{{QuestionID: 1, AnswerOption: "C", IsDoubtful: true}}})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.AttemptID != 1 {
		t.Fatalf("expected attempt id 1, got %d", result.AttemptID)
	}
}

// ── N3: unit test coverage ──────────────────────────────────────────────────

func TestListActiveExamsReturnsResults(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	items, err := service.ListActiveExams(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 active exam, got %d", len(items))
	}
}

func TestListActiveExamsRejectsZeroStudentID(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	_, err := service.ListActiveExams(context.Background(), 0)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestSaveAnswerNormalizesOptionToUppercase(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	answer, err := service.SaveAnswer(context.Background(), &actorID, "req-1", 1, 1, 1, SaveAnswerInput{AnswerOption: "c"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if answer.AnswerOption != "C" {
		t.Fatalf("expected uppercase 'C', got %q", answer.AnswerOption)
	}
}

func TestSaveAnswerTrimsAnswerText(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	answer, err := service.SaveAnswer(context.Background(), &actorID, "req-1", 1, 1, 1, SaveAnswerInput{AnswerText: "  jawaban esai  "})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if answer.AnswerText != "jawaban esai" {
		t.Fatalf("expected trimmed answer text, got %q", answer.AnswerText)
	}
}

func TestMarkDoubtfulSetsFlag(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	answer, err := service.MarkDoubtful(context.Background(), &actorID, "req-1", 1, 1, 1, true)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !answer.IsDoubtful {
		t.Fatal("expected IsDoubtful to be true")
	}
}

func TestGetQuestionReturnsFromSnapshot(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	q, err := service.GetQuestion(context.Background(), 1, 1, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if q.QuestionID != 1 {
		t.Fatalf("expected question_id 1, got %d", q.QuestionID)
	}
}

func TestGetQuestionReturnsErrWhenNotInSnapshot(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	_, err := service.GetQuestion(context.Background(), 1, 1, 999)
	if !errors.Is(err, ErrQuestionNotFound) {
		t.Fatalf("expected ErrQuestionNotFound, got %v", err)
	}
}

func TestListQuestionsReturnsNumberedItems(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	items, err := service.ListQuestions(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected at least one question item")
	}
	if items[0]["number"] != 1 {
		t.Fatalf("expected number 1, got %v", items[0]["number"])
	}
}

// ── N6: edge-case tests ─────────────────────────────────────────────────────

func TestSubmitIdempotentAlreadySubmitted(t *testing.T) {
	// stub that returns an already-submitted attempt
	service := NewService(submittedAttemptStub{}, nil)
	actorID := int64(1)
	attempt, err := service.Submit(context.Background(), &actorID, "req-1", 1, 1)
	if err != nil {
		t.Fatalf("expected no error on double submit, got %v", err)
	}
	if attempt.Status != AttemptStatusSubmitted {
		t.Fatalf("expected submitted status, got %s", attempt.Status)
	}
}

func TestSaveAnswerRejectedWhenAttemptSubmitted(t *testing.T) {
	service := NewService(submittedAttemptStub{}, nil)
	actorID := int64(1)
	_, err := service.SaveAnswer(context.Background(), &actorID, "req-1", 1, 1, 1, SaveAnswerInput{AnswerOption: "C"})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput when attempt is submitted, got %v", err)
	}
}

func TestMarkDoubtfulRejectedWhenAttemptSubmitted(t *testing.T) {
	service := NewService(submittedAttemptStub{}, nil)
	actorID := int64(1)
	_, err := service.MarkDoubtful(context.Background(), &actorID, "req-1", 1, 1, 1, true)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput when attempt is submitted, got %v", err)
	}
}

func TestSaveAnswerRejectsEmptyInput(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	_, err := service.SaveAnswer(context.Background(), &actorID, "req-1", 1, 1, 1, SaveAnswerInput{AnswerOption: "", AnswerText: "   "})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty answer, got %v", err)
	}
}

func TestSaveAnswerRejectsQuestionNotInSnapshot(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	_, err := service.SaveAnswer(context.Background(), &actorID, "req-1", 1, 1, 999, SaveAnswerInput{AnswerOption: "A"})
	if !errors.Is(err, ErrQuestionNotFound) {
		t.Fatalf("expected ErrQuestionNotFound, got %v", err)
	}
}

func TestSyncRejectsMismatchedAttemptID(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	_, err := service.Sync(context.Background(), &actorID, "req-1", 1, 1, SyncRequest{AttemptID: 999, Answers: []SyncAnswerItem{}})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for mismatched attempt_id, got %v", err)
	}
}

func TestSyncWithSubmitRequestTransitionsToSubmitted(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	actorID := int64(1)
	result, err := service.Sync(context.Background(), &actorID, "req-1", 1, 1, SyncRequest{AttemptID: 1, Answers: []SyncAnswerItem{}, SubmitRequest: true})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	submitted, _ := result.SubmitStatus["is_submitted"].(bool)
	if !submitted {
		t.Fatal("expected is_submitted true after sync with submit_request")
	}
}

func TestRecoveryStateRejectsZeroIDs(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	_, err := service.RecoveryState(context.Background(), 0, 1)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for zero studentID, got %v", err)
	}
	_, err = service.RecoveryState(context.Background(), 1, 0)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for zero examID, got %v", err)
	}
}

func TestStartOrResumeRejectsInactiveExam(t *testing.T) {
	service := NewService(inactiveExamStub{}, nil)
	actorID := int64(1)
	_, err := service.StartOrResume(context.Background(), &actorID, "req-1", 1, 1)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for inactive exam, got %v", err)
	}
}

// ── helper stubs for edge-case scenarios ────────────────────────────────────

// submittedAttemptStub returns an attempt that is already submitted.
type submittedAttemptStub struct{ stubRepository }

func (submittedAttemptStub) GetAttempt(ctx context.Context, examID, studentID int64) (*Attempt, error) {
	a := seedAttempt()
	a.Status = AttemptStatusSubmitted
	return &a, nil
}

// inactiveExamStub returns an exam with status "inactive".
type inactiveExamStub struct{ stubRepository }

func (inactiveExamStub) GetExam(ctx context.Context, examID int64) (*exams.Exam, error) {
	ex := seedExam()
	ex.Status = "inactive"
	return &ex, nil
}

// ── E4: Randomization rules ──────────────────────────────────────────────────

// multiQuestionStub returns 3 questions — 2 with RandomizeOptions=true, 1 false.
type multiQuestionStub struct{ stubRepository }

func (multiQuestionStub) ListQuestionsByExamBank(ctx context.Context, examBankID int64) ([]exambanks.Question, error) {
	return []exambanks.Question{
		{ID: 1, ExamBankID: examBankID, QuestionType: "multiple_choice", Prompt: "Q1", OptionA: "Alpha", OptionB: "Beta", OptionC: "Gamma", OptionD: "Delta", CorrectAnswer: "A", RandomizeOptions: true},
		{ID: 2, ExamBankID: examBankID, QuestionType: "multiple_choice", Prompt: "Q2", OptionA: "Sun", OptionB: "Moon", OptionC: "Star", OptionD: "Sky", CorrectAnswer: "B", RandomizeOptions: true},
		{ID: 3, ExamBankID: examBankID, QuestionType: "essay", Prompt: "Q3 essay", CorrectAnswer: "rubrik", RandomizeOptions: false},
	}, nil
}

func TestStartOrResumeSnapshotHasAllQuestions(t *testing.T) {
	service := NewService(multiQuestionStub{}, nil)
	actorID := int64(1)
	attempt, err := service.StartOrResume(context.Background(), &actorID, "req-1", 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(attempt.QuestionSnapshot) != 3 {
		t.Fatalf("expected 3 questions in snapshot, got %d", len(attempt.QuestionSnapshot))
	}
}

func TestStartOrResumeOptionOrderSetWhenRandomizeTrue(t *testing.T) {
	service := NewService(multiQuestionStub{}, nil)
	actorID := int64(1)
	attempt, err := service.StartOrResume(context.Background(), &actorID, "req-1", 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Temukan soal dengan RandomizeOptions=true dan pastikan OptionOrder terisi.
	found := false
	for _, q := range attempt.QuestionSnapshot {
		if q.RandomizeOptions {
			found = true
			if len(q.OptionOrder) == 0 {
				t.Fatalf("expected OptionOrder to be populated for RandomizeOptions=true question %d", q.QuestionID)
			}
			if len(q.OptionMap) == 0 {
				t.Fatalf("expected OptionMap to be populated for RandomizeOptions=true question %d", q.QuestionID)
			}
			// OptionOrder harus berisi kunci A/B/C/D saja (4 opsi).
			if len(q.OptionOrder) != 4 {
				t.Fatalf("expected 4 entries in OptionOrder for question %d, got %d", q.QuestionID, len(q.OptionOrder))
			}
		}
	}
	if !found {
		t.Fatal("expected at least one question with RandomizeOptions=true")
	}
}

func TestStartOrResumeOptionOrderAbsentWhenRandomizeFalse(t *testing.T) {
	service := NewService(multiQuestionStub{}, nil)
	actorID := int64(1)
	attempt, err := service.StartOrResume(context.Background(), &actorID, "req-1", 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, q := range attempt.QuestionSnapshot {
		if !q.RandomizeOptions {
			if len(q.OptionOrder) != 0 {
				t.Fatalf("expected OptionOrder to be empty for RandomizeOptions=false question %d", q.QuestionID)
			}
			if len(q.OptionMap) != 0 {
				t.Fatalf("expected OptionMap to be empty for RandomizeOptions=false question %d", q.QuestionID)
			}
		}
	}
}

func TestOptionMapContainsAllOriginalKeys(t *testing.T) {
	service := NewService(multiQuestionStub{}, nil)
	actorID := int64(1)
	attempt, err := service.StartOrResume(context.Background(), &actorID, "req-1", 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	validKeys := map[string]bool{"A": true, "B": true, "C": true, "D": true, "E": true}
	for _, q := range attempt.QuestionSnapshot {
		if !q.RandomizeOptions { continue }
		seenOriginal := map[string]bool{}
		for _, origKey := range q.OptionOrder {
			if !validKeys[origKey] {
				t.Fatalf("OptionOrder contains invalid key %q in question %d", origKey, q.QuestionID)
			}
			if seenOriginal[origKey] {
				t.Fatalf("OptionOrder contains duplicate key %q in question %d", origKey, q.QuestionID)
			}
			seenOriginal[origKey] = true
		}
		// OptionMap values harus semua muncul di OptionOrder.
		for pos, origKey := range q.OptionMap {
			_ = pos
			if !seenOriginal[origKey] {
				t.Fatalf("OptionMap value %q not found in OptionOrder for question %d", origKey, q.QuestionID)
			}
		}
	}
}

func TestShuffleQuestionsChangesOrder(t *testing.T) {
	// Dengan 10 soal, probability urutan identik setelah shuffle sangat kecil (1/10! ≈ 0).
	questions := make([]exambanks.Question, 10)
	for i := range questions {
		questions[i] = exambanks.Question{ID: int64(i + 1), ExamBankID: 1, QuestionType: "multiple_choice", Prompt: "Q"}
	}
	rng := newRng(42)
	shuffled := shuffleQuestions(questions, rng)

	if len(shuffled) != len(questions) {
		t.Fatalf("shuffled length mismatch: want %d, got %d", len(questions), len(shuffled))
	}
	// Pastikan semua ID asli masih ada (tidak ada yang hilang).
	idSet := map[int64]bool{}
	for _, q := range shuffled { idSet[q.ID] = true }
	for _, q := range questions {
		if !idSet[q.ID] { t.Fatalf("question ID %d missing after shuffle", q.ID) }
	}
	// Pastikan ada setidaknya satu posisi yang berbeda.
	sameOrder := true
	for i := range questions {
		if questions[i].ID != shuffled[i].ID { sameOrder = false; break }
	}
	if sameOrder {
		t.Fatal("shuffleQuestions produced identical order — likely not shuffling")
	}
}

func TestGetParticipantStatusesReturnsAll(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	items, err := service.GetParticipantStatuses(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 participants, got %d", len(items))
	}
}

func TestGetParticipantStatusesRejectsInvalidExamID(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	_, err := service.GetParticipantStatuses(context.Background(), 0)
	if err == nil {
		t.Fatal("expected error for examID=0, got nil")
	}
}

func TestGetParticipantStatusesFieldsPopulated(t *testing.T) {
	service := NewService(stubRepository{}, nil)
	items, err := service.GetParticipantStatuses(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	submitted := items[1]
	if submitted.AttemptStatus != AttemptStatusSubmitted {
		t.Fatalf("expected second item to be submitted, got %s", submitted.AttemptStatus)
	}
	if submitted.AnsweredCount != submitted.TotalQuestions {
		t.Fatalf("expected answered == total for submitted participant, got %d/%d", submitted.AnsweredCount, submitted.TotalQuestions)
	}
	if submitted.StudentNumber == "" {
		t.Fatal("expected student_number to be non-empty")
	}
}
