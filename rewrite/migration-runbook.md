# Migration Runbook
## CandyCBT — Legacy PHP/MySQL → Go+Echo Cutover

- **Versi**: 2.0
- **Estimasi downtime**: 2–4 jam (maintenance window)
- **Penanggung jawab**: ___________
- **Reviewer**: ___________

---

## Overview Urutan Eksekusi

```
Pre-flight → Backup → Schema migration → ETL Phase 1 → ETL Phase 2 → ETL Phase 3
→ Validation → Go/No-Go → DNS/App cutover → Smoke test → Cleanup
```

Jika **No-Go** di tahap mana pun → langsung ke [Rollback Plan](#rollback-plan).

---

## STEP 1 — Pre-flight Checklist

Selesaikan **sebelum** maintenance window dimulai.

### 1.1 Infrastruktur

- [ ] Target server Go+Echo sudah bisa diakses (health check `GET /health` → 200)
- [ ] Target DB MySQL sudah running, koneksi dari app server berhasil
- [ ] `go-migrate` tool sudah terinstall di server, versi ≥ 4.17
- [ ] ENV vars target app sudah terset: `APP_ENV`, `DB_DSN`, `AUTH_JWT_SECRET` (≥ 32 chars, bukan default)
- [ ] File `/etc/hosts` atau DNS internal sudah disiapkan untuk cutover cepat
- [ ] Akses SSH ke legacy DB server tersedia
- [ ] Waktu server legacy dan target sudah tersinkron (NTP)

### 1.2 Data Audit

- [ ] Semua query dari `rewrite/data-audit-checklist.md` sudah dijalankan
- [ ] Semua Go/No-Go criteria di audit checklist **terpenuhi**
- [ ] Known deltas (duplikat, orphan) sudah didokumentasikan
- [ ] Jumlah siswa yang password-nya perlu di-reset sudah diketahui

### 1.3 Koordinasi Tim

- [ ] Semua user legacy diberitahu tentang maintenance window
- [ ] Pesan "sistem sedang dalam pemeliharaan" sudah siap ditampilkan di legacy app
- [ ] Tim support standby selama cutover

---

## STEP 2 — Backup

**⚠️ JANGAN SKIP. Ini satu-satunya safety net.**

```bash
TIMESTAMP=$(date +%Y%m%d_%H%M%S)

# Backup legacy database
mysqldump -h LEGACY_HOST -u LEGACY_USER -p \
  --single-transaction --routines --triggers \
  --databases legacy_db \
  > /backup/legacy_db_${TIMESTAMP}.sql

# Backup target database (seed data)
mysqldump -h TARGET_HOST -u TARGET_USER -p \
  --single-transaction --databases candy_db \
  > /backup/candy_db_pre_etl_${TIMESTAMP}.sql
```

- [ ] Legacy backup selesai, size > 0
- [ ] Target backup selesai
- [ ] Backup disalin ke lokasi offsite / S3

---

## STEP 3 — Enable Maintenance Mode

```bash
# Aktifkan maintenance mode di legacy PHP app
touch /var/www/legacy/maintenance.flag
# Verifikasi: buka legacy URL → tampil maintenance page
```

- [ ] Legacy app tidak bisa diakses user
- [ ] Timestamp mulai: ___________

---

## STEP 4 — Schema Migration (go-migrate)

```bash
cd /app/cbt_apep
migrate -database "mysql://USER:PASS@HOST:3306/candy_db" \
        -path ./migrations up

# Verifikasi
migrate -database "mysql://USER:PASS@HOST:3306/candy_db" \
        -path ./migrations version
# Expected: 8
```

- [ ] `migrate up` tanpa error
- [ ] Version = 8
- [ ] Seed data (admin user, kelas 10/11/12) ada

---

## STEP 5 — ETL Phase 1: Master Data

```bash
mysql -h TARGET_HOST -u TARGET_USER -p candy_db \
  < migrations/etl/etl_01_master_data.sql \
  | tee /tmp/etl_phase1_$(date +%Y%m%d_%H%M%S).log
```

- [ ] `Phase 1 complete` di output
- [ ] `_migration_id_map` terisi: class, level, department, subject, exam_type, exam_session, student, user
- [ ] Tidak ada MySQL error

---

## STEP 6 — ETL Phase 2: Content Data

```bash
mysql -h TARGET_HOST -u TARGET_USER -p candy_db \
  < migrations/etl/etl_02_content.sql \
  | tee /tmp/etl_phase2_$(date +%Y%m%d_%H%M%S).log
```

- [ ] `Phase 2 complete` di output
- [ ] attachments, exam_banks, questions, materials, assignments count masuk akal
- [ ] Skipped rows didokumentasikan

---

## STEP 7 — ETL Phase 3: Runtime & Results

```bash
mysql -h TARGET_HOST -u TARGET_USER -p candy_db \
  < migrations/etl/etl_03_runtime_results.sql \
  | tee /tmp/etl_phase3_$(date +%Y%m%d_%H%M%S).log
```

- [ ] `Phase 3 complete` di output
- [ ] Final summary count masuk akal
- [ ] Deduplicated rows didokumentasikan

---

## STEP 8 — Validation

Jalankan semua query di `rewrite/validation-report-template.md`.

```bash
# Quick FK integrity check
mysql -h TARGET_HOST -u TARGET_USER -p candy_db -e "
  SELECT 'orphan_students'  AS chk, COUNT(*) FROM students  WHERE class_id NOT IN (SELECT id FROM classes);
  SELECT 'orphan_questions' AS chk, COUNT(*) FROM questions WHERE exam_bank_id NOT IN (SELECT id FROM exam_banks);
  SELECT 'orphan_attempts'  AS chk, COUNT(*) FROM exam_attempts WHERE exam_id NOT IN (SELECT id FROM exams);
  SELECT 'orphan_answers'   AS chk, COUNT(*) FROM student_answers WHERE attempt_id NOT IN (SELECT id FROM exam_attempts);
  SELECT 'orphan_results'   AS chk, COUNT(*) FROM exam_results WHERE attempt_id NOT IN (SELECT id FROM exam_attempts);
"
# All Expected: 0
```

- [ ] Semua FK integrity = 0 orphan
- [ ] Row count deltas terdokumentasi
- [ ] Score sampling ≥ 95% match
- [ ] **GO / NO-GO decision dibuat** → jika NO-GO: lihat [Rollback Plan](#rollback-plan)

---

## STEP 9 — Cutover: DNS / Reverse Proxy

```bash
# Contoh Nginx: ganti upstream dari legacy PHP ke Go app port 8080
# Edit /etc/nginx/sites-available/cbt.conf
nginx -t && systemctl reload nginx
```

- [ ] Traffic dialihkan ke Go+Echo app
- [ ] Timestamp cutover: ___________

---

## STEP 10 — Smoke Test

```bash
BASE_URL="https://cbt.school.domain"

# Health check
curl -sf $BASE_URL/health && echo "OK"

# Admin login
TOKEN=$(curl -sf -X POST $BASE_URL/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"ADMIN_PASSWORD"}' | jq -r '.data.token')
[ -n "$TOKEN" ] && echo "Admin login OK"

# Master data terbaca
curl -sf -H "Authorization: Bearer $TOKEN" $BASE_URL/admin/classes | jq '.data | length'

# Exam banks terbaca
curl -sf -H "Authorization: Bearer $TOKEN" $BASE_URL/admin/exam-banks | jq '.data | length'
```

- [ ] `/health` → 200
- [ ] Admin login sukses
- [ ] Master data > 0
- [ ] Timestamp smoke test selesai: ___________

---

## STEP 11 — Post-Cutover Actions

### 11.1 Password Reset

- [ ] Identifikasi user dengan password non-bcrypt (dari audit query 2.6 / 3.5)
- [ ] Generate reset token atau kirim notifikasi reset
- [ ] Komunikasikan ke user (email / WhatsApp / pengumuman)

### 11.2 File Migration

```bash
# Salin file lampiran legacy ke storage baru
rsync -avz LEGACY_HOST:/var/www/legacy/uploads/ TARGET_HOST:/var/uploads/migrated/

# Verifikasi jumlah file
ssh LEGACY_HOST "find /var/www/legacy/uploads -type f | wc -l"
ssh TARGET_HOST "find /var/uploads/migrated -type f | wc -l"
```

- [ ] Jumlah file target = jumlah file legacy

### 11.3 Monitoring (24 jam pertama)

- [ ] Error rate normal (tidak ada spike 5xx)
- [ ] DB connection pool tidak exhausted
- [ ] CPU/memory dalam batas normal

---

## STEP 12 — Cleanup (Setelah 7 Hari)

```bash
# Drop temp id_map table
mysql -h TARGET_HOST -u TARGET_USER -p candy_db \
  -e "DROP TABLE IF EXISTS _migration_id_map;"

# Archive legacy DB (jangan hapus sebelum konfirmasi manajemen)
mysqldump legacy_db | gzip > /archive/legacy_db_final_$(date +%Y%m%d).sql.gz
```

- [ ] `_migration_id_map` di-drop
- [ ] Legacy DB di-archive
- [ ] ETL log files disimpan

---

## Rollback Plan

### Rollback Cepat (< 5 menit)

```bash
# Kembalikan traffic ke legacy
# Edit nginx upstream → legacy PHP
nginx -t && systemctl reload nginx

# Hapus maintenance flag
rm /var/www/legacy/maintenance.flag
```

- [ ] Traffic kembali ke legacy
- [ ] Timestamp rollback: ___________

### Rollback DB (jika diperlukan)

```bash
mysql -h TARGET_HOST -u TARGET_USER -p \
  -e "DROP DATABASE candy_db; CREATE DATABASE candy_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -h TARGET_HOST -u TARGET_USER -p candy_db \
  < /backup/candy_db_pre_etl_TIMESTAMP.sql
```

### Post-Rollback

- [ ] Root cause diidentifikasi
- [ ] Audit checklist diupdate dengan temuan baru
- [ ] Maintenance window dijadwalkan ulang (min. 3 hari ke depan)

---

## Kontak Emergency

| Role             | Nama | Kontak |
|------------------|------|--------|
| DBA/DB Engineer  | _    | _      |
| Backend Engineer | _    | _      |
| DevOps/Infra     | _    | _      |
| Project Manager  | _    | _      |

---

## Log Timestamps

| Event                    | Timestamp      |
|--------------------------|----------------|
| Maintenance window start | ___________    |
| Legacy backup selesai    | ___________    |
| go-migrate up selesai    | ___________    |
| ETL Phase 1 selesai      | ___________    |
| ETL Phase 2 selesai      | ___________    |
| ETL Phase 3 selesai      | ___________    |
| Validation selesai       | ___________    |
| Go/No-Go decision        | GO / NO-GO     |
| Cutover selesai          | ___________    |
| Smoke test selesai       | ___________    |
| Maintenance window end   | ___________    |
| **Total downtime**       | ___________    |
