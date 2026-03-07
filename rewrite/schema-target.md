# Schema Target
## CandyCBT Rewrite ke Go + Echo + MySQL

- **Versi**: 1.0
- **Tanggal**: 7 Maret 2026
- **Epic terkait**: `B3. Desain schema target inti`

---

## 1. Tujuan

Dokumen ini mendefinisikan schema target awal untuk domain inti backend rewrite.

Status dokumen ini:
- cukup detail untuk jadi acuan implementasi repository dan migration berikutnya,
- belum seluruh tabel di-migrate ke SQL aktual,
- menjadi baseline desain sampai domain exam runtime dan master data diperinci lebih lanjut.

---

## 2. Konvensi umum

Mengikuti keputusan di `rewrite/ADR-id-and-schema-convention.md`:
- primary key default: `BIGINT AUTO_INCREMENT`
- naming: `snake_case`
- default audit fields: `created_at`, `updated_at`
- hard delete default
- relation inti menggunakan foreign key eksplisit

---

## 3. Domain schema inti

## 3.1 Identity & Access

### `users`
Tujuan: akun admin, guru, pengawas, dan user non-student lainnya.

Kolom inti:
- `id` BIGINT PK
- `username` VARCHAR(100) UNIQUE NOT NULL
- `password_hash` VARCHAR(255) NOT NULL
- `display_name` VARCHAR(150) NOT NULL
- `role` VARCHAR(50) NOT NULL
- `is_active` BOOLEAN NOT NULL DEFAULT TRUE
- `created_at` TIMESTAMP NOT NULL
- `updated_at` TIMESTAMP NOT NULL

Catatan:
- saat ini sudah diimplementasikan di migration baseline.
- role masih string tervalidasi aplikasi.

### `students`
Tujuan: identitas siswa yang ikut ujian.

Kolom inti:
- `id` BIGINT PK
- `student_number` VARCHAR(50) UNIQUE NOT NULL
- `full_name` VARCHAR(150) NOT NULL
- `class_id` BIGINT NOT NULL
- `level_id` BIGINT NOT NULL
- `department_id` BIGINT NOT NULL
- `username` VARCHAR(100) UNIQUE NOT NULL
- `password_hash` VARCHAR(255) NOT NULL
- `is_active` BOOLEAN NOT NULL DEFAULT TRUE
- `created_at` TIMESTAMP NOT NULL
- `updated_at` TIMESTAMP NOT NULL

FK:
- `class_id -> classes.id`
- `level_id -> levels.id`
- `department_id -> departments.id`

---

## 3.2 Academic Master Data

### `classes`
- `id`
- `name` UNIQUE
- `created_at`
- `updated_at`

### `levels`
- `id`
- `name` UNIQUE
- `created_at`
- `updated_at`

### `departments`
- `id`
- `name` UNIQUE
- `code` UNIQUE
- `created_at`
- `updated_at`

### `subjects`
- `id`
- `name`
- `code` UNIQUE
- `created_at`
- `updated_at`

### `exam_types`
- `id`
- `name` UNIQUE
- `created_at`
- `updated_at`

### `exam_sessions`
- `id`
- `name` UNIQUE
- `start_time` NULLABLE
- `end_time` NULLABLE
- `created_at`
- `updated_at`

---

## 3.3 Exam Catalog

### `exam_banks`
- `id`
- `subject_id` FK
- `title`
- `description`
- `created_by` FK -> users.id
- `created_at`
- `updated_at`

### `questions`
- `id`
- `exam_bank_id` FK
- `question_type` VARCHAR(30)
- `prompt` TEXT
- `option_a` TEXT NULL
- `option_b` TEXT NULL
- `option_c` TEXT NULL
- `option_d` TEXT NULL
- `option_e` TEXT NULL
- `correct_answer` TEXT NULL
- `weight` DECIMAL NULL
- `attachment_id` BIGINT NULL
- `created_at`
- `updated_at`

### `attachments`
- `id`
- `storage_driver`
- `original_name`
- `stored_name`
- `mime_type`
- `size_bytes`
- `path`
- `visibility`
- `created_at`
- `updated_at`

---

## 3.4 Exam Scheduling

### `exams`
- `id`
- `exam_bank_id` FK
- `title`
- `exam_type_id` FK
- `session_id` FK -> exam_sessions.id
- `duration_minutes`
- `start_at`
- `end_at`
- `token_required` BOOLEAN
- `show_result` BOOLEAN
- `status` VARCHAR(30)
- `created_at`
- `updated_at`

### `exam_tokens`
- `id`
- `exam_id` FK
- `token_value`
- `expires_at`
- `created_at`
- `updated_at`

---

## 3.5 Exam Runtime

### `exam_attempts`
- `id`
- `exam_id` FK
- `student_id` FK
- `status` VARCHAR(30)
- `started_at`
- `submitted_at` NULLABLE
- `finalized_at` NULLABLE
- `question_snapshot` JSON NULL
- `sync_status` VARCHAR(30)
- `created_at`
- `updated_at`

Unique:
- satu student tidak boleh punya attempt aktif ganda untuk exam yang sama sesuai business rule yang nanti difinalkan.

### `student_answers`
- `id`
- `exam_attempt_id` FK
- `question_id` FK
- `answer_text` TEXT NULL
- `answer_option` VARCHAR(20) NULL
- `is_doubtful` BOOLEAN DEFAULT FALSE
- `sync_status` VARCHAR(30)
- `answered_at` NULLABLE
- `created_at`
- `updated_at`

Unique:
- `UNIQUE(exam_attempt_id, question_id)`

### `exam_results`
- `id`
- `exam_attempt_id` FK UNIQUE
- `objective_score` DECIMAL NULL
- `essay_score` DECIMAL NULL
- `final_score` DECIMAL NULL
- `published_at` NULLABLE
- `created_at`
- `updated_at`

---

## 3.6 Learning Content

### `materials`
- `id`
- `subject_id` FK
- `title`
- `content` TEXT NULL
- `attachment_id` BIGINT NULL
- `created_by` BIGINT FK -> users.id
- `created_at`
- `updated_at`

### `assignments`
- `id`
- `subject_id` FK
- `title`
- `description` TEXT NULL
- `due_at` NULLABLE
- `created_by` BIGINT FK -> users.id
- `created_at`
- `updated_at`

### `assignment_submissions`
- `id`
- `assignment_id` FK
- `student_id` FK
- `attachment_id` BIGINT NULL
- `submission_text` TEXT NULL
- `score` DECIMAL NULL
- `submitted_at` NULLABLE
- `created_at`
- `updated_at`

Unique:
- kebijakan unique dapat berupa satu submission aktif per assignment per student, tergantung rule tugas.

---

## 3.7 Audit & Ops

### `audit_logs`
Tujuan: observability minimum untuk aksi penting.

Kolom inti:
- `id`
- `actor_type`
- `actor_id` NULLABLE
- `event_name`
- `entity_type`
- `entity_id` NULLABLE
- `request_id` NULLABLE
- `payload` JSON NULL
- `created_at`

Catatan:
- tabel ini sudah ada di migration baseline.

---

## 4. Prioritas migrasi schema fisik

Urutan implementasi migration SQL lanjutan:
1. `users`, `audit_logs` ✅ baseline ada
2. `classes`, `levels`, `departments`, `subjects`, `exam_types`, `exam_sessions`
3. `students`
4. `exam_banks`, `questions`, `attachments`
5. `exams`, `exam_tokens`
6. `exam_attempts`, `student_answers`, `exam_results`
7. `materials`, `assignments`, `assignment_submissions`

---

## 5. Acceptance Epic B3

Epic `B3` dianggap selesai secara desain jika:
- semua tabel inti memiliki definisi awal,
- relasi inti sudah dipetakan,
- unique constraint penting sudah diidentifikasi,
- migration berikutnya bisa diturunkan dari dokumen ini tanpa redefinisi besar.
