# ADR: ID and Schema Convention
## CandyCBT Go + Echo Rewrite

- **Status**: Accepted
- **Tanggal**: 7 Maret 2026
- **Epic terkait**: `B1. Finalisasi konvensi schema`

---

## Konteks

Agar implementasi database, migration, repository, dan integrasi antar domain tidak mudah berubah di tengah jalan, backend rewrite membutuhkan konvensi schema yang konsisten sejak awal.

Tanpa keputusan ini, tim berisiko mengalami:
- naming schema yang tidak seragam,
- relasi antar tabel yang ambigu,
- strategi delete yang bercampur,
- kesulitan membuat migration yang stabil,
- technical debt baru sejak fase awal rewrite.

---

## Keputusan

### 1. Strategi primary key
Gunakan **`BIGINT AUTO_INCREMENT`** sebagai primary key default untuk domain inti fase awal.

Alasan:
- lebih sederhana untuk migration dari MySQL legacy,
- mudah dibaca saat audit operasional sekolah,
- cocok untuk modular monolith fase awal,
- lebih cepat diadopsi tim dibanding UUID pada seluruh domain.

### 2. Naming convention
Gunakan **`snake_case`** untuk:
- nama tabel,
- nama kolom,
- nama foreign key,
- nama index,
- nama migration SQL object.

Contoh:
- `exam_attempts`
- `student_answers`
- `created_at`
- `updated_at`

### 3. Audit columns standar
Setiap tabel domain inti harus memiliki field berikut kecuali ada alasan kuat untuk tidak:
- `id`
- `created_at`
- `updated_at`

Untuk tabel yang memang membutuhkan soft delete nantinya, field tambahan bisa berupa:
- `deleted_at`

Namun soft delete **bukan default** pada fase awal.

### 4. Delete policy default
Gunakan **hard delete sebagai default** untuk fase awal, kecuali tabel tertentu jelas memerlukan histori atau recoverability.

Candidate soft delete di fase lanjut:
- materials
- assignments
- some content catalogs

Untuk domain operasional kritis seperti hasil ujian dan audit log, data cenderung tidak dihapus sembarangan; biasanya lebih aman menggunakan status dan retention policy daripada soft delete generik.

### 5. Reference data strategy
Gunakan pendekatan berikut:
- **reference table** untuk data yang mungkin berkembang atau diubah admin,
- **varchar + application validation** untuk value kecil yang masih stabil di fase awal,
- **native enum SQL** dihindari pada fase awal agar migration lebih fleksibel.

Awal fase implementasi:
- `role` masih boleh disimpan sebagai `VARCHAR(50)` + validation di aplikasi,
- jika kebutuhan makin besar, `roles` table dapat ditambahkan di fase lanjutan.

### 6. Foreign key discipline
Semua relasi inti wajib memiliki foreign key eksplisit jika relasinya stabil dan dibutuhkan menjaga integritas.

Contoh domain yang wajib FK:
- `students -> classes`
- `students -> levels`
- `students -> departments`
- `questions -> exam_banks`
- `student_answers -> exam_attempts`
- `student_answers -> questions`
- `exam_results -> exam_attempts`

### 7. Unique constraint discipline
Unique constraint wajib ditetapkan untuk identifier penting.

Contoh awal:
- `users.username` unique
- `students.student_number` unique (saat schema students dibuat)
- kombinasi unik domain runt ime seperti `attempt_id + question_id` pada `student_answers`

### 8. JSON usage
Kolom JSON dipakai hanya untuk data yang memang bersifat fleksibel atau payload audit, bukan untuk menyimpan relasi inti.

Contoh valid:
- `audit_logs.payload`
- metadata randomization snapshot jika benar-benar perlu

### 9. Transaction boundary
Operasi berikut wajib mendukung transaction boundary di service layer:
- final submit exam
- exam attempt initialization
- grading finalization
- create/update yang menyentuh parent-child data penting

---

## Konsekuensi

### Positif
- migration lebih stabil,
- repository lebih konsisten,
- query dan relasi lebih mudah dipahami,
- onboarding developer lebih cepat,
- validasi schema target jadi lebih objektif.

### Trade-off
- `BIGINT` bisa kurang ideal untuk distributed writes jangka panjang,
- beberapa domain mungkin perlu refactor ke soft delete atau reference table saat kebutuhan meningkat,
- perubahan dari keputusan ini di tengah jalan akan berdampak ke migration dan repository.

---

## Keputusan implementasi saat ini

Keputusan ini sudah sejalan dengan implementasi yang ada pada:
- `migrations/000001_init_schema.up.sql`
- tabel `users`
- tabel `audit_logs`
- repository base dan DB client yang sudah dibuat
