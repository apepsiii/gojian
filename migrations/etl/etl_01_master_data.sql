-- =============================================================================
-- ETL Phase 1: Master Data
-- CandyCBT Legacy → Target
-- =============================================================================
-- Jalankan: mysql -h HOST -u USER -p -e "source etl_01_master_data.sql"
-- Prasyarat:
--   1. Legacy DB ada di schema `legacy_db` (atau ganti di bawah)
--   2. Target DB ada di schema `candy_db` (atau ganti di bawah)
--   3. Jalankan SETELAH semua migration `go-migrate up` selesai
--   4. Jalankan data-audit-checklist.sql dulu, semua go/no-go terpenuhi
-- =============================================================================

SET @legacy_db = 'legacy_db';
SET @target_db = 'candy_db';
SET foreign_key_checks = 0;
SET sql_mode = 'NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION';

-- -----------------------------------------------------------------------------
-- STEP 0: Buat tabel temp untuk ID mapping (FK cross-domain resolution)
-- Drop dulu jika ada dari run sebelumnya
-- -----------------------------------------------------------------------------
DROP TABLE IF EXISTS _migration_id_map;
CREATE TABLE _migration_id_map (
    domain      VARCHAR(50)  NOT NULL,
    legacy_id   INT          NOT NULL,
    target_id   BIGINT       NOT NULL,
    PRIMARY KEY (domain, legacy_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


-- =============================================================================
-- 1. CLASSES (kelas → classes)
-- Seed di 000002 sudah ada: tingkat 10,11,12 → hanya INSERT yang belum ada
-- =============================================================================
INSERT INTO candy_db.classes (name, description, created_at, updated_at)
SELECT
    k.nama,
    NULL,
    COALESCE(k.created_at, NOW()),
    COALESCE(k.updated_at, NOW())
FROM legacy_db.kelas k
WHERE NOT EXISTS (
    SELECT 1 FROM candy_db.classes c WHERE c.name = k.nama
);

-- Simpan mapping
INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'class', k.id, c.id
FROM legacy_db.kelas k
INNER JOIN candy_db.classes c ON c.name = k.nama;

SELECT 'classes' AS table_name,
    COUNT(*) AS legacy_count FROM legacy_db.kelas;
SELECT COUNT(*) AS target_count FROM candy_db.classes;


-- =============================================================================
-- 2. LEVELS (level → levels)
-- =============================================================================
INSERT INTO candy_db.levels (name, description, created_at, updated_at)
SELECT
    l.nama,
    NULL,
    COALESCE(l.created_at, NOW()),
    COALESCE(l.updated_at, NOW())
FROM legacy_db.level l
WHERE NOT EXISTS (
    SELECT 1 FROM candy_db.levels lv WHERE lv.name = l.nama
);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'level', l.id, lv.id
FROM legacy_db.level l
INNER JOIN candy_db.levels lv ON lv.name = l.nama;

SELECT 'levels' AS table_name,
    COUNT(*) AS legacy_count FROM legacy_db.level;
SELECT COUNT(*) AS target_count FROM candy_db.levels;


-- =============================================================================
-- 3. DEPARTMENTS (pk → departments)
-- =============================================================================
INSERT INTO candy_db.departments (name, code, created_at, updated_at)
SELECT
    p.nama,
    COALESCE(NULLIF(TRIM(p.kode), ''), UPPER(LEFT(REPLACE(p.nama, ' ', ''), 4))),
    COALESCE(p.created_at, NOW()),
    COALESCE(p.updated_at, NOW())
FROM legacy_db.pk p
WHERE NOT EXISTS (
    SELECT 1 FROM candy_db.departments d WHERE d.name = p.nama
);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'department', p.id, d.id
FROM legacy_db.pk p
INNER JOIN candy_db.departments d ON d.name = p.nama;

SELECT 'departments' AS table_name,
    COUNT(*) AS legacy_count FROM legacy_db.pk;
SELECT COUNT(*) AS target_count FROM candy_db.departments;


-- =============================================================================
-- 4. SUBJECTS (mata_pelajaran → subjects)
-- =============================================================================
INSERT INTO candy_db.subjects (name, code, department_id, created_at, updated_at)
SELECT
    mp.nama,
    COALESCE(NULLIF(TRIM(mp.kode), ''), UPPER(LEFT(REPLACE(mp.nama, ' ', ''), 6))),
    -- Resolve FK via id_map
    (SELECT target_id FROM _migration_id_map
     WHERE domain = 'department' AND legacy_id = mp.pk_id),
    COALESCE(mp.created_at, NOW()),
    COALESCE(mp.updated_at, NOW())
FROM legacy_db.mata_pelajaran mp
WHERE NOT EXISTS (
    SELECT 1 FROM candy_db.subjects s WHERE s.name = mp.nama
);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'subject', mp.id, s.id
FROM legacy_db.mata_pelajaran mp
INNER JOIN candy_db.subjects s ON s.name = mp.nama;

SELECT 'subjects' AS table_name,
    COUNT(*) AS legacy_count FROM legacy_db.mata_pelajaran;
SELECT COUNT(*) AS target_count FROM candy_db.subjects;


-- =============================================================================
-- 5. EXAM TYPES (jenis → exam_types)
-- =============================================================================
INSERT INTO candy_db.exam_types (name, description, created_at, updated_at)
SELECT
    j.nama,
    j.keterangan,
    COALESCE(j.created_at, NOW()),
    COALESCE(j.updated_at, NOW())
FROM legacy_db.jenis j
WHERE NOT EXISTS (
    SELECT 1 FROM candy_db.exam_types et WHERE et.name = j.nama
);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'exam_type', j.id, et.id
FROM legacy_db.jenis j
INNER JOIN candy_db.exam_types et ON et.name = j.nama;

SELECT 'exam_types' AS table_name,
    COUNT(*) AS legacy_count FROM legacy_db.jenis;
SELECT COUNT(*) AS target_count FROM candy_db.exam_types;


-- =============================================================================
-- 6. EXAM SESSIONS (sesi → exam_sessions)
-- =============================================================================
INSERT INTO candy_db.exam_sessions (name, start_time, end_time, created_at, updated_at)
SELECT
    s.nama,
    s.mulai,
    s.selesai,
    COALESCE(s.created_at, NOW()),
    COALESCE(s.updated_at, NOW())
FROM legacy_db.sesi s
WHERE NOT EXISTS (
    SELECT 1 FROM candy_db.exam_sessions es WHERE es.name = s.nama
);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'exam_session', s.id, es.id
FROM legacy_db.sesi s
INNER JOIN candy_db.exam_sessions es ON es.name = s.nama;

SELECT 'exam_sessions' AS table_name,
    COUNT(*) AS legacy_count FROM legacy_db.sesi;
SELECT COUNT(*) AS target_count FROM candy_db.exam_sessions;


-- =============================================================================
-- 7. STUDENTS (siswa → students)
-- Depends on: class, level, department mappings above
-- =============================================================================
INSERT INTO candy_db.students (
    name,
    student_number,
    class_id,
    level_id,
    department_id,
    created_at,
    updated_at
)
SELECT
    s.nama,
    s.nis,
    (SELECT target_id FROM _migration_id_map WHERE domain = 'class' AND legacy_id = s.kelas_id),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'level' AND legacy_id = s.level_id),
    (SELECT target_id FROM _migration_id_map WHERE domain = 'department' AND legacy_id = s.pk_id),
    COALESCE(s.created_at, NOW()),
    COALESCE(s.updated_at, NOW())
FROM legacy_db.siswa s
WHERE s.username IS NOT NULL AND TRIM(s.username) != ''
  AND s.nis IS NOT NULL AND TRIM(s.nis) != '';

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'student', s.id, st.id
FROM legacy_db.siswa s
INNER JOIN candy_db.students st ON st.student_number = s.nis;

SELECT 'students (migrated)' AS note,
    COUNT(*) AS migrated_count FROM candy_db.students;
SELECT 'students (skipped — no username/NIS)' AS note,
    COUNT(*) AS skipped_count
FROM legacy_db.siswa
WHERE username IS NULL OR TRIM(username) = ''
   OR nis IS NULL OR TRIM(nis) = '';


-- =============================================================================
-- 8. USERS (pengawas → users)
-- Password: jika tidak bcrypt → set ke placeholder, paksa reset di app layer
-- role mapping: 'admin'→'admin', 'guru'→'teacher', 'pengawas'→'proctor', else 'teacher'
-- =============================================================================
INSERT INTO candy_db.users (
    name,
    username,
    email,
    password,
    role,
    created_at,
    updated_at
)
SELECT
    p.nama,
    -- Deduplicate: jika username collision dengan siswa, tambah suffix _staff
    CASE
        WHEN EXISTS (SELECT 1 FROM legacy_db.siswa si WHERE LOWER(TRIM(si.username)) = LOWER(TRIM(p.username)))
        THEN CONCAT(TRIM(p.username), '_staff')
        ELSE TRIM(p.username)
    END,
    COALESCE(NULLIF(TRIM(p.email), ''), CONCAT(LOWER(REPLACE(TRIM(p.username), ' ', '')), '@school.local')),
    -- Jika password sudah bcrypt ($2a/$2b), pakai langsung; jika tidak, set ke locked placeholder
    CASE
        WHEN p.password LIKE '$2%' THEN p.password
        ELSE '$2a$12$MIGRATED_PASSWORD_RESET_REQUIRED_PLACEHOLDER_XXXXX'
    END,
    CASE p.role
        WHEN 'admin'    THEN 'admin'
        WHEN 'guru'     THEN 'teacher'
        WHEN 'teacher'  THEN 'teacher'
        WHEN 'pengawas' THEN 'proctor'
        WHEN 'proctor'  THEN 'proctor'
        ELSE 'teacher'
    END,
    COALESCE(p.created_at, NOW()),
    COALESCE(p.updated_at, NOW())
FROM legacy_db.pengawas p
WHERE p.username IS NOT NULL AND TRIM(p.username) != ''
ON DUPLICATE KEY UPDATE
    name       = VALUES(name),
    email      = VALUES(email),
    role       = VALUES(role),
    updated_at = VALUES(updated_at);

INSERT INTO _migration_id_map (domain, legacy_id, target_id)
SELECT 'user', p.id, u.id
FROM legacy_db.pengawas p
INNER JOIN candy_db.users u ON u.username = CASE
    WHEN EXISTS (SELECT 1 FROM legacy_db.siswa si WHERE LOWER(TRIM(si.username)) = LOWER(TRIM(p.username)))
    THEN CONCAT(TRIM(p.username), '_staff')
    ELSE TRIM(p.username)
END;

SELECT 'users (migrated)' AS note,
    COUNT(*) AS migrated_count FROM candy_db.users
WHERE username != 'admin';  -- exclude seeded admin

-- =============================================================================
-- END PHASE 1
-- =============================================================================
SELECT 'Phase 1 complete' AS status, NOW() AS finished_at;

-- Ringkasan mapping yang tersimpan
SELECT domain, COUNT(*) AS mapped_rows
FROM _migration_id_map
GROUP BY domain
ORDER BY domain;

SET foreign_key_checks = 1;
