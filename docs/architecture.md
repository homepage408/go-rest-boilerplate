# System Architecture — `go-rest-boilerplate`

Boilerplate REST API berbasis **Go 1.26**, **Gin**, **sqlc (`pgx/v5`)**, **PostgreSQL**, **Redis**, dan **RabbitMQ** dengan studi kasus **Toko Online (E-Commerce)**.

---

## 1. High-Level Architecture (Clean Architecture)

```
HTTP Request
    │
    ▼
┌─────────────────────────────────────────┐
│  Delivery Layer (internal/delivery/http) │  ← Gin Router, Middleware, DTO, Validator
└────────────────────┬────────────────────┘
                     │ context.Context + DTO
                     ▼
┌─────────────────────────────────────────┐
│  Usecase Layer (internal/usecase)        │  ← Business Logic, Transactions, Idempotency
└────────────────────┬────────────────────┘
                     │ Domain / Params
                     ▼
┌─────────────────────────────────────────┐
│  Repository Layer (internal/repository)  │  ← Interface & sqlc Wrapper
└────────────────────┬────────────────────┘
                     │ sqlc.DBTX (Pool / Tx)
                     ▼
┌─────────────────────────────────────────┐
│  Infrastructure (internal/infrastructure)│  ← PostgreSQL (pgxpool), Redis, RabbitMQ, JWT
└─────────────────────────────────────────┘
```

### Aturan Ketergantungan (Dependency Rule)
1. **Handler** hanya boleh mengenal `*gin.Context`, DTO, dan Usecase. Tidak boleh ada query DB di handler.
2. **Usecase** hanya menerima `context.Context` (bukan `*gin.Context`), mengatur transaksi DB (`WithTx`), lock Redis, dan memanggil Repository.
3. **Repository** membungkus `sqlc.Queries` dan mengimplementasikan interface agar mudah di-mock saat unit test.

---

## 2. Struktur Direktori

```
├── cmd/api/main.go                  # Entry point, HTTP server, graceful shutdown
├── config/                          # Load environment variables (.env)
├── db/
│   ├── migrations/                  # SQL migration files (PostgreSQL)
│   └── queries/                     # Raw SQL queries untuk di-generate oleh sqlc
├── di/di.go                         # Dependency Injection container
├── docs/                            # Dokumentasi arsitektur & panduan teknis
│   ├── plan/README.md               # Roadmap pengembangan bertahap
│   ├── architecture.md              # Dokumen ini
│   ├── auth-and-oauth.md            # JWT, Refresh Token Rotation, Google OAuth
│   ├── rbac.md                      # Role-Based Access Control (Toko Online)
│   └── payment-and-idempotency.md   # Strict Payment & Anti-Double Payment
└── internal/
    ├── delivery/http/
    │   ├── dto/                     # Request & Response structs
    │   ├── handlers/                # HTTP handlers (Health, Auth, Product, Order, dll)
    │   ├── middleware/              # Auth, RBAC, Idempotency, Rate Limit
    │   ├── validator/               # Custom validator (go-playground/validator)
    │   └── routes.go                # Definisi seluruh endpoint
    ├── domain/                      # Domain entities & custom errors
    ├── infrastructure/              # Koneksi PostgreSQL, Redis, RabbitMQ, JWT, OAuth
    ├── repository/
    │   ├── postgres/                # Generated code oleh sqlc (DO NOT EDIT)
    │   └── *.go                     # Repository wrappers
    └── usecase/                     # Business logic
```

---

## 3. Infrastructure Setup (PostgreSQL & Redis)

### A. PostgreSQL (`pgx/v5` + `sqlc`)
- Koneksi dikelola melalui `*pgxpool.Pool` di `internal/infrastructure/database.go`.
- Konfigurasi pool: `MaxConns: 25`, `MinConns: 5`, `MaxConnLifetime: 1h`, `MaxConnIdleTime: 30m`.
- `sqlc` menghasilkan kode type-safe di `internal/repository/postgres/` dengan `DBTX` interface sehingga mendukung eksekusi normal (`pool`) maupun transaksional (`tx`).

### B. Redis (`go-redis/v9`)
- Koneksi dikelola melalui `*redis.Client` di `internal/infrastructure/cache.go`.
- **Fungsi utama Redis di boilerplate ini:**
  1. **Distributed Lock** untuk mencegah race condition pada proses pembayaran dan reservasi stok.
  2. **RBAC Permission Cache** agar tidak query DB berulang kali di setiap request.
  3. **Rate Limiting** per IP / per User.
  4. **OAuth State Storage** (menyimpan `state` sementara saat redirect ke Google OAuth).
  5. **Blacklist / Revoked Access Token** (jika diperlukan logout instan sebelum JWT expired).
