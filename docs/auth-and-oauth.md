# Authentication, Refresh Token Rotation & Google OAuth

---

## 1. Strategi Token (Dual-Token)

| Token | Format | Umur (TTL) | Penyimpanan |
| --- | --- | --- | --- |
| **Access Token** | JWT (HS256 / EdDSA) | 15 menit | Memory / Header `Authorization: Bearer <token>` |
| **Refresh Token** | Opaque Random String (32+ bytes) | 7–30 hari | Hash-nya (SHA-256) disimpan di tabel `auth_sessions` |

> **Penting:** Refresh token **tidak pernah** disimpan dalam bentuk plaintext di database. Yang disimpan di `auth_sessions.refresh_token_hash` adalah hasil hash SHA-256.

---

## 2. Refresh Token Rotation & Reuse Detection

Setiap kali client meminta access token baru melalui `POST /api/v1/auth/refresh`, sistem melakukan **rotasi**:

```
Client kirim Refresh Token A
         │
         ▼
Cek hash(Token A) di auth_sessions
         │
         ├── Tidak ditemukan / sudah expired ──► 401 Unauthorized
         │
         ├── Sudah di-revoke (revoked_at != NULL) ──► ⚠️ TOKEN REUSE DETECTED!
         │                                            Revoke SEMUA session user tersebut
         │                                            (`RevokeAllUserSessions`) → 401
         │
         └── Valid & Aktif
                  │
                  ▼
         1. Generate Refresh Token B baru
         2. Update session: `RotateRefreshToken` (ganti hash A → hash B, perpanjang expires_at)
         3. Generate Access Token JWT baru
         4. Kembalikan Access Token + Refresh Token B
```

Dengan mekanisme ini, jika Refresh Token dicuri dan digunakan oleh attacker, penggunaan berikutnya oleh user asli (atau sebaliknya) akan memicu **reuse detection** dan langsung mencabut seluruh sesi user.

---

## 3. Google OAuth 2.0 Flow

Mendukung login/register menggunakan akun Google (`login_source = 'google'` di `auth_sessions`).

### Alur Kerja
1. **Initiate (`GET /api/v1/auth/google/login`):**
   - Generate random `state` (CSRF protection) dan simpan ke Redis dengan TTL 5 menit (`oauth:state:<state>`).
   - Redirect user ke Google OAuth Consent Screen (`https://accounts.google.com/o/oauth2/v2/auth`).
2. **Callback (`GET /api/v1/auth/google/callback?code=...&state=...`):**
   - Validasi `state` di Redis (hapus setelah dipakai — *one-time use*).
   - Tukar `code` dengan Google Access Token & ID Token.
   - Verifikasi ID Token / ambil profil user dari Google (`email`, `name`, `email_verified`).
   - Cek user di PostgreSQL berdasarkan `email`:
     - Jika belum ada: buat user baru (tanpa password atau random hash, `email_verified_at = NOW()`).
     - Jika sudah ada: langsung lanjutkan.
   - Buat session di `auth_sessions` dengan `login_source = 'google'`.
   - Kembalikan Access Token + Refresh Token ke client.
