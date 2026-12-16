# CandyCBT (`gojian`) — Go + Echo + MySQL

Rewrite modern sistem **Computer-Based Testing (CandyCBT)** menggunakan **Go**, **Echo v4**, dan **MySQL**, dengan arsitektur *modular monolith* (API-first) serta antarmuka Multi-Page Application (MPA) untuk **Backpanel (Admin/Guru)** dan **Portal Siswa**.

---

## Status Proyek

| Area | Status | Keterangan |
|---|---|---|
| **Backend API (`internal/`)** | ~95% | Auth JWT, Master Data, Bank Soal, Ujian, Exam Runtime, Scoring, Materi, Tugas, Audit Log, Upload Security |
| **Database & Migrasi (`migrations/`)** | Selesai | 8 pasang migrasi `goose` (`up`/`down`) + 3 script ETL migrasi data legacy |
| **Frontend (`web/`)** | FE-0 s/d FE-7 | Portal Backpanel (Users, Students, Bank Soal, Ujian, Monitoring, Hasil, Materi, Tugas, Audit Log) & Portal Siswa (Dashboard, Exam Room, Result) |
| **Dokumentasi (`rewrite/`)** | Lengkap | PRD, ADR, Schema Target, OpenAPI 3.0 (`openapi.yaml`), Roadmap BE & FE |

---

## Tech Stack

- **Backend:** Go, Echo v4, `slog` (structured logging), JWT HS256
- **Database:** MySQL + `goose` (schema migration)
- **Frontend:** HTML + Vanilla JS + Tailwind CSS (W3CRM base), DataTables, SweetAlert2, Toastr
- **Testing:** Go `testing` (unit test & integration test dengan build tag `integration`)

---

## Struktur Direktori

```text
cmd/api/               # Entrypoint HTTP server
internal/
  app/                 # Wiring aplikasi
  assignments/         # Tugas & pengumpulan siswa
  audit/               # Audit logging
  auth/                # Login, refresh, logout, password hashing, seed
  config/              # Loader & validasi environment variable
  db/                  # MySQL client & health check
  exambanks/           # Bank soal, butir soal, attachment metadata
  exams/               # Jadwal ujian, aktivasi, token
  http/                # Handler, middleware (auth, CSRF, rate limit, security headers), router
  logger/              # Structured logger
  masterdata/          # Classes, levels, departments, subjects, exam_types, exam_sessions
  materials/           # Materi pembelajaran
  repository/          # Base repository & transaction helper
  results/             # Auto scoring PG, manual grading esai, publish policy
  runtimeexam/         # Start/resume attempt, navigasi, save answer, doubtful, sync, submit
  storage/             # Validasi upload 4 lapis (size, MIME, ext, spoofing check)
  students/            # Manajemen siswa
  testdb/              # Helper integration test DB
  users/               # Manajemen user (admin/teacher/proctor)
  validation/          # Helper validasi request
migrations/            # 000001..000008 up/down SQL + etl/
rewrite/               # Dokumen arsitektur, ADR, roadmap BE/FE, openapi.yaml
web/
  assets/              # CSS, JS app modules (api.js, auth.js, utils.js), vendor
  backpanel/           # Portal Admin/Guru
  student/             # Portal Siswa (login, dashboard, exam-room, result)
```

---

## Menjalankan Aplikasi (Local Development)

### 1. Prasyarat
- Go 1.23+
- MySQL 8.0+ / MariaDB

### 2. Konfigurasi Environment
Variabel utama (memiliki default aman untuk local development):
- `APP_NAME`, `APP_ENV` (`local` / `production`), `HTTP_ADDRESS` (default `:8080`)
- `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`
- `DB_PING_ON_STARTUP`
- `AUTH_MODE`, `AUTH_JWT_SECRET` (di `production` wajib minimal 32 karakter dan bukan default)
- `RATE_LIMIT_LOGIN_MAX_ATTEMPTS`, `RATE_LIMIT_LOGIN_WINDOW`

### 3. Jalankan Server
```bash
go run ./cmd/api
```

### 4. Akses Aplikasi
- **Health Check:** `http://localhost:8080/api/v1/health`
- **Login Backpanel (Admin/Guru):** `http://localhost:8080/backpanel/auth/login.html`
- **Login Siswa:** `http://localhost:8080/student/auth/login.html`

> **Akun Admin Default (dari migrasi awal):**
> - Username: `admin`
> - Password: `admin123`
>
> *Segera ganti password pada environment non-lokal.*

---

## Ringkasan Endpoint API (`/api/v1`)

Dokumentasi lengkap seluruh 70+ endpoint tersedia di [`rewrite/openapi.yaml`](./rewrite/openapi.yaml).

- **Public & Auth:** `GET /health`, `GET /csrf-token`, `POST /auth/login`, `POST /auth/refresh`, `GET /auth/me`, `POST /auth/logout`
- **Student Runtime (`/me/...`):**
  - Ujian: `GET /me/exams/active`, `POST /me/exams/:examId/start`, `GET /me/exams/:examId/recovery`, `POST /me/exams/:examId/sync`, `POST /me/exams/:examId/submit`, `GET /me/exams/:examId/result`
  - Soal: `GET /me/exams/:examId/questions`, `PUT /me/exams/:examId/questions/:questionId/answer`, `PUT /me/exams/:examId/questions/:questionId/doubtful`
  - Materi & Tugas: `GET /me/materials`, `POST /me/assignments/:id/submissions`
- **Admin / Staff (`/admin/...`):**
  - Manajemen: `users`, `students`, `classes`, `levels`, `departments`, `subjects`, `exam-types`, `sessions`
  - Ujian: `exam-banks`, `questions`, `exams` (`activate`, `deactivate`, `token/refresh`, `participants/status`), `results`, `essay-grade`
  - Konten & Ops: `materials`, `assignments`, `submissions/:id/grade`, `audit-logs`, `upload`

---

## Testing

```bash
# Unit test seluruh package
go test ./...

# Integration test repository (membutuhkan MySQL test DB)
go test -tags integration -v ./internal/auth/ ./internal/runtimeexam/ ./internal/results/
```

---

## Dokumentasi Lanjutan (`rewrite/`)

- [`rewrite/implementation-roadmap.md`](./rewrite/implementation-roadmap.md) — Roadmap & status backend
- [`rewrite/fe-implementation-roadmap.md`](./rewrite/fe-implementation-roadmap.md) — Roadmap & checklist frontend
- [`rewrite/openapi.yaml`](./rewrite/openapi.yaml) — Spesifikasi OpenAPI 3.0.3
- [`rewrite/schema-target.md`](./rewrite/schema-target.md) — Desain skema database target
- [`rewrite/migration-runbook.md`](./rewrite/migration-runbook.md) — Panduan migrasi database & ETL
