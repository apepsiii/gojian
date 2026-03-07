-- =============================================================================
-- ETL Phase 3: Scheduling, Runtime & Results
-- CandyCBT Legacy → Target
-- =============================================================================
-- Jalankan SETELAH etl_02_content.sql selesai tanpa error
-- Tabel: exams, exam_tokens, exam_attempts, student_answers,
--        exam_results, assignment_submissions
-- Prasyarat: _migration_id_map terisi dari Phase 1 + Phase 2
-- =============================================================================

SET foreign_key_checks = 0;
SET sql_mode = 'NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION';

-- Sanity check
SELECT COUNT(*) AS id_map_rows FROM _migration_id_map;


-- =============================================================================
-- 1. EXAMS (ujian → exams)
-- Depends on: exam_banks, exam_types, exam_sessions, users, classes
-- =============================================================================
INSERT INTO candy_db.exams (
    title,
    exam_bank_id,
    exam_type_id,
    exam_session_id,
    class_id,
    proctor_id,
    date,
    duration_minutes,
    token_required,
    show_result,
    status,
    created_at,
    updated_at
)
SELECT
    u.judul,
    (SELECT target_id FROM _migration_id_map WHERE domain = 'exam_bank'    AND legacy_id = u.mapel_id),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'exam_type'    AND legacy_id = u.jenis_id),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'exam_session' AND legacy_id = u.sesi_id),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'class'        AND legacy_id = u.kelas_id),
    COALESCE(
        (SELECT target_id FROM _migration_id_map WHERE domain = 'user' AND legacy_id = u.pengawas_id),
        1
    ),
    u.tanggal,
    u.durasi,
    COALESCE(u.pakai_token, FALSE),
    COALESCE(u.tampil_hasil, FALSE),
    CASE LOWER(TRIM(COALESCE(u.status, 'draft')))
        WHEN 'draft'     THEN 'draft'
        WHEN 'active'    THEN 'active'
        WHEN 'aktif'     THEN 'active'
        WHEN 'completed' THEN 'completed'
        WHEN 'selesai'   THEN 'completed'
        ELSE 'draft'
    END,
    COALESCE(u.created_at, NOW()),
    COALESCE(u.updated_at, NOW())
FROM legacy_db.ujian u
WHERE EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'exam_bank' AND legacy_id = u.mapel_id
);

SELECT 'exams skipped (orphan exam_bank)' AS note, COUNT(*) AS skipped
FROM legacy_db.ujian u
WHERE NOT EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'exam_bank' AND legacy_id = u.mapel_id
);

-- ID mapping: match via judul + tanggal + class
INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'exam', u.id, e.id
FROM legacy_db.ujian u
INNER JOIN candy_db.exams e
    ON e.title    = u.judul
    AND e.date    = u.tanggal
    AND e.class_id = (
        SELECT target_id FROM _migration_id_map WHERE domain = 'class' AND legacy_id = u.kelas_id
    );

SELECT 'exams' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.ujian)   AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.exams)    AS target_count;


-- =============================================================================
-- 2. EXAM TOKENS (token → exam_tokens)
-- Depends on: exams
-- =============================================================================
INSERT INTO candy_db.exam_tokens (
    exam_id,
    token,
    valid_from,
    valid_until,
    is_active,
    created_at,
    updated_at
)
SELECT
    (SELECT target_id FROM _migration_id_map WHERE domain = 'exam' AND legacy_id = t.ujian_id),
    t.kode,
    t.berlaku_dari,
    t.berlaku_sampai,
    COALESCE(t.aktif, TRUE),
    COALESCE(t.created_at, NOW()),
    COALESCE(t.updated_at, NOW())
FROM legacy_db.token t
WHERE EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'exam' AND legacy_id = t.ujian_id
);

SELECT 'exam_tokens' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.token)        AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.exam_tokens)   AS target_count;


-- =============================================================================
-- 3. EXAM ATTEMPTS (nilai_temp → exam_attempts)
-- Depends on: exams, students, users (proctor)
-- Deduplicate: retain MAX(id) per (ujian_id, siswa_id)
-- NOTE: question_snapshot = NULL (historical data — no JSON available)
-- =============================================================================
INSERT INTO candy_db.exam_attempts (
    exam_id,
    student_id,
    proctor_id,
    token_used,
    started_at,
    submitted_at,
    status,
    question_snapshot,
    sync_status,
    created_at,
    updated_at
)
SELECT
    (SELECT target_id FROM _migration_id_map WHERE domain = 'exam'    AND legacy_id = nt.ujian_id),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'student' AND legacy_id = nt.siswa_id),
    COALESCE(
        (SELECT target_id FROM _migration_id_map WHERE domain = 'user' AND legacy_id = nt.pengawas_id),
        NULL
    ),
    nt.token_digunakan,
    nt.mulai,
    nt.selesai,
    CASE LOWER(TRIM(COALESCE(nt.status, 'submitted')))
        WHEN 'ongoing'   THEN 'ongoing'
        WHEN 'berlangsung' THEN 'ongoing'
        WHEN 'submitted' THEN 'submitted'
        WHEN 'selesai'   THEN 'submitted'
        WHEN 'graded'    THEN 'graded'
        WHEN 'dinilai'   THEN 'graded'
        ELSE 'submitted'
    END,
    NULL,   -- question_snapshot: tidak tersedia untuk data historis
    'synced',
    COALESCE(nt.created_at, NOW()),
    COALESCE(nt.updated_at, NOW())
FROM legacy_db.nilai_temp nt
INNER JOIN (
    -- Deduplicate: retain MAX(id) per ujian_id+siswa_id
    SELECT MAX(id) AS id
    FROM legacy_db.nilai_temp
    GROUP BY ujian_id, siswa_id
) AS dedup ON dedup.id = nt.id
WHERE EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'exam'    AND legacy_id = nt.ujian_id
)
AND EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'student' AND legacy_id = nt.siswa_id
);

-- Log deduplicated
SELECT 'exam_attempts deduplicated (duplicates dropped)' AS note,
    (SELECT COUNT(*) FROM legacy_db.nilai_temp) -
    (SELECT COUNT(*) FROM (
        SELECT MAX(id) FROM legacy_db.nilai_temp GROUP BY ujian_id, siswa_id
    ) x) AS dropped_count;

-- Log orphaned
SELECT 'exam_attempts skipped (orphan exam/student)' AS note, COUNT(*) AS skipped
FROM legacy_db.nilai_temp nt
WHERE NOT EXISTS (SELECT 1 FROM _migration_id_map WHERE domain = 'exam'    AND legacy_id = nt.ujian_id)
   OR NOT EXISTS (SELECT 1 FROM _migration_id_map WHERE domain = 'student' AND legacy_id = nt.siswa_id);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'attempt', nt.id, ea.id
FROM legacy_db.nilai_temp nt
INNER JOIN candy_db.exam_attempts ea
    ON ea.exam_id    = (SELECT target_id FROM _migration_id_map WHERE domain = 'exam'    AND legacy_id = nt.ujian_id)
    AND ea.student_id = (SELECT target_id FROM _migration_id_map WHERE domain = 'student' AND legacy_id = nt.siswa_id);

SELECT 'exam_attempts' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.nilai_temp)      AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.exam_attempts)    AS target_count;


-- =============================================================================
-- 4. STUDENT ANSWERS (jawaban → student_answers)
-- Depends on: exam_attempts, questions
-- Deduplicate: retain MAX(id) per (nilai_temp_id, soal_id)
-- =============================================================================
INSERT INTO candy_db.student_answers (
    attempt_id,
    question_id,
    answer_text,
    is_correct,
    is_doubtful,
    answered_at,
    sync_status,
    created_at,
    updated_at
)
SELECT
    (SELECT target_id FROM _migration_id_map WHERE domain = 'attempt'  AND legacy_id = j.nilai_temp_id),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'question' AND legacy_id = j.soal_id),
    j.jawaban,
    -- is_correct: derive dari jawaban vs kunci soal
    CASE
        WHEN s.tipe IN ('pg', 'multiple_choice') AND UPPER(TRIM(j.jawaban)) = UPPER(TRIM(s.kunci))
            THEN TRUE
        WHEN s.tipe = 'essay'
            THEN NULL   -- essay belum bisa autograde
        ELSE FALSE
    END,
    COALESCE(j.ragu, FALSE),
    j.waktu_jawab,
    'synced',
    COALESCE(j.created_at, NOW()),
    COALESCE(j.updated_at, NOW())
FROM legacy_db.jawaban j
INNER JOIN (
    -- Deduplicate: retain MAX(id) per attempt+question
    SELECT MAX(id) AS id
    FROM legacy_db.jawaban
    GROUP BY nilai_temp_id, soal_id
) AS dedup ON dedup.id = j.id
INNER JOIN legacy_db.soal s ON s.id = j.soal_id
WHERE EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'attempt'  AND legacy_id = j.nilai_temp_id
)
AND EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'question' AND legacy_id = j.soal_id
);

SELECT 'student_answers deduplicated (dropped)' AS note,
    (SELECT COUNT(*) FROM legacy_db.jawaban) -
    (SELECT COUNT(*) FROM (
        SELECT MAX(id) FROM legacy_db.jawaban GROUP BY nilai_temp_id, soal_id
    ) x) AS dropped_count;

SELECT 'student_answers' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.jawaban)           AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.student_answers)    AS target_count;


-- =============================================================================
-- 5. EXAM RESULTS (nilai → exam_results)
-- Depends on: exam_attempts
-- Note: Ambil attempt yang sudah ter-insert dari nilai_temp (dedup'd)
-- =============================================================================
INSERT INTO candy_db.exam_results (
    attempt_id,
    objective_score,
    essay_score,
    final_score,
    is_published,
    published_at,
    created_at,
    updated_at
)
SELECT
    (SELECT target_id FROM _migration_id_map WHERE domain = 'attempt' AND legacy_id = n.nilai_temp_id),
    COALESCE(n.nilai_pg, 0.00),
    COALESCE(n.nilai_essay, 0.00),
    COALESCE(n.nilai_akhir, n.nilai_pg, 0.00),
    COALESCE(n.dipublikasikan, FALSE),
    n.tanggal_publikasi,
    COALESCE(n.created_at, NOW()),
    COALESCE(n.updated_at, NOW())
FROM legacy_db.nilai n
WHERE EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'attempt' AND legacy_id = n.nilai_temp_id
);

SELECT 'exam_results skipped (orphan attempt)' AS note, COUNT(*) AS skipped
FROM legacy_db.nilai n
WHERE NOT EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'attempt' AND legacy_id = n.nilai_temp_id
);

SELECT 'exam_results' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.nilai)           AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.exam_results)     AS target_count;


-- =============================================================================
-- 6. ASSIGNMENT SUBMISSIONS (jawaban_tugas → assignment_submissions)
-- Depends on: assignments, students, users (grader)
-- Deduplicate: retain MAX(id) per (tugas_id, siswa_id) — UNIQUE KEY in target
-- =============================================================================
INSERT INTO candy_db.assignment_submissions (
    assignment_id,
    student_id,
    submission_text,
    file_path,
    score,
    feedback,
    graded_by,
    graded_at,
    submitted_at,
    created_at,
    updated_at
)
SELECT
    (SELECT target_id FROM _migration_id_map WHERE domain = 'assignment' AND legacy_id = jt.tugas_id),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'student'    AND legacy_id = jt.siswa_id),
    jt.jawaban,
    CASE WHEN jt.file_path IS NOT NULL
        THEN CONCAT('/uploads/migrated/', SUBSTRING_INDEX(jt.file_path, '/', -1))
        ELSE NULL
    END,
    jt.nilai,
    jt.catatan,
    COALESCE(
        (SELECT target_id FROM _migration_id_map WHERE domain = 'user' AND legacy_id = jt.dinilai_oleh),
        NULL
    ),
    jt.dinilai_pada,
    COALESCE(jt.dikumpulkan_pada, jt.created_at, NOW()),
    COALESCE(jt.created_at, NOW()),
    COALESCE(jt.updated_at, NOW())
FROM legacy_db.jawaban_tugas jt
INNER JOIN (
    SELECT MAX(id) AS id
    FROM legacy_db.jawaban_tugas
    GROUP BY tugas_id, siswa_id
) AS dedup ON dedup.id = jt.id
WHERE EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'assignment' AND legacy_id = jt.tugas_id
)
AND EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'student' AND legacy_id = jt.siswa_id
);

SELECT 'assignment_submissions deduplicated (dropped)' AS note,
    (SELECT COUNT(*) FROM legacy_db.jawaban_tugas) -
    (SELECT COUNT(*) FROM (
        SELECT MAX(id) FROM legacy_db.jawaban_tugas GROUP BY tugas_id, siswa_id
    ) x) AS dropped_count;

SELECT 'assignment_submissions' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.jawaban_tugas)              AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.assignment_submissions)      AS target_count;


-- =============================================================================
-- END PHASE 3
-- =============================================================================
SELECT 'Phase 3 complete' AS status, NOW() AS finished_at;

-- Final summary semua mapping
SELECT domain, COUNT(*) AS mapped_rows
FROM _migration_id_map
GROUP BY domain
ORDER BY domain;

-- Ringkasan akhir: semua target table count
SELECT 'users'                    AS tabel, COUNT(*) AS jumlah FROM candy_db.users
UNION ALL SELECT 'students',               COUNT(*) FROM candy_db.students
UNION ALL SELECT 'classes',                COUNT(*) FROM candy_db.classes
UNION ALL SELECT 'levels',                 COUNT(*) FROM candy_db.levels
UNION ALL SELECT 'departments',            COUNT(*) FROM candy_db.departments
UNION ALL SELECT 'subjects',               COUNT(*) FROM candy_db.subjects
UNION ALL SELECT 'exam_types',             COUNT(*) FROM candy_db.exam_types
UNION ALL SELECT 'exam_sessions',          COUNT(*) FROM candy_db.exam_sessions
UNION ALL SELECT 'attachments',            COUNT(*) FROM candy_db.attachments
UNION ALL SELECT 'exam_banks',             COUNT(*) FROM candy_db.exam_banks
UNION ALL SELECT 'questions',              COUNT(*) FROM candy_db.questions
UNION ALL SELECT 'materials',              COUNT(*) FROM candy_db.materials
UNION ALL SELECT 'assignments',            COUNT(*) FROM candy_db.assignments
UNION ALL SELECT 'exams',                  COUNT(*) FROM candy_db.exams
UNION ALL SELECT 'exam_tokens',            COUNT(*) FROM candy_db.exam_tokens
UNION ALL SELECT 'exam_attempts',          COUNT(*) FROM candy_db.exam_attempts
UNION ALL SELECT 'student_answers',        COUNT(*) FROM candy_db.student_answers
UNION ALL SELECT 'exam_results',           COUNT(*) FROM candy_db.exam_results
UNION ALL SELECT 'assignment_submissions', COUNT(*) FROM candy_db.assignment_submissions
ORDER BY tabel;

SET foreign_key_checks = 1;
