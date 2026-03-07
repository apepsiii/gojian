# Legacy to Target Schema Mapping
## CandyCBT — Legacy PHP/MySQL → Go Rewrite MySQL

- **Versi**: 1.0
- **Tanggal**: 8 Maret 2026
- **Sumber legacy**: `config/candy293r1.sql` (tidak tersedia di repo — referensi dari `DB-MIGRATION-Go-Echo.md` dan dokumentasi legacy)
- **Schema target**: `migrations/000001` – `000008`

---

## 1. Inventori Tabel Legacy (L1)

Berdasarkan `DB-MIGRATION-Go-Echo.md` bagian Domain Migrasi dan Mapping Awal:

| # | Tabel Legacy       | Domain             | Catatan                                        |
|---|--------------------|--------------------|------------------------------------------------|
| 1 | `siswa`            | Identity           | Data siswa, kredensial login                   |
| 2 | `pengawas`         | Identity           | Users: admin/guru/pengawas                     |
| 3 | `kelas`            | Master Data        | Referensi kelas                                |
| 4 | `level`            | Master Data        | Referensi tingkat/level                        |
| 5 | `pk`               | Master Data        | Program keahlian / jurusan                     |
| 6 | `mata_pelajaran`   | Master Data        | Referensi mata pelajaran                       |
| 7 | `jenis`            | Master Data        | Jenis ujian (UTS, UAS, dst.)                   |
| 8 | `sesi`             | Master Data        | Sesi ujian (jam)                               |
| 9 | `mapel`            | Exam Catalog       | Bank soal per mata pelajaran                   |
| 10| `soal`             | Exam Catalog       | Soal ujian                                     |
| 11| `file_pendukung`   | Exam Catalog       | File attachment untuk soal/materi              |
| 12| `ujian`            | Exam Scheduling    | Konfigurasi ujian                              |
| 13| `token`            | Exam Scheduling    | Token akses ujian                              |
| 14| `nilai_temp`       | Exam Runtime       | State sementara attempt siswa                  |
| 15| `jawaban`          | Exam Runtime       | Jawaban per soal per siswa                     |
| 16| `nilai`            | Exam Results       | Nilai final ujian                              |
| 17| `log`              | Ops/Audit          | Log aktivitas (opsional migrasi)               |
| 18| `berita_acara`     | Ops                | Berita acara ujian (opsional)                  |
| 19| `materi`           | E-learning         | Materi pembelajaran                            |
| 20| `tugas`            | E-learning         | Penugasan                                      |
| 21| `jawaban_tugas`    | E-learning         | Submission tugas                               |
| 22| `setting`          | Config             | Konfigurasi aplikasi (tidak dimigrasikan)      |
| 23| `session` (PHP)    | Config             | PHP session (tidak dimigrasikan)               |
| 24| `server`           | Config             | Konfigurasi server (tidak dimigrasikan)        |
| 25| `sinkron`          | Config             | Status sinkronisasi (tidak dimigrasikan)       |
| 26| `pengumuman`       | Config             | Pengumuman (out of scope saat ini)             |

**Total tabel legacy**: 26  
**Yang dimigrasikan**: 21 (tabel 1–21)  
**Yang tidak dimigrasikan**: 5 (setting, session, server, sinkron, pengumuman — tidak ada padanan di target schema)

---

## 2. Mapping Tabel dan Kolom (L2)

### 2.1 Domain: Identity & Access

#### `siswa` → `students`

| Kolom Legacy          | Kolom Target          | Tipe Target        | Transformasi                                                   |
|-----------------------|-----------------------|--------------------|----------------------------------------------------------------|
| `id`                  | `id`                  | BIGINT AUTO        | Retain atau remap jika collision dengan seed data              |
| `nis` / `nisn`        | `student_number`      | VARCHAR(50) UNIQUE | Gunakan NIS jika unik; fallback ke NISN                        |
| `nama`                | `full_name`           | VARCHAR(150)       | Trim whitespace                                                |
| `kelas_id`            | `class_id`            | BIGINT FK          | Remap via ID mapping table setelah migrasi `classes`           |
| `level_id`            | `level_id`            | BIGINT FK          | Remap via ID mapping table                                     |
| `pk_id`               | `department_id`       | BIGINT FK          | Remap via ID mapping table                                     |
| `username`            | `username`            | VARCHAR(100) UNIQUE| Lowercase, trim; duplikat → tambah suffix `_2`, `_3`           |
| `password`            | `password_hash`       | VARCHAR(255)       | **Jika plaintext di legacy: hash ulang dengan bcrypt cost 10** |
| `aktif`               | `is_active`           | BOOLEAN            | `1` → `TRUE`, `0` → `FALSE`                                   |
| `created_at`          | `created_at`          | TIMESTAMP          | Retain jika ada; fallback ke NOW()                             |
| —                     | `updated_at`          | TIMESTAMP          | Set ke created_at jika tidak ada legacy value                  |

**⚠️ Perhatian**: Jika `password` di legacy disimpan sebagai MD5/SHA1 plaintext — **siswa harus reset password** saat pertama login ke sistem baru. Jangan rehash MD5 menjadi bcrypt karena hasilnya tidak valid.

#### `pengawas` → `users`

| Kolom Legacy    | Kolom Target     | Tipe Target        | Transformasi                                                     |
|-----------------|------------------|--------------------|------------------------------------------------------------------|
| `id`            | `id`             | BIGINT AUTO        | Retain atau remap                                                |
| `nama`          | `display_name`   | VARCHAR(150)       | Trim whitespace                                                  |
| `username`      | `username`       | VARCHAR(100) UNIQUE| Lowercase, trim; cek duplikat dengan `siswa.username`            |
| `password`      | `password_hash`  | VARCHAR(255)       | Sama dengan siswa — cek apakah sudah bcrypt atau plaintext       |
| `role`          | `role`           | VARCHAR(50)        | Map: `admin`→`admin`, `guru`→`teacher`, `pengawas`→`proctor`    |
| `aktif`         | `is_active`      | BOOLEAN            | `1`→`TRUE`, `0`→`FALSE`                                         |
| `created_at`    | `created_at`     | TIMESTAMP          | Retain jika ada                                                  |

---

### 2.2 Domain: Master Data

#### `kelas` → `classes`

| Kolom Legacy | Kolom Target | Transformasi                  |
|--------------|--------------|-------------------------------|
| `id`         | `id`         | Retain; seed data sudah ada   |
| `nama`       | `name`       | Trim; cek duplikat dengan seed|

> **Catatan**: Seed data migration `000002` sudah membuat `X-A`, `XI-A`, `XII-A`. Jika legacy punya kelas berbeda, INSERT tambahan; jika nama sama → `ON DUPLICATE KEY UPDATE`.

#### `level` → `levels`

| Kolom Legacy | Kolom Target | Transformasi            |
|--------------|--------------|-------------------------|
| `id`         | `id`         | Retain                  |
| `nama`       | `name`       | Trim; cek duplikat seed |

#### `pk` → `departments`

| Kolom Legacy | Kolom Target | Transformasi                                   |
|--------------|--------------|------------------------------------------------|
| `id`         | `id`         | Retain                                         |
| `nama`       | `name`       | Trim; max 150 chars                            |
| `kode`       | `code`       | Uppercase, trim; wajib unik                    |
| —            | `code`       | Jika legacy tidak punya kode: generate dari nama|

#### `mata_pelajaran` → `subjects`

| Kolom Legacy | Kolom Target | Transformasi                 |
|--------------|--------------|------------------------------|
| `id`         | `id`         | Retain                       |
| `nama`       | `name`       | Trim                         |
| `kode`       | `code`       | Uppercase, trim; wajib unik  |

#### `jenis` → `exam_types`

| Kolom Legacy | Kolom Target | Transformasi |
|--------------|--------------|--------------|
| `id`         | `id`         | Retain       |
| `nama`       | `name`       | Trim         |

#### `sesi` → `exam_sessions`

| Kolom Legacy  | Kolom Target  | Transformasi                          |
|---------------|---------------|---------------------------------------|
| `id`          | `id`          | Retain                                |
| `nama`        | `name`        | Trim                                  |
| `jam_mulai`   | `start_time`  | TIME format `HH:MM:SS`                |
| `jam_selesai` | `end_time`    | TIME format `HH:MM:SS`                |

---

### 2.3 Domain: Exam Catalog

#### `mapel` → `exam_banks`

| Kolom Legacy    | Kolom Target  | Transformasi                                               |
|-----------------|---------------|------------------------------------------------------------|
| `id`            | `id`          | Retain                                                     |
| `mata_pelajaran_id` | `subject_id` | Remap via subjects ID mapping                           |
| `judul` / `nama`| `title`       | Trim; max 255 chars                                        |
| `keterangan`    | `description` | Trim; NULL jika kosong                                     |
| `dibuat_oleh`   | `created_by`  | Remap via users ID mapping; fallback ke admin ID jika NULL |
| `created_at`    | `created_at`  | Retain                                                     |

#### `soal` → `questions`

| Kolom Legacy        | Kolom Target       | Transformasi                                                  |
|---------------------|--------------------|---------------------------------------------------------------|
| `id`                | `id`               | Retain                                                        |
| `mapel_id`          | `exam_bank_id`     | Remap via exam_banks ID mapping                               |
| `tipe`              | `question_type`    | Map: `pg`→`multiple_choice`, `essay`→`essay`                  |
| `pertanyaan`        | `prompt`           | Retain; strip HTML jika ada                                   |
| `a`–`e`             | `option_a`–`option_e` | Retain; NULL jika essay                                  |
| `kunci`             | `correct_answer`   | Map opsi label ke `A`–`E`; NULL untuk essay                   |
| `bobot`             | `weight`           | DECIMAL(6,2); default 1.00 jika NULL                          |
| `file_id`           | `attachment_id`    | Remap via attachments ID mapping; NULL jika tidak ada         |
| `acak_opsi`         | `randomize_options`| `1`/`0` → TINYINT                                             |
| `pembahasan`        | `explanation`      | Retain; NULL jika kosong                                      |

#### `file_pendukung` → `attachments`

| Kolom Legacy      | Kolom Target      | Transformasi                                                     |
|-------------------|-------------------|------------------------------------------------------------------|
| `id`              | `id`              | Retain                                                           |
| `nama_asli`       | `original_name`   | Retain                                                           |
| `nama_tersimpan`  | `stored_name`     | Retain; verifikasi file masih ada di filesystem                  |
| `mime_type`       | `mime_type`       | Retain; fallback ke deteksi dari ekstensi jika NULL              |
| `ukuran`          | `size_bytes`      | BIGINT; konversi dari KB ke bytes jika perlu                     |
| `path`            | `path`            | Retain; sesuaikan prefix jika storage path berubah              |
| —                 | `storage_driver`  | Set ke `'local'` untuk semua legacy records                      |
| —                 | `visibility`      | Set ke `'private'` untuk semua legacy records                    |

---

### 2.4 Domain: Exam Scheduling

#### `ujian` → `exams`

| Kolom Legacy        | Kolom Target         | Transformasi                                                    |
|---------------------|----------------------|-----------------------------------------------------------------|
| `id`                | `id`                 | Retain                                                          |
| `mapel_id`          | `exam_bank_id`       | Remap via exam_banks mapping                                    |
| `judul`             | `title`              | Trim; max 255 chars                                             |
| `jenis_id`          | `exam_type_id`       | Remap via exam_types mapping                                    |
| `sesi_id`           | `session_id`         | Remap via exam_sessions mapping                                 |
| `durasi`            | `duration_minutes`   | INT; konversi jika tersimpan dalam detik                        |
| `tanggal` + `jam_mulai` | `start_at`      | Gabungkan DATE + TIME → DATETIME                                |
| `tanggal` + `jam_selesai` | `end_at`      | Gabungkan DATE + TIME → DATETIME                                |
| `pakai_token`       | `token_required`     | `1`/`0` TINYINT                                                 |
| `tampilkan_nilai`   | `show_result`        | `1`/`0` TINYINT                                                 |
| `status`            | `status`             | Map: `aktif`→`active`, `nonaktif`→`draft`, selesai→`completed` |

#### `token` → `exam_tokens`

| Kolom Legacy  | Kolom Target   | Transformasi                                 |
|---------------|----------------|----------------------------------------------|
| `id`          | `id`           | Retain                                       |
| `ujian_id`    | `exam_id`      | Remap via exams mapping                      |
| `kode`        | `token_value`  | Retain; cek uniqueness                       |
| `berlaku_hingga` | `expires_at`| DATETIME; format target: `YYYY-MM-DD HH:MM:SS`|

---

### 2.5 Domain: Exam Runtime & Results

#### `nilai_temp` → `exam_attempts`

| Kolom Legacy        | Kolom Target         | Transformasi                                                      |
|---------------------|----------------------|-------------------------------------------------------------------|
| `id`                | `id`                 | Retain                                                            |
| `ujian_id`          | `exam_id`            | Remap                                                             |
| `siswa_id`          | `student_id`         | Remap                                                             |
| `status`            | `status`             | Map: `mulai`→`in_progress`, `selesai`→`submitted`, `final`→`finalized` |
| `mulai_at`          | `started_at`         | DATETIME; retain                                                  |
| `submit_at`         | `submitted_at`       | DATETIME; NULL jika belum submit                                  |
| —                   | `finalized_at`       | Set ke `submitted_at` jika status final; NULL otherwise           |
| —                   | `question_snapshot`  | Set ke NULL — snapshot tidak ada di legacy                        |
| —                   | `sync_status`        | Set ke `'synced'` untuk semua historical records                  |

> **⚠️ Perhatian**: `question_snapshot` adalah fitur baru — historical attempts tidak punya snapshot. Ini berarti `GET /me/exams/:examId/questions` tidak bisa digunakan untuk historical attempts yang dimigrasikan. Dokumentasikan sebagai known limitation.

#### `jawaban` → `student_answers`

| Kolom Legacy        | Kolom Target        | Transformasi                                                   |
|---------------------|---------------------|----------------------------------------------------------------|
| `id`                | `id`                | Retain                                                         |
| `nilai_temp_id`     | `exam_attempt_id`   | Remap via exam_attempts mapping                                |
| `soal_id`           | `question_id`       | Remap via questions mapping                                    |
| `jawaban`           | `answer_option`     | Uppercase `A`–`E`; NULL jika essay                             |
| `jawaban_essay`     | `answer_text`       | Retain; NULL jika PG                                           |
| `ragu`              | `is_doubtful`       | `1`/`0` TINYINT; default `0`                                   |
| `updated_at`        | `answered_at`       | Gunakan `updated_at` sebagai proxy untuk `answered_at`         |
| —                   | `sync_status`       | Set ke `'synced'` untuk semua historical                       |

#### `nilai` → `exam_results`

| Kolom Legacy        | Kolom Target        | Transformasi                                                   |
|---------------------|---------------------|----------------------------------------------------------------|
| `id`                | `id`                | Retain                                                         |
| `nilai_temp_id`     | `exam_attempt_id`   | Remap; jika nilai_temp tidak ada → skip (orphan)               |
| `nilai_pg`          | `objective_score`   | DECIMAL(8,2); retain                                           |
| `nilai_essay`       | `essay_score`       | DECIMAL(8,2); NULL jika tidak ada                              |
| `nilai_akhir`       | `final_score`       | DECIMAL(8,2); jika NULL hitung ulang dari objective+essay      |
| `published_at`      | `published_at`      | DATETIME; NULL jika belum dipublish                            |

---

### 2.6 Domain: E-learning

#### `materi` → `materials`

| Kolom Legacy    | Kolom Target    | Transformasi                                         |
|-----------------|-----------------|------------------------------------------------------|
| `id`            | `id`            | Retain                                               |
| `mapel_id`      | `subject_id`    | Remap via subjects mapping                           |
| `judul`         | `title`         | Trim; max 255 chars                                  |
| `konten`        | `content`       | Retain; NULL jika kosong                             |
| `file_id`       | `attachment_id` | Remap via attachments mapping; NULL jika tidak ada   |
| `dibuat_oleh`   | `created_by`    | Remap via users mapping; fallback ke admin ID        |
| `created_at`    | `created_at`    | Retain                                               |

#### `tugas` → `assignments`

| Kolom Legacy      | Kolom Target     | Transformasi                                       |
|-------------------|------------------|----------------------------------------------------|
| `id`              | `id`             | Retain                                             |
| `mapel_id`        | `subject_id`     | Remap via subjects mapping                         |
| `judul`           | `title`          | Trim; max 255 chars                                |
| `deskripsi`       | `description`    | Retain; NULL jika kosong                           |
| `tenggat`         | `due_at`         | TIMESTAMP; retain; NULL jika tidak ada tenggat     |
| `file_id`         | `attachment_id`  | Remap via attachments mapping; NULL jika tidak ada |
| `dibuat_oleh`     | `created_by`     | Remap via users mapping; fallback ke admin ID      |
| `created_at`      | `created_at`     | Retain                                             |

#### `jawaban_tugas` → `assignment_submissions`

| Kolom Legacy      | Kolom Target     | Transformasi                                          |
|-------------------|------------------|-------------------------------------------------------|
| `id`              | `id`             | Retain                                                |
| `tugas_id`        | `assignment_id`  | Remap                                                 |
| `siswa_id`        | `student_id`     | Remap                                                 |
| `konten`          | `content`        | Retain; NULL jika kosong                              |
| `file_id`         | `attachment_id`  | Remap; NULL jika tidak ada                            |
| `nilai`           | `score`          | DECIMAL(5,2); NULL jika belum dinilai                 |
| `dinilai_oleh`    | `graded_by`      | Remap via users mapping; NULL jika belum dinilai      |
| `dinilai_at`      | `graded_at`      | TIMESTAMP; NULL jika belum dinilai                    |
| `dikumpulkan_at`  | `submitted_at`   | TIMESTAMP; retain; fallback ke `created_at`           |

---

## 3. Tabel yang Tidak Dimigrasikan

| Tabel Legacy  | Alasan                                                        |
|---------------|---------------------------------------------------------------|
| `setting`     | Konfigurasi app — digantikan oleh environment variables       |
| `session`     | PHP session storage — tidak relevan di Go JWT-based auth      |
| `server`      | Metadata server legacy — tidak ada padanan                    |
| `sinkron`     | Status sinkronisasi modul legacy — tidak ada padanan          |
| `pengumuman`  | Fitur pengumuman — out of scope untuk phase 1 rewrite         |
| `log`         | Log aktivitas — dimigrasikan opsional jika diperlukan audit   |
| `berita_acara`| Berita acara ujian — out of scope untuk phase 1               |

---

## 4. Known Limitations Post-Migration

1. **`question_snapshot` NULL untuk historical attempts**: Fitur navigasi soal (`GET /me/exams/:id/questions`) tidak dapat digunakan untuk attempts hasil migrasi. Historical result tetap tersedia via `GET /me/exams/:id/result`.

2. **Password policy**: Jika password legacy tidak disimpan dalam bcrypt — siswa dan guru harus reset password saat first login. Sistem target menggunakan bcrypt cost 10.

3. **File attachment path**: Jika storage path legacy berbeda dengan `STORAGE_BASE_PATH` baru, perlu script rename/symlink atau update kolom `path` di `attachments`.

4. **Token expired**: Semua `exam_tokens` yang dimigrasikan kemungkinan sudah expired — tidak perlu dimigrasikan jika ujian sudah selesai.

5. **ID collision dengan seed data**: Migration `000002` sudah INSERT seed records. ETL harus menggunakan `INSERT IGNORE` atau `ON DUPLICATE KEY UPDATE`, dan ID mapping table harus mempertimbangkan offset jika diperlukan.

---

## 5. ID Mapping Strategy

Karena beberapa tabel di target sudah punya seed data (classes, levels, departments, subjects, exam_types, exam_sessions), ID dari legacy mungkin berbeda dengan ID di target.

**Rekomendasi**: Buat tabel sementara mapping di DB target selama proses ETL:

```sql
-- Jalankan di database target sebelum ETL
CREATE TABLE IF NOT EXISTS _migration_id_map (
    domain      VARCHAR(50)  NOT NULL,
    legacy_id   BIGINT       NOT NULL,
    target_id   BIGINT       NOT NULL,
    PRIMARY KEY (domain, legacy_id)
);
```

Setiap INSERT ke tabel target: simpan `(domain, legacy_id, target_id)` ke `_migration_id_map`. Tabel ini digunakan oleh semua tahap ETL berikutnya untuk resolve FK. Hapus setelah validasi selesai.
