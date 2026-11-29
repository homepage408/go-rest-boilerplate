# Development Plan — `go-rest-boilerplate`

**Stack:** Go 1.26 · Gin · sqlc (`pgx/v5`) · PostgreSQL · Redis · RabbitMQ

---

## Ringkasan Kondisi Saat Ini

- **Entry point & Graceful Shutdown:** `cmd/api/main.go` sudah siap (signal handling, HTTP server timeouts, graceful shutdown).
- **DI & Infrastructure:** `di/di.go` sudah menghubungkan `pgxpool.Pool`, `sqlc.Queries`, `Validator`, dan `AuthHandler` (Redis & RabbitMQ masih di-comment).
- **Routing:** `internal/delivery/http/routes.go` sudah memiliki `"/"`, `"/health"`, serta kerangka `/api/v1/auth/register` dan `/api/v1/auth/login`.
- **Database Schema:** `db/migrations/00001_migrations.up.sql` sudah mendefinisikan tabel untuk Auth/RBAC (`users`, `roles`, `permissions`, `auth_sessions`), Katalog (`categories`, `products`, `product_variants`, `product_images`), Inventory (`inventory_stock`, `inventory_movements`, `inventory_reservations`), Cart & Order (`carts`, `cart_items`, `orders`, `order_items`), serta `idempotency_keys` dan `audit_logs`.

---

## Phase 1: Foundation — Routing `"/"` & `"/health"`

Tujuan: Memastikan server, routing dasar, dan pengecekan kesehatan dependencies berjalan rapi sebelum masuk ke fitur bisnis.

1. **Pisahkan Handler `System` / `Health`**
   - Buat `internal/delivery/http/handlers/health_handler.go` agar `routes.go` tidak berisi logic inline.
   - `GET /`: Mengembalikan info aplikasi (`app_name`, `version`, `status`).
   - `GET /health`:
     - Liveness check dasar (`status: "ok"`).
     - Readiness check ke PostgreSQL (`pool.Ping(ctx)`), dan opsional Redis/RabbitMQ jika sudah diaktifkan.
     - Kembalikan HTTP `200 OK` jika sehat, atau `503 Service Unavailable` jika dependency utama gagal.
2. **Standardisasi Response & Middleware Dasar**
   - Pastikan semua endpoint menggunakan struct response dari `internal/delivery/http/dto/response/response.go` (`SuccessResponse[T]` dan `ErrorResponse`).
   - Tambahkan middleware dasar di `NewRouter`: Request ID, Structured Logging, Recovery, dan CORS.

---

## Phase 2: Authentication & Session Management

Tujuan: Menyelesaikan modul autentikasi yang sudah mulai di-scaffold (`internal/usecase/auth_usecase.go`, `internal/delivery/http/handlers/auth_handler.go`).

1. **Register (`POST /api/v1/auth/register`)**
   - Validasi input DTO (`RegisterUser`).
   - Cek duplikasi email (`GetUserByEmail` — tangani `pgx.ErrNoRows` dengan benar).
   - Hash password (bcrypt/argon2), simpan user via `CreateUser`.
   - Kembalikan HTTP `201 Created` dengan `RegisterUserResponse`.
2. **Login (`POST /api/v1/auth/login`)**
   - Verifikasi email & password.
   - Generate Access Token (JWT via `internal/infrastructure/jwt_service.go`) + Refresh Token.
   - Simpan session ke `auth_sessions` (`CreateUserSession`).
3. **Refresh Token & Logout**
   - `POST /api/v1/auth/refresh`: Rotasi refresh token (`RotateRefreshToken`).
   - `POST /api/v1/auth/logout`: Revoke session aktif (`RevokeUserSession`) atau semua session (`RevokeAllUserSessions`).
4. **Auth Middleware**
   - Validasi JWT Bearer token, ekstrak `user_id` ke `gin.Context`.

---

## Phase 3: RBAC (Roles & Permissions)

1. **Query sqlc & Repository:** Tambahkan query untuk `roles`, `permissions`, `user_roles`, `role_permissions`.
2. **Middleware `RequirePermission(code string)`:** Cek permission user (bisa di-cache di Redis untuk performa).

---

## Phase 4: Product Catalog (Categories, Products, Variants, Images)

1. **sqlc Queries & Repository:** CRUD untuk `categories`, `products`, `product_variants`, `product_images`.
2. **Endpoints:**
   - `GET /api/v1/categories` & `POST /api/v1/categories`
   - `GET /api/v1/products` (pagination + filter), `GET /api/v1/products/:id`, `POST /api/v1/products`, `PATCH /api/v1/products/:id`, `DELETE /api/v1/products/:id` (soft delete via `deleted_at`).

---

## Phase 5: Inventory Management

1. **Stock & Movements:** Query dan endpoint untuk melihat stok (`inventory_stock`) dan mencatat mutasi (`inventory_movements`).
2. **Reservation:** Mekanisme reserve stok saat checkout (`inventory_reservations`) menggunakan database transaction (`queries.WithTx(tx)`).

---

## Phase 6: Cart & Orders

1. **Cart (`carts`, `cart_items`):**
   - `GET /api/v1/cart`, `POST /api/v1/cart/items`, `PATCH /api/v1/cart/items/:id`, `DELETE /api/v1/cart/items/:id`.
2. **Checkout & Orders (`orders`, `order_items`):**
   - `POST /api/v1/orders` (dalam satu transaksi DB: validasi cart, reserve stok, buat order & order_items, kosongkan cart).
   - `GET /api/v1/orders` & `GET /api/v1/orders/:id`.
   - Dukungan `Idempotency-Key` header menggunakan tabel `idempotency_keys` untuk mencegah double order.

---

## Phase 7: Infrastructure & Production Readiness

1. **Aktifkan Redis & RabbitMQ** di `di/di.go` (untuk caching, rate limiting, dan async event seperti email/notifikasi order).
2. **Audit Logs:** Catat aksi penting ke `audit_logs`.
3. **Testing:** Unit test untuk usecase (mock `sqlc.Querier` interface) dan integration test untuk repository/handler.
