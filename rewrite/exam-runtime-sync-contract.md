# Exam Runtime Sync Contract

Dokumen ini mendefinisikan kontrak minimal backend–frontend untuk mode offline-tolerant pada runtime ujian siswa.

## Tujuan

- mencegah kehilangan jawaban saat refresh / gangguan jaringan
- memungkinkan recovery state pada perangkat yang sama
- memberi dasar merge rule saat local persistence disinkronkan kembali

## Endpoint recovery minimal

### `GET /api/v1/me/exams/:examId/recovery`

Response memuat:

- metadata exam
- metadata attempt
- snapshot soal
- jawaban tersimpan di server
- `submit_status`

Contoh struktur respons:

```json
{
  "success": true,
  "message": "ok",
  "data": {
    "exam": {
      "id": 1,
      "status": "active"
    },
    "attempt": {
      "id": 10,
      "status": "in_progress",
      "sync_status": "synced"
    },
    "questions": [],
    "answers": [],
    "submit_status": {
      "is_submitted": false,
      "submitted_at": null
    }
  }
}
```

## Endpoint sync minimal

### `POST /api/v1/me/exams/:examId/sync`

Request body baseline:

```json
{
  "device_id": "browser-device-1",
  "attempt_id": 10,
  "answers": [
    {
      "question_id": 101,
      "answer_option": "C",
      "answer_text": "",
      "is_doubtful": false,
      "client_updated_at": "2026-03-07T08:00:00Z"
    }
  ],
  "submit_request": false
}
```

Response baseline:

```json
{
  "success": true,
  "message": "synced",
  "data": {
    "attempt_id": 10,
    "sync_status": "synced",
    "answers": [
      {
        "question_id": 101,
        "sync_status": "synced"
      }
    ],
    "submit_status": {
      "is_submitted": false,
      "submitted_at": null
    }
  }
}
```

## Merge rules baseline

1. Jawaban dengan `client_updated_at` terbaru menang selama attempt belum `submitted`.
2. Jika attempt sudah `submitted`, payload jawaban baru ditolak.
3. Response harus mengembalikan state server terkini agar client bisa memperbarui local storage.
4. Retry request yang sama harus aman dan tidak membuat duplikasi jawaban.

## Minimum client persistence

Client minimal perlu menyimpan:

- `attempt_id`
- `exam_id`
- snapshot soal
- jawaban lokal
- `client_updated_at` per jawaban
- flag apakah submit final sudah pernah dicoba

## Catatan MVP

Implementasi backend saat ini menyediakan baseline recovery dan sync server-side. Conflict resolution kompleks lintas perangkat masih menjadi lanjutan setelah MVP ini stabil.