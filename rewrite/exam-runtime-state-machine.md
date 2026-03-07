# Exam Runtime State Machine

Dokumen ini mendefinisikan baseline state machine untuk `exam_attempt` pada MVP runtime siswa.

## Status

- `in_progress`
- `submitted`
- `finalized`

## Transisi valid

- `start` -> membuat attempt baru dengan status `in_progress`
- `resume` -> attempt existing tetap `in_progress`
- `submit` -> `in_progress` menjadi `submitted`
- `finalize` -> `submitted` menjadi `finalized`

## Transisi invalid

- `submitted` -> `in_progress`
- `finalized` -> `in_progress`
- `finalized` -> `submitted`
- membuat attempt baru kedua untuk kombinasi `exam_id + student_id`

## Aturan MVP

- Request `start` harus idempotent: jika attempt sudah ada dan masih `in_progress`, kembalikan attempt yang sama.
- `submit` harus idempotent: jika attempt sudah `submitted` atau `finalized`, kembalikan status terakhir tanpa duplikasi side effect.
- Snapshot soal disimpan pada saat attempt pertama dibuat.
- Endpoint question navigation hanya boleh membaca data dari snapshot tersebut.
- Save answer dilakukan via upsert berdasarkan pasangan unik `exam_attempt_id + question_id`.

## Recovery scenarios

### Refresh browser saat attempt masih berjalan

- Client memanggil endpoint recovery state.
- Server mengembalikan:
	- metadata attempt
	- snapshot soal
	- jawaban terakhir yang sudah tersimpan di server
	- status submit terakhir jika ada
- Client melakukan merge dengan local storage di perangkat yang sama menggunakan versi data terbaru berdasarkan `answered_at` / `updated_at`.

### Response submit hilang

- Client boleh retry `submit` dengan aman.
- Jika server sudah menandai `submitted`, response berikutnya harus mengembalikan status attempt terkini tanpa side effect tambahan.
- Tidak boleh tercipta attempt baru atau result ganda.

### Save answer saat koneksi putus

- Client menyimpan jawaban ke local persistence.
- Saat koneksi pulih, client mengirim payload sync berisi kumpulan jawaban yang belum tersinkron.
- Server merespons daftar status sinkronisasi per jawaban.

## Sync status baseline

Nilai `sync_status` MVP:

- `synced` — state sudah diterima server
- `pending` — dipakai client secara lokal, belum tersinkron ke server
- `conflict` — server mendeteksi data perlu rekonsiliasi manual/otomatis

Pada backend saat ini, baseline server menyimpan state final sebagai `synced`. Kontrak `pending` dan `conflict` disediakan untuk kebutuhan client offline-tolerant berikutnya.

## Merge rule baseline

- Jika jawaban server belum ada, payload sync client diterima.
- Jika jawaban server ada dan client mengirim payload dengan timestamp lebih baru, backend menerima payload client.
- Jika timestamp client lebih lama dari versi server, backend mengembalikan versi server sebagai sumber kebenaran.
- Jika submit final sudah tercatat `submitted`, jawaban baru harus ditolak.
