# Payments & Business-Critical Operations

Use this guide when implementing payments, billing, subscriptions, payouts, webhooks, ledger/balance changes, order workflows, or inventory/resource reservations.

## 1. Idempotency & Duplicate Requests

- **Client-initiated mutations** (charges, refunds, payouts, transfers, order creation):
  - Require or generate an explicit idempotency key scoped by `(actor/tenant, operation, idempotency_key)`.
  - Store the idempotency record atomically (unique constraint) along with a **request payload hash** (or canonical parameter fingerprint).
  - If the same key arrives with an **identical payload**: return the stored outcome (or a safe `in_progress` / `409 Conflict` response if still executing—never execute twice).
  - If the same key arrives with a **different payload**: reject with `409` / `422` (parameter mismatch).
- Propagate idempotency keys downstream to payment providers on retries so provider-side side effects are also deduplicated.

## 2. Webhook Handling & Signature Verification

- **Verify authenticity first**:
  - Verify webhook signatures using the **raw request body bytes** (before JSON re-serialization) and constant-time comparison.
  - Validate timestamp tolerance / replay window when the provider includes a signed timestamp.
  - Reject unverified requests with `401`/`400` before parsing or mutating state.
- **Assume at-least-once & out-of-order delivery**:
  - Deduplicate incoming events using a unique constraint on `(provider, external_event_id)` before applying state changes.
  - Do not assume webhooks arrive in lifecycle order (e.g., `payment.succeeded` may arrive before `payment.created`, or `refunded` after an outdated `pending`). Guard state transitions explicitly or fetch current authoritative state from the provider when ambiguous.
- **Acknowledge fast, process safely**:
  - Avoid slow synchronous work inside webhook handlers that could trigger provider timeouts and retry storms; persist/enqueue safely or keep handler transactions fast and bounded.

## 3. Money Representation & Ledger Integrity

- **Never use floating-point numbers** for currency, tax, fees, or quantities requiring exact arithmetic. Use integer minor units (e.g., `amount_cents` + `currency` ISO code) or fixed-precision decimal types, and state rounding rules explicitly.
- **Immutable ledger / audit entries**: For balances, wallets, payouts, or credits, prefer append-only ledger entries (`debit`/`credit` with `reference_id`, `balance_after` or reconciled sum) rather than blindly overwriting a balance column without an audit trail.
- **Server-side calculation**: Always compute totals, discounts, taxes, and fees on the server from authoritative catalog/pricing data—never trust client-submitted prices or totals.

## 4. State Transitions & Reconciliation

- **Explicit state machines**:
  - Define valid states and allowed transitions explicitly (e.g., `pending -> authorized -> captured -> refunded`, `pending -> failed`).
  - Enforce transitions atomically in the database (`WHERE id = $1 AND status = $expected_from_status`) so concurrent callbacks/requests cannot apply conflicting transitions.
- **Reconciliation**:
  - Handle ambiguous or stuck states (e.g., network timeout after calling payment provider): record `unknown`/`processing` state with provider reference/idempotency key, then reconcile via webhooks or scheduled status-polling jobs against the provider as source of truth.
  - Design periodic reconciliation queries/jobs to detect mismatches between internal orders/ledgers and provider settlements.

## 5. Inventory & Resource Reservation

- Prevent overselling/double-booking under concurrency using atomic conditional updates (`available_qty >= requested_qty`), pessimistic row locks (`FOR UPDATE`), or unique constraint claims.
- Use **expiring reservations** (e.g., `reserved_until` timestamp) for multi-step checkouts, with background expiration/cleanup to release abandoned holds safely and idempotently.
- Separate `available`, `reserved`, and `committed` states/quantities clearly so failed or expired payments release holds cleanly without corrupting stock counts.

## 6. Auditability & Failure Recovery

- Record immutable audit metadata for every critical transition: `correlation_id`, `actor` (user/system/webhook), `provider_event_id`, `previous_state`, `new_state`, and timestamp.
- Never silently swallow failures during multi-step critical workflows; record failure reason/classification and provide safe idempotent retry or manual compensation paths (dead-letter queues, admin reconciliation tools).
