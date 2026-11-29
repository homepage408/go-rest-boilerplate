# RBAC (Role-Based Access Control) — Toko Online

Skema database sudah menyediakan tabel `roles`, `permissions`, `role_permissions`, dan `user_roles`.

---

## 1. Daftar Role (Studi Kasus Toko Online)

| Role Code | Deskripsi |
| --- | --- |
| `super_admin` | Akses penuh ke seluruh sistem, manajemen role/permission, dan audit log |
| `admin` | Mengelola produk, kategori, order, dan melihat laporan |
| `staff_warehouse` | Mengelola stok gudang (`inventory_stock`, `inventory_movements`) dan status pengiriman |
| `customer` | Melihat katalog, mengelola cart, membuat order, dan melihat riwayat order pribadi |

---

## 2. Matriks Permission

| Permission Code | `super_admin` | `admin` | `staff_warehouse` | `customer` |
| --- | :---: | :---: | :---: | :---: |
| `product:read` | ✅ | ✅ | ✅ | ✅ |
| `product:write` | ✅ | ✅ | ❌ | ❌ |
| `category:write` | ✅ | ✅ | ❌ | ❌ |
| `inventory:read` | ✅ | ✅ | ✅ | ❌ |
| `inventory:adjust` | ✅ | ❌ | ✅ | ❌ |
| `order:read_all` | ✅ | ✅ | ✅ | ❌ |
| `order:create` | ✅ | ❌ | ❌ | ✅ |
| `order:update_status` | ✅ | ✅ | ✅ | ❌ |
| `user:manage` | ✅ | ❌ | ❌ | ❌ |
| `audit:read` | ✅ | ❌ | ❌ | ❌ |

---

## 3. Implementasi Middleware & Caching (Redis)

Agar pengecekan permission tidak membebani PostgreSQL di setiap request:

1. **Auth Middleware** memvalidasi JWT dan menyimpan `user_id` ke `gin.Context`.
2. **RBAC Middleware (`RequirePermission("product:write")`)**:
   - Cek cache Redis: `rbac:user:<user_id>:perms` (Set of permission codes, TTL 15 menit).
   - Jika *cache miss*: query ke PostgreSQL (`user_roles` JOIN `role_permissions` JOIN `permissions`), lalu simpan ke Redis.
   - Jika permission yang diminta tidak ada di Set → kembalikan `403 Forbidden`.
   - **Cache Invalidation:** Setiap kali role atau permission user diubah oleh `super_admin`, hapus key `rbac:user:<user_id>:perms` di Redis.
