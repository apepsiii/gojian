# PRD Rewrite
## CandyCBT Rewrite ke Go + Echo + MySQL

- **Versi dokumen**: 1.1
- **Tanggal**: 7 Maret 2026
- **Target platform**: Backend rewrite menggunakan **Go**, **Echo**, dan **MySQL**
- **Sumber baseline**:
  - `context/PRD-CandyCBTModTJKT.md`
  - `context/technical.md`
  - `context/DOKUMENTASI-STRUKTUR-DATABASE.md`
  - `context/SECURITY-HARDENING-CHECKLIST.md`

---

## 1. Ringkasan Eksekutif

Rewrite ini bertujuan memodernisasi `CandyCBTModTJKT` dari aplikasi PHP procedural menjadi platform backend yang lebih maintainable, aman, konsisten, dan scalable dengan stack:
- **Go** sebagai bahasa utama backend
- **Echo** sebagai web framework
- **MySQL** sebagai database utama
- pola **API-first** untuk mendukung panel admin, portal siswa, dan potensi frontend modern di masa depan

Target rewrite **bukan hanya memindahkan fitur lama**, tetapi juga memperbaiki titik lemah proyek saat ini: autentikasi, integritas data, konsistensi API, observability, keamanan upload, stabilitas engine ujian, dan maintainability kode.

Salah satu improvement paling penting adalah mengurangi risiko siswa mendapatkan **nilai 0 karena kegagalan submit**, terutama saat koneksi tidak stabil, perangkat mati mendadak, atau terjadi submit bersamaan dalam jumlah besar.

Rewrite dianggap berhasil bila sistem baru **setara fitur** dengan legacy sekaligus **lebih baik secara teknis dan operasional**.

---

## 2. Problem Statement

Versi aplikasi saat ini berhasil secara fungsional, tetapi memiliki keterbatasan teknis utama:
- arsitektur procedural sulit diskalakan,
- query dan validasi tersebar,
- keamanan dasar perlu ditingkatkan,
- relasi data belum didefinisikan ketat,
- naming convention belum konsisten,
- logging teknis dan auditability terbatas,
- submit ujian dan penyimpanan jawaban berpotensi terkena duplikasi/race condition,
- siswa berisiko kehilangan jawaban atau mendapatkan nilai 0 jika submit gagal,
- testing dan deployment belum punya kontrak teknis yang kuat.

Rewrite diperlukan agar platform siap untuk:
1. operasional sekolah jangka panjang,
2. pertumbuhan fitur yang lebih aman,
3. integrasi antar layanan di masa depan,
4. standar engineering modern,
5. stabilitas lebih tinggi pada window ujian aktif.

---

## 3. Tujuan Rewrite

### Tujuan Produk
1. Mempertahankan seluruh fitur inti CBT dan e-learning yang bernilai.
2. Menyediakan fondasi backend modern berbasis API.
3. Menurunkan risiko bug, inkonsistensi data, dan celah keamanan.
4. Meningkatkan kualitas operasional saat ujian aktif dibanding sistem legacy.

### Tujuan Teknis
1. Membangun arsitektur modular berbasis domain/service/repository.
2. Menggunakan autentikasi yang aman dan konsisten.
3. Menegakkan integritas data dengan schema migration yang disiplin.
4. Menyediakan API versioning dan dokumentasi endpoint.
5. Menyederhanakan testing, observability, dan deployment.
6. Menghilangkan technical debt utama dari legacy seperti query raw tersebar, relasi implicit, naming tidak seragam, dan minimnya audit trail.

### Tujuan Improvement dari Legacy
Rewrite harus secara eksplisit memperbaiki kelemahan proyek saat ini:
1. Menghapus ketergantungan pada autentikasi yang lemah atau tidak seragam.
2. Mengurangi risiko duplikasi `jawaban`, `nilai`, dan state attempt ujian.
3. Menjamin submit ujian aman dari double-submit dan retry effect.
4. Menyediakan observability minimum untuk troubleshooting dan audit operasional.
5. Menstandarkan schema, API contract, dan domain naming.
6. Memastikan perubahan fitur baru tidak lagi menyentuh banyak file secara acak.
7. Mengurangi risiko kehilangan jawaban karena gangguan jaringan, perangkat offline, atau perangkat siswa mati mendadak.

---

## 4. Scope Rewrite

### In Scope
- Authentication & authorization
- Master data management
- Bank soal
- Jadwal ujian & aktivasi
- Engine pelaksanaan ujian
- Penilaian & hasil ujian
- Materi belajar & tugas
- Audit log dan monitoring operasional dasar
- API untuk admin/guru/siswa
- Database migration plan dari legacy schema
- Perbaikan kualitas sistem berdasarkan temuan technical debt legacy

### Out of Scope (fase awal)
- Mobile app native
- Multi-tenant SaaS
- AI proctoring
- Event-driven microservices penuh
- Realtime websocket kompleks (kecuali benar-benar dibutuhkan)
- Redesign total frontend publik pada fase pertama

---

## 5. Persona User

### 5.1 Siswa
- Login, akses jadwal, mengerjakan ujian, melihat hasil, akses materi dan tugas.

### 5.2 Guru
- Kelola bank soal, jadwal ujian, materi, tugas, penilaian esai/tugas.

### 5.3 Admin
- Kelola data master, user, konfigurasi, monitoring, sinkronisasi.

### 5.4 Pengawas/Proktor
- Monitoring status peserta, token, reset, operasional ujian.

---

## 6. Prinsip Rewrite

1. **Feature parity dulu**, inovasi besar belakangan.
2. **API-first design**.
3. **Security by default**.
4. **Schema discipline** dengan migration terkelola.
5. **Incremental delivery**, bukan big-bang replacement jika bisa dihindari.
6. **Operational safety first**, terutama pada domain ujian aktif.
7. **Backward understanding before replacement**: business rule legacy harus dipahami sebelum ditulis ulang.
8. **Improvement-driven rewrite**: parity fitur tidak cukup; kualitas sistem baru harus terukur lebih baik dari legacy.

### Prinsip Modernisasi yang Wajib
1. Rewrite tidak boleh membawa technical debt lama tanpa alasan yang jelas.
2. Schema target boleh didesain ulang bila hal itu meningkatkan integritas data dan maintainability.
3. Endpoint ujian harus tahan retry, koneksi putus, dan refresh klien.
4. Operasi kritis harus dapat diobservasi dan diaudit.
5. Migration strategy dianggap bagian inti produk, bukan lampiran teknis semata.
6. Pengalaman ujian harus dirancang **offline-tolerant** sejauh mungkin untuk mencegah kehilangan hasil pekerjaan siswa.

---

## 7. Kebutuhan Fungsional Utama

### FR-01 Authentication & Authorization
- Sistem harus mendukung login berbasis role: siswa, guru, admin, pengawas.
- Sistem harus menyediakan auth flow yang aman dan konsisten.
- Semua endpoint harus membatasi akses berdasarkan role.

**Acceptance targets**
- Password akun aktif disimpan dengan hash kuat.
- Tidak ada endpoint sensitif yang lolos tanpa auth dan role guard.
- Auth flow dapat diaudit untuk login sukses/gagal.

### FR-02 Student Exam Experience
- Siswa dapat melihat jadwal ujian aktif.
- Siswa dapat memulai ujian dan memuat soal secara bertahap.
- Jawaban harus dapat disimpan berkala.
- Submit ujian harus aman dan idempotent.

### FR-02A Local Answer Persistence / Offline-Tolerant Exam Flow
- Sistem harus mendukung penyimpanan jawaban siswa secara lokal di sisi klien selama ujian berlangsung.
- Sistem harus tetap menjaga jawaban sementara walau koneksi internet terputus, perangkat berpindah jaringan, atau browser di-refresh.
- Pada saat submit final, jawaban yang tersimpan lokal harus dikirim ke server sebagai satu paket sinkronisasi akhir atau melalui mekanisme sync yang aman.
- Jika perangkat offline saat ujian berlangsung, siswa tetap dapat melanjutkan mengerjakan soal selama policy ujian mengizinkan.
- Jika perangkat mati mendadak atau browser tertutup, jawaban lokal yang sudah tersimpan harus dapat dipulihkan saat siswa kembali login/melanjutkan attempt pada perangkat yang sama atau alur recovery yang ditentukan.
- Server harus memvalidasi dan memproses submit akhir tanpa menyebabkan hasil default 0 hanya karena sebagian request sebelumnya gagal terkirim.

**Acceptance targets**
- Save answer aman dipanggil berulang untuk soal yang sama.
- Submit ujian tidak menghasilkan hasil ganda walau dipanggil lebih dari satu kali.
- Attempt siswa bisa dilanjutkan kembali sesuai rule bisnis.
- Jawaban yang sudah tersimpan lokal tidak hilang hanya karena koneksi putus sementara.
- Submit akhir tidak langsung menghasilkan nilai 0 hanya karena koneksi buruk atau lonjakan submit serentak.
- Sistem mampu membedakan antara "siswa benar-benar tidak menjawab" dan "jawaban belum tersinkron karena masalah konektivitas".

### FR-03 Question Bank Management
- Guru/admin dapat CRUD bank soal.
- Soal mendukung PG, esai, dan file/media pendukung.
- Sistem mendukung pengacakan soal dan opsi.
- Sistem harus menyimpan aturan/randomization state yang bisa ditelusuri untuk audit bila diperlukan.

### FR-04 Exam Scheduling
- Guru/admin dapat membuat, mengubah, mengaktifkan, menonaktifkan jadwal ujian.
- Sistem mendukung durasi, token, sesi, kelas/jurusan target, hasil tampil/tidak.

### FR-05 Grading & Results
- Sistem menghitung nilai objektif otomatis.
- Sistem mendukung penilaian esai dan tugas manual/semi-manual.
- Sistem menyimpan hasil final dan riwayat proses ujian.
- Sistem harus menjaga konsistensi hasil walau ada retry submit atau proses penilaian ulang.
- Sistem tidak boleh mempublikasikan nilai final 0 secara prematur sebelum proses sinkronisasi jawaban final tervalidasi lengkap.

### FR-06 E-learning
- Guru dapat unggah materi dan tugas.
- Siswa dapat melihat materi dan submit tugas.
- Guru dapat melihat jawaban dan memberi nilai.
- Sistem harus menerapkan validasi upload dan kontrol akses file yang lebih ketat dari legacy.

### FR-07 Audit & Monitoring
- Sistem mencatat login, mulai ujian, submit ujian, reset, dan aktivitas penting lain.
- Sistem harus menyediakan log yang cukup untuk troubleshooting insiden ujian dan audit operasional.
- Sistem harus mampu mencatat status sinkronisasi jawaban, submit offline/online, dan kegagalan finalisasi.

### FR-08 Data Integrity & Migration Safety
- Sistem rewrite harus memiliki migration strategy versioned.
- Sistem harus mendukung validasi hasil migrasi data dari legacy ke target schema.
- Sistem harus menegakkan unique constraint dan foreign key pada domain inti.

### FR-09 API Consistency
- Semua fitur inti harus tersedia melalui API yang terdokumentasi.
- Response API harus memiliki format yang konsisten.
- Error API harus aman dan tetap berguna bagi frontend/client.

---

## 8. Kebutuhan Non-Fungsional

### NFR-01 Performance
- Endpoint ujian utama harus cepat dan stabil pada load lab sekolah.
- Target p95 endpoint inti ujian < 800ms pada jaringan lokal normal.
- Endpoint save answer dan load question harus tetap responsif pada skenario ujian serentak kelas/lab.
- Endpoint submit final harus tetap stabil saat banyak siswa submit bersamaan.

### NFR-02 Availability
- Sistem harus tetap stabil selama periode ujian aktif.
- Recovery state ujian harus memungkinkan jika terjadi refresh/koneksi putus.
- Perubahan kritis harus bisa dirilis di luar window ujian aktif dengan kontrol yang jelas.
- Sistem harus mendukung mode operasi yang tetap aman ketika koneksi klien tidak selalu online sepanjang ujian.

### NFR-03 Security
- Password harus di-hash.
- Endpoint sensitif harus terproteksi.
- Upload file harus tervalidasi.
- Input user harus tervalidasi dan aman dari SQLi/XSS.
- Secret tidak boleh hard-coded di source code produksi.
- Sistem harus punya audit trail minimum untuk auth dan exam runtime.

### NFR-04 Maintainability
- Gunakan struktur Go modular yang memisahkan handler, service, repository, model, middleware.
- Coverage minimal untuk domain kritis.
- Naming domain, route, field, dan tabel harus konsisten.
- Business rule inti tidak boleh tersembunyi di handler.

### NFR-05 Observability
- Sistem harus memiliki structured logging.
- Error penting harus bisa ditelusuri per request dan user.
- Endpoint kritis harus memiliki request correlation / request ID.

### NFR-06 Data Integrity
- Tabel transaksi inti harus memiliki unique constraint untuk mencegah duplikasi proses.
- Relasi inti harus ditegakkan dengan foreign key bila data sudah bersih.
- Operasi finalisasi ujian harus menggunakan transaksi database.
- Finalisasi hasil harus memverifikasi kelengkapan payload sinkronisasi sebelum nilai akhir dikunci.

### NFR-08 Offline Resilience
- Klien harus memiliki mekanisme penyimpanan lokal yang tahan refresh/crash untuk jawaban sementara.
- Backend harus menerima submit final yang bersifat retry-safe.
- Sistem harus mampu menangani lonjakan submit bersamaan tanpa menjatuhkan hasil siswa menjadi 0 secara salah.

### NFR-07 Release Safety
- Setiap perubahan schema harus melalui migration tool yang versioned.
- Harus tersedia rollback strategy untuk release dan migrasi database.
- Harus ada smoke test minimal untuk auth, exam runtime, scoring, dan tugas.

---

## 9. Target Arsitektur Produk

Rewrite diarahkan ke model berikut:
- **REST API backend** dengan Echo
- **MySQL relational schema** dengan FK dan migration tool
- frontend existing dapat dipertahankan sementara atau diganti bertahap

Kemungkinan strategi transisi:
1. **Parallel run**: backend Go dibangun per domain, frontend lama dialihkan bertahap.
2. **Big cutover**: seluruh domain diganti sekaligus setelah parity tercapai.

**Rekomendasi**: **parallel run bertahap**.

### Kriteria bahwa Rewrite Lebih Baik dari Legacy
Rewrite dianggap berhasil bila:
1. Tidak ada login plain text atau auth flow lemah.
2. Tidak ada query kritis bergantung pada string interpolation dari input user.
3. Tidak ada duplikasi hasil ujian karena kelemahan desain transaksi.
4. Rule bisnis inti lebih mudah diuji dan diaudit.
5. Perubahan fitur domain tidak lagi menuntut modifikasi acak di banyak file.

---

## 10. Fase Rewrite yang Disarankan

### Phase 1 — Foundation
- setup project Go + Echo
- auth, config, logging, DB access, migration tool
- master user dan role

### Phase 2 — Master Data & Exam Catalog
- master data
- bank soal
- jadwal ujian

### Phase 3 — Exam Engine
- start exam
- load soal
- save answer
- submit exam
- scoring
- recovery attempt state
- idempotent finalization
- transaction boundary untuk proses kritis
- local answer persistence / offline-tolerant sync design
- sync status validation sebelum publish final score

### Phase 4 — E-learning
- materi
- tugas
- penilaian tugas
- upload policy yang aman

### Phase 5 — Monitoring & Hardening
- audit log
- reporting
- ops readiness
- observability enhancement
- performance tuning
- release checklist dan incident readiness

---

## 11. Success Metrics

1. Semua fitur inti CBT existing tersedia kembali di sistem baru.
2. Tidak ada duplikasi nilai/jawaban setelah rewrite.
3. Login dan pelaksanaan ujian lebih aman dibanding legacy.
4. Waktu perubahan fitur baru lebih cepat karena arsitektur modular.
5. Satu domain baru bisa diuji dan dirilis tanpa menyentuh seluruh sistem.
6. Investigasi error lebih cepat karena log dan trace lebih baik.
7. Stabilitas operasional saat ujian lebih baik daripada sistem lama.
8. Risiko nilai 0 akibat submit gagal atau koneksi buruk turun secara signifikan.

### KPI Teknis yang Direkomendasikan
- p95 load question < 800 ms
- p95 save answer < 500 ms pada load normal lab
- p95 submit final tetap stabil pada beban submit serentak yang disimulasikan
- duplikasi `exam_result` = 0
- duplikasi `student_answer` pada kombinasi unik = 0
- seluruh endpoint kritis terdokumentasi dalam OpenAPI
- error auth akibat bug migrasi berada di bawah ambang yang disepakati selama cutover
- insiden "nilai 0 karena submit gagal" = 0 pada skenario yang sudah tercakup desain offline-tolerant

---

## 12. Deliverables Rewrite

1. PRD rewrite
2. Technical design rewrite
3. DB migration plan rewrite
4. Security checklist rewrite
5. API plan documentation
6. Skema target dan migration scripts
7. Backlog implementasi per fase

---

## 13. Risiko Utama

1. Perbedaan perilaku bisnis antara legacy dan rewrite.
2. Migrasi data historis yang kotor/tidak konsisten.
3. Ketergantungan operasional sekolah pada fitur lama yang undocumented.
4. Tekanan parity fitur yang tinggi sebelum sistem baru stabil.

### Mitigasi
- Dokumentasikan rule bisnis sebelum coding.
- Jalankan migration audit dini.
- Validasi tiap domain dengan stakeholder sekolah.
- Uji domain inti CBT lebih dulu sebelum modul tambahan.
- Siapkan sample dataset/golden scenarios dari legacy untuk memverifikasi hasil rewrite.

---

## 14. Improvement Backlog yang Wajib Menjadi Input Rewrite

Masukan dari proyek saat ini yang wajib dianggap sebagai requirement desain, bukan sekadar nice-to-have:

1. **Autentikasi legacy perlu diperbaiki total**
  - rewrite wajib memakai password hashing, auth guard konsisten, dan session/token policy jelas.

2. **Integritas data ujian harus ditegakkan di level schema dan service**
  - unique constraint, FK, dan transaksi DB adalah bagian inti desain.

3. **Submit ujian harus tahan retry dan aman terhadap race condition**
  - endpoint submit dan save answer wajib dirancang idempotent.

3a. **Jawaban siswa harus tetap aman walau koneksi buruk atau perangkat mati**
  - rewrite harus mendukung local persistence dan final sync yang aman.

4. **Observability bukan fitur tambahan**
  - login, start exam, submit, reset, dan grading harus bisa diaudit.

5. **Kontrak API dan struktur kode harus konsisten sejak awal**
  - rewrite tidak boleh mengulang pola handler campur query campur business logic.

6. **Migrasi data harus dianggap proyek tersendiri**
  - data audit, mapping, cleanup, dan validation report harus masuk deliverable.

7. **Rilis harus aman untuk konteks sekolah**
  - semua deployment dianggap sensitif karena berdampak langsung ke jadwal ujian aktif.

---

## 15. Definition of Success for Rewrite PRD

PRD rewrite ini dianggap matang jika dapat menjadi acuan untuk:
1. desain arsitektur backend baru,
2. penyusunan backlog implementasi per fase,
3. penetapan migration strategy legacy ke target,
4. validasi kualitas sistem baru terhadap kelemahan proyek saat ini,
5. penyelarasan parity fitur dan improvement teknis sekaligus.
# PRD Rewrite
## CandyCBT Rewrite ke Go + Echo + MySQL

- **Versi dokumen**: 1.0
- **Tanggal**: 7 Maret 2026
- **Target platform**: Backend rewrite menggunakan **Go**, **Echo**, dan **MySQL**
- **Sumber baseline**:
  - `context/PRD-CandyCBTModTJKT.md`
  - `context/technical.md`
  - `context/DOKUMENTASI-STRUKTUR-DATABASE.md`

---

## 1. Ringkasan Eksekutif

Rewrite ini bertujuan memodernisasi `CandyCBTModTJKT` dari aplikasi PHP procedural menjadi platform backend yang lebih maintainable, aman, dan scalable dengan stack:

- **Go** sebagai bahasa utama backend
- **Echo** sebagai web framework
- **MySQL** sebagai database utama
- pola API-first untuk mendukung panel admin, portal siswa, dan potensi frontend modern di masa depan

Target rewrite bukan hanya memindahkan fitur lama, tetapi juga memperbaiki kelemahan teknis utama: keamanan autentikasi, integritas data, standardisasi API, observability, dan maintainability kode.

---

## 2. Problem Statement

Versi aplikasi saat ini berhasil secara fungsional, tetapi memiliki keterbatasan teknis:
- arsitektur procedural sulit diskalakan,
- query dan validasi tersebar,
- keamanan dasar perlu ditingkatkan,
- relasi data belum didefinisikan ketat,
- integrasi dan testing masih sulit dilakukan secara sistematis.

Rewrite diperlukan agar platform siap untuk:
1. jangka panjang operasional sekolah,
2. pertumbuhan fitur,
3. integrasi antar layanan,
4. standar engineering modern.

---

## 3. Tujuan Rewrite

### Tujuan Produk
1. Mempertahankan seluruh fitur inti CBT dan e-learning yang bernilai.
2. Menyediakan fondasi backend modern berbasis API.
3. Menurunkan risiko bug, inkonsistensi data, dan celah keamanan.

### Tujuan Teknis
1. Membangun arsitektur modular berbasis domain/service/repository.
2. Menggunakan autentikasi yang aman dan konsisten.
3. Menegakkan integritas data dengan schema migration yang lebih disiplin.
4. Menyediakan API versioning dan dokumentasi endpoint.
5. Menyederhanakan testing, observability, dan deployment.

---

## 4. Scope Rewrite

### In Scope
- Authentication & authorization
- Master data management
- Bank soal
- Jadwal ujian & aktivasi
- Engine pelaksanaan ujian
- Penilaian & hasil ujian
- Materi belajar & tugas
- Audit log dan monitoring operasional dasar
- API untuk admin/guru/siswa
- Database migration plan dari legacy schema

### Out of Scope (fase awal)
- Mobile app native
- Multi-tenant SaaS
- AI proctoring
- Event-driven microservices penuh
- Realtime websocket kompleks (kecuali benar-benar dibutuhkan)

---

## 5. Persona User

### 5.1 Siswa
- Login, akses jadwal, mengerjakan ujian, melihat hasil, akses materi dan tugas.

### 5.2 Guru
- Kelola bank soal, jadwal ujian, materi, tugas, penilaian esai/tugas.

### 5.3 Admin
- Kelola data master, user, konfigurasi, monitoring, sinkronisasi.

### 5.4 Pengawas/Proktor
- Monitoring status peserta, token, reset, operasional ujian.

---

## 6. Prinsip Rewrite

1. **Feature parity dulu**, inovasi besar belakangan.
2. **API-first design**.
3. **Security by default**.
4. **Schema discipline** dengan migration terkelola.
5. **Incremental delivery**, bukan big-bang replacement jika bisa dihindari.

---

## 7. Kebutuhan Fungsional Utama

### FR-01 Authentication & Authorization
- Sistem harus mendukung login berbasis role: siswa, guru, admin, pengawas.
- Sistem harus menyediakan session atau token-based auth yang aman.
- Semua endpoint harus membatasi akses berdasarkan role.

### FR-02 Student Exam Experience
- Siswa dapat melihat jadwal ujian aktif.
- Siswa dapat memulai ujian dan memuat soal secara bertahap.
- Jawaban harus dapat disimpan berkala.
- Submit ujian harus aman dan idempotent.

### FR-03 Question Bank Management
- Guru/admin dapat CRUD bank soal.
- Soal mendukung PG, esai, dan file/media pendukung.
- Sistem mendukung pengacakan soal dan opsi.

### FR-04 Exam Scheduling
- Guru/admin dapat membuat, mengubah, mengaktifkan, menonaktifkan jadwal ujian.
- Sistem mendukung durasi, token, sesi, kelas/jurusan target, hasil tampil/tidak.

### FR-05 Grading & Results
- Sistem menghitung nilai objektif otomatis.
- Sistem mendukung penilaian esai dan tugas manual/semi-manual.
- Sistem menyimpan hasil final dan riwayat proses ujian.

### FR-06 E-learning
- Guru dapat unggah materi dan tugas.
- Siswa dapat melihat materi dan submit tugas.
- Guru dapat melihat jawaban dan memberi nilai.

### FR-07 Audit & Monitoring
- Sistem mencatat login, mulai ujian, submit ujian, reset, dan aktivitas penting lain.

---

## 8. Kebutuhan Non-Fungsional

### NFR-01 Performance
- Endpoint ujian utama harus cepat dan stabil pada load lab sekolah.
- Target p95 endpoint inti ujian < 800ms pada jaringan lokal normal.

### NFR-02 Availability
- Sistem harus tetap stabil selama periode ujian aktif.
- Recovery state ujian harus memungkinkan jika terjadi refresh/koneksi putus.

### NFR-03 Security
- Password harus di-hash.
- Endpoint sensitif harus terproteksi.
- Upload file harus tervalidasi.
- Input user harus tervalidasi dan aman dari SQLi/XSS.

### NFR-04 Maintainability
- Gunakan struktur Go modular yang memisahkan handler, service, repository, model, middleware.
- Coverage minimal untuk domain kritis.

### NFR-05 Observability
- Sistem harus memiliki structured logging.
- Error penting harus bisa ditelusuri per request dan user.

---

## 9. Target Arsitektur Produk

Rewrite diarahkan ke model berikut:
- **REST API backend** dengan Echo
- **MySQL relational schema** dengan FK dan migration tool
- **opsional** frontend tetap existing sementara atau frontend baru bertahap

Kemungkinan strategi transisi:
1. **Parallel run**: backend Go dibangun per domain, frontend lama dialihkan bertahap.
2. **Big cutover**: seluruh domain diganti sekaligus setelah parity tercapai.

Rekomendasi: **parallel run bertahap**.

---

## 10. Fase Rewrite yang Disarankan

### Phase 1 — Foundation
- setup project Go + Echo
- auth, config, logging, DB access, migration tool
- master user dan role
- baseline security, request validation, request ID, dan error handling standar

### Phase 2 — Master Data & Exam Catalog
- master data
- bank soal
- jadwal ujian
- target schema inti dengan naming dan relasi konsisten

### Phase 3 — Exam Engine
- start exam
- load soal
- save answer
- submit exam
- scoring
- recovery attempt state
- idempotent finalization
- transaction boundary untuk proses kritis

### Phase 4 — E-learning
- materi
- tugas
- penilaian tugas
- upload policy yang aman

### Phase 5 — Monitoring & Hardening
- audit log
- reporting
- ops readiness
- observability enhancement
- performance tuning
- release checklist dan incident readiness

---

## 11. Success Metrics

1. Semua fitur inti CBT existing tersedia kembali di sistem baru.
2. Tidak ada duplikasi nilai/jawaban setelah rewrite.
3. Login dan pelaksanaan ujian lebih aman dibanding legacy.
4. Waktu perubahan fitur baru lebih cepat karena arsitektur modular.
5. Satu domain baru bisa diuji dan dirilis tanpa menyentuh seluruh sistem.

---

## 12. Deliverables Rewrite

1. PRD rewrite
2. Technical design rewrite
3. DB migration plan rewrite
4. Security checklist rewrite
5. API plan documentation
6. Skema target dan migration scripts
7. Backlog implementasi per fase

---

## 13. Risiko Utama

1. Perbedaan perilaku bisnis antara legacy dan rewrite.
2. Migrasi data historis yang kotor/tidak konsisten.
3. Ketergantungan operasional sekolah pada fitur lama yang undocumented.
4. Tekanan parity fitur yang tinggi sebelum sistem baru stabil.

### Mitigasi
- Dokumentasikan rule bisnis sebelum coding.
- Jalankan migration audit dini.
- Validasi tiap domain dengan stakeholder sekolah.
- Uji domain inti CBT lebih dulu sebelum modul tambahan.
