# CandyCBT — Frontend UI Implementation Plan

> **Dokumen ini** merupakan rencana lengkap pengembangan antarmuka (UI) untuk sistem CandyCBT,
> menggunakan template **W3CRM by DexignZone** (Tailwind CSS Admin Dashboard) sebagai design base.
> Backend: Go 1.23 + Echo v4, REST API di `:8080`, JWT HS256.

---

## Daftar Isi

1. [Stack & Dependensi](#1-stack--dependensi)
2. [Arsitektur Frontend](#2-arsitektur-frontend)
3. [Struktur Folder](#3-struktur-folder)
4. [Konvensi & Standar Kode](#4-konvensi--standar-kode)
5. [Layout & Komponen Reusable](#5-layout--komponen-reusable)
6. [Integrasi API & Auth Flow](#6-integrasi-api--auth-flow)
7. [Inventory Halaman — Admin/Teacher Portal](#7-inventory-halaman--adminteacher-portal)
8. [Inventory Halaman — Student Portal](#8-inventory-halaman--student-portal)
9. [Fase Implementasi](#9-fase-implementasi)
10. [Detail Teknis Halaman Kritis](#10-detail-teknis-halaman-kritis)
11. [Checklist Per-Halaman](#11-checklist-per-halaman)

---

## 1. Stack & Dependensi

### Template Base
| Item | Versi | Keterangan |
|---|---|---|
| **Tailwind CSS** | 3.3.3 | `important: true`, dark mode via `[data-theme-version="dark"]` |
| **Flowbite** | 1.8.1 | Komponen Tailwind (modal, dropdown, tooltip) |
| **jQuery** | (bundled) | DOM manipulation, event handling |
| **jQuery DataTables** | latest | Tabel interaktif dengan pagination, search, export |
| **Chart.js** | (via template) | Grafik dashboard (bar, doughnut, line) |
| **Tagify** | (via template) | Multi-tag input untuk soal dan materi |
| **Nice Select** | (via template) | Custom dropdown select |
| **SweetAlert2** | (via uc-sweetalert.html) | Dialog konfirmasi delete/submit |
| **Toastr** | (via uc-toastr.html) | Toast notifikasi |

### Build Tool
```
PostCSS + Sass
- postcss-import
- postcss-nesting
- sass 1.69.5
```
Output: `assets/css/style.css` (compiled dari `src/scss/main.scss`)

### Icon Libraries (semua CDN/lokal di assets)
- **FontAwesome 5** — ikon umum (`fa fa-*`)
- **Line Awesome** — ikon line-style (`la la-*`)
- **Simple Line Icons** — ikon tipis (`icon-*`)
- **Themify Icons** — tambahan (`ti-*`)
- **Material Icons** (Google CDN) — ikon material (`material-icons`)

### Theming via Body Data Attributes
```html
<body
  data-typography="poppins"
  data-theme-version="light"          <!-- light | dark -->
  data-layout="vertical"
  data-nav-headerbg="black"           <!-- black | color_2 | color_3 ... -->
  data-headerbg="color_1"             <!-- color_1 = default primary -->
  data-sidebar-style="full"           <!-- full | mini | compact | modern -->
>
```

---

## 2. Arsitektur Frontend

### Pendekatan: Multi-Page (MPA) dengan Vanilla JS + Fetch API

CandyCBT **bukan SPA** (tidak menggunakan React/Vue/Angular). Setiap halaman adalah file HTML
terpisah yang di-serve oleh backend Go (via `echo.Static`) atau Nginx.

```
┌─────────────────────────────────────────────────────┐
│  Browser                                            │
│  ┌──────────────┐  fetch/XHR  ┌──────────────────┐  │
│  │  HTML Pages  │ ──────────► │  Go Echo API     │  │
│  │  + JS modules│ ◄────────── │  :8080           │  │
│  └──────────────┘  JSON resp  └──────────────────┘  │
└─────────────────────────────────────────────────────┘
```

### Dua Portal Terpisah

| Portal | Direktori | User | Akses Sidebar |
|---|---|---|---|
| **Admin/Teacher** | `web/backpanel/` | role: `admin`, `teacher` | Full sidebar nav |
| **Student** | `web/student/` | role: `student` | Minimal / tanpa sidebar |

### Token Storage Strategy

| Token | Storage | Alasan |
|---|---|---|
| `access_token` (15m) | `sessionStorage` | Bersih saat tab ditutup |
| `refresh_token` (24h) | `localStorage` | Persist antar tab/session |
| `user_info` (name, role) | `localStorage` | Display di header |

> **Auth Guard**: setiap halaman memanggil `checkAuth()` di `<script>` awal.  
> Jika `access_token` tidak ada / expired → redirect ke login.  
> Jika `refresh_token` valid → call `POST /auth/refresh` otomatis, simpan token baru.

---

## 3. Struktur Folder

```
web/
├── assets/                          # Dari template W3CRM (CSS, JS, images, vendor)
│   ├── css/
│   │   └── style.css                # Compiled Tailwind output
│   ├── js/
│   │   ├── custom.min.js            # Template JS (sidebar, theme, hamburger)
│   │   ├── dezui.js                 # Template component JS (dropdown, tabs, etc.)
│   │   └── app/                     # Modul JS spesifik CandyCBT
│   │       ├── api.js               # Fetch wrapper, token interceptor, refresh flow
│   │       ├── auth.js              # checkAuth(), login(), logout(), getUser()
│   │       ├── utils.js             # formatDate(), formatScore(), debounce(), toast()
│   │       ├── datatables.js        # Helper inisialisasi DataTable dengan auth header
│   │       └── uploader.js          # File upload helper (material, import)
│   ├── images/
│   │   └── candy-logo.svg           # Logo CandyCBT (ganti W3CRM)
│   └── vendor/                      # jQuery, DataTables, Flowbite, dll. (dari template)
│
├── backpanel/                           # Admin/Teacher Portal
│   ├── _partials/
│   │   ├── head.html                # <head> tag, CSS links (include via template engine / SSI)
│   │   ├── nav-header.html          # Brand logo + hamburger
│   │   ├── sidebar.html             # .deznav dengan menu CandyCBT
│   │   ├── header.html              # Top bar: search, bell, profile dropdown
│   │   └── footer.html              # Copyright + script tags
│   │
│   ├── auth/
│   │   ├── login.html               # Login admin/guru
│   │   └── forgot-password.html     # Lupa password
│   │
│   ├── dashboard.html               # Dashboard utama
│   │
│   ├── exams/
│   │   ├── index.html               # List ujian
│   │   ├── create.html              # Buat ujian baru
│   │   ├── edit.html                # Edit ujian (query: ?id=)
│   │   ├── detail.html              # Detail ujian + token + monitoring tab
│   │   └── monitoring.html          # Live monitoring peserta ujian
│   │
│   ├── exam-banks/
│   │   ├── index.html               # List bank soal
│   │   ├── create.html              # Buat bank soal
│   │   ├── edit.html                # Edit bank soal
│   │   └── detail.html              # Detail bank soal + list soal
│   │
│   ├── questions/
│   │   ├── index.html               # List soal (per bank)
│   │   ├── create.html              # Buat soal
│   │   └── edit.html                # Edit soal
│   │
│   ├── results/
│   │   ├── index.html               # List hasil ujian (pilih ujian dulu)
│   │   ├── detail.html              # Rekap hasil 1 siswa
│   │   └── grading.html             # Penilaian esai manual
│   │
│   ├── students/
│   │   ├── index.html               # List siswa
│   │   ├── create.html              # Tambah siswa
│   │   ├── edit.html                # Edit siswa
│   │   ├── detail.html              # Profil siswa
│   │   └── import.html              # Import CSV/Excel
│   │
│   ├── users/
│   │   ├── index.html               # List user admin/guru (admin only)
│   │   ├── create.html
│   │   └── edit.html
│   │
│   ├── master/
│   │   ├── classes.html             # Manajemen kelas
│   │   ├── levels.html              # Manajemen tingkatan
│   │   ├── departments.html         # Manajemen jurusan
│   │   ├── subjects.html            # Manajemen mata pelajaran
│   │   ├── exam-types.html          # Jenis ujian
│   │   └── sessions.html            # Tahun ajaran / sesi
│   │
│   ├── materials/
│   │   ├── index.html               # List materi
│   │   ├── create.html
│   │   └── detail.html
│   │
│   ├── assignments/
│   │   ├── index.html               # List penugasan
│   │   ├── create.html
│   │   └── detail.html
│   │
│   └── audit-logs/
│       └── index.html               # Log aktivitas sistem
│
└── student/                         # Student Portal
    ├── auth/
    │   └── login.html               # Login siswa
    ├── dashboard.html               # Daftar ujian aktif
    ├── exam-room.html               # Ruang ujian (timer, soal, navigasi, submit)
    └── result.html                  # Hasil ujian setelah submit
```

---

## 4. Konvensi & Standar Kode

### Penamaan File
- Semua huruf kecil, kata dipisah dengan `-` (kebab-case)
- Contoh: `exam-banks/detail.html`, `master/exam-types.html`

### JavaScript Modules
- Satu file per fitur utama di `assets/js/app/`
- Gunakan IIFE atau `DOMContentLoaded` untuk menghindari pollusi global
- API calls selalu melalui `api.js`, tidak langsung `fetch()`

### CSS Class Naming
- Gunakan class Tailwind utilitas sesuai pola template (tidak custom CSS baru kecuali perlu)
- Komponen custom: prefix `cbt-` (mis. `cbt-timer-box`, `cbt-q-nav`)
- Status badge: `badge badge-primary`, `badge badge-success`, `badge badge-danger`

### Error Handling
- HTTP 401 → `auth.js` auto-refresh atau redirect ke login
- HTTP 403 → tampilkan alert "Akses tidak diizinkan"
- HTTP 422 → tampilkan error per field di form
- HTTP 500 → tampilkan toast error "Terjadi kesalahan server"

### Loading State
- Tombol submit: disable + spinner icon saat request in-flight
- Tabel: skeleton row 5 baris saat loading DataTable
- Halaman: `#preloader` template digunakan untuk initial load

---

## 5. Layout & Komponen Reusable

### 5.1 Layout Admin (Full Sidebar)

```html
<body data-typography="poppins" data-theme-version="light"
      data-layout="vertical" data-nav-headerbg="black" data-headerbg="color_1">

  <!-- Preloader -->
  <div id="preloader">
    <div class="sk-three-bounce">...</div>
  </div>

  <div id="main-wrapper">
    <!-- ① Brand + Hamburger -->
    <div class="nav-header">...</div>

    <!-- ② Chatbox (notifikasi panel kanan - bisa dinonaktifkan) -->
    <div class="chatbox">...</div>

    <!-- ③ Top Bar -->
    <div class="header">
      <!-- Search, dark mode toggle, notification bell, profile dropdown -->
    </div>

    <!-- ④ Sidebar -->
    <div class="deznav">
      <div class="deznav-scroll">
        <ul class="metismenu" id="menu">
          <!-- Menu items sesuai role -->
        </ul>
      </div>
    </div>

    <!-- ⑤ Content Area -->
    <div class="content-body">
      <!-- Breadcrumb -->
      <div class="page-titles">...</div>
      <!-- Page content -->
      <div class="container-fluid">...</div>
    </div>

    <!-- ⑥ Footer -->
    <div class="footer">...</div>
  </div>

  <!-- JS bundles di sini -->
</body>
```

### 5.2 Layout Student (Minimal / Auth)

```html
<body class="h-[100vh]" data-typography="poppins" data-theme-version="light">
  <div class="authincation min-h-[100vh] h-full flex">
    <div class="container-fluid">
      <div class="row h-full">
        <div class="lg:w-1/2 w-full mx-auto self-center">
          <!-- Content -->
        </div>
      </div>
    </div>
  </div>
</body>
```

### 5.3 Komponen Reusable

#### Stat Card (Dashboard)
```html
<div class="card chart-grd same-card overflow-hidden relative">
  <div class="card-body depostit-card p-0">
    <div class="depostit-card-media flex justify-between px-5 pt-[18px]">
      <div>
        <h6 class="font-normal"><!-- Label --></h6>
        <h3 class="font-semibold leading-[1.346]"><!-- Nilai --></h3>
      </div>
      <div class="icon-box bg-primary-light h-[2.5rem] w-[2.5rem] ...">
        <!-- SVG icon -->
      </div>
    </div>
    <!-- Mini chart via ApexCharts/Sparkline -->
  </div>
</div>
```

#### DataTable Card
```html
<div class="card">
  <div class="card-header">
    <h4 class="card-title"><!-- Judul --></h4>
    <a href="create.html" class="btn btn-primary btn-sm">+ Tambah</a>
  </div>
  <div class="card-body">
    <div class="table-responsive">
      <table id="tbl-example" class="table display">
        <thead>...</thead>
        <tbody><!-- diisi via DataTables AJAX --></tbody>
      </table>
    </div>
  </div>
</div>
```

#### Form Card
```html
<div class="card">
  <div class="card-header">
    <h4 class="card-title"><!-- Judul Form --></h4>
  </div>
  <div class="card-body">
    <form id="frm-example" novalidate>
      <div class="mb-3 row">
        <label class="col-sm-3 col-form-label">Nama</label>
        <div class="col-sm-9">
          <input type="text" class="form-control" name="name" required>
          <div class="invalid-feedback"><!-- Pesan error --></div>
        </div>
      </div>
      <!-- ... -->
      <div class="mb-0 row">
        <div class="col-sm-9 offset-sm-3">
          <button type="submit" class="btn btn-primary me-2">Simpan</button>
          <a href="index.html" class="btn btn-light">Batal</a>
        </div>
      </div>
    </form>
  </div>
</div>
```

#### Modal Konfirmasi Delete
```html
<!-- Trigger: data-bs-toggle="modal" data-bs-target="#modalDelete" -->
<div class="modal fade" id="modalDelete">
  <div class="modal-dialog modal-dialog-centered">
    <div class="modal-content">
      <div class="modal-header">
        <h5 class="modal-title">Konfirmasi Hapus</h5>
        <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
      </div>
      <div class="modal-body">
        <p>Yakin ingin menghapus <strong id="delete-target-name"></strong>?</p>
      </div>
      <div class="modal-footer">
        <button type="button" class="btn btn-light" data-bs-dismiss="modal">Batal</button>
        <button type="button" class="btn btn-danger" id="btn-confirm-delete">Hapus</button>
      </div>
    </div>
  </div>
</div>
```

#### Toast Notification (via Toastr)
```javascript
// di utils.js
function toast(type, message) {
  toastr[type](message, '', { timeOut: 3000, positionClass: 'toast-top-right' });
}
// Usage:
toast('success', 'Data berhasil disimpan');
toast('error', 'Terjadi kesalahan');
toast('warning', 'Sesi hampir berakhir');
```

#### Sidebar Menu CandyCBT (di `_partials/sidebar.html`)
```html
<ul class="metismenu" id="menu">
  <li class="menu-title">MENU UTAMA</li>
  <li><a href="/backpanel/dashboard.html">
    <div class="menu-icon"><!-- Dashboard SVG --></div>
    <span class="nav-text">Dashboard</span>
  </a></li>

  <li class="menu-title">MANAJEMEN UJIAN</li>
  <li><a href="/backpanel/exams/index.html">
    <div class="menu-icon"><!-- Exam SVG --></div>
    <span class="nav-text">Ujian</span>
  </a></li>
  <li><a href="/backpanel/exam-banks/index.html">
    <div class="menu-icon"><!-- Bank SVG --></div>
    <span class="nav-text">Bank Soal</span>
  </a></li>
  <li><a href="/backpanel/results/index.html">
    <div class="menu-icon"><!-- Results SVG --></div>
    <span class="nav-text">Hasil Ujian</span>
  </a></li>

  <li class="menu-title">PENGGUNA & DATA</li>
  <li><a href="/backpanel/students/index.html">
    <div class="menu-icon"><!-- Student SVG --></div>
    <span class="nav-text">Siswa</span>
  </a></li>
  <li><a class="has-arrow" href="javascript:void(0);">
    <div class="menu-icon"><!-- Master SVG --></div>
    <span class="nav-text">Master Data</span>
  </a>
    <ul class="sub-menu">
      <li><a href="/backpanel/master/classes.html">Kelas</a></li>
      <li><a href="/backpanel/master/levels.html">Tingkatan</a></li>
      <li><a href="/backpanel/master/departments.html">Jurusan</a></li>
      <li><a href="/backpanel/master/subjects.html">Mata Pelajaran</a></li>
      <li><a href="/backpanel/master/exam-types.html">Jenis Ujian</a></li>
      <li><a href="/backpanel/master/sessions.html">Sesi / Tahun Ajaran</a></li>
    </ul>
  </li>
  <li><a href="/backpanel/materials/index.html">
    <span class="nav-text">Materi</span>
  </a></li>
  <li><a href="/backpanel/assignments/index.html">
    <span class="nav-text">Penugasan</span>
  </a></li>

  <!-- Admin only -->
  <li class="menu-title admin-only">ADMINISTRASI</li>
  <li class="admin-only"><a href="/backpanel/users/index.html">
    <span class="nav-text">Pengguna</span>
  </a></li>
  <li class="admin-only"><a href="/backpanel/audit-logs/index.html">
    <span class="nav-text">Audit Log</span>
  </a></li>
</ul>
```

---

## 6. Integrasi API & Auth Flow

### 6.1 File `assets/js/app/api.js`

```javascript
const API_BASE = '/api/v1';   // atau 'http://localhost:8080/api/v1' saat dev

async function apiFetch(path, options = {}) {
  const token = sessionStorage.getItem('access_token');
  const headers = {
    'Content-Type': 'application/json',
    ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
    ...(options.headers || {})
  };

  let res = await fetch(API_BASE + path, { ...options, headers });

  // Auto-refresh jika 401
  if (res.status === 401) {
    const refreshed = await tryRefreshToken();
    if (refreshed) {
      headers['Authorization'] = `Bearer ${sessionStorage.getItem('access_token')}`;
      res = await fetch(API_BASE + path, { ...options, headers });
    } else {
      redirectToLogin();
      return;
    }
  }

  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw { status: res.status, message: err.message || 'Request gagal' };
  }

  return res.json();
}

async function tryRefreshToken() {
  const refreshToken = localStorage.getItem('refresh_token');
  if (!refreshToken) return false;
  try {
    const res = await fetch(API_BASE + '/auth/refresh', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken })
    });
    if (!res.ok) return false;
    const data = await res.json();
    sessionStorage.setItem('access_token', data.data.access_token);
    localStorage.setItem('refresh_token', data.data.refresh_token);
    return true;
  } catch {
    return false;
  }
}

function redirectToLogin() {
  const isStudent = window.location.pathname.startsWith('/student');
  window.location.href = isStudent ? '/student/auth/login.html' : '/backpanel/auth/login.html';
}
```

### 6.2 File `assets/js/app/auth.js`

```javascript
function checkAuth() {
  const token = sessionStorage.getItem('access_token');
  const refresh = localStorage.getItem('refresh_token');
  if (!token && !refresh) {
    redirectToLogin();
    return false;
  }
  return true;
}

async function login(username, password) {
  const data = await apiFetch('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ username, password })
  });
  sessionStorage.setItem('access_token', data.data.access_token);
  localStorage.setItem('refresh_token', data.data.refresh_token);
  localStorage.setItem('user_info', JSON.stringify(data.data.user));
  return data.data.user;
}

function logout() {
  sessionStorage.removeItem('access_token');
  localStorage.removeItem('refresh_token');
  localStorage.removeItem('user_info');
  redirectToLogin();
}

function getUser() {
  return JSON.parse(localStorage.getItem('user_info') || '{}');
}

// Guard role admin-only
function requireAdmin() {
  const user = getUser();
  if (user.role !== 'admin') {
    document.querySelectorAll('.admin-only').forEach(el => el.remove());
  }
}
```

### 6.3 DataTable dengan Auth Header

```javascript
// assets/js/app/datatables.js
function initDataTable(tableId, ajaxUrl, columns, options = {}) {
  return $(`#${tableId}`).DataTable({
    processing: true,
    serverSide: true,
    ajax: {
      url: API_BASE + ajaxUrl,
      beforeSend: xhr => {
        xhr.setRequestHeader('Authorization', `Bearer ${sessionStorage.getItem('access_token')}`);
      }
    },
    columns,
    language: {
      paginate: { previous: 'Sebelumnya', next: 'Berikutnya' },
      search: 'Cari:',
      lengthMenu: 'Tampilkan _MENU_ data',
      info: 'Menampilkan _START_-_END_ dari _TOTAL_ data',
      zeroRecords: 'Tidak ada data ditemukan',
      emptyTable: 'Belum ada data'
    },
    ...options
  });
}
```

---

## 7. Inventory Halaman — Admin/Teacher Portal

### 7.1 Auth

| File | Route | Endpoint API | Komponen |
|---|---|---|---|
| `auth/login.html` | `/backpanel/auth/login` | `POST /auth/login` | Form, show/hide password |
| `auth/forgot-password.html` | `/backpanel/auth/forgot-password` | — (future) | Form email |

**Login Flow:**
1. Submit form → `auth.login(username, password)`
2. Simpan token → cek `user.role`
3. Redirect: `admin` → `dashboard.html`, `teacher` → `dashboard.html`

---

### 7.2 Dashboard

| File | Endpoint API | Komponen |
|---|---|---|
| `dashboard.html` | `GET /backpanel/exams` (count), `GET /backpanel/students` (count), `GET /backpanel/results` | 4 stat card, 1 bar chart, 1 tabel ujian terbaru |

**Stat Cards:**
- Total Ujian Aktif
- Total Siswa Terdaftar
- Total Bank Soal
- Total Hasil Diproses

**Chart:** Ujian per bulan (bar chart via Chart.js)

**Tabel:** 5 ujian terbaru (tanpa pagination DataTables, manual fetch)

---

### 7.3 Manajemen Ujian

| File | Endpoint Utama | Keterangan |
|---|---|---|
| `exams/index.html` | `GET /backpanel/exams` | DataTable: judul, tipe, status, tanggal, aksi |
| `exams/create.html` | `POST /backpanel/exams` | Form lengkap, pilih bank soal (AJAX select) |
| `exams/edit.html` | `GET /backpanel/exams/:id` + `PUT /backpanel/exams/:id` | Prefill form dari API |
| `exams/detail.html` | `GET /backpanel/exams/:id` | Info ujian + token generator + tab monitoring |
| `exams/monitoring.html` | `GET /backpanel/exams/:id/participants` | Polling 10 detik, grid avatar status |

**Form Ujian (`create.html` / `edit.html`):**
```
- Judul *
- Deskripsi
- Bank Soal * (AJAX Nice Select → GET /backpanel/exam-banks)
- Tipe Ujian * (AJAX Nice Select → GET /backpanel/exam-types)
- Sesi * (AJAX Nice Select → GET /backpanel/sessions)
- Kelas * (multi-select Tagify → GET /backpanel/classes)
- Mata Pelajaran * (AJAX → GET /backpanel/subjects)
- Durasi (menit) *
- Tanggal Mulai / Tanggal Selesai *
- Token Mode: otomatis / manual
- Jumlah Soal Ditampilkan (jika acak)
- Status: draft / active / closed
```

**Detail Ujian — Tab:**
1. **Info** — semua field ujian (read-only)
2. **Token** — tampilkan token aktif + tombol "Generate Token Baru"
3. **Monitoring** — lihat peserta online/offline/selesai (auto-refresh)
4. **Hasil** — link ke `results/index.html?exam_id=X`

---

### 7.4 Bank Soal & Pertanyaan

| File | Endpoint Utama | Keterangan |
|---|---|---|
| `exam-banks/index.html` | `GET /backpanel/exam-banks` | DataTable: nama, subjek, jml soal, aksi |
| `exam-banks/create.html` | `POST /backpanel/exam-banks` | Form: nama, mata pelajaran, deskripsi |
| `exam-banks/edit.html` | `GET + PUT /backpanel/exam-banks/:id` | — |
| `exam-banks/detail.html` | `GET /backpanel/exam-banks/:id/questions` | List soal dalam bank + tombol tambah |
| `questions/create.html` | `POST /backpanel/exam-banks/:id/questions` | Form soal lengkap |
| `questions/edit.html` | `GET + PUT /backpanel/questions/:id` | Prefill form |

**Form Soal (`create.html` / `edit.html`):**
```
- Tipe Soal *: multiple_choice | essay | true_false
  [jika multiple_choice / true_false]:
    - Teks Soal * (textarea, bisa HTML)
    - Opsi A, B, C, D, E (input text, min 2)
    - Jawaban Benar * (radio/select)
    - Bobot Nilai * (angka)
  [jika essay]:
    - Teks Soal * (textarea)
    - Bobot Nilai *
    - Kunci Jawaban (opsional, untuk referensi guru)
- Nomor Urut (auto-increment atau manual)
- Upload Gambar soal (opsional → POST /upload)
```

---

### 7.5 Hasil Ujian

| File | Endpoint Utama | Keterangan |
|---|---|---|
| `results/index.html` | `GET /backpanel/results?exam_id=X` | DataTable: siswa, skor, waktu selesai, status |
| `results/detail.html` | `GET /backpanel/results/:attempt_id` | Rekap per soal, jawaban siswa vs kunci |
| `results/grading.html` | `GET /backpanel/results/:attempt_id` + `PUT /backpanel/results/:id/essay` | Form nilai soal esai |

**Detail Hasil:**
- Header: nama siswa, ujian, total skor, durasi mengerjakan
- Per soal: teks soal, jawaban siswa, jawaban benar, skor diraih
- Soal esai: tampilkan teks jawaban + input nilai manual

---

### 7.6 Siswa

| File | Endpoint Utama | Keterangan |
|---|---|---|
| `students/index.html` | `GET /backpanel/students` | DataTable: nama, NISN, kelas, status, aksi |
| `students/create.html` | `POST /backpanel/students` | Form lengkap |
| `students/edit.html` | `GET + PUT /backpanel/students/:id` | — |
| `students/detail.html` | `GET /backpanel/students/:id` | Profil + riwayat ujian |
| `students/import.html` | `POST /backpanel/students/import` | Upload CSV/Excel, preview, konfirmasi |

**Form Siswa:**
```
- Nama Lengkap *
- NISN *
- Username * (login)
- Password * (create only)
- Kelas * (select → GET /backpanel/classes)
- Email
- Telepon
- Status: active | inactive
```

**Import Siswa:**
1. Download template CSV (link statis)
2. Upload file → preview 5 baris pertama
3. Tombol "Proses Import" → `POST /backpanel/students/import`
4. Tampilkan hasil: berhasil X, gagal Y (dengan detail error baris)

---

### 7.7 Pengguna (Admin Only)

| File | Endpoint Utama | Keterangan |
|---|---|---|
| `users/index.html` | `GET /backpanel/users` | DataTable: nama, username, role, status |
| `users/create.html` | `POST /backpanel/users` | Form: nama, username, password, role, email |
| `users/edit.html` | `GET + PUT /backpanel/users/:id` | Tidak bisa edit password di sini |

---

### 7.8 Master Data

Semua halaman menggunakan pola yang sama: DataTable + modal inline untuk create/edit.

| File | Endpoint | Fields |
|---|---|---|
| `master/classes.html` | `/backpanel/classes` | Nama kelas, level, status |
| `master/levels.html` | `/backpanel/levels` | Nama tingkatan (X, XI, XII) |
| `master/departments.html` | `/backpanel/departments` | Nama jurusan |
| `master/subjects.html` | `/backpanel/subjects` | Nama mapel, deskripsi |
| `master/exam-types.html` | `/backpanel/exam-types` | Nama jenis ujian (PTS, PAS, dsb.) |
| `master/sessions.html` | `/backpanel/sessions` | Tahun ajaran, semester, status aktif |

**Pola UI Master Data:**
- DataTable di kiri, form di kanan (layout 2 kolom) ATAU
- Tombol "Tambah" buka modal
- Edit: klik baris → modal isi data otomatis
- Hapus: konfirmasi modal → `DELETE /backpanel/{resource}/:id`

---

### 7.9 Materi & Penugasan

| File | Endpoint | Keterangan |
|---|---|---|
| `materials/index.html` | `GET /backpanel/materials` | DataTable: judul, mapel, file, tanggal |
| `materials/create.html` | `POST /backpanel/materials` + `POST /upload` | Form + upload file |
| `materials/detail.html` | `GET /backpanel/materials/:id` | Preview metadata + link download |
| `assignments/index.html` | `GET /backpanel/assignments` | DataTable |
| `assignments/create.html` | `POST /backpanel/assignments` | Form: judul, instruksi, deadline, kelas |
| `assignments/detail.html` | `GET /backpanel/assignments/:id` | Detail + list submisi siswa |

---

### 7.10 Audit Logs

| File | Endpoint | Keterangan |
|---|---|---|
| `audit-logs/index.html` | `GET /backpanel/audit-logs` | DataTable dengan filter |

**Filter Audit Log:**
- Tanggal mulai / selesai (date picker)
- User (input text)
- Action (dropdown: create, update, delete, login, logout)
- Resource (dropdown: exam, student, user, dll.)

---

## 8. Inventory Halaman — Student Portal

### 8.1 Login Siswa

| File | Endpoint | Keterangan |
|---|---|---|
| `student/auth/login.html` | `POST /auth/login` | Form username + password, redirect ke dashboard |

- Desain menggunakan layout auth (`.authincation`) dari `page-login.html`
- Tampilan lebih sederhana, fokus siswa
- Setelah login berhasil: cek `user.role === 'student'`

---

### 8.2 Dashboard Siswa

| File | Endpoint | Komponen |
|---|---|---|
| `student/dashboard.html` | `GET /student/exams` | List card ujian aktif, filter status |

**Card Ujian Aktif:**
```
┌────────────────────────────────────────┐
│  [Ikon Ujian]  MATEMATIKA              │
│  PTS Semester 1 — Kelas XI RPL 1       │
│  Durasi: 90 menit                      │
│  Token: [Input Token] [Mulai Ujian]    │
│  Status: Belum Dikerjakan              │
└────────────────────────────────────────┘
```

**Status Badge:**
- `not_started` → badge abu "Belum Mulai"
- `in_progress` → badge biru "Sedang Berlangsung" + tombol "Lanjutkan"
- `submitted` → badge hijau "Selesai" + link "Lihat Hasil"
- `expired` → badge merah "Waktu Habis"

---

### 8.3 Ruang Ujian (Exam Room)

**File:** `student/exam-room.html`  
**Endpoint Utama:**
- `POST /student/exams/{examId}/start` — mulai/lanjutkan ujian
- `GET /student/exams/{examId}/questions` — ambil daftar soal
- `POST /student/answers` — simpan jawaban (per soal)
- `POST /student/exams/{examId}/submit` — submit ujian

**Layout Exam Room (Fullscreen / Tanpa Sidebar):**

```
┌────────────────────────────────────────────────────────┐
│  [Logo]  MATEMATIKA — PTS Semester 1        [⏱ 01:23:45] │
├──────────────────────────┬─────────────────────────────┤
│                          │  Navigasi Soal              │
│  Soal 5 dari 40          │  [1][2][3][4][■][6]...      │
│                          │  ■ = sedang dikerjakan       │
│  Berapakah hasil dari    │  ● = sudah dijawab           │
│  3 × (2 + 5) - 4 = ...  │  ○ = belum dijawab           │
│                          │                             │
│  ○ A. 17                 │  Soal Dijawab: 12/40        │
│  ○ B. 21                 │  Soal Belum: 28/40          │
│  ● C. 17                 │                             │
│  ○ D. 25                 │  [Simpan & Lanjut]          │
│  ○ E. 13                 │                             │
│                          │  [Submit Ujian]             │
│  [← Sebelumnya]  [Selanjutnya →]                      │
└────────────────────────────────────────────────────────┘
```

**Logika Timer:**
```javascript
// Timer countdown dari duration × 60 detik
// Simpan startTime ke localStorage (antisipasi refresh)
// Sisa waktu < 5 menit → timer berubah merah + peringatan toast
// Waktu habis → auto-submit
```

**Auto-Save Jawaban:**
```javascript
// Setiap klik opsi → debounce 500ms → POST /student/answers
// Response 200 → titik navigasi berubah ● (hijau)
// Gagal → retry 1x → toast warning
```

**Submit Konfirmasi:**
```javascript
// Klik "Submit Ujian" → SweetAlert2 konfirmasi
// Tampilkan: X soal dijawab, Y soal belum
// Konfirmasi → POST /student/exams/{id}/submit
// Success → redirect ke result.html?attempt_id=X
```

**Anti-Cheat (Basic):**
- Blokir right-click
- Deteksi visibilitychange (tab pindah) → toast peringatan
- Tidak ada copy-paste pada teks soal

---

### 8.4 Hasil Ujian Siswa

| File | Endpoint | Keterangan |
|---|---|---|
| `student/result.html` | `GET /student/results/:attempt_id` | Tampilkan skor final |

**Tampilan Hasil:**
```
┌─────────────────────────────────┐
│  ✓ Ujian Selesai!               │
│                                 │
│  MATEMATIKA — PTS Sem. 1        │
│                                 │
│       Skor Anda:                │
│         85 / 100                │
│                                 │
│  Benar: 34   Salah: 6           │
│  Waktu: 67 menit                │
│                                 │
│  [Kembali ke Dashboard]         │
└─────────────────────────────────┘
```

> Jika ada soal esai → tampilkan "Nilai menunggu koreksi guru" untuk bagian esai.

---

## 9. Fase Implementasi

### Fase FE-1 — Fondasi & Auth (Estimasi: 2–3 hari)
- [ ] Setup folder struktur `web/`
- [ ] Copy & kustomisasi template assets (ganti logo, warna primary jika perlu)
- [ ] Buat `assets/js/app/api.js` — fetch wrapper + refresh flow
- [ ] Buat `assets/js/app/auth.js` — checkAuth, login, logout, getUser
- [ ] Buat `assets/js/app/utils.js` — formatDate, toast, debounce
- [ ] Buat `backpanel/auth/login.html`
- [ ] Buat `student/auth/login.html`
- [ ] Kustomisasi `_partials/sidebar.html` (menu CandyCBT)
- [ ] Test login kedua portal, token storage, redirect

### Fase FE-2 — Dashboard & Master Data (Estimasi: 3–4 hari)
- [ ] Buat `backpanel/dashboard.html` (4 stat card + chart + tabel ujian)
- [ ] Buat `assets/js/app/datatables.js` helper
- [ ] 6 halaman master data (classes, levels, departments, subjects, exam-types, sessions)
- [ ] Buat `backpanel/users/` (3 halaman — admin only)
- [ ] Buat `backpanel/students/index.html` + `create.html` + `edit.html`

### Fase FE-3 — Bank Soal & Ujian (Estimasi: 4–5 hari)
- [ ] Buat `backpanel/exam-banks/` (4 halaman)
- [ ] Buat `backpanel/questions/` (create + edit) — form soal lengkap dengan tipe dinamis
- [ ] Buat `backpanel/exams/` (5 halaman)
- [ ] Token management di `exams/detail.html`
- [ ] `backpanel/students/import.html`

### Fase FE-4 — Hasil & Audit (Estimasi: 2–3 hari)
- [ ] Buat `backpanel/results/` (index, detail, grading)
- [ ] Penilaian esai manual di `grading.html`
- [ ] Buat `backpanel/materials/` dan `backpanel/assignments/`
- [ ] Buat `backpanel/audit-logs/index.html`

### Fase FE-5 — Student Portal (Estimasi: 3–4 hari)
- [ ] Buat `student/dashboard.html` (list ujian + input token)
- [ ] Buat `student/exam-room.html` — halaman paling kritis
  - Timer countdown
  - Navigasi soal (grid)
  - Auto-save jawaban
  - Submit dengan konfirmasi
- [ ] Buat `student/result.html`
- [ ] Test end-to-end: login → mulai ujian → jawab → submit → lihat hasil

### Fase FE-6 — Polish & QA (Estimasi: 2 hari)
- [ ] Responsive test (mobile/tablet)
- [ ] Dark mode test
- [ ] Error state handling (empty state, 404, 500)
- [ ] Loading skeleton / spinner
- [ ] Cross-browser test (Chrome, Firefox, Edge)
- [ ] Periksa semua form validation

---

## 10. Detail Teknis Halaman Kritis

### 10.1 Exam Room — State Machine

```
IDLE
  │
  ▼ (POST /student/exams/{id}/start → attempt created/resumed)
LOADING_QUESTIONS
  │
  ▼ (GET /student/exams/{id}/questions → soal array)
ANSWERING
  │── auto-save per jawaban (POST /student/answers)
  │── countdown timer berjalan
  │── klik navigasi → pindah soal
  │
  ├── timer habis → AUTO_SUBMIT
  └── klik Submit → CONFIRM → SUBMITTING
                                  │
                                  ▼ (POST /student/exams/{id}/submit)
                               DONE → redirect result.html
```

### 10.2 DataTable Server-Side

Backend perlu mendukung parameter query DataTables:
```
GET /backpanel/students?draw=1&start=0&length=10&search[value]=keyword
                  &order[0][column]=0&order[0][dir]=asc
```
Response:
```json
{
  "draw": 1,
  "recordsTotal": 100,
  "recordsFiltered": 5,
  "data": [...]
}
```
> Jika backend belum support format ini, gunakan DataTables client-side AJAX:
> fetch semua data sekaligus, biarkan DataTables handle pagination/search di browser.

### 10.3 Monitoring Peserta (Polling)

```javascript
// exams/monitoring.html
let monitorInterval;

async function loadParticipants(examId) {
  const data = await apiFetch(`/backpanel/exams/${examId}/participants`);
  renderGrid(data.data); // update DOM
}

// Start polling setiap 10 detik
monitorInterval = setInterval(() => loadParticipants(examId), 10000);

// Stop saat halaman ditinggal
document.addEventListener('visibilitychange', () => {
  if (document.hidden) clearInterval(monitorInterval);
  else monitorInterval = setInterval(() => loadParticipants(examId), 10000);
});
```

### 10.4 Form Soal Dinamis (Tipe-Aware)

```javascript
// questions/create.html
document.getElementById('question_type').addEventListener('change', function() {
  const type = this.value;
  document.getElementById('section-options').style.display =
    ['multiple_choice', 'true_false'].includes(type) ? 'block' : 'none';
  document.getElementById('section-essay-key').style.display =
    type === 'essay' ? 'block' : 'none';
});
```

---

## 11. Checklist Per-Halaman

Format: `[status]` = `[ ]` belum / `[x]` selesai

### Admin Portal
```
[ ] backpanel/auth/login.html
[ ] backpanel/auth/forgot-password.html
[ ] backpanel/dashboard.html
[ ] backpanel/exams/index.html
[ ] backpanel/exams/create.html
[ ] backpanel/exams/edit.html
[ ] backpanel/exams/detail.html
[ ] backpanel/exams/monitoring.html
[ ] backpanel/exam-banks/index.html
[ ] backpanel/exam-banks/create.html
[ ] backpanel/exam-banks/edit.html
[ ] backpanel/exam-banks/detail.html
[ ] backpanel/questions/create.html
[ ] backpanel/questions/edit.html
[ ] backpanel/results/index.html
[ ] backpanel/results/detail.html
[ ] backpanel/results/grading.html
[ ] backpanel/students/index.html
[ ] backpanel/students/create.html
[ ] backpanel/students/edit.html
[ ] backpanel/students/detail.html
[ ] backpanel/students/import.html
[ ] backpanel/users/index.html
[ ] backpanel/users/create.html
[ ] backpanel/users/edit.html
[ ] backpanel/master/classes.html
[ ] backpanel/master/levels.html
[ ] backpanel/master/departments.html
[ ] backpanel/master/subjects.html
[ ] backpanel/master/exam-types.html
[ ] backpanel/master/sessions.html
[ ] backpanel/materials/index.html
[ ] backpanel/materials/create.html
[ ] backpanel/materials/detail.html
[ ] backpanel/assignments/index.html
[ ] backpanel/assignments/create.html
[ ] backpanel/assignments/detail.html
[ ] backpanel/audit-logs/index.html
```

### Student Portal
```
[ ] student/auth/login.html
[ ] student/dashboard.html
[ ] student/exam-room.html    ← PRIORITAS TERTINGGI
[ ] student/result.html
```

### JS Modules
```
[ ] assets/js/app/api.js
[ ] assets/js/app/auth.js
[ ] assets/js/app/utils.js
[ ] assets/js/app/datatables.js
[ ] assets/js/app/uploader.js
```

---

*Dokumen ini dibuat sebagai referensi implementasi. Update checklist seiring progress development.*
