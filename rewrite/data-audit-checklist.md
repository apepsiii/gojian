# Data Audit Checklist
## CandyCBT — Legacy Database Quality Checks

- **Versi**: 1.0
- **Tanggal**: 8 Maret 2026
- **Dijalankan pada**: Database **legacy** (`candy293r1`) sebelum ETL dimulai
- **Tools**: MySQL client / `mysql -h HOST -u USER -p DBNAME < checklist.sql`

Semua query di bawah dijalankan pada database **legacy**. Simpan output ke file CSV untuk lampiran validation report.

---

## 1. Pre-flight: Konfirmasi Tabel Ada

```sql
-- Pastikan semua tabel legacy yang akan dimigrasikan ada
SELECT table_name, table_rows
FROM information_schema.tables
WHERE table_schema = DATABASE()
  AND table_name IN (
    'siswa', 'pengawas',
    'kelas', 'level', 'pk', 'mata_pelajaran', 'jenis', 'sesi',
    'mapel', 'soal', 'file_pendukung',
    'ujian', 'token',
    'nilai_temp', 'jawaban', 'nilai',
    'materi', 'tugas', 'jawaban_tugas'
  )
ORDER BY table_name;
-- Expected: 19 rows. Jika ada yang kurang — STOP, identifikasi nama tabel yang benar.
```

---

## 2. Identity: Siswa

```sql
-- 2.1 Total siswa
SELECT COUNT(*) AS total_siswa FROM siswa;

-- 2.2 Duplicate username siswa
SELECT username, COUNT(*) AS cnt
FROM siswa
GROUP BY username
HAVING cnt > 1
ORDER BY cnt DESC;
-- Expected: 0 rows. Jika ada duplikat → catat, tambahkan suffix saat ETL.

-- 2.3 Siswa tanpa username (NULL atau kosong)
SELECT COUNT(*) AS siswa_tanpa_username
FROM siswa
WHERE username IS NULL OR TRIM(username) = '';
-- Expected: 0. Jika > 0 → buat username dari NIS sebelum ETL.

-- 2.4 Siswa dengan NIS duplikat
SELECT nis, COUNT(*) AS cnt
FROM siswa
GROUP BY nis
HAVING cnt > 1;
-- Expected: 0. NIS harus unik untuk menjadi student_number.

-- 2.5 Siswa dengan referensi kelas/level/pk invalid
SELECT s.id, s.nama, s.kelas_id, s.level_id, s.pk_id
FROM siswa s
LEFT JOIN kelas k ON k.id = s.kelas_id
LEFT JOIN level l ON l.id = s.level_id
LEFT JOIN pk p ON p.id = s.pk_id
WHERE k.id IS NULL OR l.id IS NULL OR p.id IS NULL;
-- Expected: 0. Orphan FK → assign ke default atau SKIP.

-- 2.6 Cek format password (apakah sudah bcrypt atau masih plaintext/MD5)
SELECT
  COUNT(*) AS total,
  SUM(CASE WHEN password LIKE '$2%' THEN 1 ELSE 0 END) AS bcrypt_count,
  SUM(CASE WHEN LENGTH(password) = 32 THEN 1 ELSE 0 END) AS possible_md5,
  SUM(CASE WHEN LENGTH(password) = 40 THEN 1 ELSE 0 END) AS possible_sha1,
  SUM(CASE WHEN LENGTH(password) NOT IN (32,40) AND password NOT LIKE '$2%' THEN 1 ELSE 0 END) AS other
FROM siswa;
-- Jika possible_md5 > 0: siswa perlu reset password setelah migrasi.
```

---

## 3. Identity: Pengawas/Users

```sql
-- 3.1 Total users
SELECT COUNT(*) AS total_pengawas FROM pengawas;

-- 3.2 Duplicate username pengawas
SELECT username, COUNT(*) AS cnt
FROM pengawas
GROUP BY username
HAVING cnt > 1;
-- Expected: 0.

-- 3.3 Username collision antara siswa dan pengawas
SELECT s.username AS siswa_username, p.username AS pengawas_username
FROM siswa s
INNER JOIN pengawas p ON LOWER(TRIM(s.username)) = LOWER(TRIM(p.username));
-- Expected: 0. Collision → rename salah satu sebelum ETL (tambah suffix _guru dll).

-- 3.4 Pengawas dengan role tidak dikenal
SELECT DISTINCT role FROM pengawas;
-- Expected: hanya nilai yang bisa dipetakan ke: admin, teacher, proctor

-- 3.5 Cek format password pengawas
SELECT
  COUNT(*) AS total,
  SUM(CASE WHEN password LIKE '$2%' THEN 1 ELSE 0 END) AS bcrypt_count,
  SUM(CASE WHEN LENGTH(password) = 32 THEN 1 ELSE 0 END) AS possible_md5
FROM pengawas;
```

---

## 4. Master Data

```sql
-- 4.1 Kelas duplikat
SELECT nama, COUNT(*) AS cnt FROM kelas GROUP BY nama HAVING cnt > 1;

-- 4.2 Level duplikat
SELECT nama, COUNT(*) AS cnt FROM level GROUP BY nama HAVING cnt > 1;

-- 4.3 PK/Departemen tanpa kode
SELECT id, nama FROM pk WHERE kode IS NULL OR TRIM(kode) = '';
-- Jika ada → perlu generate kode dari nama sebelum ETL.

-- 4.4 Mata pelajaran tanpa kode
SELECT id, nama FROM mata_pelajaran WHERE kode IS NULL OR TRIM(kode) = '';

-- 4.5 Kode departemen duplikat
SELECT kode, COUNT(*) FROM pk GROUP BY kode HAVING COUNT(*) > 1;

-- 4.6 Kode mata pelajaran duplikat
SELECT kode, COUNT(*) FROM mata_pelajaran GROUP BY kode HAVING COUNT(*) > 1;
```

---

## 5. Exam Catalog

```sql
-- 5.1 Bank soal (mapel) tanpa mata pelajaran valid
SELECT m.id, m.judul
FROM mapel m
LEFT JOIN mata_pelajaran mp ON mp.id = m.mata_pelajaran_id
WHERE mp.id IS NULL;
-- Orphan exam_banks → tidak bisa dimigrasikan tanpa FK valid.

-- 5.2 Bank soal tanpa pembuat valid
SELECT m.id, m.judul
FROM mapel m
LEFT JOIN pengawas p ON p.id = m.dibuat_oleh
WHERE p.id IS NULL;
-- created_by akan di-fallback ke admin ID jika NULL.

-- 5.3 Total soal per tipe
SELECT tipe, COUNT(*) AS total FROM soal GROUP BY tipe;
-- Catat untuk validasi post-migration.

-- 5.4 Soal dengan exam_bank tidak ada
SELECT s.id
FROM soal s
LEFT JOIN mapel m ON m.id = s.mapel_id
WHERE m.id IS NULL;
-- Expected: 0. Orphan soal → skip.

-- 5.5 Soal PG tanpa jawaban kunci
SELECT id, pertanyaan FROM soal
WHERE tipe IN ('pg', 'multiple_choice')
  AND (kunci IS NULL OR TRIM(kunci) = '');
-- Catat: soal tanpa kunci tidak bisa diautograde.

-- 5.6 Soal dengan bobot NULL
SELECT COUNT(*) AS soal_tanpa_bobot FROM soal WHERE bobot IS NULL;
-- Akan di-set ke 1.00 saat ETL.

-- 5.7 File pendukung yang direferensikan tapi tidak ada di tabel
SELECT s.id, s.file_id
FROM soal s
LEFT JOIN file_pendukung f ON f.id = s.file_id
WHERE s.file_id IS NOT NULL AND f.id IS NULL;
-- Orphan file_id → set attachment_id = NULL di target.
```

---

## 6. Exam Runtime

```sql
-- 6.1 Attempt (nilai_temp) tanpa ujian valid
SELECT nt.id
FROM nilai_temp nt
LEFT JOIN ujian u ON u.id = nt.ujian_id
WHERE u.id IS NULL;
-- Expected: 0. Orphan attempt → tidak ada FK valid untuk exam_id.

-- 6.2 Attempt tanpa siswa valid
SELECT nt.id
FROM nilai_temp nt
LEFT JOIN siswa s ON s.id = nt.siswa_id
WHERE s.id IS NULL;

-- 6.3 Duplicate attempt (ujian_id + siswa_id)
SELECT ujian_id, siswa_id, COUNT(*) AS cnt
FROM nilai_temp
GROUP BY ujian_id, siswa_id
HAVING cnt > 1;
-- Target: UNIQUE KEY uk_exam_attempt_exam_student — duplikat harus di-deduplicate.
-- Strategi: retain yang terbaru (MAX(id)) atau yang punya status paling final.

-- 6.4 Jawaban orphan (tanpa attempt valid)
SELECT j.id
FROM jawaban j
LEFT JOIN nilai_temp nt ON nt.id = j.nilai_temp_id
WHERE nt.id IS NULL;
-- Expected: 0. Orphan jawaban → skip.

-- 6.5 Jawaban orphan (tanpa soal valid)
SELECT j.id
FROM jawaban j
LEFT JOIN soal s ON s.id = j.soal_id
WHERE s.id IS NULL;

-- 6.6 Duplicate jawaban (attempt + soal)
SELECT nilai_temp_id, soal_id, COUNT(*) AS cnt
FROM jawaban
GROUP BY nilai_temp_id, soal_id
HAVING cnt > 1;
-- Target: UNIQUE KEY — deduplicate sebelum INSERT (retain terbaru).

-- 6.7 Nilai (exam_results) orphan tanpa attempt
SELECT n.id
FROM nilai n
LEFT JOIN nilai_temp nt ON nt.id = n.nilai_temp_id
WHERE nt.id IS NULL;
-- Expected: 0. Orphan nilai → skip.

-- 6.8 Nilai dengan skor negatif atau > batas wajar
SELECT id, nilai_pg, nilai_essay, nilai_akhir
FROM nilai
WHERE nilai_pg < 0 OR nilai_essay < 0 OR nilai_akhir < 0
   OR nilai_pg > 100 OR nilai_essay > 100 OR nilai_akhir > 200;
-- Catat untuk review manual sebelum ETL.
```

---

## 7. E-learning

```sql
-- 7.1 Materi tanpa subject valid
SELECT m.id FROM materi m
LEFT JOIN mata_pelajaran mp ON mp.id = m.mapel_id
WHERE mp.id IS NULL;

-- 7.2 Tugas tanpa subject valid
SELECT t.id FROM tugas t
LEFT JOIN mata_pelajaran mp ON mp.id = t.mapel_id
WHERE mp.id IS NULL;

-- 7.3 Submission tanpa tugas valid
SELECT jt.id FROM jawaban_tugas jt
LEFT JOIN tugas t ON t.id = jt.tugas_id
WHERE t.id IS NULL;

-- 7.4 Submission tanpa siswa valid
SELECT jt.id FROM jawaban_tugas jt
LEFT JOIN siswa s ON s.id = jt.siswa_id
WHERE s.id IS NULL;

-- 7.5 Duplicate submission (tugas + siswa)
SELECT tugas_id, siswa_id, COUNT(*) AS cnt
FROM jawaban_tugas
GROUP BY tugas_id, siswa_id
HAVING cnt > 1;
-- Target: UNIQUE KEY uq_assignment_submissions_student — deduplicate.
```

---

## 8. Rangkuman Temuan

Isi setelah menjalankan semua query di atas. Template:

| No | Check                                | Legacy Count | Issue Count | Action                     |
|----|--------------------------------------|--------------|-------------|----------------------------|
| 1  | Total siswa                          | _            | —           | Informasi saja             |
| 2  | Duplicate username siswa             | _            | _           | Tambah suffix              |
| 3  | Siswa tanpa username                 | _            | _           | Generate dari NIS          |
| 4  | NIS duplikat                         | _            | _           | Investigasi manual         |
| 5  | Siswa referensi FK invalid           | _            | _           | Assign default / skip      |
| 6  | Password format (bcrypt vs MD5)      | _            | _           | Flag untuk reset password  |
| 7  | Username collision siswa-pengawas    | _            | _           | Rename dengan suffix       |
| 8  | Role pengawas tidak dikenal          | _            | _           | Map manual                 |
| 9  | Kelas/level/dept duplikat            | _            | _           | Merge atau skip            |
| 10 | Dept/subj tanpa kode                 | _            | _           | Generate kode              |
| 11 | Exam bank tanpa subject/creator      | _            | _           | Fallback / skip            |
| 12 | Soal orphan                          | _            | _           | Skip                       |
| 13 | Soal PG tanpa kunci                  | _            | _           | Flag, no autograde         |
| 14 | Attempt duplicate                    | _            | _           | Retain terbaru             |
| 15 | Jawaban orphan                       | _            | _           | Skip                       |
| 16 | Jawaban duplicate                    | _            | _           | Retain terbaru             |
| 17 | Nilai orphan                         | _            | _           | Skip                       |
| 18 | Nilai skor tidak wajar               | _            | _           | Review manual              |
| 19 | Submission tugas orphan/duplicate    | _            | _           | Deduplicate / skip         |

---

## 9. Go/No-Go Criteria Pre-ETL

ETL boleh dilanjutkan jika:

- [ ] Semua tabel legacy ditemukan (check 1)
- [ ] Duplikat username sudah di-resolve atau strategy sudah didefinisikan
- [ ] Tidak ada lebih dari 5% siswa dengan referensi FK invalid
- [ ] Format password didokumentasikan (bcrypt atau harus reset)
- [ ] Tidak ada collision username antara `siswa` dan `pengawas`
- [ ] Duplicate attempts sudah punya strategi deduplicate
- [ ] Nilai skor tidak wajar sudah di-review manual
