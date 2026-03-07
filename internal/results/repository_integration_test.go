//go:build integration

package results_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"cbt_apep/internal/results"
	"cbt_apep/internal/runtimeexam"
	"cbt_apep/internal/testdb"
)

func TestMain(m *testing.M) {
	testdb.InitOnce()
	os.Exit(m.Run())
}

// ── fixture helpers ───────────────────────────────────────────────────────────

type resultsFixtures struct {
	ExamID     int64
	StudentID  int64
	AttemptID  int64
	ExamBankID int64
	QuestionID int64
}

// setupResultsFixtures menyiapkan seluruh chain data referensial dan sebuah
// attempt yang sudah "submitted" agar bisa di-insert hasilnya.
func setupResultsFixtures(t *testing.T) resultsFixtures {
	t.Helper()
	db := testdb.GetRaw(t)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	classID := testdb.LastInsertID(t, db, `INSERT INTO classes (name) VALUES (?)`, "Kls-"+suffix)
	levelID := testdb.LastInsertID(t, db, `INSERT INTO levels (name) VALUES (?)`, "Lvl-"+suffix)
	deptID := testdb.LastInsertID(t, db,
		`INSERT INTO departments (name, code) VALUES (?,?)`, "Dpt-"+suffix, "DP"+suffix[:8])
	subjectID := testdb.LastInsertID(t, db,
		`INSERT INTO subjects (name, code) VALUES (?,?)`, "Sbj-"+suffix, "SB"+suffix[:8])
	examTypeID := testdb.LastInsertID(t, db, `INSERT INTO exam_types (name) VALUES (?)`, "Tp-"+suffix)
	sessionID := testdb.LastInsertID(t, db, `INSERT INTO exam_sessions (name) VALUES (?)`, "Ss-"+suffix)

	userID := testdb.LastInsertID(t, db,
		`INSERT INTO users (username, password_hash, display_name, role, is_active) VALUES (?,?,?,?,1)`,
		"guru_"+suffix, "$2a$10$x", "Guru Integ", "teacher",
	)
	studentID := testdb.LastInsertID(t, db,
		`INSERT INTO students (student_number, full_name, class_id, level_id, department_id, username, password_hash, is_active) VALUES (?,?,?,?,?,?,?,1)`,
		"SIS"+suffix[:8], "Siswa Integ", classID, levelID, deptID, "stu_"+suffix, "$2a$10$x",
	)

	examBankID := testdb.LastInsertID(t, db,
		`INSERT INTO exam_banks (subject_id, title, created_by) VALUES (?,?,?)`,
		subjectID, "Bank Res "+suffix, userID,
	)
	questionID := testdb.LastInsertID(t, db,
		`INSERT INTO questions (exam_bank_id, question_type, prompt, option_a, option_b, option_c, correct_answer, weight, randomize_options) VALUES (?,?,?,?,?,?,?,?,0)`,
		examBankID, "multiple_choice", "1+1=?", "1", "2", "3", "B", 1.0,
	)

	start := time.Now().UTC().Add(-2 * time.Hour)
	end := time.Now().UTC().Add(1 * time.Hour)
	examID := testdb.LastInsertID(t, db,
		`INSERT INTO exams (exam_bank_id, title, exam_type_id, session_id, duration_minutes, start_at, end_at, token_required, show_result, status) VALUES (?,?,?,?,?,?,?,0,1,'active')`,
		examBankID, "Ujian Res "+suffix, examTypeID, sessionID, 60, start, end,
	)

	// buat attempt yang sudah submitted
	submitTime := time.Now().UTC().Add(-30 * time.Minute)
	snapshot := `[{"question_id":1,"question_type":"multiple_choice","prompt":"1+1=?"}]`
	attemptID := testdb.LastInsertID(t, db,
		`INSERT INTO exam_attempts (exam_id, student_id, status, started_at, submitted_at, question_snapshot, sync_status) VALUES (?,?,?,?,?,?,?)`,
		examID, studentID, runtimeexam.AttemptStatusSubmitted, start.Add(time.Minute), submitTime, snapshot, "synced",
	)

	// sisipkan satu jawaban agar GetAttemptContext bisa dipakai
	testdb.MustExec(t, db,
		`INSERT INTO student_answers (exam_attempt_id, question_id, answer_option, sync_status, answered_at) VALUES (?,?,?,?,?)`,
		attemptID, questionID, "B", "synced", submitTime,
	)

	f := resultsFixtures{
		ExamID: examID, StudentID: studentID, AttemptID: attemptID,
		ExamBankID: examBankID, QuestionID: questionID,
	}

	t.Cleanup(func() {
		testdb.MustExec(t, db, `DELETE FROM exam_results WHERE exam_attempt_id = ?`, attemptID)
		testdb.MustExec(t, db, `DELETE FROM student_answers WHERE exam_attempt_id = ?`, attemptID)
		testdb.MustExec(t, db, `DELETE FROM exam_attempts WHERE id = ?`, attemptID)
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

// ── tests ─────────────────────────────────────────────────────────────────────

func TestResultsRepo_UpsertResult_Insert(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupResultsFixtures(t)

	repo := results.NewRepository(client)

	now := time.Now().UTC()
	result, err := repo.UpsertResult(ctx, f.AttemptID, 80.0, 0.0, 80.0, &now)
	if err != nil {
		t.Fatalf("UpsertResult: %v", err)
	}

	if result.ExamAttemptID != f.AttemptID {
		t.Errorf("ExamAttemptID = %d; want %d", result.ExamAttemptID, f.AttemptID)
	}
	if result.ObjectiveScore != 80.0 {
		t.Errorf("ObjectiveScore = %v; want 80.0", result.ObjectiveScore)
	}
	if result.FinalScore != 80.0 {
		t.Errorf("FinalScore = %v; want 80.0", result.FinalScore)
	}
	if result.PublishedAt == nil {
		t.Error("PublishedAt = nil; want non-nil")
	}
}

func TestResultsRepo_UpsertResult_Idempotent(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupResultsFixtures(t)

	repo := results.NewRepository(client)
	now := time.Now().UTC()

	first, err := repo.UpsertResult(ctx, f.AttemptID, 70.0, 0.0, 70.0, &now)
	if err != nil {
		t.Fatalf("UpsertResult (1): %v", err)
	}

	// upsert ke-2 dengan nilai berbeda — ON DUPLICATE KEY UPDATE
	second, err := repo.UpsertResult(ctx, f.AttemptID, 90.0, 10.0, 85.0, &now)
	if err != nil {
		t.Fatalf("UpsertResult (2): %v", err)
	}

	// nilai harus diperbarui
	if second.ObjectiveScore != 90.0 {
		t.Errorf("ObjectiveScore setelah update = %v; want 90.0", second.ObjectiveScore)
	}
	if second.EssayScore != 10.0 {
		t.Errorf("EssayScore setelah update = %v; want 10.0", second.EssayScore)
	}
	if second.FinalScore != 85.0 {
		t.Errorf("FinalScore setelah update = %v; want 85.0", second.FinalScore)
	}
	// ID tidak berubah
	if first.ID != second.ID {
		t.Errorf("result ID berubah setelah upsert: %d -> %d", first.ID, second.ID)
	}
}

func TestResultsRepo_GetResultByAttemptID_Found(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupResultsFixtures(t)

	repo := results.NewRepository(client)
	now := time.Now().UTC()

	_, err := repo.UpsertResult(ctx, f.AttemptID, 75.0, 5.0, 72.5, &now)
	if err != nil {
		t.Fatalf("UpsertResult: %v", err)
	}

	got, err := repo.GetResultByAttemptID(ctx, f.AttemptID)
	if err != nil {
		t.Fatalf("GetResultByAttemptID: %v", err)
	}

	if got.ExamAttemptID != f.AttemptID {
		t.Errorf("ExamAttemptID = %d; want %d", got.ExamAttemptID, f.AttemptID)
	}
	if got.ObjectiveScore != 75.0 {
		t.Errorf("ObjectiveScore = %v; want 75.0", got.ObjectiveScore)
	}
	if got.EssayScore != 5.0 {
		t.Errorf("EssayScore = %v; want 5.0", got.EssayScore)
	}
	if got.FinalScore != 72.5 {
		t.Errorf("FinalScore = %v; want 72.5", got.FinalScore)
	}
}

func TestResultsRepo_GetResultByAttemptID_NotFound(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()

	repo := results.NewRepository(client)
	_, err := repo.GetResultByAttemptID(ctx, 999999999)
	if err == nil {
		t.Fatal("ingin ErrNotFound, dapat nil")
	}
	if err != results.ErrNotFound {
		t.Errorf("error = %v; want ErrNotFound", err)
	}
}

func TestResultsRepo_UpdateEssayScore(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupResultsFixtures(t)

	repo := results.NewRepository(client)
	now := time.Now().UTC()

	// insert awal
	_, err := repo.UpsertResult(ctx, f.AttemptID, 80.0, 0.0, 80.0, &now)
	if err != nil {
		t.Fatalf("UpsertResult: %v", err)
	}

	updated, err := repo.UpdateEssayScore(ctx, f.AttemptID, 15.0, 88.0)
	if err != nil {
		t.Fatalf("UpdateEssayScore: %v", err)
	}
	if updated.EssayScore != 15.0 {
		t.Errorf("EssayScore = %v; want 15.0", updated.EssayScore)
	}
	if updated.FinalScore != 88.0 {
		t.Errorf("FinalScore = %v; want 88.0", updated.FinalScore)
	}
}

func TestResultsRepo_ListResultsByExamID(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupResultsFixtures(t)

	repo := results.NewRepository(client)
	now := time.Now().UTC()

	// belum ada result
	list, err := repo.ListResultsByExamID(ctx, f.ExamID)
	if err != nil {
		t.Fatalf("ListResultsByExamID (kosong): %v", err)
	}
	if len(list) != 0 {
		t.Errorf("len = %d; want 0 sebelum UpsertResult", len(list))
	}

	// insert satu result
	_, err = repo.UpsertResult(ctx, f.AttemptID, 95.0, 0.0, 95.0, &now)
	if err != nil {
		t.Fatalf("UpsertResult: %v", err)
	}

	list, err = repo.ListResultsByExamID(ctx, f.ExamID)
	if err != nil {
		t.Fatalf("ListResultsByExamID: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d; want 1", len(list))
	}
	item := list[0]
	if item.ExamID != f.ExamID {
		t.Errorf("ExamID = %d; want %d", item.ExamID, f.ExamID)
	}
	if item.StudentID != f.StudentID {
		t.Errorf("StudentID = %d; want %d", item.StudentID, f.StudentID)
	}
	if item.ObjectiveScore != 95.0 {
		t.Errorf("ObjectiveScore = %v; want 95.0", item.ObjectiveScore)
	}
	if !item.Published {
		t.Error("Published = false; want true (PublishedAt di-set)")
	}
}

func TestResultsRepo_GetAttemptContext(t *testing.T) {
	client := testdb.GetClient(t)
	ctx := context.Background()
	f := setupResultsFixtures(t)

	repo := results.NewRepository(client)

	ac, err := repo.GetAttemptContext(ctx, f.ExamID, f.StudentID)
	if err != nil {
		t.Fatalf("GetAttemptContext: %v", err)
	}

	if ac.Attempt.ID != f.AttemptID {
		t.Errorf("Attempt.ID = %d; want %d", ac.Attempt.ID, f.AttemptID)
	}
	if ac.Exam.ID != f.ExamID {
		t.Errorf("Exam.ID = %d; want %d", ac.Exam.ID, f.ExamID)
	}
	if len(ac.Answers) != 1 {
		t.Errorf("len(Answers) = %d; want 1", len(ac.Answers))
	}
	if len(ac.Questions) == 0 {
		t.Error("Questions kosong; diharapkan ada minimal 1")
	}
}
