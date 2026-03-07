# CBT APEP Backend Scaffold

Backend scaffold awal untuk rewrite `CandyCBT` menggunakan **Go**, **Echo**, dan **MySQL**.

## Yang sudah tersedia

- struktur project modular minimal
- bootstrap server di `cmd/api`
- config berbasis environment variable
- structured logging
- DB client base dengan ping opsional saat startup
- request ID middleware
- security headers middleware
- recovery middleware
- response envelope standar
- health endpoint `GET /api/v1/health`
- auth module minimal (`POST /api/v1/auth/login`, `GET /api/v1/auth/me`)
- role guard middleware untuk endpoint berbasis role
- repository base dan transaction helper awal
- audit log service minimal
- CRUD users admin-only
- CRUD students admin-only
- CRUD master data inti admin-only (`classes`, `levels`, `departments`, `subjects`, `exam_types`, `exam_sessions`)
- CRUD exam banks + questions admin-only
- metadata attachment dasar untuk soal
- CRUD exam scheduling + activation workflow + token refresh admin-only
- runtime ujian siswa baseline (`active exams`, `start/resume`, navigation, save answer, doubtful, submit)
- scoring dan results baseline untuk soal objektif + publish policy awal
- CRUD materials admin-only
- migration baseline awal di folder `migrations/`
- dokumen roadmap implementasi di `rewrite/implementation-roadmap.md`
- ADR schema convention di `rewrite/ADR-id-and-schema-convention.md`
- ADR migration tooling di `rewrite/ADR-migration-tooling.md`
- target schema awal di `rewrite/schema-target.md`
- migration runbook awal di `rewrite/migration-runbook.md`

## Struktur utama

```text
cmd/api
internal/app
internal/auth
internal/audit
internal/config
internal/db
internal/repository
internal/http/handler
internal/http/middleware
internal/http/response
internal/http/router
internal/logger
internal/exambanks
internal/exams
internal/masterdata
internal/runtimeexam
internal/students
internal/users
migrations
rewrite
```

## Environment variables utama

- `APP_NAME`
- `APP_ENV`
- `HTTP_ADDRESS`
- `HTTP_REQUEST_TIMEOUT`
- `DB_HOST`
- `DB_PORT`
- `DB_NAME`
- `DB_USER`
- `DB_PASSWORD`
- `DB_MAX_OPEN_CONNS`
- `DB_MAX_IDLE_CONNS`
- `DB_CONN_MAX_LIFETIME`
- `DB_PING_ON_STARTUP`
- `AUTH_MODE`
- `AUTH_JWT_SECRET`
- `REQUEST_BODY_BYTES`

Semua punya default aman untuk local development.

## Menjalankan aplikasi

```bash
go run ./cmd/api
```

Lalu buka:

- `http://localhost:8080/api/v1/health`

## Auth seed default

Migration awal auth menambahkan 1 user admin default:

- username: `admin`
- password: `admin123`
- role: `admin`

Ganti segera pada environment non-lokal.

## Contoh flow auth

`POST /api/v1/auth/login`

Request body:

```json
{
	"username": "admin",
	"password": "admin123"
}
```

Response sukses akan mengembalikan access token Bearer. Gunakan token itu untuk memanggil `GET /api/v1/auth/me` dengan header `Authorization: Bearer <token>`.

## Contoh endpoint role-protected

- `GET /api/v1/admin/dashboard`
- `GET /api/v1/admin/users`
- `POST /api/v1/admin/users`
- `GET /api/v1/admin/users/:id`
- `PUT /api/v1/admin/users/:id`
- `DELETE /api/v1/admin/users/:id`
- `GET /api/v1/admin/students`
- `POST /api/v1/admin/students`
- `GET /api/v1/admin/students/:id`
- `PUT /api/v1/admin/students/:id`
- `DELETE /api/v1/admin/students/:id`
- `GET /api/v1/admin/classes`
- `GET /api/v1/admin/levels`
- `GET /api/v1/admin/departments`
- `GET /api/v1/admin/subjects`
- `GET /api/v1/admin/exam-types`
- `GET /api/v1/admin/sessions`
- `GET /api/v1/admin/exam-banks`
- `POST /api/v1/admin/exam-banks`
- `GET /api/v1/admin/exam-banks/:id`
- `PUT /api/v1/admin/exam-banks/:id`
- `DELETE /api/v1/admin/exam-banks/:id`
- `GET /api/v1/admin/exams`
- `POST /api/v1/admin/exams`
- `GET /api/v1/admin/exams/:id`
- `PUT /api/v1/admin/exams/:id`
- `DELETE /api/v1/admin/exams/:id`
- `POST /api/v1/admin/exams/:id/activate`
- `POST /api/v1/admin/exams/:id/deactivate`
- `POST /api/v1/admin/exams/:id/token/refresh`
- `GET /api/v1/me/exams/active`
- `POST /api/v1/me/exams/:examId/start`
- `GET /api/v1/me/exams/:examId/questions`
- `GET /api/v1/me/exams/:examId/questions/:questionId`
- `PUT /api/v1/me/exams/:examId/questions/:questionId/answer`
- `PUT /api/v1/me/exams/:examId/questions/:questionId/doubtful`
- `GET /api/v1/me/exams/:examId/recovery`
- `POST /api/v1/me/exams/:examId/sync`
- `POST /api/v1/me/exams/:examId/submit`
- `GET /api/v1/me/exams/:examId/result`
- `GET /api/v1/admin/exam-banks/:id/questions`
- `POST /api/v1/admin/exam-banks/:id/questions`
- `GET /api/v1/admin/questions/:id`
- `PUT /api/v1/admin/questions/:id`
- `DELETE /api/v1/admin/questions/:id`
- `POST /api/v1/admin/exams/:id/score/:studentId`
- `GET /api/v1/admin/exams/:id/results`
- `GET /api/v1/admin/materials`
- `POST /api/v1/admin/materials`
- `GET /api/v1/admin/materials/:id`
- `PUT /api/v1/admin/materials/:id`
- `DELETE /api/v1/admin/materials/:id`

Endpoint ini membutuhkan:
- token valid
- role `admin`

## Audit log saat ini

Saat ini audit log minimal sudah mencatat:

- login sukses
- user dibuat
- user diubah
- user dihapus

Jika DB belum aktif, audit log akan no-op agar development scaffold tetap ringan.

## Catatan migration

Folder `migrations/` saat ini berisi baseline SQL awal dan seed auth default.
Tool migrasi yang dipilih untuk fase awal adalah **`goose`**.
Wiring command migration ke task runner aplikasi belum dipasang otomatis, tetapi keputusan tooling, runbook, dan schema target awal sudah terdokumentasi di folder `rewrite/`.

## Langkah berikutnya yang direkomendasikan

1. finalkan strategi refresh/logout/revocation auth production-grade
2. turunkan `rewrite/schema-target.md` menjadi migration domain berikutnya
3. tambahkan wrapper command/task untuk `goose`
4. implement master data domain berikutnya
5. lanjut ke exam runtime engine
