# ADR: Migration Tooling
## CandyCBT Go + Echo Rewrite

- **Status**: Accepted
- **Tanggal**: 7 Maret 2026
- **Epic terkait**: `B2. Pilih tooling migration`

---

## Konteks

Backend rewrite membutuhkan tooling migration yang:
- sederhana dipakai tim,
- cocok untuk SQL migration file berbasis MySQL,
- mudah dijalankan di local, staging, dan production,
- tidak memaksa ORM tertentu,
- cocok untuk struktur proyek Go modular saat ini.

Pilihan yang sudah sempat dipertimbangkan dari dokumen sebelumnya:
- `goose`
- `golang-migrate`

---

## Keputusan

Gunakan **`goose`** sebagai migration tool untuk fase awal.

---

## Alasan pemilihan

### 1. SQL-first friendly
Proyek ini sudah memakai migration file SQL plain di folder `migrations/`, sehingga `goose` cocok dengan gaya kerja yang sudah berjalan.

### 2. Ringan dan mudah diadopsi
`goose` sederhana untuk tim yang ingin cepat bergerak tanpa menambah kompleksitas framework migration berlebih.

### 3. Cocok untuk MySQL
`goose` bekerja baik untuk migration SQL pada MySQL dan umum dipakai di proyek Go modular monolith.

### 4. Tidak mengunci ORM
Karena arsitektur saat ini memakai `database/sql` dan repository pattern, `goose` tidak memaksa style data access tertentu.

---

## Konsekuensi implementasi

### Yang akan dilakukan
- folder migration tetap di `migrations/`
- format file tetap SQL versioned
- command dev/prod nanti mengacu ke `goose`
- README dan runbook migrasi harus menyebut `goose`

### Yang belum dilakukan saat ini
- integrasi CLI `goose` ke task/Makefile belum dipasang,
- wiring command migrasi ke binary app belum dibuat,
- runbook migrasi operasional detail masih bisa ditambah nanti.

Artinya keputusan tooling sudah final, tetapi wiring operasionalnya bisa menyusul tanpa menghalangi pekerjaan domain berikutnya.

---

## Format migration yang dipertahankan

Gunakan file seperti:
- `000001_init_schema.up.sql`
- `000001_init_schema.down.sql`

Penomoran tetap versioned dan urut.

---

## Status saat ini

Implementasi repository dan migration baseline saat ini sudah kompatibel dengan keputusan ini.
