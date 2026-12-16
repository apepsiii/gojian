# CandyCBT — Frontend Implementation Roadmap

> Roadmap implementasi tahap-demi-tahap berdasarkan `ui-implementation.md`.
> Setiap fase memiliki: daftar file yang dibuat, endpoint API yang dipakai, dan kriteria "Done".

---

## Ringkasan Fase

| Fase | Nama | Estimasi | Output Utama |
|---|---|---|---|
| **FE-0** | Setup & Asset Base | 1 hari | Folder `web/`, template dikonfigurasi, JS modules kosong |
| **FE-1** | Auth & Navigasi | 2 hari | Login kedua portal berfungsi, sidebar aktif |
| **FE-2** | Dashboard & Master Data | 3 hari | Dashboard live, 6 halaman master CRUD |
| **FE-3** | Pengguna & Siswa | 2 hari | CRUD user + siswa + import CSV |
| **FE-4** | Bank Soal & Ujian | 4 hari | Bank soal, form soal dinamis, CRUD ujian, token |
| **FE-5** | Hasil Ujian | 2 hari | List hasil, detail, penilaian esai |
| **FE-6** | Materi, Tugas, Audit | 2 hari | Materials, assignments, audit log |
| **FE-7** | Student Portal | 4 hari | Login siswa, dashboard, exam room, hasil |
| **FE-8** | Polish & QA | 2 hari | Responsive, dark mode, error state, cross-browser |

**Total estimasi: ~22 hari kerja**

---

## FE-0 — Setup & Asset Base

> **Tujuan:** Menyiapkan fondasi teknis sebelum ada halaman yang dibuat.

### Tugas

| # | Pekerjaan | Detail |
|---|---|---|
| 0.1 | Buat struktur folder `web/` | Sesuai tree di `ui-implementation.md` §3 |
| 0.2 | Copy assets dari template W3CRM | `vendor/`, `css/`, `images/`, `js/custom.min.js`, `js/dezui.js` |
| 0.3 | Ganti logo | Buat/pasang `candy-logo.svg` di `assets/images/` |
| 0.4 | Buat `assets/js/app/api.js` | Fetch wrapper + auto-refresh token 401 |
| 0.5 | Buat `assets/js/app/auth.js` | `checkAuth()`, `login()`, `logout()`, `getUser()`, `requireAdmin()` |
| 0.6 | Buat `assets/js/app/utils.js` | `formatDate()`, `formatScore()`, `debounce()`, `toast()` |
| 0.7 | Buat `assets/js/app/datatables.js` | Helper `initDataTable()` dengan auth header |
| 0.8 | Buat `assets/js/app/uploader.js` | Helper upload file ke `POST /upload` |
| 0.9 | Buat `_partials/sidebar.html` | Menu CandyCBT (ganti menu W3CRM) |
| 0.10 | Buat `_partials/head.html` | `<head>` standar: CSS, font, meta |
| 0.11 | Buat `_partials/header.html` | Top bar: bell, profile dropdown, dark toggle |
| 0.12 | Buat `_partials/footer.html` | Copyright + script bundle |

### File yang Dibuat
```
web/
└── assets/
    └── js/app/
        ├── api.js
        ├── auth.js
        ├── utils.js
        ├── datatables.js
        └── uploader.js
web/backpanel/
└── _partials/
    ├── head.html
    ├── nav-header.html
    ├── sidebar.html
    ├── header.html
    └── footer.html
```

### Kriteria Done ✓
- [ ] Folder struktur lengkap ada di disk
- [ ] `api.js`: `apiFetch()` bisa dipanggil dari console browser, handle 401
- [ ] `auth.js`: `login()` berhasil simpan token ke storage
- [ ] Sidebar HTML tidak punya menu W3CRM (Employee, Finance, dll.) — sudah menu CandyCBT

---

## FE-1 — Auth & Navigasi

> **Tujuan:** Kedua portal bisa login dan redirect ke halaman yang benar.

### Tugas

| # | File | Endpoint API | Keterangan |
|---|---|---|---|
| 1.1 | `backpanel/auth/login.html` | `POST /api/v1/auth/login` | Form username+password, role guard |
| 1.2 | `backpanel/auth/forgot-password.html` | — | Placeholder halaman, form email |
| 1.3 | `student/auth/login.html` | `POST /api/v1/auth/login` | Desain auth-page, redirect `/student/dashboard.html` |

### Logic Detail

**`backpanel/auth/login.html`**
```
1. Cek sessionStorage: jika sudah ada token → redirect dashboard
2. Submit form:
   a. Disable tombol + spinner
   b. Panggil apiFetch POST /auth/login
   c. Simpan access_token, refresh_token, user_info
   d. Cek role: admin/teacher → /backpanel/dashboard.html
      role: student → redirect ke /student/dashboard.html (salah portal)
3. Error → toast merah + enable tombol kembali
```

**`student/auth/login.html`**
```
1. Submit form → apiFetch POST /auth/login
2. Cek role: student → /student/dashboard.html
   bukan student → toast "Gunakan portal guru/admin"
```

### File yang Dibuat
```
web/backpanel/auth/
├── login.html
└── forgot-password.html
web/student/auth/
└── login.html
```

### Kriteria Done ✓
- [ ] Login admin/teacher berhasil masuk ke `backpanel/dashboard.html` (meski belum ada isinya)
- [ ] Login siswa berhasil masuk ke `student/dashboard.html`
- [ ] Token tersimpan di storage dengan benar
- [ ] Halaman yang butuh auth (cek `checkAuth()`) redirect ke login jika belum login
- [ ] Tombol logout membersihkan storage dan redirect

---

## FE-2 — Dashboard & Master Data

> **Tujuan:** Dashboard backpanel berfungsi dengan data live, semua master data CRUD.

### Tugas

| # | File | Endpoint API | Keterangan |
|---|---|---|---|
| 2.1 | `backpanel/dashboard.html` | `GET /api/v1/admin/exams`, `GET /api/v1/admin/students`, `GET /api/v1/admin/results` | 4 stat card + bar chart + tabel |
| 2.2 | `backpanel/master/sessions.html` | `GET/POST/PUT/DELETE /api/v1/admin/sessions` | DataTable + modal CRUD |
| 2.3 | `backpanel/master/levels.html` | `/api/v1/admin/levels` | DataTable + modal CRUD |
| 2.4 | `backpanel/master/departments.html` | `/api/v1/admin/departments` | DataTable + modal CRUD |
| 2.5 | `backpanel/master/classes.html` | `/api/v1/admin/classes` | DataTable + modal CRUD, relasi level |
| 2.6 | `backpanel/master/subjects.html` | `/api/v1/admin/subjects` | DataTable + modal CRUD |
| 2.7 | `backpanel/master/exam-types.html` | `/api/v1/admin/exam-types` | DataTable + modal CRUD |

### Dashboard — Komponen Detail

**4 Stat Card:**
| Card | Endpoint | Value |
|---|---|---|
| Ujian Aktif | `GET /admin/exams?status=active` | `meta.total` |
| Total Siswa | `GET /admin/students` | `meta.total` |
| Bank Soal | `GET /admin/exam-banks` | `meta.total` |
| Hasil Diproses | `GET /admin/results` | `meta.total` |

**Bar Chart (Chart.js):** Ujian per bulan — fetch `GET /admin/exams` dan group by `created_at` bulan.

**Tabel Ujian Terbaru:** Fetch `GET /admin/exams?limit=5&sort=created_at:desc`, render manual (bukan DataTables).

### Pola UI Master Data (dipakai semua 6 halaman)
```
[Card header: Judul + tombol "+ Tambah"]
[DataTable: kolom data + kolom Aksi (Edit | Hapus)]

[Modal #modalForm: Form create/edit, shared satu modal]
[Modal #modalDelete: Konfirmasi hapus]

JS:
- initDataTable() → load data dari API
- btnTambah.click → buka modal, kosongkan form, set action=create
- btnEdit.click(id) → fetch data by id, isi form, set action=edit
- form.submit → POST (create) atau PUT (edit) → reload DataTable
- btnHapus.click(id) → buka modal hapus, set target id
- btnConfirmDelete.click → DELETE → reload DataTable
```

### File yang Dibuat
```
web/backpanel/
├── dashboard.html
└── master/
    ├── sessions.html
    ├── levels.html
    ├── departments.html
    ├── classes.html
    ├── subjects.html
    └── exam-types.html
```

### Kriteria Done ✓
- [ ] Dashboard menampilkan angka nyata dari API (bukan dummy)
- [ ] Chart.js bar chart terbaca
- [ ] Semua 6 halaman master: create, edit, delete berfungsi
- [ ] Validasi form: field required tidak bisa dikosongkan
- [ ] Pesan toast muncul setiap operasi CUD

---

## FE-3 — Pengguna & Siswa

> **Tujuan:** Manajemen user admin/guru dan data siswa lengkap dengan import.

### Tugas

| # | File | Endpoint API | Keterangan |
|---|---|---|---|
| 3.1 | `backpanel/users/index.html` | `GET /api/v1/admin/users` | DataTable, hanya muncul untuk role=admin |
| 3.2 | `backpanel/users/create.html` | `POST /api/v1/admin/users` | Form: nama, username, password, role, email |
| 3.3 | `backpanel/users/edit.html` | `GET + PUT /api/v1/admin/users/:id` | Prefill, no edit password |
| 3.4 | `backpanel/students/index.html` | `GET /api/v1/admin/students` | DataTable: NISN, nama, kelas, status |
| 3.5 | `backpanel/students/create.html` | `POST /api/v1/admin/students` | Form lengkap |
| 3.6 | `backpanel/students/edit.html` | `GET + PUT /api/v1/admin/students/:id` | Prefill form |
| 3.7 | `backpanel/students/detail.html` | `GET /api/v1/admin/students/:id` | Profil + riwayat ujian |
| 3.8 | `backpanel/students/import.html` | `POST /api/v1/admin/students/import` | Upload CSV, preview, proses |

### Import Siswa — Alur
```
Step 1: User download template CSV (link ke /assets/templates/students-template.csv)
Step 2: User pilih file → onchange preview 5 baris pertama di tabel
Step 3: Klik "Upload & Preview" → POST /admin/students/import?dry_run=true
        → Server return: valid: [{...}], errors: [{row, message}]
Step 4: Tampilkan ringkasan: "X data valid, Y data error"
        Tampilkan tabel error jika ada
Step 5: Jika ada data valid → tombol "Proses Import" aktif
        Klik → POST /admin/students/import (tanpa dry_run)
        → Toast hasil akhir
```

### File yang Dibuat
```
web/backpanel/
├── users/
│   ├── index.html
│   ├── create.html
│   └── edit.html
└── students/
    ├── index.html
    ├── create.html
    ├── edit.html
    ├── detail.html
    └── import.html
```

### Kriteria Done ✓
- [ ] Halaman users **tidak terlihat** di sidebar jika role bukan `admin`
- [ ] CRUD user berfungsi
- [ ] CRUD siswa berfungsi, dropdown Kelas terisi dari API
- [ ] Import: preview CSV berfungsi, error per baris ditampilkan
- [ ] Detail siswa menampilkan riwayat ujian

---

## FE-4 — Bank Soal & Ujian

> **Tujuan:** Seluruh manajemen konten ujian dari bank soal hingga monitoring peserta.

### Tugas

| # | File | Endpoint API | Keterangan |
|---|---|---|---|
| 4.1 | `backpanel/exam-banks/index.html` | `GET /api/v1/admin/exam-banks` | DataTable |
| 4.2 | `backpanel/exam-banks/create.html` | `POST /api/v1/admin/exam-banks` | Form: nama, mapel, deskripsi |
| 4.3 | `backpanel/exam-banks/edit.html` | `GET + PUT /api/v1/admin/exam-banks/:id` | Prefill |
| 4.4 | `backpanel/exam-banks/detail.html` | `GET /api/v1/admin/exam-banks/:id/questions` | List soal + tombol tambah/edit/hapus |
| 4.5 | `backpanel/questions/create.html` | `POST /api/v1/admin/exam-banks/:id/questions` | Form soal dinamis per tipe |
| 4.6 | `backpanel/questions/edit.html` | `GET + PUT /api/v1/admin/questions/:id` | Prefill form soal |
| 4.7 | `backpanel/exams/index.html` | `GET /api/v1/admin/exams` | DataTable: judul, status, jadwal |
| 4.8 | `backpanel/exams/create.html` | `POST /api/v1/admin/exams` | Form ujian lengkap |
| 4.9 | `backpanel/exams/edit.html` | `GET + PUT /api/v1/admin/exams/:id` | Prefill |
| 4.10 | `backpanel/exams/detail.html` | `GET /api/v1/admin/exams/:id` | Info + Token tab + link monitoring |
| 4.11 | `backpanel/exams/monitoring.html` | `GET /api/v1/admin/exams/:id/participants` | Grid peserta, polling 10 detik |

### Form Soal — Tipe Dinamis

```
[Select: Tipe Soal] → onChange tampilkan/sembunyikan section

Tipe: multiple_choice / true_false
  [Section #options — TAMPIL]
    - Teks Soal (textarea)
    - Opsi A, B, C, D, E (input text)
    - Jawaban Benar (radio)
    - Bobot Nilai (number)
  [Section #essay-key — SEMBUNYI]

Tipe: essay
  [Section #options — SEMBUNYI]
  [Section #essay-key — TAMPIL]
    - Teks Soal (textarea)
    - Bobot Nilai (number)
    - Kunci Jawaban (textarea, opsional)
```

### Form Ujian — Field Lengkap

```
Kolom Kiri:
  - Judul *
  - Deskripsi (textarea)
  - Bank Soal * (AJAX Nice Select, search)
  - Tipe Ujian * (select dari /admin/exam-types)
  - Sesi * (select dari /admin/sessions)
  - Mata Pelajaran * (select dari /admin/subjects)

Kolom Kanan:
  - Kelas * (multi-tag dari /admin/classes)
  - Durasi (menit) *
  - Tanggal Mulai * (datetime-local)
  - Tanggal Selesai * (datetime-local)
  - Mode Token: [otomatis | manual]
    (jika manual: input token field)
  - Acak Soal: [Ya | Tidak]
    (jika Ya: input Jumlah Soal Ditampilkan)
  - Status: [draft | active | closed]
```

### Token Management (di `exams/detail.html`)

```
Tab "Token":
  - Tampilkan token aktif dalam kotak besar (copyable)
  - Tombol "Generate Token Baru" → POST /admin/exams/:id/token
  - History token sebelumnya (opsional)
```

### File yang Dibuat
```
web/backpanel/
├── exam-banks/
│   ├── index.html
│   ├── create.html
│   ├── edit.html
│   └── detail.html
├── questions/
│   ├── create.html
│   └── edit.html
└── exams/
    ├── index.html
    ├── create.html
    ├── edit.html
    ├── detail.html
    └── monitoring.html
```

### Kriteria Done ✓
- [ ] Bank soal CRUD berfungsi
- [ ] Form soal: section options/essay tampil/sembunyi sesuai tipe
- [ ] Upload gambar soal berfungsi (opsional, via `POST /upload`)
- [ ] Ujian CRUD berfungsi, dropdown AJAX terisi
- [ ] Token di detail ujian bisa disalin (click-to-copy)
- [ ] Monitoring: grid peserta refresh otomatis tiap 10 detik

---

## FE-5 — Hasil Ujian

> **Tujuan:** Guru/admin bisa melihat rekap nilai dan menilai soal esai.

### Tugas

| # | File | Endpoint API | Keterangan |
|---|---|---|---|
| 5.1 | `backpanel/results/index.html` | `GET /api/v1/admin/results?exam_id=X` | Pilih ujian → DataTable hasil |
| 5.2 | `backpanel/results/detail.html` | `GET /api/v1/admin/results/:attempt_id` | Rekap per soal |
| 5.3 | `backpanel/results/grading.html` | `GET + PUT /api/v1/admin/results/:id/essay` | Form nilai esai |

### Alur Halaman Hasil

```
results/index.html:
  1. Select dropdown "Pilih Ujian" (GET /admin/exams)
  2. onChange → reload DataTable dengan ?exam_id=X
  3. Kolom: No | Nama Siswa | Kelas | Skor | Status | Waktu Selesai | Aksi
  4. Aksi: [Detail] [Nilai Esai (jika ada soal esai)]

results/detail.html:
  - Header: nama, ujian, total skor, waktu mulai-selesai, durasi
  - Tabel per soal:
    No | Teks Soal (truncated) | Tipe | Jawaban Siswa | Benar/Salah | Skor

results/grading.html:
  - List soal esai yang belum dinilai
  - Tiap soal: teks soal, jawaban siswa (full), input nilai (0–bobot), kunci jawaban
  - Tombol "Simpan Nilai" per soal → PUT /admin/results/:id/essay
  - Tombol "Simpan Semua" → batch update
```

### File yang Dibuat
```
web/backpanel/results/
├── index.html
├── detail.html
└── grading.html
```

### Kriteria Done ✓
- [ ] Dropdown ujian terisi, DataTable reload saat ganti ujian
- [ ] Detail hasil menampilkan semua soal dengan status benar/salah
- [ ] Form grading esai: input nilai per soal, simpan berhasil
- [ ] Skor total update setelah semua esai dinilai

---

## FE-6 — Materi, Penugasan & Audit Log

> **Tujuan:** Fitur pendukung guru/admin — upload materi, buat tugas, lihat log.

### Tugas

| # | File | Endpoint API | Keterangan |
|---|---|---|---|
| 6.1 | `backpanel/materials/index.html` | `GET /api/v1/admin/materials` | DataTable: judul, mapel, ukuran, tanggal |
| 6.2 | `backpanel/materials/create.html` | `POST /api/v1/admin/materials` + `POST /upload` | Form + file upload |
| 6.3 | `backpanel/materials/detail.html` | `GET /api/v1/admin/materials/:id` | Preview info + link download |
| 6.4 | `backpanel/assignments/index.html` | `GET /api/v1/admin/assignments` | DataTable |
| 6.5 | `backpanel/assignments/create.html` | `POST /api/v1/admin/assignments` | Form: judul, instruksi, deadline, kelas |
| 6.6 | `backpanel/assignments/detail.html` | `GET /api/v1/admin/assignments/:id` | Detail + list submisi siswa |
| 6.7 | `backpanel/audit-logs/index.html` | `GET /api/v1/admin/audit-logs` | DataTable + filter tanggal/user/aksi |

### Upload Materi — Alur
```
1. Form: Judul*, Mata Pelajaran*, Deskripsi, Kelas (multi), File*
2. Pilih file → tampilkan nama file + ukuran
3. Submit:
   a. POST /upload → dapat file_url
   b. POST /admin/materials dengan { ..., file_url }
4. Redirect ke materials/index.html
```

### Filter Audit Log
```
[Tanggal Mulai] [Tanggal Selesai] [User] [Aksi ▼] [Resource ▼] [Cari]
→ Semua filter dikirim sebagai query param ke GET /admin/audit-logs
→ DataTable re-render
```

### File yang Dibuat
```
web/backpanel/
├── materials/
│   ├── index.html
│   ├── create.html
│   └── detail.html
├── assignments/
│   ├── index.html
│   ├── create.html
│   └── detail.html
└── audit-logs/
    └── index.html
```

### Kriteria Done ✓
- [ ] Upload file materi berfungsi, file tersimpan dan bisa didownload
- [ ] Assignments CRUD berfungsi, multi-kelas dengan Tagify
- [ ] Audit log filter by tanggal dan aksi berfungsi

---

## FE-7 — Student Portal

> **Tujuan:** Siswa bisa login, melihat ujian, mengerjakan, dan melihat hasil. Ini fase paling kritis.

### Tugas

| # | File | Endpoint API | Keterangan |
|---|---|---|---|
| 7.1 | `student/dashboard.html` | `GET /api/v1/student/exams` | List card ujian + input token |
| 7.2 | `student/exam-room.html` | (lihat detail bawah) | Ruang ujian fullscreen |
| 7.3 | `student/result.html` | `GET /api/v1/student/results/:attempt_id` | Skor final |

### Dashboard Siswa — Detail
```
- Fetch GET /student/exams → list ujian yang ditugaskan ke kelas siswa
- Render kartu per ujian (lihat pola di ui-implementation.md §8.2)
- Status card:
  not_started → input token + tombol "Mulai Ujian"
  in_progress  → tombol "Lanjutkan" (langsung masuk exam-room)
  submitted    → tombol "Lihat Hasil" → student/result.html
  expired      → hanya badge merah
```

### Exam Room — Endpoint

| Aksi | Endpoint | Kapan |
|---|---|---|
| Mulai / lanjut ujian | `POST /api/v1/student/exams/{id}/start` | Halaman load pertama |
| Ambil soal | `GET /api/v1/student/exams/{id}/questions` | Setelah start sukses |
| Simpan jawaban | `POST /api/v1/student/answers` | Tiap klik opsi |
| Submit ujian | `POST /api/v1/student/exams/{id}/submit` | Tombol submit / waktu habis |

### Exam Room — State Machine
```
[LOAD]
  └─► POST /start → dapat attempt_id, remaining_seconds
        └─► GET /questions → dapat array soal
              └─► [ANSWERING]
                    ├─ klik opsi → debounce 500ms → POST /answers
                    ├─ timer tick (setiap detik)
                    ├─ timer < 5 menit → peringatan
                    ├─ timer = 0 → [AUTO_SUBMIT]
                    └─ klik Submit → SweetAlert confirm → [SUBMIT]
                                        └─► POST /submit
                                              └─► redirect result.html
```

### Timer — Implementasi
```javascript
// Saat halaman load:
//   remaining = attempt.remaining_seconds (dari API)
//   startEpoch = Date.now()
//   localStorage.setItem('exam_start', startEpoch)
//   localStorage.setItem('exam_duration', remaining)

// Setiap detik (setInterval):
//   elapsed = (Date.now() - startEpoch) / 1000
//   left = remaining - elapsed
//   if (left <= 0) → autoSubmit()
//   if (left <= 300) → timerEl.classList.add('text-danger')
//   updateTimerDisplay(left)  // format HH:MM:SS

// Jika siswa refresh browser:
//   startEpoch = localStorage.getItem('exam_start')
//   remaining = localStorage.getItem('exam_duration')
//   hitung ulang left → lanjut countdown
```

### File yang Dibuat
```
web/student/
├── auth/login.html
├── dashboard.html
├── exam-room.html
└── result.html
```

### Kriteria Done ✓
- [ ] Login siswa, redirect ke dashboard
- [ ] Dashboard menampilkan ujian dengan status badge benar
- [ ] Input token: jika salah → toast error; benar → masuk exam room
- [ ] Soal tampil, navigasi antar soal berfungsi
- [ ] Klik opsi → auto-save (cek titik navigasi berubah hijau)
- [ ] Timer countdown berjalan dan tidak reset saat refresh
- [ ] Submit muncul konfirmasi dengan ringkasan dijawab/belum
- [ ] Setelah submit → result.html menampilkan skor
- [ ] Timer habis → auto-submit tanpa interaksi

---

## FE-8 — Polish & QA

> **Tujuan:** Memastikan semua halaman stabil, responsif, dan siap produksi.

### Tugas

| # | Pekerjaan | Cek di |
|---|---|---|
| 8.1 | Responsive mobile (≤768px) | Semua halaman — sidebar collapse, tabel scroll horizontal |
| 8.2 | Responsive tablet (769–1024px) | Sidebar mini, card grid 2 kolom |
| 8.3 | Dark mode | Toggle header → semua halaman menyesuaikan |
| 8.4 | Empty state | DataTable tanpa data → pesan "Belum ada data" dengan ikon |
| 8.5 | Error state 401/403/500 | Setiap `apiFetch()` diuji dengan token invalid/expired |
| 8.6 | Loading state | Tombol submit spinner, DataTable processing overlay |
| 8.7 | Form validation | Semua required field, format email, angka min/max |
| 8.8 | Cross-browser | Chrome, Firefox, Edge (minimal) |
| 8.9 | Halaman 404 custom | `page-error-404.html` dari template, link kembali ke dashboard |
| 8.10 | Print / export | DataTable: tombol export CSV/Excel (DataTables Buttons plugin) |
| 8.11 | Keamanan dasar | Tidak ada token di URL, `X-Frame-Options` deny (backend), HTTPS redirect |
| 8.12 | `backpanel` path obscurity | Pastikan tidak ada link ke `/backpanel/` di halaman publik |

### Kriteria Done ✓
- [ ] Tidak ada halaman yang crash di mobile
- [ ] Dark mode aktif di semua halaman tanpa elemen yang "bolong" warna
- [ ] Auth guard: akses langsung ke URL protected → redirect login
- [ ] Semua toast muncul dengan pesan yang jelas (bukan "undefined" atau kode HTTP)
- [ ] Exam room berfungsi di Chrome mobile (siswa sering pakai HP)

---

## Urutan Prioritas (Jika Deadline Mepet)

Jika waktu terbatas, implementasi minimal yang harus selesai:

```
Wajib (MVP):
  FE-0 → FE-1 → FE-4 (exam + bank soal) → FE-7 (student portal)

Penting:
  FE-2 (dashboard + master) → FE-3 (siswa) → FE-5 (hasil)

Bisa Menyusul:
  FE-6 (materi, tugas, audit) → FE-8 (polish)
```

---

## Checklist Global

### Backpanel
```
FE-0: Setup
[x] Struktur folder web/ dibuat
[x] Assets template tercopy
[x] api.js, auth.js, utils.js, datatables.js selesai
[x] Sidebar menu CandyCBT selesai

FE-1: Auth
[x] backpanel/auth/login.html
[x] student/auth/login.html

FE-2: Dashboard & Master
[x] backpanel/dashboard.html
[x] backpanel/master/sessions.html
[x] backpanel/master/levels.html
[x] backpanel/master/departments.html
[x] backpanel/master/classes.html
[x] backpanel/master/subjects.html
[x] backpanel/master/exam-types.html

FE-3: Pengguna & Siswa
[x] backpanel/users/index.html
[x] backpanel/users/create.html
[x] backpanel/users/edit.html
[x] backpanel/students/index.html
[x] backpanel/students/create.html
[x] backpanel/students/edit.html
[x] backpanel/students/detail.html
[x] backpanel/students/import.html

FE-4: Bank Soal & Ujian
[x] backpanel/exam-banks/index.html
[x] backpanel/exam-banks/create.html
[x] backpanel/exam-banks/edit.html
[x] backpanel/exam-banks/detail.html
[x] backpanel/questions/create.html
[x] backpanel/questions/edit.html
[x] backpanel/exams/index.html
[x] backpanel/exams/create.html
[x] backpanel/exams/edit.html
[x] backpanel/exams/detail.html
[x] backpanel/exams/monitoring.html

FE-5: Hasil Ujian
[x] backpanel/results/index.html
[x] backpanel/results/detail.html
[x] backpanel/results/grading.html

FE-6: Materi, Tugas, Audit
[x] backpanel/materials/index.html
[x] backpanel/materials/create.html
[x] backpanel/materials/detail.html
[x] backpanel/assignments/index.html
[x] backpanel/assignments/create.html
[x] backpanel/assignments/detail.html
[x] backpanel/audit-logs/index.html
```

### Student Portal
```
FE-7: Student Portal
[x] student/dashboard.html
[x] student/exam-room.html   ← PRIORITAS TERTINGGI
[x] student/result.html
```

### QA
```
FE-8: Polish & QA
[ ] Responsive mobile
[ ] Responsive tablet
[ ] Dark mode
[ ] Empty state
[ ] Error state
[ ] Loading state
[ ] Form validation
[ ] Cross-browser
[ ] Exam room di Chrome mobile
```

---

*Update checklist ini setiap kali sebuah file selesai diimplementasi.*
