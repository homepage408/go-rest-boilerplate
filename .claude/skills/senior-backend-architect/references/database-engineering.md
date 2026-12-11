# Database Engineering

Use this guide when designing schemas, writing queries, authoring migrations, managing transactions, or solving concurrency and performance issues.

## 1. Data Modeling & Integrity

- **Enforce invariants in the database, not only in application code**:
  - Use `NOT NULL`, `UNIQUE`, `CHECK` constraints, and foreign keys with explicit `ON DELETE` / `ON UPDATE` behavior.
  - Use composite unique constraints for tenant-scoped uniqueness (e.g., `(tenant_id, slug)` or `(provider, external_event_id)`).
- **Appropriate types**:
  - Store timestamps in UTC with timezone-aware types.
  - Store monetary values as exact integer minor units (e.g., cents) or fixed-precision `DECIMAL`/`NUMERIC`—never binary floating point (`FLOAT`/`DOUBLE`).
- **Soft deletes vs hard deletes**: If soft deletes (`deleted_at`) are used by the project, ensure unique indexes and queries consistently account for deleted rows (e.g., partial unique indexes `WHERE deleted_at IS NULL`) and foreign-key semantics.

## 2. Indexes & Query Efficiency

- Index foreign keys, frequent filter/join columns, and sort columns based on actual query access patterns.
- **Composite index ordering**: Put equality-filtered columns (e.g., `tenant_id`, `status`) before range/sort columns (e.g., `created_at`).
- **Avoid N+1 queries**: Batch lookups (`IN (...)` / joins / dataloaders) instead of querying inside loops.
- **Bounded queries & pagination**:
  - Enforce maximum page sizes on all list endpoints.
  - Prefer cursor/keyset pagination (`WHERE (created_at, id) < (...)`) for large or shifting datasets; use offset pagination only when datasets are small/bounded or total page jumping is explicitly required.
- Project only needed columns on hot or wide-table queries; inspect execution plans (`EXPLAIN`) for non-trivial queries when optimizing performance.

## 3. Migrations & Schema Safety

- **Reversible & incremental**: Make migrations deterministic and provide safe rollback paths where the project's migration tool supports them (or document forward-fix steps when irreversible).
- **Avoid destructive changes carelessly**: Never drop columns/tables, truncate data, or rewrite large tables destructively without explicit safeguards, backup/verification plans, and confirmation.
- **Zero-downtime / expand-and-contract pattern** for breaking schema changes:
  1. **Expand**: Add new nullable columns/tables; deploy code that dual-writes or reads both old and new.
  2. **Backfill**: Migrate historical rows in bounded batches (avoid single massive table-locking `UPDATE`s).
  3. **Contract**: Enforce `NOT NULL`/constraints once backfilled, switch reads, then remove old columns in a later release after old code versions are gone.
- **Lock awareness**: Be cautious with `ALTER TABLE` locks, adding constraints/indexes on large tables (use non-blocking/concurrent index creation where supported by the database), and long-running backfill transactions.

## 4. Transactions & Consistency

- **Keep transactions short and local**: Wrap multi-step database writes that must succeed or fail together in a single ACID transaction.
- **Never hold DB transactions open across external network calls** (HTTP requests, payment gateways, email sending, third-party queues). Instead:
  - Commit local state (or an outbox record) first, then perform external calls, OR
  - Call external provider first (with idempotency), then record result locally with reconciliation for partial failures.
- Choose appropriate isolation levels (`READ COMMITTED` vs `REPEATABLE READ` / `SERIALIZABLE`) when business invariants depend on cross-row reads before writes.

## 5. Concurrency & Race-Condition Prevention

Never rely on naive `SELECT` -> check in app memory -> `UPDATE` for contended resources (balances, stock, quotas, state transitions, unique claims). Use one of:
1. **Atomic conditional update**: `UPDATE items SET stock = stock - $1 WHERE id = $2 AND stock >= $1 RETURNING ...` (check affected row count).
2. **Optimistic locking**: Include a `version` (or `updated_at`) predicate in `WHERE` and handle zero-row conflicts cleanly.
3. **Pessimistic locking**: `SELECT ... FOR UPDATE` inside a short transaction when multiple dependent rows must be locked together.
4. **Unique constraints**: Let the DB enforce single-winner guarantees (e.g., idempotency keys, one active subscription per scope) and handle conflict errors gracefully.

- **Deadlock prevention**: Whenever acquiring locks on multiple rows/tables in one transaction, always lock resources in a deterministic canonical order (e.g., sorted by primary key).
