# API Plan Documentation
## Go + Echo Rewrite API Plan

- **Style**: REST API
- **Versioning**: `/api/v1`
- **Format**: JSON
- **Auth**: Bearer token / session-based hybrid (diputuskan saat technical design final)

---

## 1. Desain Prinsip API

1. API berbasis domain.
2. Response format konsisten.
3. Versioning eksplisit.
4. Endpoint kritis bersifat idempotent bila perlu.
5. API siap didokumentasikan ke OpenAPI/Swagger.

---

## 2. Domain API

### Auth
- login
- logout
- refresh token
- current profile

### Master Data
- users
- students
- classes
- levels
- departments
- subjects
- exam types
- sessions

### Exam Bank
- exam banks
- questions
- attachments

### Exam Scheduling
- exams
- exam activation
- tokens
- participant status

### Exam Runtime
- active exams for student
- start attempt
- get question list/numbering
- get question detail
- save answer
- mark doubtful
- submit exam
- result summary

### Learning
- materials
- assignments
- assignment submissions

### Reporting & Audit
- scores
- exam results
- audit logs
- announcements

---

## 3. Response Contract Standar

### Success
```json
{
  "success": true,
  "message": "ok",
  "data": {},
  "meta": {}
}
```

### Error
```json
{
  "success": false,
  "message": "validation error",
  "errors": [
    {
      "field": "username",
      "message": "username is required"
    }
  ]
}
```

---

## 4. Endpoint Plan Awal

## 4.1 Auth

### `POST /api/v1/auth/login`
**Use case**: login siswa/admin/guru/pengawas

Request:
- `username`
- `password`

Response:
- access/session info
- role
- basic profile

### `POST /api/v1/auth/logout`
### `POST /api/v1/auth/refresh`
### `GET /api/v1/auth/me`

---

## 4.2 Students & Users

### `GET /api/v1/students`
### `POST /api/v1/students`
### `GET /api/v1/students/:id`
### `PUT /api/v1/students/:id`
### `DELETE /api/v1/students/:id`

### `GET /api/v1/users`
### `POST /api/v1/users`
### `GET /api/v1/users/:id`
### `PUT /api/v1/users/:id`
### `DELETE /api/v1/users/:id`

---

## 4.3 Master Data

### `GET /api/v1/classes`
### `POST /api/v1/classes`
### `GET /api/v1/departments`
### `GET /api/v1/subjects`
### `GET /api/v1/exam-types`
### `GET /api/v1/sessions`

---

## 4.4 Exam Banks

### `GET /api/v1/exam-banks`
### `POST /api/v1/exam-banks`
### `GET /api/v1/exam-banks/:id`
### `PUT /api/v1/exam-banks/:id`
### `DELETE /api/v1/exam-banks/:id`

### `GET /api/v1/exam-banks/:id/questions`
### `POST /api/v1/exam-banks/:id/questions`
### `GET /api/v1/questions/:id`
### `PUT /api/v1/questions/:id`
### `DELETE /api/v1/questions/:id`

---

## 4.5 Exams / Scheduling

### `GET /api/v1/exams`
### `POST /api/v1/exams`
### `GET /api/v1/exams/:id`
### `PUT /api/v1/exams/:id`
### `DELETE /api/v1/exams/:id`

### `POST /api/v1/exams/:id/activate`
### `POST /api/v1/exams/:id/deactivate`
### `POST /api/v1/exams/:id/token/refresh`
### `GET /api/v1/exams/:id/participants/status`

---

## 4.6 Exam Runtime (Student)

### `GET /api/v1/me/exams/active`
Daftar ujian aktif untuk siswa login.

### `POST /api/v1/me/exams/:examId/start`
Membuat / melanjutkan exam attempt.

### `GET /api/v1/me/exams/:examId/questions`
Mengembalikan numbering/status soal.

### `GET /api/v1/me/exams/:examId/questions/:questionId`
Mengambil detail satu soal.

### `PUT /api/v1/me/exams/:examId/questions/:questionId/answer`
Menyimpan jawaban PG/esai.

### `PUT /api/v1/me/exams/:examId/questions/:questionId/doubtful`
Menandai ragu-ragu.

### `POST /api/v1/me/exams/:examId/submit`
Submit final ujian. Harus idempotent.

### `GET /api/v1/me/exams/:examId/result`
Mengambil hasil jika aturan exam mengizinkan.

---

## 4.7 Materials & Assignments

### `GET /api/v1/materials`
### `POST /api/v1/materials`
### `GET /api/v1/materials/:id`
### `PUT /api/v1/materials/:id`
### `DELETE /api/v1/materials/:id`

### `GET /api/v1/assignments`
### `POST /api/v1/assignments`
### `GET /api/v1/assignments/:id`
### `PUT /api/v1/assignments/:id`
### `DELETE /api/v1/assignments/:id`

### `POST /api/v1/assignments/:id/submissions`
### `GET /api/v1/assignments/:id/submissions`
### `PUT /api/v1/submissions/:id/grade`

---

## 4.8 Results & Reporting

### `GET /api/v1/results`
### `GET /api/v1/results/:id`
### `GET /api/v1/exams/:id/results`
### `GET /api/v1/reports/exams/:id/summary`

---

## 4.9 Audit & Ops

### `GET /api/v1/audit-logs`
### `GET /api/v1/announcements`
### `POST /api/v1/announcements`
### `GET /api/v1/health`

---

## 5. Middleware Plan

- Recovery
- Request ID
- Logging
- Auth
- Role Authorization
- Rate Limiting
- Timeout
- CORS

---

## 6. Idempotency Requirements

Endpoint berikut wajib diperlakukan idempotent atau aman dari double submit:
- `POST /me/exams/:examId/start`
- `PUT /me/exams/:examId/questions/:questionId/answer`
- `POST /me/exams/:examId/submit`
- `POST /assignments/:id/submissions` (dengan rule bisnis yang jelas)

---

## 7. Error Codes yang Direkomendasikan

- `400` validation error
- `401` unauthenticated
- `403` unauthorized
- `404` not found
- `409` conflict / duplicate / invalid state
- `422` business rule violation
- `429` too many requests
- `500` internal server error

---

## 8. Open Questions

1. Auth akhir: JWT penuh atau session hybrid?
2. Frontend lama akan tetap hidup saat transisi atau tidak?
3. Apakah question snapshot perlu disimpan saat exam start?
4. Apakah hasil ujian boleh tampil langsung untuk semua tipe exam?
5. Bagaimana strategi sinkronisasi legacy selama cutover?

---

## 9. Deliverables Selanjutnya

1. OpenAPI spec draft
2. endpoint-by-endpoint request/response examples
3. role matrix per endpoint
4. idempotency & transaction rule notes
5. API backlog per sprint/fase
