# Implementation Roadmap
## CandyCBT Rewrite ke Go + Echo + MySQL

- **Versi dokumen**: 1.0
- **Tanggal**: 7 Maret 2026
- **Sumber turunan**:
  - `rewrite/PRD-Go-Echo-Rewrite.md`
  - `rewrite/Technical-Document-Go-Echo.md`
  - `rewrite/API-Plan-Documentation-Go-Echo.md`
  - `rewrite/DB-MIGRATION-Go-Echo.md`
  - `rewrite/Security-Checklist-Go-Echo.md`

---

## 1. Tujuan Dokumen

Dokumen ini mengubah artefak perencanaan rewrite menjadi **backlog implementasi yang konkret, berurutan, dan bisa dieksekusi** oleh tim engineering.

Fokus utama roadmap:
- membangun backend modular monolith dengan Go + Echo + MySQL,
- mencapai **feature parity** dengan legacy,
- memperbaiki kualitas teknis dan operasional sistem,
- menempatkan **reliability exam runtime** sebagai area paling kritis,
- menyiapkan migrasi data legacy secara aman.

---

## 2. Asumsi Kerja

Roadmap ini memakai asumsi berikut:
- fase awal menggunakan **modular monolith**, bukan microservices,
- backend bersifat **API-first**,
- database target adalah **MySQL** dengan schema baru yang lebih disiplin,
- domain paling kritis adalah **exam runtime**, terutama save answer, submit final, dan recovery,
- implementasi dilakukan bertahap, tidak big-bang sekaligus.

---

## 3. Prioritas

- **P0** — fondasi / blocker / domain kritis yang harus lebih dulu
- **P1** — penting untuk MVP dan parity inti
- **P2** — penting setelah core stabil atau untuk fase lanjutan

---

## 4. Backlog Implementasi

## Epic A — Fondasi proyek

### A1. Inisialisasi project Go
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: none
- **Task**:
  - buat `go.mod`
  - tentukan module path
  - siapkan `cmd/api`
  - siapkan struktur `internal/...`
  - tambah `.gitignore`
- **Deliverable**:
  - skeleton project backend Go
- **Acceptance**:
  - aplikasi bisa start
  - tersedia endpoint health sederhana

### A2. Setup config management
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: A1
- **Task**:
  - buat loader config dari env
  - definisikan config app, db, auth, storage, logging
  - validasi env yang wajib
- **Deliverable**:
  - package `internal/config`
- **Acceptance**:
  - app gagal start jika config kritis tidak ada
  - app start jika config valid

### A3. Setup logger dan request ID
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: A1
- **Task**:
  - pilih logger terstruktur
  - implement request ID middleware
  - masukkan request ID ke log
- **Deliverable**:
  - `internal/logger`
  - middleware request ID
- **Acceptance**:
  - tiap request tercatat dengan request ID

### A4. Middleware baseline
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: A1, A3
- **Task**:
  - recovery middleware
  - logging middleware
  - timeout middleware
  - body size limit
  - CORS policy awal
- **Acceptance**:
  - panic tidak menjatuhkan server
  - timeout menghasilkan response konsisten

### A5. Standard API response envelope
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: A1
- **Task**:
  - helper success response
  - helper error response
  - format validation error konsisten
- **Acceptance**:
  - endpoint awal memakai contract response standar

---

## Epic B — Database foundation dan migration

### B1. Finalisasi konvensi schema
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: none
- **Task**:
  - putuskan tipe ID
  - putuskan audit fields standar
  - putuskan soft delete atau hard delete default
  - putuskan enum atau reference table
- **Deliverable**:
  - keputusan schema lintas domain
- **Acceptance**:
  - semua domain inti mengacu ke aturan yang sama

### B2. Pilih tooling migration
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: A1
- **Task**:
  - pilih tooling migration
  - siapkan cara menjalankan migration di local dan deployment
- **Acceptance**:
  - migration up/down bisa dijalankan

### B3. Desain schema target inti
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: B1
- **Task**:
  - definisikan tabel inti:
    - `users`
    - `students`
    - `classes`
    - `levels`
    - `departments`
    - `subjects`
    - `exam_types`
    - `exam_sessions`
    - `exam_banks`
    - `questions`
    - `attachments`
    - `exams`
    - `exam_attempts`
    - `student_answers`
    - `exam_results`
    - `exam_tokens`
    - `materials`
    - `assignments`
    - `assignment_submissions`
    - `audit_logs`
- **Deliverable**:
  - schema spec / ERD target
- **Acceptance**:
  - FK dan unique constraint inti telah didefinisikan

### B4. Migration baseline v1
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: B2, B3
- **Task**:
  - buat migration SQL awal
  - definisikan index utama
- **Acceptance**:
  - database kosong bisa dibangun penuh dari migration

### B5. Database connection dan repository base
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: A2, B4
- **Task**:
  - setup koneksi MySQL
  - health check DB
  - helper transaksi
- **Acceptance**:
  - aplikasi bisa memeriksa koneksi DB saat boot

---

## Epic C — Authentication dan authorization

### C1. Putuskan strategi auth final ✅ Implemented
- **Prioritas**: P0
- **Dependency**: none
- **Task**:
  - pilih JWT, session, atau hybrid
  - definisikan TTL, refresh, logout, revocation
- **Deliverable**:
  - `rewrite/ADR-auth-strategy.md` ✅
- **Acceptance**:
  - flow auth terdokumentasi lengkap ✅
- **Catatan implementasi**:
  - JWT HS256, stateless, access token TTL 15m default
  - Refresh stateless: kirim access token lama → dapat access token baru
  - Logout: client buang token + audit log (tidak ada server-side revocation)
  - Secret guard: `config.Validate()` tolak default + tolak < 32 karakter di production

### C2. Implement password hashing
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: C1
- **Task**:
  - implement bcrypt atau argon2id
  - helper compare hash
- **Acceptance**:
  - tidak ada penyimpanan plaintext password

### C3. Login endpoint
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: C1, C2, B5
- **Task**:
  - implement `POST /api/v1/auth/login`
  - validasi request
  - verifikasi user aktif
  - issue token/session
  - audit login success/fail
- **Acceptance**:
  - login valid sukses
  - login invalid gagal dengan response aman

### C4. Auth middleware
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: C3
- **Task**:
  - parse token/session
  - inject current user ke context
  - tangani unauthorized/expired
- **Acceptance**:
  - endpoint protected menolak request tanpa auth

### C5. Role-based authorization
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: C4
- **Task**:
  - guard role untuk `student`, `teacher`, `admin`, `proctor`
- **Acceptance**:
  - endpoint role-protected menolak role yang salah

### C6. Logout, refresh, dan current profile
- **Status**: ✅ Implemented
- **Prioritas**: P1
- **Dependency**: C3, C4
- **Task**:
  - implement logout
  - implement refresh token/session
  - implement `GET /api/v1/auth/me`
- **Acceptance**:
  - lifecycle auth sesuai keputusan final

### C7. Login rate limiting
- **Status**: ✅ Implemented (sliding window per IP — default 10 req/menit, konfigurabel via `RATE_LIMIT_LOGIN_MAX_ATTEMPTS` + `RATE_LIMIT_LOGIN_WINDOW`; hanya diterapkan pada `POST /auth/login`)
- **Prioritas**: P1
- **Dependency**: C3, A4
- **Task**:
  - rate limiting khusus login ✅
  - logging percobaan gagal berulang ✅ (`slog.Warn` saat threshold tercapai)
- **Acceptance**:
  - brute-force sederhana tertahan

---

## Epic D — Master data inti

### D1. CRUD users
- **Status**: ✅ Implemented
- **Prioritas**: P1
- **Dependency**: C5, B5
- **Acceptance**:
  - create, list, detail, update, delete berjalan
  - username unik enforced

### ✅ Implemented — D2. CRUD students
- **Prioritas**: P1
- **Dependency**: D1, B5
- **Acceptance**:
  - relasi siswa ke kelas/level valid

### ✅ Implemented — D3. CRUD classes, levels, departments, subjects, sessions, exam types
- **Prioritas**: P1
- **Dependency**: B5, C5
- **Acceptance**:
  - seluruh master inti tersedia via API

### ✅ Implemented — D4. Seed data dasar
- **Prioritas**: P1
- **Dependency**: D3
- **Task**:
  - role awal
  - admin awal
  - referensi default
- **Acceptance**:
  - local dan staging mudah di-bootstrap

---

## Epic E — Exam bank management

### ✅ Implemented — E1. CRUD exam banks
- **Prioritas**: P1
- **Dependency**: D3
- **Acceptance**:
  - bank soal bisa dibuat dan dihubungkan ke domain akademik terkait

### ✅ Implemented — E2. CRUD questions
- **Prioritas**: P1
- **Dependency**: E1
- **Task**:
  - dukung pilihan ganda
  - dukung esai
  - simpan metadata randomization
- **Acceptance**:
  - soal tersimpan lengkap dan valid

### ✅ Implemented — E3. Attachment handling metadata
- **Prioritas**: P1
- **Dependency**: E2, A2
- **Task**:
  - abstraksi storage
  - metadata file di DB
  - validasi mime, extension, dan size
- **Acceptance**:
  - upload invalid ditolak
  - file valid tersimpan dengan nama aman

### E4. Randomization rules
- **Status**: ✅ Implemented (Fisher-Yates shuffle urutan soal per attempt; per-soal option shuffle jika `RandomizeOptions=true`; `OptionOrder` + `OptionMap` dipersist di snapshot untuk audit; soal dengan `RandomizeOptions=false` tidak diacak opsinya)
- **Prioritas**: P1
- **Dependency**: E2
- **Task**:
  - definisikan random soal ✅ (`shuffleQuestions` di `runtimeexam/service.go`)
  - definisikan random opsi ✅ (`shuffleOptions` di `runtimeexam/service.go`)
  - persist snapshot/randomization state ✅ (`AttemptQuestion.OptionOrder` + `OptionMap`)
- **Acceptance**:
  - urutan soal dan opsi dapat diaudit ulang

---

## Epic F — Exam scheduling

### ✅ Implemented — F1. CRUD exams
- **Prioritas**: P1
- **Dependency**: E1, D3
- **Acceptance**:
  - exam memiliki durasi, jadwal, target, dan policy hasil

### ✅ Implemented — F2. Activation workflow
- **Prioritas**: P1
- **Dependency**: F1
- **Task**:
  - activate/deactivate exam
  - definisikan status machine exam
- **Acceptance**:
  - exam tidak bisa dimulai sebelum aktif

### ✅ Implemented — F3. Token management
- **Prioritas**: P1
- **Dependency**: F2
- **Task**:
  - generate/refresh token
  - definisikan expiry policy
- **Acceptance**:
  - token mengikuti rule exam

### F4. Participant status monitoring
- **Status**: ✅ Implemented (`GET /api/v1/admin/exams/:examId/participants/status` — admin/proctor endpoint; `ParticipantStatus` model menyertakan `student_id`, `student_name`, `student_number`, `attempt_status`, `answered_count`, `total_questions`, `started_at`, `submitted_at`, `last_activity_at`; di-wire di admin group dengan `RequireRoles("admin")`)
- **Prioritas**: P2
- **Dependency**: Epic G
- **Acceptance**:
  - pengawas dapat melihat status peserta inti

---

## Epic G — Exam runtime engine

### ✅ Implemented — G1. Spesifikasi state machine attempt
- **Prioritas**: P0
- **Dependency**: B3
- **Task**:
  - definisikan status `exam_attempt`
  - definisikan transisi valid dan invalid
- **Deliverable**:
  - state machine spec untuk attempt
- **Acceptance**:
  - transisi illegal terdokumentasi dan ditolak

### ✅ Implemented — G2. Start / resume exam attempt
- **Prioritas**: P0
- **Dependency**: G1, F2, C4
- **Task**:
  - implement create-or-resume attempt
  - cegah attempt ganda
  - simpan snapshot soal peserta
- **Acceptance**:
  - request berulang tidak membuat attempt duplikat

### ✅ Implemented — G3. Fetch active exams for student
- **Prioritas**: P1
- **Dependency**: F2, C4
- **Acceptance**:
  - siswa hanya melihat exam yang relevan

### ✅ Implemented — G4. Question navigation endpoints
- **Prioritas**: P1
- **Dependency**: G2
- **Task**:
  - list numbering/status soal
  - get detail soal
- **Acceptance**:
  - hanya soal dari snapshot peserta yang dapat diakses

### ✅ Implemented — G5. Save answer idempotent
- **Prioritas**: P0
- **Dependency**: G2, G4
- **Task**:
  - implement upsert jawaban
  - track perubahan jawaban dan waktu update
- **Acceptance**:
  - save berulang tidak membuat duplikasi jawaban

### ✅ Implemented — G6. Mark doubtful
- **Prioritas**: P2
- **Dependency**: G4
- **Acceptance**:
  - status ragu-ragu tersimpan per soal/attempt

### ✅ Implemented — G7. Final submit idempotent
- **Prioritas**: P0
- **Dependency**: G5
- **Task**:
  - implement submit final idempotent
  - definisikan transaction boundary
  - cegah double-submit
- **Acceptance**:
  - submit ulang tidak membuat hasil ganda

### ✅ Implemented — G8. Attempt recovery flow
- **Prioritas**: P0
- **Dependency**: G2, G5
- **Task**:
  - resume setelah refresh
  - tangani kasus response submit hilang
  - recovery state inti
- **Acceptance**:
  - siswa bisa lanjut tanpa kehilangan state utama

### ✅ Implemented — G9. Sync status tracking
- **Prioritas**: P0
- **Dependency**: G5, G7
- **Task**:
  - simpan status sinkronisasi jawaban/final submit
  - catat event sync penting
- **Acceptance**:
  - sistem bisa membedakan jawaban kosong vs belum tersinkron

### ✅ Implemented — G10. Client contract untuk offline-tolerant mode
- **Prioritas**: P0
- **Dependency**: G5, G8, G9
- **Task**:
  - definisikan payload sync
  - definisikan aturan merge/conflict
  - definisikan minimum recovery pada perangkat yang sama
- **Deliverable**:
  - exam runtime API contract detail
- **Acceptance**:
  - frontend memiliki kontrak yang jelas untuk local persistence dan resync

---

## Epic H — Scoring dan results

### H1. Auto scoring PG
- **Status**: ✅ Implemented (baseline objective scoring untuk pilihan ganda)
- **Prioritas**: P1
- **Dependency**: G7
- **Acceptance**:
  - jawaban objektif menghasilkan skor benar

### H2. Manual grading esai/tugas
- **Status**: ✅ Implemented (`PUT /api/v1/admin/exams/:id/students/:studentId/essay-grade` — admin endpoint; `GradeEssay` service method menerima `score` (0–100), mengambil existing objective score dari `exam_results`, menghitung ulang `final_score = objective + essay`, lalu `UPDATE exam_results` via `UpdateEssayScore`; validasi `ErrInvalidScore` jika score < 0 atau > 100; audit log `exam_result.essay_graded`; 3 service tests + 2 handler tests)
- **Prioritas**: P2
- **Dependency**: E2, H1
- **Acceptance**:
  - guru dapat memberi nilai manual

### H3. Final result calculation
- **Status**: ✅ Implemented (persist objective/final score ke `exam_results`)
- **Prioritas**: P1
- **Dependency**: H1
- **Task**:
  - aggregate score
  - persist `exam_results`
- **Acceptance**:
  - satu attempt final hanya punya satu hasil final valid

### H4. Result publish rules
- **Status**: ✅ Implemented (menghormati `show_result` + result publication state)
- **Prioritas**: P1
- **Dependency**: H3
- **Task**:
  - hormati policy visibility hasil
  - tunda publish jika final sync belum tervalidasi
- **Acceptance**:
  - nilai 0 tidak dipublikasikan prematur akibat submit parsial/gagal

### H5. Result summary endpoint
- **Status**: ✅ Implemented (endpoint siswa result + admin list exam results)
- **Prioritas**: P1
- **Dependency**: H4
- **Acceptance**:
  - hasil hanya ditampilkan sesuai policy exam

---

## Epic I — Materials dan assignments

### I1. CRUD materials
- **Status**: ✅ Implemented (admin CRUD + student-facing list/get with optional `?subject_id=` filter)
- **Endpoints**:
  - `GET /api/v1/admin/materials` — admin list all
  - `POST /api/v1/admin/materials` — admin create
  - `GET /api/v1/admin/materials/:id` — admin get by ID
  - `PUT /api/v1/admin/materials/:id` — admin update
  - `DELETE /api/v1/admin/materials/:id` — admin delete
  - `GET /api/v1/me/materials` — student list (optional `?subject_id=`)
  - `GET /api/v1/me/materials/:id` — student get by ID
- **Prioritas**: P2
- **Dependency**: D3, E3
- **Acceptance**:
  - guru bisa unggah materi dan siswa bisa melihat materi

### I2. CRUD assignments
- **Status**: ✅ Implemented (admin CRUD + student-facing `POST /me/assignments/:id/submissions`; `optional ?subject_id=` filter pada List; `Assignment` model dengan `subject_id`, `title`, `description`, `due_at`, `attachment_id`; di-wire di admin group)
- **Endpoints**:
  - `GET /api/v1/admin/assignments` — admin list (optional `?subject_id=`)
  - `POST /api/v1/admin/assignments` — admin create
  - `GET /api/v1/admin/assignments/:id` — admin get by ID
  - `PUT /api/v1/admin/assignments/:id` — admin update
  - `DELETE /api/v1/admin/assignments/:id` — admin delete
- **Prioritas**: P2
- **Dependency**: D3
- **Acceptance**:
  - tugas bisa dibuat dan ditampilkan

### I3. Assignment submissions
- **Status**: ✅ Implemented (`POST /me/assignments/:id/submissions` — student submit idempotent via `ON DUPLICATE KEY UPDATE`; `GET /admin/assignments/:id/submissions` — admin list; `AssignmentSubmission` model dengan `content`, `attachment_id`, `score`, `graded_by`, `graded_at`, `submitted_at`)
- **Endpoints**:
  - `POST /api/v1/me/assignments/:id/submissions` — student submit
  - `GET /api/v1/admin/assignments/:id/submissions` — admin list submissions
- **Prioritas**: P2
- **Dependency**: I2, E3
- **Acceptance**:
  - siswa bisa submit dan guru bisa melihat submission

### I4. Grade assignment submission
- **Status**: ✅ Implemented (`PUT /admin/submissions/:id/grade` — admin endpoint; `GradeSubmission` service method menerima `score` (0–100), audit log `assignment.graded`; validasi `ErrInvalidScore`; migration `000008_assignments.up.sql`; 4 service tests + 4 handler tests)
- **Endpoints**:
  - `PUT /api/v1/admin/submissions/:id/grade` — admin grade
- **Prioritas**: P2
- **Dependency**: I3
- **Acceptance**:
  - nilai tugas tersimpan dan bisa diambil kembali

---

## Epic J — Audit, observability, dan operasi

### J1. Audit log service
- **Status**: ✅ Implemented (minimal)
- **Prioritas**: P0
- **Dependency**: A3, B5
- **Task**:
  - log login
  - log start exam
  - log save/submit dan aksi ops penting
- **Acceptance**:
  - aksi kritis tercatat dengan user ID dan request ID

### J2. Health endpoint
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: A1, B5
- **Acceptance**:
  - `GET /api/v1/health` tersedia

### J3. Error format dan correlation
- **Status**: ✅ Implemented (`ErrorEnvelope` menyertakan `request_id` dari context; `RequestID` middleware menghasilkan/meneruskan `X-Request-ID` di setiap response)
- **Prioritas**: P0
- **Dependency**: A5, A3
- **Acceptance**:
  - error penting punya request correlation

### J4. Metrics plan dan instrumentation
- **Prioritas**: P2
- **Dependency**: Epic G, Epic H
- **Acceptance**:
  - metrik inti exam dapat diukur

---

## Epic K — Security baseline execution

### K1. Input validation framework
- **Status**: ✅ Implemented (baseline)
- **Prioritas**: P0
- **Dependency**: A1
- **Acceptance**:
  - body, path, dan query invalid ditolak konsisten

### K2. Query safety review
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: B5
- **Detail**:
  - audit grep `fmt.Sprintf.*SELECT|INSERT|UPDATE|DELETE` di semua repository → hanya ditemukan di `masterdata/repository.go`
  - `masterdata/repository.go`: `fmt.Sprintf` dipakai untuk table name interpolation (bukan user input); **hardening dilakukan** dengan menambahkan `allowedTables` allowlist + `validateTable()` yang dipanggil di awal setiap method; table name tidak pernah melewati nilai selain closed set: `classes`, `levels`, `departments`, `subjects`, `exam_types`, `exam_sessions`
  - semua domain lain (auth, users, students, exams, exambanks, assignments, materials, results, runtimeexam) menggunakan parameterized query `?` secara konsisten
- **Acceptance**:
  - semua query menggunakan parameterization ✅
  - satu-satunya `fmt.Sprintf` table-name dilindungi allowlist ✅

### K3. Upload security enforcement
- **Status**: ✅ Implemented
- **Prioritas**: P1
- **Dependency**: E3
- **Detail**:
  - buat `internal/storage` package dengan `ValidateUpload(*multipart.FileHeader, ValidationOptions) error`
  - whitelist MIME types: `image/jpeg`, `image/png`, `image/gif`, `image/webp`, `application/pdf`, `audio/mpeg`, `video/mp4`
  - whitelist extensions: `.jpg`, `.jpeg`, `.png`, `.gif`, `.webp`, `.pdf`, `.mp3`, `.mp4`
  - validasi 4 lapis: ukuran, MIME type, extension, MIME↔extension consistency check (cegah extension spoofing)
  - `POST /admin/upload` endpoint via `UploadHandler.Upload` — safe filename (timestamp+ext), tidak memakai filename asli
  - 8 unit test di `internal/storage/storage_test.go`
- **Acceptance**:
  - whitelist ext/mime/size aktif ✅
  - MIME↔extension mismatch ditolak ✅

### K4. Secret management
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: A2
- **Detail**:
  - semua secret dari environment variable, tidak ada hardcoded secret
  - `config.Validate()` menolak `AUTH_JWT_SECRET=""` untuk mode jwt
  - tambahan guard: jika `APP_ENV=production` dan `AUTH_JWT_SECRET == "change-me-in-production"` → error saat startup
  - tambahan guard: jika `APP_ENV=production` dan `len(AUTH_JWT_SECRET) < 32` → error saat startup
- **Acceptance**:
  - tidak ada secret hard-coded ✅
  - default JWT secret ditolak di production ✅

### K5. Security headers
- **Status**: ✅ Implemented (`SecurityHeaders()` middleware aktif di router — `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `X-XSS-Protection`, `Strict-Transport-Security`, `Permissions-Policy`)
- **Prioritas**: P1
- **Dependency**: A4
- **Acceptance**:
  - header keamanan dasar aktif

### K6. Access control tests
- **Status**: ✅ Implemented (unauthorized access pada student endpoints ter-cover di `runtime_exam_handler_test.go` — tanpa claims dan dengan role admin)
- **Prioritas**: P1
- **Dependency**: C5
- **Acceptance**:
  - broken access control dasar ter-cover test

---

## Epic L — Data migration program

### L1. Inventory tabel legacy
- **Prioritas**: P0
- **Dependency**: akses schema legacy
- **Acceptance**:
  - semua tabel sumber utama terdaftar

### L2. Mapping spec legacy ke target
- **Prioritas**: P0
- **Dependency**: B3, L1
- **Acceptance**:
  - tiap tabel penting punya aturan mapping

### L3. Data audit checklist execution
- **Prioritas**: P0
- **Dependency**: L1
- **Task**:
  - cari duplicate username
  - cari orphan answers
  - cari orphan scores
  - cari inkonsistensi data inti
- **Acceptance**:
  - temuan kualitas data terdokumentasi

### L4. ETL script master data
- **Prioritas**: P1
- **Dependency**: L2, L3, B4
- **Acceptance**:
  - master data bisa dimigrasikan ke schema baru

### L5. ETL script content data
- **Prioritas**: P1
- **Dependency**: L4
- **Acceptance**:
  - bank soal, materi, dan tugas bisa dimigrasikan

### L6. ETL script runtime dan historical results
- **Prioritas**: P1
- **Dependency**: Epic G, Epic H stabil
- **Acceptance**:
  - sample hasil historis cocok

### L7. Validation report
- **Prioritas**: P1
- **Dependency**: L4, L5, L6
- **Acceptance**:
  - jumlah record dan sample scoring tervalidasi

### L8. Cutover runbook
- **Prioritas**: P1
- **Dependency**: L7
- **Acceptance**:
  - langkah cutover terdokumentasi dan bisa diulang

---

## Epic M — Dokumentasi engineering

### M1. README backend
- **Prioritas**: P0
- **Dependency**: A1, A2
- **Acceptance**:
  - ada cara run local, config, dan migration

### M2. API docs / OpenAPI ✅ Implemented
- **Prioritas**: P1
- **Dependency**: endpoint inti tersedia
- **Deliverable**:
  - `rewrite/openapi.yaml` ✅ — OpenAPI 3.0.3, 70+ endpoint terdokumentasi
- **Acceptance**:
  - endpoint utama terdokumentasi ✅
- **Catatan implementasi**:
  - Mencakup seluruh route: Auth, Runtime Exam, Results, Exam Management, Exam Banks, Questions, Materials, Assignments, Users, Students, Master Data (6 resource), Audit Logs, Upload
  - Semua schema request/response sesuai model Go aktual
  - Security scheme: BearerAuth (JWT HS256)
  - Reusable components: schemas, responses, parameters

### M3. ADR / decision records
- **Prioritas**: P1
- **Dependency**: keputusan arsitektur penting
- **Acceptance**:
  - auth, ID strategy, migration tool, dan storage terdokumentasi

### M4. Migration runbook docs
- **Prioritas**: P1
- **Dependency**: Epic L
- **Acceptance**:
  - proses migrasi bisa diikuti langkah demi langkah

---

## Epic N — Testing dan quality gates

### N1. Test harness dasar
- **Status**: ✅ Implemented
- **Prioritas**: P0
- **Dependency**: A1
- **Acceptance**:
  - unit test dapat dijalankan di local/CI

### N2. Unit test auth service
- **Status**: ✅ Implemented (baseline)
- **Prioritas**: P0
- **Dependency**: Epic C
- **Acceptance**:
  - login, password, dan token logic ter-cover

### N3. Unit test exam runtime service
- **Status**: ✅ Implemented (21 tests: ListActiveExams, StartOrResume, ListQuestions, GetQuestion, SaveAnswer normalization, MarkDoubtful, Submit, RecoveryState, Sync)
- **Prioritas**: P0
- **Dependency**: Epic G
- **Acceptance**:
  - start, save, submit, dan recovery ter-cover

### N4. Integration test repository
- **Status**: ✅ Implemented
- **Prioritas**: P1
- **Dependency**: B5
- **Task**:
  - `internal/testdb/testdb.go` — helper package (`//go:build integration`): `InitOnce`, `GetRaw`, `GetClient`, `Cleanup`, `MustExec`, `LastInsertID`
  - `internal/auth/repository_integration_test.go` — `FindByUsername` (found/not-found/inactive), `FindByID` (found/not-found)
  - `internal/runtimeexam/repository_integration_test.go` — `GetOrCreateAttempt` (create + idempotent), `UpsertAnswer` (insert + update), `SubmitAttempt` (status change + idempotent), `ListAnswers`
  - `internal/results/repository_integration_test.go` — `UpsertResult` (insert + idempotent), `GetResultByAttemptID` (found/not-found), `UpdateEssayScore`, `ListResultsByExamID`, `GetAttemptContext`
- **Run**: `go test -tags integration -v ./internal/auth/ ./internal/runtimeexam/ ./internal/results/`
- **Env vars**: `TEST_DB_HOST`, `TEST_DB_PORT`, `TEST_DB_USER`, `TEST_DB_PASSWORD`, `TEST_DB_NAME` (default: `cbt_test`)
- **Acceptance**:
  - query utama lolos pada DB test ✅

### N5. End-to-end happy path minimal
- **Prioritas**: P1
- **Dependency**: Epic C, F, G, H minimal
- **Task**:
  - login siswa
  - mulai ujian
  - simpan jawaban
  - submit ujian
  - lihat hasil
- **Acceptance**:
  - alur lengkap berjalan

### N6. Edge-case tests wajib
- **Status**: ✅ Implemented (double submit idempoten, save/mark saat submitted ditolak, input kosong ditolak, question not in snapshot, mismatched attemptID, unauthorized tanpa claims, unauthorized role admin di student endpoint, invalid param ID)
- **Prioritas**: P0
- **Dependency**: Epic G
- **Task**:
  - double submit ✅
  - repeated save answer ✅
  - unauthorized access ✅
  - recovery setelah response hilang ✅ (via RecoveryState zero-ID guard)
- **Acceptance**:
  - edge case inti tidak merusak data

---

## 5. Urutan implementasi yang direkomendasikan

### Fase 0 — Keputusan desain
1. `B1` finalisasi konvensi schema ✅
2. `C1` putuskan strategi auth final ✅ → `rewrite/ADR-auth-strategy.md`
3. `G1` spesifikasi state machine exam attempt ✅

### Fase 1 — Foundation runnable
4. `A1`–`A5`
5. `B2`, `B4`, `B5`
6. `J2`, `J3`, `K1`, `K4`
7. `M1`, `N1`

### Fase 2 — Auth dan master basics
8. `C2`–`C5`
9. `D1`–`D4`
10. `J1`

### Fase 3 — Exam core
11. `E1`–`E4`
12. `F1`–`F3`
13. `G2`, `G4`, `G5`, `G7`, `G8`, `G9`, `G10`
14. `H1`, `H3`, `H4`, `H5`
15. `N2`, `N3`, `N6`

### Fase 4 — Migration dan parity modules
16. `L1`–`L8` ✅
17. `I1`–`I4` ✅
18. `M2`–`M4` ✅ (`M2` → `openapi.yaml`, `M3` → ADR lengkap, `M4` → runbook)
19. `N4` ✅, `N5` ❌ (outstanding)

---

## 6. Critical path

Jalur kritis implementasi backend ujian:
- `B1` — schema decision
- `C1` — auth decision
- `G1` — attempt state machine
- `A1`–`A5` — project bootstrap
- `B2`–`B5` — database ready
- `C2`–`C5` — auth live
- `F1`–`F3` — scheduling live
- `G2`–`G10` — runtime live
- `H1`–`H5` — result live
- `N3`, `N6` — edge-case coverage

Jika tiga keputusan awal (`B1`, `C1`, `G1`) tidak difinalkan, implementasi akan mudah bolak-balik.

---

## 7. Sprint awal yang realistis

### Sprint 1 — Foundation runnable
- `A1`–`A5`
- `B2`
- `B5`
- `J2`
- `K1`
- `M1`
- `N1`

### Sprint 2 — DB dan auth
- `B1`–`B4`
- `C1`–`C5`
- `J1`
- `K4`
- `N2`

### Sprint 3 — Master data dan exam setup
- `D1`–`D4`
- `E1`–`E2`
- `F1`–`F2`

### Sprint 4 — Exam runtime MVP
- `G1`–`G5`
- `G7`–`G9`
- `H1`
- `H3`
- `N3`
- `N6`

### Sprint 5 — Recovery, result rules, dan hardening
- `G8`
- `G10`
- `H4`–`H5`
- `K3`
- `K5`
- `M2`

---

## 8. Risiko utama dan mitigasi

### Risiko utama
1. business rule legacy tersembunyi di kode lama
2. scoring legacy tidak identik dengan sistem baru
3. schema berubah terlalu sering di tengah implementasi
4. offline/recovery contract tidak tajam sejak awal
5. submit final tidak benar-benar idempotent
6. data historis legacy kotor dan tidak konsisten

### Mitigasi
- buat ADR untuk auth, schema, dan attempt state machine
- siapkan golden sample untuk validasi scoring
- buat test khusus retry, double-submit, dan recovery
- audit log untuk start/save/submit/finalization
- jangan publish result sebelum final sync tervalidasi
- lakukan data audit sebelum ETL penuh

---

## 9. Definition of Done per milestone

### Milestone M1 — Backend foundation ready
Selesai jika:
- aplikasi bisa start
- config valid
- DB terhubung
- migration berjalan
- health endpoint tersedia
- logging dan request ID aktif

### Milestone M2 — Auth dan master ready
Selesai jika:
- login berjalan
- endpoint protected aman
- role guard aktif
- master data inti bisa dikelola via API

### Milestone M3 — Exam runtime MVP ready
Selesai jika:
- siswa bisa mulai ujian
- soal bisa dimuat
- jawaban bisa disimpan berkala
- submit final idempotent
- hasil final tersimpan aman

### Milestone M4 — Migration ready
Selesai jika:
- mapping legacy lengkap
- dry-run migrasi sukses
- sample validasi data lolos

---

## 10. Artefak lanjutan yang direkomendasikan

Agar implementasi tidak mudah revisi di tengah jalan, sebaiknya dibuat dokumen lanjutan berikut:
- `rewrite/ADR-auth-strategy.md` ✅ Selesai
- `rewrite/ADR-id-and-schema-convention.md` ✅ Selesai
- `rewrite/exam-runtime-state-machine.md` ✅ Selesai
- `rewrite/schema-target.md` ✅ Selesai
- `rewrite/legacy-to-target-mapping.md` ✅ Selesai

---

## 11. Ringkasan eksekusi

Roadmap ini menempatkan **exam runtime reliability** sebagai pusat implementasi, sejalan dengan PRD rewrite yang menekankan:
- submit aman,
- recovery state ujian,
- pencegahan nilai 0 prematur,
- observability untuk insiden operasional,
- migrasi data yang tervalidasi.

Urutan kerja yang disarankan adalah:
1. finalkan keputusan arsitektur inti,
2. bangun fondasi proyek,
3. hidupkan auth dan database,
4. implement exam scheduling dan runtime,
5. tambahkan scoring, hardening, dan migrasi.
