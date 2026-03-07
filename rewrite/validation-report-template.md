# Validation Report Template
## CandyCBT — Post-ETL Data Integrity Verification

- **Versi**: 1.0
- **Diisi oleh**: [Nama Engineer]
- **Tanggal ETL**: ___________
- **Legacy DB host**: ___________
- **Target DB host**: ___________
- **Go-migrate version applied**: ___________

---

## Section 1 — Row Count Comparison

Jalankan setelah semua tiga fase ETL selesai. Bandingkan jumlah legacy vs target.

### 1.1 Master Data

```sql
SELECT
    'kelas'         AS legacy_table, COUNT(*) AS legacy_rows FROM legacy_db.kelas
UNION ALL SELECT 'level',            COUNT(*) FROM legacy_db.level
UNION ALL SELECT 'pk',               COUNT(*) FROM legacy_db.pk
UNION ALL SELECT 'mata_pelajaran',   COUNT(*) FROM legacy_db.mata_pelajaran
UNION ALL SELECT 'jenis',            COUNT(*) FROM legacy_db.jenis
UNION ALL SELECT 'sesi',             COUNT(*) FROM legacy_db.sesi
UNION ALL SELECT 'siswa',            COUNT(*) FROM legacy_db.siswa
UNION ALL SELECT 'pengawas',         COUNT(*) FROM legacy_db.pengawas;
```

```sql
SELECT
    'classes'      AS target_table, COUNT(*) AS target_rows FROM candy_db.classes
UNION ALL SELECT 'levels',          COUNT(*) FROM candy_db.levels
UNION ALL SELECT 'departments',     COUNT(*) FROM candy_db.departments
UNION ALL SELECT 'subjects',        COUNT(*) FROM candy_db.subjects
UNION ALL SELECT 'exam_types',      COUNT(*) FROM candy_db.exam_types
UNION ALL SELECT 'exam_sessions',   COUNT(*) FROM candy_db.exam_sessions
UNION ALL SELECT 'students',        COUNT(*) FROM candy_db.students
UNION ALL SELECT 'users (ex-admin)', COUNT(*) FROM candy_db.users WHERE username != 'admin';
```

| Legacy Table      | Legacy Rows | Target Table     | Target Rows | Δ | Status |
|-------------------|-------------|------------------|-------------|---|--------|
| kelas             | _           | classes          | _           | _ | ☐      |
| level             | _           | levels           | _           | _ | ☐      |
| pk                | _           | departments      | _           | _ | ☐      |
| mata_pelajaran    | _           | subjects         | _           | _ | ☐      |
| jenis             | _           | exam_types       | _           | _ | ☐      |
| sesi              | _           | exam_sessions    | _           | _ | ☐      |
| siswa             | _           | students         | _           | _ | ☐      |
| pengawas          | _           | users (ex-admin) | _           | _ | ☐      |

> Δ > 0 boleh terjadi hanya karena deduplikat username atau baris invalid.
> Catat di Section 5 (Known Deltas).

---

### 1.2 Content Data

```sql
SELECT 'file_pendukung' AS legacy_table, COUNT(*) FROM legacy_db.file_pendukung
UNION ALL SELECT 'mapel',   COUNT(*) FROM legacy_db.mapel
UNION ALL SELECT 'soal',    COUNT(*) FROM legacy_db.soal
UNION ALL SELECT 'materi',  COUNT(*) FROM legacy_db.materi
UNION ALL SELECT 'tugas',   COUNT(*) FROM legacy_db.tugas;
```

```sql
SELECT 'attachments' AS target_table, COUNT(*) FROM candy_db.attachments
UNION ALL SELECT 'exam_banks',  COUNT(*) FROM candy_db.exam_banks
UNION ALL SELECT 'questions',   COUNT(*) FROM candy_db.questions
UNION ALL SELECT 'materials',   COUNT(*) FROM candy_db.materials
UNION ALL SELECT 'assignments', COUNT(*) FROM candy_db.assignments;
```

| Legacy Table    | Legacy Rows | Target Table | Target Rows | Δ | Status |
|-----------------|-------------|--------------|-------------|---|--------|
| file_pendukung  | _           | attachments  | _           | _ | ☐      |
| mapel           | _           | exam_banks   | _           | _ | ☐      |
| soal            | _           | questions    | _           | _ | ☐      |
| materi          | _           | materials    | _           | _ | ☐      |
| tugas           | _           | assignments  | _           | _ | ☐      |

---

### 1.3 Runtime & Results

```sql
SELECT 'ujian'          AS legacy_table, COUNT(*) FROM legacy_db.ujian
UNION ALL SELECT 'token',       COUNT(*) FROM legacy_db.token
UNION ALL SELECT 'nilai_temp',  COUNT(*) FROM legacy_db.nilai_temp
UNION ALL SELECT 'jawaban',     COUNT(*) FROM legacy_db.jawaban
UNION ALL SELECT 'nilai',       COUNT(*) FROM legacy_db.nilai
UNION ALL SELECT 'jawaban_tugas', COUNT(*) FROM legacy_db.jawaban_tugas;
```

```sql
SELECT 'exams'                  AS target_table, COUNT(*) FROM candy_db.exams
UNION ALL SELECT 'exam_tokens',  COUNT(*) FROM candy_db.exam_tokens
UNION ALL SELECT 'exam_attempts', COUNT(*) FROM candy_db.exam_attempts
UNION ALL SELECT 'student_answers', COUNT(*) FROM candy_db.student_answers
UNION ALL SELECT 'exam_results', COUNT(*) FROM candy_db.exam_results
UNION ALL SELECT 'assignment_submissions', COUNT(*) FROM candy_db.assignment_submissions;
```

| Legacy Table   | Legacy Rows | Target Table             | Target Rows | Δ | Status |
|----------------|-------------|--------------------------|-------------|---|--------|
| ujian          | _           | exams                    | _           | _ | ☐      |
| token          | _           | exam_tokens              | _           | _ | ☐      |
| nilai_temp     | _           | exam_attempts            | _           | _ | ☐      |
| jawaban        | _           | student_answers          | _           | _ | ☐      |
| nilai          | _           | exam_results             | _           | _ | ☐      |
| jawaban_tugas  | _           | assignment_submissions   | _           | _ | ☐      |

---

## Section 2 — Foreign Key Integrity (Post-ETL)

Jalankan di target DB setelah semua fase ETL.

### 2.1 Orphan students
```sql
SELECT COUNT(*) AS orphan_students_no_class
FROM candy_db.students WHERE class_id NOT IN (SELECT id FROM candy_db.classes);
-- Expected: 0

SELECT COUNT(*) AS orphan_students_no_level
FROM candy_db.students WHERE level_id NOT IN (SELECT id FROM candy_db.levels);
-- Expected: 0
```

### 2.2 Orphan questions
```sql
SELECT COUNT(*) AS orphan_questions
FROM candy_db.questions
WHERE exam_bank_id NOT IN (SELECT id FROM candy_db.exam_banks);
-- Expected: 0
```

### 2.3 Orphan exams
```sql
SELECT COUNT(*) AS orphan_exams_no_bank
FROM candy_db.exams
WHERE exam_bank_id NOT IN (SELECT id FROM candy_db.exam_banks);

SELECT COUNT(*) AS orphan_exams_no_class
FROM candy_db.exams
WHERE class_id NOT IN (SELECT id FROM candy_db.classes);
-- Both Expected: 0
```

### 2.4 Orphan attempts
```sql
SELECT COUNT(*) AS orphan_attempts_no_exam
FROM candy_db.exam_attempts
WHERE exam_id NOT IN (SELECT id FROM candy_db.exams);

SELECT COUNT(*) AS orphan_attempts_no_student
FROM candy_db.exam_attempts
WHERE student_id NOT IN (SELECT id FROM candy_db.students);
-- Both Expected: 0
```

### 2.5 Orphan student_answers
```sql
SELECT COUNT(*) AS orphan_answers_no_attempt
FROM candy_db.student_answers
WHERE attempt_id NOT IN (SELECT id FROM candy_db.exam_attempts);

SELECT COUNT(*) AS orphan_answers_no_question
FROM candy_db.student_answers
WHERE question_id NOT IN (SELECT id FROM candy_db.questions);
-- Both Expected: 0
```

### 2.6 Orphan exam_results
```sql
SELECT COUNT(*) AS orphan_results
FROM candy_db.exam_results
WHERE attempt_id NOT IN (SELECT id FROM candy_db.exam_attempts);
-- Expected: 0
```

### 2.7 Orphan assignment_submissions
```sql
SELECT COUNT(*) AS orphan_submissions_no_assignment
FROM candy_db.assignment_submissions
WHERE assignment_id NOT IN (SELECT id FROM candy_db.assignments);

SELECT COUNT(*) AS orphan_submissions_no_student
FROM candy_db.assignment_submissions
WHERE student_id NOT IN (SELECT id FROM candy_db.students);
-- Both Expected: 0
```

---

## Section 3 — Score Sampling Validation

Pilih 5–10 attempt secara acak, bandingkan nilai legacy vs nilai target.

```sql
-- Ambil 10 sample acak
SELECT
    nt.id                                  AS legacy_attempt_id,
    s.nama                                 AS siswa,
    u.judul                                AS ujian,
    n.nilai_pg                             AS legacy_pg,
    n.nilai_essay                          AS legacy_essay,
    n.nilai_akhir                          AS legacy_final
FROM legacy_db.nilai_temp nt
INNER JOIN legacy_db.nilai n ON n.nilai_temp_id = nt.id
INNER JOIN legacy_db.siswa s ON s.id = nt.siswa_id
INNER JOIN legacy_db.ujian u ON u.id = nt.ujian_id
ORDER BY RAND()
LIMIT 10;
```

Kemudian validasi di target DB menggunakan student_number & exam title:
```sql
SELECT
    ea.id                                  AS target_attempt_id,
    st.student_number,
    e.title,
    er.objective_score,
    er.essay_score,
    er.final_score
FROM candy_db.exam_results er
INNER JOIN candy_db.exam_attempts ea ON ea.id = er.attempt_id
INNER JOIN candy_db.students st       ON st.id = ea.student_id
INNER JOIN candy_db.exams e           ON e.id  = ea.exam_id
WHERE st.student_number IN (/* NIS dari sample di atas */)
  AND e.title IN (/* judul ujian dari sample di atas */);
```

Isi tabel verifikasi manual:

| NIS Siswa | Judul Ujian | Legacy Final | Target Final | Match? |
|-----------|-------------|--------------|--------------|--------|
| _         | _           | _            | _            | ☐      |
| _         | _           | _            | _            | ☐      |
| _         | _           | _            | _            | ☐      |
| _         | _           | _            | _            | ☐      |
| _         | _           | _            | _            | ☐      |

---

## Section 4 — User & Student Login Test

Setelah migrasi, tes login manual untuk set sampel:
- [ ] Admin bawaan (`admin` / password di seed) → bisa login → dapat token JWT
- [ ] 1 user pengawas yang password bcrypt → login sukses
- [ ] 1 user pengawas yang password MD5 → login **gagal** (expected) → reset password flow
- [ ] 1 siswa dengan NIS valid → API `/student/profile` mengembalikan data benar

---

## Section 5 — Known Deltas & Justification

Catat semua baris yang sengaja di-drop atau ditransformasi.

| Table           | Delta | Reason                                        |
|-----------------|-------|-----------------------------------------------|
| students        | _     | Siswa tanpa username/NIS di-skip              |
| users           | _     | Username collision → suffix `_staff`          |
| exam_attempts   | _     | Duplicate per ujian+siswa → retain MAX(id)    |
| student_answers | _     | Duplicate per attempt+soal → retain MAX(id)   |
| questions       | _     | Soal tanpa bank valid → di-skip               |
| _others_        | _     | ___                                           |

---

## Section 6 — Go / No-Go Decision

### Criteria

| # | Kriteria                                                        | Status |
|---|-----------------------------------------------------------------|--------|
| 1 | Semua FK integrity checks (Section 2) = 0 orphan               | ☐      |
| 2 | Row delta ≤ 2% dari expected untuk tabel runtime               | ☐      |
| 3 | Score sampling ≥ 95% match (Section 3)                         | ☐      |
| 4 | Admin login berhasil                                            | ☐      |
| 5 | Satu siswa contoh dapat diakses via API                         | ☐      |
| 6 | Jumlah password yang perlu reset sudah didokumentasikan         | ☐      |

### Keputusan

- [ ] **GO** — Semua kriteria terpenuhi. Lanjutkan cutover.
- [ ] **CONDITIONAL GO** — Kriteria terpenuhi kecuali: ___. Diterima dengan catatan: ___.
- [ ] **NO-GO** — Temuan kritis: ___. ETL perlu diulang / data perlu dibersihkan.

**Ditandatangani oleh**: ___________  
**Tanggal**: ___________
