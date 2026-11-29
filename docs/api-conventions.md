# API Conventions & Error Handling

---

## 1. Standard Response Envelope

Seluruh endpoint wajib menggunakan struct dari `internal/delivery/http/dto/response/response.go`:

### Success Response
```json
{
  "success": true,
  "message": "Service is healthy",
  "data": { ... }
}
```

### Error Response
```json
{
  "success": false,
  "message": "Validation failed",
  "errors": { ... }
}
```

### List / Paginated Response
- Slice kosong **wajib** dikembalikan sebagai `[]`, bukan `null`.
- Gunakan query params standar: `?page=1&per_page=20`.

---

## 2. HTTP Status Codes

| Status Code | Penggunaan |
| --- | --- |
| `200 OK` | GET, PUT/PATCH, atau aksi idempotent yang mengembalikan hasil sebelumnya |
| `201 Created` | POST yang berhasil membuat resource baru (Register, Create Product, Create Order) |
| `400 Bad Request` | JSON tidak valid atau parameter tidak sesuai format |
| `401 Unauthorized` | Token tidak ada, expired, tidak valid, atau refresh token reuse terdeteksi |
| `403 Forbidden` | User terautentikasi tetapi tidak memiliki permission RBAC yang dibutuhkan |
| `404 Not Found` | Resource tidak ditemukan (`pgx.ErrNoRows`) |
| `409 Conflict` | Konflik state (email sudah terdaftar, order sudah dibayar, lock sedang aktif) |
| `422 Unprocessable Entity` | Validasi bisnis gagal atau `Idempotency-Key` dipakai ulang dengan payload berbeda |
| `429 Too Many Requests` | Melebihi batas rate limit Redis |
| `500 Internal Server Error` | Error tak terduga (detail error internal tidak boleh bocor ke client) |
| `503 Service Unavailable` | Dependency utama (PostgreSQL / Redis) sedang down pada `GET /health` |

---

## 3. Header Konvensi

- `Authorization: Bearer <access_token>` — Wajib untuk endpoint terproteksi.
- `Idempotency-Key: <uuid>` — Wajib untuk endpoint mutasi sensitif (`POST /api/v1/orders`, `POST /api/v1/payments`).
- `X-Request-ID: <uuid>` — Di-generate oleh middleware jika tidak dikirim client untuk keperluan tracing log.
