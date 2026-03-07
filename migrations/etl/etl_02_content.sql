-- =============================================================================
-- ETL Phase 2: Content Data
-- CandyCBT Legacy → Target
-- =============================================================================
-- Jalankan SETELAH etl_01_master_data.sql selesai tanpa error
-- Tabel: attachments, exam_banks, questions, materials, assignments
-- Prasyarat: _migration_id_map sudah terisi dari Phase 1
-- =============================================================================

SET foreign_key_checks = 0;
SET sql_mode = 'NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION';

-- Pastikan id_map ada dari Phase 1
SELECT COUNT(*) AS id_map_rows_from_phase1 FROM _migration_id_map;
-- Jika 0 → STOP, jalankan Phase 1 dulu.


-- =============================================================================
-- 1. ATTACHMENTS (file_pendukung → attachments)
-- Migrasikan dulu sebelum questions (questions.attachment_id FK ke sini)
-- =============================================================================
INSERT INTO candy_db.attachments (
    file_name,
    file_path,
    file_type,
    file_size,
    created_by,
    created_at,
    updated_at
)
SELECT
    fp.nama_file,
    -- Path perlu di-prefix dengan storage path baru; legacy mungkin relatif
    CONCAT('/uploads/migrated/', fp.nama_file),
    COALESCE(fp.tipe, 'application/octet-stream'),
    COALESCE(fp.ukuran, 0),
    -- Resolve creator ke user target, fallback ke admin (id=1)
    COALESCE(
        (SELECT target_id FROM _migration_id_map WHERE domain = 'user' AND legacy_id = fp.dibuat_oleh),
        1
    ),
    COALESCE(fp.created_at, NOW()),
    COALESCE(fp.updated_at, NOW())
FROM legacy_db.file_pendukung fp;

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'attachment', fp.id, a.id
FROM legacy_db.file_pendukung fp
INNER JOIN candy_db.attachments a
    ON a.file_path = CONCAT('/uploads/migrated/', fp.nama_file)
    AND a.file_name = fp.nama_file;

SELECT 'attachments' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.file_pendukung) AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.attachments)     AS target_count;


-- =============================================================================
-- 2. EXAM BANKS (mapel → exam_banks)
-- Depends on: subjects, users
-- =============================================================================
INSERT INTO candy_db.exam_banks (
    name,
    description,
    subject_id,
    created_by,
    randomize_questions,
    created_at,
    updated_at
)
SELECT
    m.judul,
    m.keterangan,
    (SELECT target_id FROM _migration_id_map WHERE domain = 'subject'  AND legacy_id = m.mata_pelajaran_id),
    COALESCE(
        (SELECT target_id FROM _migration_id_map WHERE domain = 'user' AND legacy_id = m.dibuat_oleh),
        1
    ),
    COALESCE(m.acak, FALSE),
    COALESCE(m.created_at, NOW()),
    COALESCE(m.updated_at, NOW())
FROM legacy_db.mapel m
WHERE EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = m.mata_pelajaran_id
);

-- Log skipped (orphan subject_id)
SELECT 'exam_banks skipped (orphan subject)' AS note, COUNT(*) AS skipped
FROM legacy_db.mapel m
WHERE NOT EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = m.mata_pelajaran_id
);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'exam_bank', m.id, eb.id
FROM legacy_db.mapel m
INNER JOIN candy_db.exam_banks eb ON eb.name = m.judul
    AND eb.subject_id = (
        SELECT target_id FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = m.mata_pelajaran_id
    );

SELECT 'exam_banks' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.mapel)       AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.exam_banks)   AS target_count;


-- =============================================================================
-- 3. QUESTIONS (soal → questions)
-- Depends on: exam_banks, attachments
-- question_type mapping: 'pg'→'multiple_choice', 'essay'→'essay', default 'multiple_choice'
-- =============================================================================
INSERT INTO candy_db.questions (
    exam_bank_id,
    question_type,
    question_text,
    option_a,
    option_b,
    option_c,
    option_d,
    option_e,
    correct_answer,
    weight,
    attachment_id,
    randomize_options,
    created_at,
    updated_at
)
SELECT
    (SELECT target_id FROM _migration_id_map WHERE domain = 'exam_bank' AND legacy_id = s.mapel_id),
    CASE LOWER(TRIM(s.tipe))
        WHEN 'pg'              THEN 'multiple_choice'
        WHEN 'multiple_choice' THEN 'multiple_choice'
        WHEN 'essay'           THEN 'essay'
        ELSE 'multiple_choice'
    END,
    s.pertanyaan,
    s.opsi_a,
    s.opsi_b,
    s.opsi_c,
    s.opsi_d,
    s.opsi_e,
    NULLIF(TRIM(s.kunci), ''),       -- NULL untuk essay, kunci untuk PG
    COALESCE(s.bobot, 1.00),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'attachment' AND legacy_id = s.file_id),
    COALESCE(s.acak_opsi, FALSE),
    COALESCE(s.created_at, NOW()),
    COALESCE(s.updated_at, NOW())
FROM legacy_db.soal s
WHERE s.pertanyaan IS NOT NULL AND TRIM(s.pertanyaan) != ''
  AND EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'exam_bank' AND legacy_id = s.mapel_id
  );

-- Log skipped
SELECT 'questions skipped (orphan exam_bank)' AS note, COUNT(*) AS skipped
FROM legacy_db.soal s
WHERE NOT EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'exam_bank' AND legacy_id = s.mapel_id
);
SELECT 'questions skipped (empty text)' AS note, COUNT(*) AS skipped
FROM legacy_db.soal WHERE pertanyaan IS NULL OR TRIM(pertanyaan) = '';

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'question', s.id, q.id
FROM legacy_db.soal s
INNER JOIN candy_db.questions q
    ON q.exam_bank_id = (
        SELECT target_id FROM _migration_id_map WHERE domain = 'exam_bank' AND legacy_id = s.mapel_id
    )
    AND q.question_text = s.pertanyaan
    AND q.created_at    = COALESCE(s.created_at, NOW());

SELECT 'questions' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.soal)       AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.questions)   AS target_count;


-- =============================================================================
-- 4. MATERIALS (materi → materials)
-- Depends on: subjects, users, attachments
-- =============================================================================
INSERT INTO candy_db.materials (
    title,
    description,
    subject_id,
    attachment_id,
    created_by,
    created_at,
    updated_at
)
SELECT
    m.judul,
    m.keterangan,
    (SELECT target_id FROM _migration_id_map WHERE domain = 'subject'    AND legacy_id = m.mapel_id),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'attachment' AND legacy_id = m.file_id),
    COALESCE(
        (SELECT target_id FROM _migration_id_map WHERE domain = 'user' AND legacy_id = m.dibuat_oleh),
        1
    ),
    COALESCE(m.created_at, NOW()),
    COALESCE(m.updated_at, NOW())
FROM legacy_db.materi m
WHERE EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = m.mapel_id
);

SELECT 'materials skipped (orphan subject)' AS note, COUNT(*) AS skipped
FROM legacy_db.materi m
WHERE NOT EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = m.mapel_id
);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'material', m.id, mat.id
FROM legacy_db.materi m
INNER JOIN candy_db.materials mat
    ON mat.title      = m.judul
    AND mat.subject_id = (
        SELECT target_id FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = m.mapel_id
    );

SELECT 'materials' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.materi)      AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.materials)    AS target_count;


-- =============================================================================
-- 5. ASSIGNMENTS (tugas → assignments)
-- Depends on: subjects, users
-- =============================================================================
INSERT INTO candy_db.assignments (
    title,
    description,
    subject_id,
    due_date,
    created_by,
    created_at,
    updated_at
)
SELECT
    t.judul,
    t.keterangan,
    (SELECT target_id FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = t.mapel_id),
    t.tenggat,
    COALESCE(
        (SELECT target_id FROM _migration_id_map WHERE domain = 'user' AND legacy_id = t.dibuat_oleh),
        1
    ),
    COALESCE(t.created_at, NOW()),
    COALESCE(t.updated_at, NOW())
FROM legacy_db.tugas t
WHERE EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = t.mapel_id
);

SELECT 'assignments skipped (orphan subject)' AS note, COUNT(*) AS skipped
FROM legacy_db.tugas t
WHERE NOT EXISTS (
    SELECT 1 FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = t.mapel_id
);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'assignment', t.id, a.id
FROM legacy_db.tugas t
INNER JOIN candy_db.assignments a
    ON a.title      = t.judul
    AND a.subject_id = (
        SELECT target_id FROM _migration_id_map WHERE domain = 'subject' AND legacy_id = t.mapel_id
    );

SELECT 'assignments' AS table_name,
    (SELECT COUNT(*) FROM legacy_db.tugas)       AS legacy_count,
    (SELECT COUNT(*) FROM candy_db.assignments)  AS target_count;


-- =============================================================================
-- END PHASE 2
-- =============================================================================
SELECT 'Phase 2 complete' AS status, NOW() AS finished_at;

SELECT domain, COUNT(*) AS mapped_rows
FROM _migration_id_map
GROUP BY domain
ORDER BY domain;

SET foreign_key_checks = 1;
