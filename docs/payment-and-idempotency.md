# Strict Payment & Anti-Double Payment Architecture

Dalam sistem toko online, **pembayaran tidak boleh terjadi dua kali dalam kondisi apa pun** (baik karena double-click user, retry jaringan, race condition, maupun webhook duplikat dari payment gateway).

---

## 1. Pertahanan Berlapis (4 Layer Protection)

### Layer 1: Idempotency Key (`Idempotency-Key` Header)
- Setiap request `POST /api/v1/orders` atau `POST /api/v1/payments` **wajib** menyertakan header `Idempotency-Key: <uuid>`.
- Disimpan di tabel `idempotency_keys` (`scope`, `idempotency_key`, `request_hash`, `status`, `response_status`, `response_body`).
- **Aturan:**
  - Jika key belum ada: insert dengan `status = 'processing'`, lanjutkan proses.
  - Jika key sudah ada & `status = 'completed'`: langsung kembalikan `response_body` yang tersimpan (tanpa memproses ulang pembayaran).
  - Jika key sudah ada & `status = 'processing'`: kembalikan `409 Conflict` (request sedang diproses).
  - Jika `request_hash` berbeda dengan request sebelumnya untuk key yang sama: kembalikan `422 Unprocessable Entity`.

### Layer 2: Distributed Lock (Redis)
- Sebelum masuk ke transaksi pembayaran untuk `order_id` tertentu, ambil lock di Redis:
  - Key: `lock:payment:order:<order_id>` dengan `SET NX PX 10000` (10 detik).
- Jika gagal mendapatkan lock → berarti ada request lain yang sedang memproses order yang sama → tolak dengan `409 Conflict`.

### Layer 3: Database Row-Level Locking (`SELECT ... FOR UPDATE`)
- Di dalam transaksi PostgreSQL (`queries.WithTx(tx)`):
  ```sql
  SELECT id, status, grand_total
  FROM orders
  WHERE id = $1
  FOR UPDATE;
  ```
- `FOR UPDATE` mengunci baris order tersebut di level database sehingga transaksi lain yang mencoba membayar order yang sama harus menunggu hingga transaksi pertama selesai (`COMMIT`/`ROLLBACK`).
- **Validasi State Machine:**
  - Pembayaran **hanya** boleh diproses jika `orders.status == 'pending'`.
  - Jika `status == 'paid'`, `'cancelled'`, atau `'expired'` → langsung `ROLLBACK` dan kembalikan error `409 Conflict: order already paid/closed`.

### Layer 4: Webhook Deduplication
- Payment gateway (Midtrans, Xendit, Stripe, dll) sering mengirim webhook lebih dari sekali (*at-least-once delivery*).
- Verifikasi signature webhook terlebih dahulu.
- Gunakan `SELECT ... FOR UPDATE` pada `orders`, cek apakah `status` sudah `'paid'`. Jika sudah `'paid'`, langsung kembalikan `200 OK` (idempotent) tanpa mengubah saldo, stok, atau status lagi.

---

## 2. Alur State Machine Order

```
  [pending] ──(payment success)──► [paid] ──► [processing] ──► [shipped] ──► [completed]
      │
      ├──(user cancel / timeout)──► [cancelled] / [expired] (release inventory_reservations)
```

Transisi mundur atau transisi ganda (misalnya `paid` → `paid`) **dilarang keras** di level query maupun usecase.
