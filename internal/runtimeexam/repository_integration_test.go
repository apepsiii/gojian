//go:build integration

package runtimeexam_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"cbt_apep/internal/runtimeexam"
	"cbt_apep/internal/testdb"
)

func TestMain(m *testing.M) {
	testdb.InitOnce()
	os.Exit(m.Run())
}

// ── fixture helpers ───────────────────────────────────────────────────────────

// fixtures menyimpan ID dari data yang di-seed untuk satu test run.
type fixtures struct {
	ClassID      int64
	LevelID      int64
	DeptID       int64
	SubjectID    int64
	ExamTypeID   int64
	SessionID    int64
	UserID       int64
	StudentID    int64
	ExamBankID   int64
	QuestionID   int64
	ExamID       int64
}

// setupFixtures menyisipkan seluruh chain data referensial yang dibutuhkan
// test runtimeexam. Semua entitas di-cleanup via t.Cleanup.
func setupFixtures(t *testing.T) fixtures {
	t.Helper()
	db := testdb.GetRaw(t)
	ctx := context.Background()
	_ = ctx

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	// master data
	classID := testdb.LastInsertID(t, db,
		`INSERT INTO classes (name) VALUES (?)`, "Kelas-"+suffix)
	levelID := testdb.LastInsertID(t, db,
		`INSERT INTO levels (name) VALUES (?)`, "Level-"+suffix)
	deptID := testdb.LastInsertID(t, db,
		`INSERT INTO departments (name, code) VALUES (?,?)`,
		"Dept-"+suffix, "D"+suffix[:8])
	subjectID := testdb.LastInsertID(t, db,
		`INSERT INTO subjects (name, code) VALUES (?,?)`,
		"Subj-"+suffix, "S"+suffix[:8])
	examTypeID := testdb.LastInsertID(t, db,
		`INSERT INTO exam_types (name) VALUES (?)`, "Tipe-"+suffix)
	sessionID := testdb.LastInsertID(t, db,
		`INSERT INTO exam_sessions (name) VALUES (?)`, "Sesi-"+suffix)

	// user (teacher/creator)
	userID := testdb.LastInsertID(t, db,
		`INSERT INTO users (username, password_hash, display_name, role, is_active)
		 VALUES (?,?,?,?,1)`,
		"teacher_"+suffix, "$2a$10$x", "Teacher Integ", "teacher",
	)

	// student
	studentID := testdb.LastInsertID(t, db,
		`INSERT INTO students (student_number, full_name, class_id, level_id, department_id, username, password_hash, is_active)
		 VALUES (?,?,?,?,?,?,?,1)`,
		"SIS"+suffix[:8], "Student Integ", classID, levelID, deptID,
		"stu_"+suffix, "$2a$10$x",
	)

	// exam bank + question
	examBankID := testdb.LastInsertID(t, db,
		`INSERT INTO exam_banks (subject_id, title, created_by) VALUES (?,?,?)`,
		subjectID, "Bank Integ "+suffix, userID,
	)
	questionID := testdb.LastInsertID(t, db,
		`INSERT INTO questions (exam_bank_id, question_type, prompt, option_a, option_b, option_c, correct_answer, weight, randomize_options)
		 VALUES (?,?,?,?,?,?,?,?,0)`,
		examBankID, "multiple_choice", "2+2=?", "2", "3", "4", "C", 1.0,
	)

	// exam (status=active agar muncul di ListActiveExams)
	start := time.Now().UTC().Add(-1 * time.Hour)
	end := time.Now().UTC().Add(2 * time.Hour)
	examID := testdb.LastInsertID(t, db,
		`INSERT INTO exams (exam_bank_id, title, exam_type_id, session_id, duration_minutes, start_at, end_at, token_required, show_result, status)
		 VALUES (?,?,?,?,?,?,?,0,0,'active')`,
		examBankID, "Ujian Integ "+suffix, examTypeID, sessionID, 60, start, end,
	)

	f := fixtures{
		ClassID: classID, LevelID: levelID, DeptID: deptID,
		SubjectID: subjectID, ExamTypeID: examTypeID, SessionID: sessionID,
		UserID: userID, StudentID: studentID,
		ExamBankID: examBankID, QuestionID: questionID,
		ExamID: examID,
	}

	t.Cleanup(func() {
		// urutan FK: dalam → luar
		testdb.Cleanup(t, db,
			"student_answers",
			"exam_attempts",
			"exam_tokens",
		)
		testdb.MustExec(t, db, `DELETE FROM exams WHERE id = ?`, examID)
		testdb.MustExec(t, db, `DELETE FROM questions WHERE id = ?`, questionID)
		testdb.MustExec(t, db, `DELETE FROM exam_banks WHERE id = ?`, examBankID)
		testdb.MustExec(t, db, `DELETE FROM students WHERE id = ?`, studentID)
		testdb.MustExec(t, db, `DELETE FROM users WHERE id = ?`, userID)
		testdb.MustExec(t, db, `DELETE FROM exam_sessions WHERE id = ?`, sessionID)
		testdb.MustExec(t, db, `DELETE FROM exam_types WHERE id = ?`, examTypeID)
		testdb.MustExec(t, db, `DELETE FROM subjects WHERE id = ?`, subjectID)
		testdb.MustExec(t, db, `DELETE FROM departments WHERE id = ?`, deptID)
		testdb.MustExec(t, db, `DELETE FROM levels WHERE id = ?`, levelID)
		testdb.MustExec(t, db, `DELETE FROM classes WHERE id = ?`, classID)
	})

	return f
}

// snapshot minimal untuk GetOrCreateAttempt
func makeSnapshot(questionID int64) []runtimeexam.AttemptQuestion {
	return []runtimeexam.AttemptQuestion{{
		QuestionID:   questionID,
		QuestionType: "multiple_choice",
		Prompt:       "2+2=?",
		OptionA:      "2",
		OptionB:      "3",
		OptionC:      "4",
	}}
}

// ── tests ─────────────────────────────────────────────────────────────────────

func TestRuntimeRepo_GetOrCreateAttempt_CreatesNew(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupFixtures(t)

	repo := runtimeexam.NewRepository(client)
	snapshot := makeSnapshot(f.QuestionID)

	attempt, err := repo.GetOrCreateAttempt(ctx, f.ExamID, f.StudentID, snapshot)
	if err != nil {
		t.Fatalf("GetOrCreateAttempt: %v", err)
	}

	if attempt.ID == 0 {
		t.Error("attempt.ID = 0; diharapkan > 0")
	}
	if attempt.ExamID != f.ExamID {
		t.Errorf("attempt.ExamID = %d; want %d", attempt.ExamID, f.ExamID)
	}
	if attempt.StudentID != f.StudentID {
		t.Errorf("attempt.StudentID = %d; want %d", attempt.StudentID, f.StudentID)
	}
	if attempt.Status != runtimeexam.AttemptStatusInProgress {
		t.Errorf("attempt.Status = %q; want %q", attempt.Status, runtimeexam.AttemptStatusInProgress)
	}
}

func TestRuntimeRepo_GetOrCreateAttempt_Idempotent(t *testing.T) {
	// Memanggil GetOrCreateAttempt dua kali harus mengembalikan attempt yang sama.
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupFixtures(t)

	repo := runtimeexam.NewRepository(client)
	snapshot := makeSnapshot(f.QuestionID)

	first, err := repo.GetOrCreateAttempt(ctx, f.ExamID, f.StudentID, snapshot)
	if err != nil {
		t.Fatalf("GetOrCreateAttempt (1): %v", err)
	}
	second, err := repo.GetOrCreateAttempt(ctx, f.ExamID, f.StudentID, snapshot)
	if err != nil {
		t.Fatalf("GetOrCreateAttempt (2): %v", err)
	}

	if first.ID != second.ID {
		t.Errorf("attempt ID berbeda: %d vs %d; harusnya sama (idempotent)", first.ID, second.ID)
	}
}

func TestRuntimeRepo_UpsertAnswer_CreateAndUpdate(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupFixtures(t)

	repo := runtimeexam.NewRepository(client)
	snapshot := makeSnapshot(f.QuestionID)

	attempt, err := repo.GetOrCreateAttempt(ctx, f.ExamID, f.StudentID, snapshot)
	if err != nil {
		t.Fatalf("GetOrCreateAttempt: %v", err)
	}

	// insert pertama
	input := runtimeexam.SaveAnswerInput{AnswerOption: "C"}
	ans, err := repo.UpsertAnswer(ctx, attempt.ID, f.QuestionID, input)
	if err != nil {
		t.Fatalf("UpsertAnswer (insert): %v", err)
	}
	if ans.AnswerOption != "C" {
		t.Errorf("AnswerOption = %q; want %q", ans.AnswerOption, "C")
	}
	firstID := ans.ID

	// update — jawaban berubah
	input2 := runtimeexam.SaveAnswerInput{AnswerOption: "A"}
	ans2, err := repo.UpsertAnswer(ctx, attempt.ID, f.QuestionID, input2)
	if err != nil {
		t.Fatalf("UpsertAnswer (update): %v", err)
	}
	if ans2.AnswerOption != "A" {
		t.Errorf("AnswerOption setelah update = %q; want %q", ans2.AnswerOption, "A")
	}
	// ON DUPLICATE KEY UPDATE — ID tetap sama
	if ans2.ID != firstID {
		t.Errorf("answer ID berubah setelah upsert: %d -> %d; harusnya tetap", firstID, ans2.ID)
	}
}

func TestRuntimeRepo_SubmitAttempt_ChangesStatus(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupFixtures(t)

	repo := runtimeexam.NewRepository(client)
	snapshot := makeSnapshot(f.QuestionID)

	attempt, err := repo.GetOrCreateAttempt(ctx, f.ExamID, f.StudentID, snapshot)
	if err != nil {
		t.Fatalf("GetOrCreateAttempt: %v", err)
	}

	// simpan satu jawaban sebelum submit
	_, err = repo.UpsertAnswer(ctx, attempt.ID, f.QuestionID, runtimeexam.SaveAnswerInput{AnswerOption: "C"})
	if err != nil {
		t.Fatalf("UpsertAnswer sebelum submit: %v", err)
	}

	submitted, err := repo.SubmitAttempt(ctx, attempt.ID)
	if err != nil {
		t.Fatalf("SubmitAttempt: %v", err)
	}

	if submitted.Status != runtimeexam.AttemptStatusSubmitted {
		t.Errorf("status = %q; want %q", submitted.Status, runtimeexam.AttemptStatusSubmitted)
	}
	if submitted.SubmittedAt == nil {
		t.Error("SubmittedAt = nil; want non-nil")
	}
}

func TestRuntimeRepo_SubmitAttempt_Idempotent(t *testing.T) {
	// Submit dua kali: status tetap submitted, submitted_at tidak berubah.
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupFixtures(t)

	repo := runtimeexam.NewRepository(client)
	snapshot := makeSnapshot(f.QuestionID)

	attempt, err := repo.GetOrCreateAttempt(ctx, f.ExamID, f.StudentID, snapshot)
	if err != nil {
		t.Fatalf("GetOrCreateAttempt: %v", err)
	}

	first, err := repo.SubmitAttempt(ctx, attempt.ID)
	if err != nil {
		t.Fatalf("SubmitAttempt (1): %v", err)
	}

	// tunggu sebentar agar timestamp berbeda jika ada bug
	time.Sleep(10 * time.Millisecond)

	second, err := repo.SubmitAttempt(ctx, attempt.ID)
	if err != nil {
		t.Fatalf("SubmitAttempt (2): %v", err)
	}

	if second.Status != runtimeexam.AttemptStatusSubmitted {
		t.Errorf("status setelah submit ke-2 = %q; want submitted", second.Status)
	}
	if first.SubmittedAt == nil || second.SubmittedAt == nil {
		t.Fatal("SubmittedAt nil")
	}
	if !first.SubmittedAt.Equal(*second.SubmittedAt) {
		t.Errorf("submitted_at berubah setelah submit ke-2: %v vs %v", first.SubmittedAt, second.SubmittedAt)
	}
}

func TestRuntimeRepo_ListAnswers(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupFixtures(t)

	repo := runtimeexam.NewRepository(client)
	snapshot := makeSnapshot(f.QuestionID)

	attempt, err := repo.GetOrCreateAttempt(ctx, f.ExamID, f.StudentID, snapshot)
	if err != nil {
		t.Fatalf("GetOrCreateAttempt: %v", err)
	}

	// belum ada jawaban
	answers, err := repo.ListAnswers(ctx, attempt.ID)
	if err != nil {
		t.Fatalf("ListAnswers (kosong): %v", err)
	}
	if len(answers) != 0 {
		t.Errorf("len(answers) = %d; want 0 sebelum UpsertAnswer", len(answers))
	}

	// upsert satu jawaban
	_, err = repo.UpsertAnswer(ctx, attempt.ID, f.QuestionID, runtimeexam.SaveAnswerInput{AnswerOption: "B"})
	if err != nil {
		t.Fatalf("UpsertAnswer: %v", err)
	}

	answers, err = repo.ListAnswers(ctx, attempt.ID)
	if err != nil {
		t.Fatalf("ListAnswers: %v", err)
	}
	if len(answers) != 1 {
		t.Errorf("len(answers) = %d; want 1", len(answers))
	}
	if answers[0].AnswerOption != "B" {
		t.Errorf("answers[0].AnswerOption = %q; want %q", answers[0].AnswerOption, "B")
	}
}
