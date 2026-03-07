# DB Migration Plan for Rewrite
## Legacy PHP/MySQL ke Go + Echo + MySQL

- **Tujuan**: mendefinisikan strategi migrasi data dan schema dari sistem legacy ke backend Go baru.
- **Baseline**:
  - legacy schema: `config/candy293r1.sql`
  - database doc: `context/DOKUMENTASI-STRUKTUR-DATABASE.md`

---

## 1. Strategi Umum

Rewrite tetap menggunakan **MySQL**, tetapi schema target sebaiknya:
- menegakkan foreign key nyata,
- memakai naming convention konsisten,
- mengurangi kolom ambigu,
- menambahkan audit fields standar,
- memisahkan concern domain dengan lebih jelas.

### Prinsip migrasi
1. Data legacy tidak diasumsikan bersih.
2. Buat schema target baru yang lebih rapi.
3. Gunakan ETL/migration scripts untuk memindahkan data secara terkontrol.
4. Hindari memaksa schema legacy dipakai apa adanya jika menghambat maintainability.

---

## 2. Opsi Strategi Migrasi

### Opsi A — Lift and Improve
- pertahankan struktur utama legacy lalu tambahkan FK/index/cleanup.
- cepat, tetapi technical debt schema masih terbawa.

### Opsi B — Target Schema Redesign (Recommended)
- buat schema target baru yang konsisten.
- migrasikan data dengan mapping khusus.
- lebih mahal di awal, lebih baik untuk jangka panjang.

**Rekomendasi**: gunakan **Opsi B**.

---

## 3. Domain Migrasi

### Domain 1 — Identity & Access
- siswa
- pengawas/admin/guru
- role/permission (baru jika diperlukan)

### Domain 2 — Academic Master Data
- kelas
- level
- pk/jurusan
- sesi
- jenis ujian
- mata pelajaran

### Domain 3 — Exam Catalog
- mapel/bank soal
- soal
- file pendukung
- ujian

### Domain 4 — Exam Runtime & Result
- jawaban
- nilai_temp
- nilai
- token
- log
- berita acara

### Domain 5 — Learning Content
- materi
- tugas
- jawaban_tugas

### Domain 6 — Config & Ops
- setting
- session
- server
- sinkron
- pengumuman

---

## 4. Aturan Desain Schema Target

1. Gunakan `snake_case` konsisten.
2. Gunakan `id` numerik/bigint atau UUID secara konsisten per domain.
3. Tambahkan kolom standar:
   - `created_at`
   - `updated_at`
   - `deleted_at` (jika soft delete dipilih)
4. Definisikan FK eksplisit.
5. Tambahkan unique constraint yang relevan.
6. Gunakan enum/reference table untuk status bila perlu.

---

## 5. Mapping Awal Legacy ke Target

### Identity
- `siswa` -> `students`
- `pengawas` -> `users`

### Master
- `kelas` -> `classes`
- `level` -> `levels`
- `pk` -> `departments`
- `mata_pelajaran` -> `subjects`
- `jenis` -> `exam_types`
- `sesi` -> `exam_sessions`

### Exam
- `mapel` -> `exam_banks`
- `soal` -> `questions`
- `ujian` -> `exams`
- `jawaban` -> `student_answers`
- `nilai_temp` -> `exam_attempts`
- `nilai` -> `exam_results`
- `file_pendukung` -> `attachments`
- `token` -> `exam_tokens`

### E-learning
- `materi` -> `materials`
- `tugas` -> `assignments`
- `jawaban_tugas` -> `assignment_submissions`

---

## 6. Tahap Migrasi yang Disarankan

## Phase 1 — Data Audit
- identifikasi duplikasi
- identifikasi orphan rows
- identifikasi nilai null/format tidak konsisten
- identifikasi status yang tidak standar

## Phase 2 — Schema Target Initialization
- generate schema baru
- siapkan migration tool (mis. goose/atlas/golang-migrate)
- definisikan FK, index, unique, default timestamps

## Phase 3 — Master Data Migration
- migrasi users, students, classes, departments, sessions, subjects
- lakukan ID mapping table jika ID berubah

## Phase 4 — Content Migration
- migrasi exam bank, question bank, materials, assignments
- migrasi attachments dan mapping file path

## Phase 5 — Runtime & Results Migration
- migrasi exams
- migrasi historical answers/results
- migrasi log penting bila diperlukan

## Phase 6 — Validation & Dual Run
- validasi jumlah record
- validasi sampling hasil nilai
- jalankan parallel verification dengan data legacy

---

## 7. Data Quality Checks Wajib

### Sebelum migrasi
- [ ] tidak ada duplikasi username penting
- [ ] tidak ada jawaban orphan tanpa siswa
- [ ] tidak ada nilai orphan tanpa ujian
- [ ] mapel dan soal konsisten
- [ ] tugas dan submission konsisten

### Sesudah migrasi
- [ ] jumlah siswa cocok
- [ ] jumlah guru/admin/pengawas cocok
- [ ] jumlah bank soal cocok
- [ ] jumlah ujian cocok
- [ ] jumlah hasil ujian sesuai toleransi
- [ ] sample scoring tervalidasi

---

## 8. Compatibility Strategy

### Opsi kompatibilitas
1. **read-only bridge** ke DB lama sementara
2. **ETL one-time migration** lalu cutover
3. **incremental sync** selama masa transisi

**Rekomendasi**:
- gunakan **ETL + validation + cutover bertahap**
- incremental sync hanya jika masa transisi panjang dan sistem tetap aktif paralel

---

## 9. Risiko Migrasi

1. Data historis tidak bersih
2. Relasi implicit di legacy sulit dipetakan 100%
3. File attachment mungkin hilang/tidak sinkron dengan DB
4. Rule scoring tertentu tersembunyi di kode lama, bukan schema

### Mitigasi
- buat mapping spec per tabel
- sampling manual dengan stakeholder
- audit file system selain DB
- dokumentasikan semua business rule yang ditemukan

---

## 10. Deliverables yang Direkomendasikan

1. `schema-target.md`
2. `legacy-to-target-mapping.md`
3. `data-audit-checklist.md`
4. `migration-runbook.md`
5. `validation-report-template.md`

---

## 11. Definition of Done

Migrasi database dianggap siap jika:
- schema target final disepakati,
- rules mapping terdokumentasi,
- migration tooling dipilih,
- audit data selesai,
- dry-run migrasi berhasil minimal satu kali.
