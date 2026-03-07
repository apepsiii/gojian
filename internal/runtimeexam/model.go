package runtimeexam

import "time"

const (
	AttemptStatusInProgress = "in_progress"
	AttemptStatusSubmitted  = "submitted"
	AttemptStatusFinalized  = "finalized"
)

type ActiveExam struct {
	ExamID          int64     `json:"exam_id"`
	Title           string    `json:"title"`
	StartAt         time.Time `json:"start_at"`
	EndAt           time.Time `json:"end_at"`
	DurationMinutes int       `json:"duration_minutes"`
	TokenRequired   bool      `json:"token_required"`
	Status          string    `json:"status"`
}

type AttemptQuestion struct {
	QuestionID       int64             `json:"question_id"`
	QuestionType     string            `json:"question_type"`
	Prompt           string            `json:"prompt"`
	OptionA          string            `json:"option_a,omitempty"`
	OptionB          string            `json:"option_b,omitempty"`
	OptionC          string            `json:"option_c,omitempty"`
	OptionD          string            `json:"option_d,omitempty"`
	OptionE          string            `json:"option_e,omitempty"`
	RandomizeOptions bool              `json:"randomize_options"`
	// OptionOrder menyimpan urutan kunci opsi setelah diacak (e.g. ["C","A","D","B"]).
	// Hanya diisi jika RandomizeOptions=true. Dipakai untuk audit dan re-render.
	OptionOrder      []string          `json:"option_order,omitempty"`
	// OptionMap memetakan kunci tampilan (posisi 0,1,2,…) ke kunci asli A/B/C/D/E.
	// e.g. {"0":"C","1":"A","2":"D","3":"B"} artinya posisi 1 = opsi C asli.
	OptionMap        map[string]string `json:"option_map,omitempty"`
}

type Attempt struct {
	ID               int64             `json:"id"`
	ExamID           int64             `json:"exam_id"`
	StudentID        int64             `json:"student_id"`
	Status           string            `json:"status"`
	StartedAt        time.Time         `json:"started_at"`
	SubmittedAt      *time.Time        `json:"submitted_at,omitempty"`
	FinalizedAt      *time.Time        `json:"finalized_at,omitempty"`
	QuestionSnapshot []AttemptQuestion `json:"question_snapshot"`
	SyncStatus       string            `json:"sync_status"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

type Answer struct {
	ID            int64      `json:"id"`
	ExamAttemptID int64      `json:"exam_attempt_id"`
	QuestionID    int64      `json:"question_id"`
	AnswerText    string     `json:"answer_text,omitempty"`
	AnswerOption  string     `json:"answer_option,omitempty"`
	IsDoubtful    bool       `json:"is_doubtful"`
	SyncStatus    string     `json:"sync_status"`
	AnsweredAt    *time.Time `json:"answered_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type SaveAnswerInput struct {
	AnswerText   string `json:"answer_text"`
	AnswerOption string `json:"answer_option"`
}

type SyncAnswerItem struct {
	QuestionID      int64  `json:"question_id"`
	AnswerText      string `json:"answer_text,omitempty"`
	AnswerOption    string `json:"answer_option,omitempty"`
	IsDoubtful      bool   `json:"is_doubtful"`
	ClientUpdatedAt string `json:"client_updated_at,omitempty"`
}

type SyncRequest struct {
	DeviceID      string           `json:"device_id"`
	AttemptID     int64            `json:"attempt_id"`
	Answers       []SyncAnswerItem `json:"answers"`
	SubmitRequest bool             `json:"submit_request"`
}

type RecoveryState struct {
	Exam         ActiveExam          `json:"exam"`
	Attempt      Attempt             `json:"attempt"`
	Questions    []AttemptQuestion   `json:"questions"`
	Answers      []Answer            `json:"answers"`
	SubmitStatus map[string]any      `json:"submit_status"`
}

type SyncResult struct {
	AttemptID    int64              `json:"attempt_id"`
	SyncStatus   string             `json:"sync_status"`
	Answers      []map[string]any   `json:"answers"`
	SubmitStatus map[string]any     `json:"submit_status"`
}

// ParticipantStatus merangkum kondisi satu peserta pada sebuah exam.
// Digunakan oleh endpoint admin/proctor F4.
type ParticipantStatus struct {
	StudentID       int64      `json:"student_id"`
	StudentName     string     `json:"student_name"`
	StudentNumber   string     `json:"student_number"`
	AttemptStatus   string     `json:"attempt_status"`
	AnsweredCount   int        `json:"answered_count"`
	TotalQuestions  int        `json:"total_questions"`
	StartedAt       *time.Time `json:"started_at,omitempty"`
	SubmittedAt     *time.Time `json:"submitted_at,omitempty"`
	LastActivityAt  *time.Time `json:"last_activity_at,omitempty"`
}