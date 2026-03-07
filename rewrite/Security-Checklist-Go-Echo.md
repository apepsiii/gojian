# Security Checklist
## Rewrite Security Baseline for Go + Echo + MySQL

---

## 1. Authentication & Authorization

- [ ] Password di-hash dengan bcrypt/argon2id
- [ ] Login rate limiting diterapkan
- [ ] Token/session invalidation tersedia saat logout
- [ ] Role-based access control diterapkan di middleware/service
- [ ] Refresh token policy jelas jika menggunakan JWT
- [ ] Sensitive endpoint mewajibkan auth

---

## 2. Session / Token Security

### Jika menggunakan JWT
- [ ] Access token short-lived
- [ ] Refresh token disimpan aman
- [ ] Token signing key tidak hard-coded
- [ ] Token rotation dipertimbangkan
- [ ] Revocation strategy didefinisikan

### Jika menggunakan session/cookie
- [ ] `HttpOnly` cookie aktif
- [ ] `Secure` cookie aktif di HTTPS
- [ ] TTL session jelas
- [ ] Session fixation dicegah

---

## 3. Request Security

- [ ] Input validation untuk query/body/path params
- [ ] Payload size limit diterapkan
- [ ] Content type validation diterapkan
- [ ] CORS policy jelas
- [ ] Panic recovery middleware aktif
- [ ] Request timeout dikonfigurasi

---

## 4. Database Security

- [ ] Semua query parameterized
- [ ] Tidak ada raw interpolated SQL dari input user
- [ ] Least privilege DB user diterapkan
- [ ] Migration scripts direview sebelum production
- [ ] Constraint dan unique index dipakai untuk mengurangi abuse/data corruption

---

## 5. Upload Security

- [ ] MIME type validation
- [ ] Extension whitelist
- [ ] Max upload size
- [ ] Safe file naming
- [ ] Malware scanning (opsional, jika infrastruktur memungkinkan)
- [ ] Public/private file access policy jelas

---

## 6. API Security

- [ ] API versioning diterapkan
- [ ] Error response tidak membocorkan internal detail
- [ ] Audit log untuk action kritis
- [ ] Idempotency untuk submit ujian/finalization
- [ ] Rate limiting endpoint rawan abuse

---

## 7. Application Security Headers

- [ ] `X-Content-Type-Options: nosniff`
- [ ] `X-Frame-Options` / CSP policy sesuai kebutuhan
- [ ] `Referrer-Policy`
- [ ] `Content-Security-Policy` bila frontend satu origin

---

## 8. Secret Management

- [ ] Secret tidak disimpan hard-coded
- [ ] Gunakan env/config secure store
- [ ] Rotasi secret direncanakan
- [ ] Secret berbeda antar environment

---

## 9. Logging & Audit

- [ ] Structured logging aktif
- [ ] User ID / request ID tercatat
- [ ] Login success/fail tercatat
- [ ] Start/submit exam tercatat
- [ ] Reset/status critical operation tercatat
- [ ] Sensitive data tidak ditulis ke log

---

## 10. Operational Security

- [ ] HTTPS enforced untuk environment non-lokal
- [ ] Backup database terenkripsi / disimpan aman
- [ ] Access production dibatasi
- [ ] Deploy credentials terpisah dari app config
- [ ] Dependency scan dilakukan berkala

---

## 11. Security Testing Minimum

- [ ] Auth flow tested
- [ ] Broken access control tested
- [ ] Validation failure tested
- [ ] Rate limiting tested
- [ ] Upload rejection path tested
- [ ] SQL injection regression tested

---

## 12. Baseline Definition of Done

Security baseline dianggap tercapai jika:
- auth aman,
- access control enforced,
- input validation aktif,
- upload aman,
- structured audit log tersedia,
- tidak ada secret hard-coded,
- endpoint kritis terlindungi dan teruji.
