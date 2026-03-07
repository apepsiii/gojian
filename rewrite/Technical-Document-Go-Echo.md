# Technical Document
## Rewrite Architecture for Go + Echo + MySQL

- **Target stack**: Go, Echo, MySQL
- **Objective**: membangun backend modular, aman, teruji, dan maintainable untuk menggantikan sistem legacy.

---

## 1. Arsitektur Target

### 1.1 High-Level Architecture
- `API Layer` — Echo handlers dan route groups
- `Middleware Layer` — auth, logging, request ID, recovery, rate limit
- `Service Layer` — business rules domain
- `Repository Layer` — akses data MySQL
- `Storage Layer` — file uploads / object storage abstraction
- `Infrastructure Layer` — config, logger, migrations, background jobs

### 1.2 Domain Modules
- Auth
- Users
- Students
- Master Data
- Exam Bank
- Exam Scheduling
- Exam Runtime
- Scoring & Results
- Materials
- Assignments
- Audit & Monitoring

---

## 2. Struktur Project yang Disarankan

```text
/cmd/api
/internal/config
/internal/http
/internal/http/handler
/internal/http/middleware
/internal/domain
/internal/service
/internal/repository
/internal/model
/internal/auth
/internal/storage
/internal/logger
/internal/validation
/internal/worker
/migrations
/docs
/tests
```

---

## 3. Technical Principles

1. **Clean modular monolith** untuk fase awal.
2. **Context-first request flow** untuk tracing dan cancellation.
3. **Dependency injection sederhana** berbasis constructor.
4. **Structured logging** di seluruh request penting.
5. **Migration-based schema management**.
6. **DTO terpisah dari entity model** untuk API clarity.

---

## 4. Pilihan Teknis yang Direkomendasikan

### Core
- Go 1.23+ (atau versi stabil yang disepakati tim)
- Echo untuk HTTP framework
- `database/sql` + driver MySQL atau ORM ringan sesuai preferensi tim
- `golang-migrate` / `goose` untuk migrasi
- `zap` / `zerolog` / `slog` untuk structured logging
- `validator` untuk request validation

### Auth
- JWT access token + refresh token, atau session-based auth untuk admin panel
- bcrypt/argon2id untuk password hashing

### Docs
- OpenAPI / Swagger generation

### Testing
- unit test untuk service layer
- integration test untuk repository dan endpoint inti

---

## 5. Target Improvement terhadap Sistem Lama

### Dibanding legacy, sistem baru harus:
1. Tidak bergantung pada query raw yang tersebar.
2. Memiliki auth yang aman dan standard.
3. Menjamin idempotency operasi penting seperti submit ujian.
4. Menegakkan FK dan unique constraint nyata.
5. Memiliki contract API yang terdokumentasi.
6. Mudah diobservasi dan diuji.

---

## 6. Komponen Teknis Kritis

### 6.1 Auth Service
Tanggung jawab:
- login/logout
- token/session issuance
- role resolution
- password verification
- password reset flow (future)

### 6.2 Exam Runtime Service
Tanggung jawab:
- start attempt
- load next question / question navigation
- save answer
- mark doubtful flag
- submit final
- recover attempt state

### 6.3 Scoring Service
Tanggung jawab:
- scoring PG otomatis
- penilaian esai/tugas
- final result calculation
- publish result logic

### 6.4 Content Service
Tanggung jawab:
- materi
- tugas
- submission
- attachment metadata

---

## 7. Data Flow Ujian yang Disarankan

1. user login
2. fetch active exams for student
3. start exam attempt
4. create `exam_attempt`
5. load questions snapshot / randomized mapping
6. save answers incrementally
7. submit final via idempotent endpoint
8. scoring service calculate result
9. store final `exam_result`
10. audit log saved

---

## 8. Database Access Strategy

### Rekomendasi
- Gunakan repository layer per domain.
- Hindari business logic di handler.
- Gunakan transaction boundary di service layer untuk operasi kritis.

### Operasi yang wajib transaksi
- submit ujian final
- start attempt jika ada alokasi token/state awal
- penilaian final esai batch
- migrasi assignment submission yang menyentuh file metadata

---

## 9. Observability Plan

### Logging
- request ID
- user ID
- role
- route
- latency
- status code
- action specific event

### Metrics (opsional tahap awal, disarankan tahap lanjut)
- login success/fail count
- exam start count
- answer save latency
- exam submit success/fail
- DB query latency p95

### Error Monitoring
- central error format
- panic recovery middleware
- audit event untuk aksi kritis

---

## 10. Testing Strategy

### Unit tests
- service auth
- service exam runtime
- scoring logic
- assignment submission logic

### Integration tests
- repository queries
- migration smoke
- auth flow
- exam flow

### End-to-end scenario minimal
- siswa login
- mulai ujian
- simpan jawaban
- submit ujian
- lihat hasil

---

## 11. Deployment Strategy

### Environment yang disarankan
- local dev
- staging/lab clone
- production

### Konfigurasi
- gunakan env vars atau config file aman
- pisahkan secret per environment
- migration dijalankan sebagai langkah deployment yang terkontrol

---

## 12. Rewrite Risks

1. Business rule tersembunyi di kode lama
2. Ketidaksesuaian scoring dengan legacy
3. API contract terlalu cepat berubah kalau domain belum matang
4. File upload/attachment migration sering terlewat

### Mitigasi
- tulis contract test dan golden sample data
- validasi scoring dengan sample legacy
- freeze API contract per versi
- buat file inventory plan

---

## 13. Rekomendasi Prioritas Implementasi

### Fase 1
- auth
- config
- logger
- health endpoint
- DB migration setup
- user & role base

### Fase 2
- master data API
- subjects/classes/sessions/departments
- question bank API

### Fase 3
- exam scheduling API
- exam runtime API
- scoring baseline

### Fase 4
- materials & assignments API
- audit log write (✅ implemented: `audit.Service.Log` called from all domain services)
- audit log read (✅ implemented: `GET /admin/audit-logs` with filter by event_name/entity_type/actor_id + pagination)
- reporting baseline

### Fase 5
- optimization, metrics, hardening, test coverage expansion
- **J4 Metrics — P2 (planned, not yet implemented)**:
  - Metrics instrumentation via Prometheus or `expvar` middleware
  - Key signals: login success/fail count, exam start/submit count, answer-save latency, DB query latency p95
  - Recommended approach: Echo middleware counter → expose `GET /admin/metrics` (expvar) or `/metrics` (Prometheus scrape endpoint)
  - Blocker: requires infrastructure decision (pull vs push model, dashboard tooling)

---

## 14. Definition of Done

Sistem backend rewrite dianggap siap fase awal bila:
- auth stabil,
- master data API tersedia,
- exam runtime minimal berjalan end-to-end,
- schema migration tool berfungsi,
- API terdokumentasi,
- security baseline terpenuhi.
