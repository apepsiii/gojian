# ADR: Authentication Strategy

- **Status**: Accepted
- **Tanggal keputusan**: Maret 2026
- **Epic terkait**: `C1. Putuskan strategi auth final`
- **Penulis**: Tim Backend CandyCBT

---

## 1. Konteks

Backend rewrite CandyCBT membutuhkan mekanisme autentikasi yang:
- cocok untuk API-first (mobile + web frontend),
- tidak memerlukan state server untuk setiap request,
- mendukung multi-role (`admin`, `teacher`, `student`, `proctor`),
- mudah dioperasikan tanpa infrastruktur session store tambahan,
- bisa dicabut (revocable) secara efektif untuk kasus darurat.

---

## 2. Opsi yang Dipertimbangkan

### Opsi A — Stateless JWT (access token only)
- Token di-parse lokal di setiap request, tanpa DB lookup.
- Tidak bisa dicabut sebelum expired.
- TTL pendek mempersingkat window serangan.

### Opsi B — Stateless JWT dengan refresh token (access + refresh)
- Access token TTL pendek (~15 menit).
- Refresh token TTL lebih panjang, disimpan client.
- Logout client-side: client membuang token. Server tidak menyimpan denylist.
- Refresh endpoint memvalidasi access token lama + re-issue access token baru.

### Opsi C — Server-side session (cookie-based)
- Session ID disimpan di DB atau Redis.
- Revocable kapan saja.
- Memerlukan session store tambahan — tidak tersedia di fase awal.

### Opsi D — Hybrid (JWT + server-side revocation list)
- JWT dengan `jti` claim, denylist di Redis.
- Revocable, tapi memerlukan Redis dan lookup per request.

---

## 3. Keputusan

**Opsi B dipilih** — Stateless JWT dengan refresh token, tanpa server-side session store.

Pertimbangan:
- Fase awal tidak memiliki Redis atau session store.
- API diakses dari berbagai klien (browser, mobile) sehingga cookie-based kurang portabel.
- TTL access token pendek (15 menit default) membatasi window penyalahgunaan token yang bocor.
- Logout efektif secara fungsional: client membuang kedua token. Token lama secara teknis masih valid sampai expired, tapi TTL pendek membatasi risikonya.
- Kesederhanaan operasional: tidak ada infrastruktur tambahan.

---

## 4. Detail Implementasi

### Token format

**Access Token**
- Algoritma: **HS256** (HMAC-SHA256)
- Library: `github.com/golang-jwt/jwt/v5`
- Claims:

| Claim | Tipe | Keterangan |
|---|---|---|
| `sub` | string | username |
| `user_id` | int64 | ID user di tabel `users` |
| `username` | string | username unik |
| `display_name` | string | nama tampilan |
| `role` | string | `admin` / `teacher` / `student` / `proctor` |
| `iat` | int64 | issued-at (Unix) |
| `exp` | int64 | expiry (Unix) |

- Default TTL: **15 menit** (konfigurabel via `AUTH_ACCESS_TOKEN_TTL`)
- Signing key: `AUTH_JWT_SECRET` (env, wajib ≥ 32 karakter di production, bukan default value)

**Refresh Token**
- Format: access token dengan TTL lebih panjang (implementasi saat ini memakai access token yang di-reissue)
- Default TTL: **24 jam** (konfigurabel via `AUTH_REFRESH_TOKEN_TTL`)
- Tidak disimpan di server — client menyimpan dan mengirim saat ingin memperpanjang sesi

### Alur autentikasi

```
POST /api/v1/auth/login
  → validasi username + bcrypt password
  → issue access token (JWT HS256, TTL 15m)
  → audit log: auth.login.success / auth.login.failed
  → return: { token, user }

GET /api/v1/* (protected)
  → Authorization: Bearer <access_token>
  → middleware Auth: ParseAccessToken → set auth_claims ke context
  → middleware RequireRoles: cek role dari claims

POST /api/v1/auth/refresh
  → Authorization: Bearer <access_token lama>
  → ParseAccessToken → lookup user di DB (cek IsActive)
  → issue access token baru
  → audit log: auth.refresh.success

POST /api/v1/auth/logout
  → client membuang token (tidak ada server-side action)
  → audit log: auth.logout
  → return: 200 OK

GET /api/v1/auth/me
  → ParseAccessToken → CurrentUser (DB lookup by UserID)
  → return: user data aktual dari DB
```

### Role authorization

Role diambil dari JWT claims, **bukan** dari DB pada setiap request (kecuali `/auth/me`). Konsekuensi: perubahan role user baru efektif setelah access token lama expired atau user login ulang.

| Role | Akses |
|---|---|
| `admin` | semua endpoint `/admin/*` + endpoint autentikasi |
| `teacher` | belum diimplementasikan sebagai guard terpisah — treated as admin untuk saat ini |
| `student` | endpoint `/me/*` |
| `proctor` | endpoint monitoring exam (disamakan dengan `admin` saat ini) |

### Password hashing

- Algoritma: **bcrypt**, cost factor 10 (default Go bcrypt)
- Tidak ada plaintext password di DB
- `CheckPassword(hash, plain string) error` di `internal/auth/password.go`

---

## 5. Konsekuensi dan Tradeoff

### Diterima
| Konsekuensi | Mitigasi |
|---|---|
| Token tidak bisa dicabut sebelum expired | TTL access token pendek (15 menit) |
| Perubahan role tidak instant | Logout + login ulang; atau tunggu TTL |
| Jika JWT secret bocor, semua token valid | Rotasi `AUTH_JWT_SECRET` → semua sesi terputus sekaligus |

### Ditolak untuk fase ini
- Redis-based denylist: terlalu kompleks untuk fase awal
- Cookie-based session: tidak portabel untuk API-first multi-client
- Opaque refresh token dengan DB storage: ditunda ke fase lanjutan jika diperlukan

---

## 6. Konfigurasi

| Env | Default | Keterangan |
|---|---|---|
| `AUTH_MODE` | `jwt` | Harus `jwt` saat ini |
| `AUTH_JWT_SECRET` | `change-me-in-production` | Wajib diganti, ≥ 32 karakter di production |
| `AUTH_ACCESS_TOKEN_TTL` | `15m` | Go duration string |
| `AUTH_REFRESH_TOKEN_TTL` | `24h` | Go duration string |
| `AUTH_SESSION_COOKIE_TTL` | `24h` | Tidak dipakai saat ini (placeholder untuk opsi C di masa depan) |

---

## 7. File terkait

| File | Keterangan |
|---|---|
| `internal/auth/service.go` | Login, Refresh, Logout, ParseAccessToken, issueAccessToken |
| `internal/auth/model.go` | Struct `User`, `Claims` |
| `internal/auth/password.go` | bcrypt hash + compare |
| `internal/http/middleware/auth.go` | Auth middleware, RequireRoles |
| `internal/http/handler/auth_handler.go` | Login, Refresh, Logout, Me handlers |
| `internal/config/config.go` | AuthConfig, Validate() secret guard |

---

## 8. Revisi yang direkomendasikan (fase lanjutan)

Jika skala atau kebutuhan keamanan meningkat:
1. **Opaque refresh token** — simpan hash refresh token di DB (`user_refresh_tokens`), enable revocation per token
2. **Token denylist** — Redis SET dengan TTL = sisa waktu access token expired; lookup per request
3. **Per-device session** — track `device_id` di refresh token untuk revoke per perangkat
