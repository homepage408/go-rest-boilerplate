# Database (PostgreSQL + sqlc) & Redis Setup

---

## 1. PostgreSQL (`pgx/v5` + `sqlc`)

### Konfigurasi Connection Pool
Dikelola di `internal/infrastructure/database.go` menggunakan `pgxpool.Pool`:
- `MaxConns`: `25`
- `MinConns`: `5`
- `MaxConnLifetime`: `1 hour`
- `MaxConnIdleTime`: `30 minutes`
- `HealthCheckPeriod`: `1 minute`

### Workflow `sqlc`
Konfigurasi berada di `sqlc.yaml`:
1. Tambah/ubah skema tabel di `db/migrations/`.
2. Tulis query SQL di `db/queries/*.sql` dengan anotasi `-- name: NamaFungsi :one | :many | :exec | :execrows`.
3. Jalankan `sqlc generate` untuk menghasilkan kode Go type-safe di `internal/repository/postgres/`.
4. **Jangan pernah mengedit file di `internal/repository/postgres/` secara manual.**

### Transaksi Database (`WithTx`)
Gunakan pola `defer tx.Rollback(ctx)` di layer Usecase:
```go
tx, err := pool.Begin(ctx)
if err != nil {
    return err
}
defer tx.Rollback(ctx)

qtx := queries.WithTx(tx)
// jalankan semua query dengan qtx...

return tx.Commit(ctx)
```

---

## 2. Redis (`go-redis/v9`)

### Konfigurasi & Aktivasi
Dikelola di `internal/infrastructure/cache.go` (`InitRedis`). Di `di/di.go`, pastikan `Redis` diinisialisasi saat startup dan ditutup pada `cleanup()`.

### Konvensi Penamaan Key (Key Naming)

| Kebutuhan | Format Key | TTL |
| --- | --- | --- |
| OAuth CSRF State | `oauth:state:<random_state>` | 5 menit |
| RBAC Permission Cache | `rbac:user:<user_id>:perms` | 15 menit |
| Payment Distributed Lock | `lock:payment:order:<order_id>` | 10 detik |
| Rate Limiter | `ratelimit:<ip_or_user>:<endpoint>` | 1 menit |

### Health Check Integration
Saat Redis diaktifkan di `di/di.go`, tambahkan `redis.Ping(ctx)` ke `HealthHandler.Health` (`GET /health`) agar status `redis: "up" | "down"` ikut terpantau.
