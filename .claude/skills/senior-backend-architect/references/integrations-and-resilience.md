# External Integrations & Resilience

Use this guide when integrating third-party HTTP/gRPC APIs, message brokers, webhooks, email/SMS providers, storage services, or background job workers.

## 1. Adapter Boundaries

- **Isolate vendor specifics behind internal adapters/ports**:
  - Keep third-party SDK types, HTTP paths, auth headers, and vendor error codes inside an infrastructure adapter module.
  - Map vendor payloads into internal domain DTOs at the boundary so vendor schema changes do not ripple through business logic.
- Centralize outbound client configuration (base URLs, auth credentials, TLS settings, timeouts, user-agent, default headers).

## 2. Timeouts, Retries & Backoff

- **Every outbound network call must have explicit timeouts** (connect timeout and request/total timeout). Never rely on unbounded default client timeouts.
- **Retry only when safe**:
  - Safe to retry: idempotent reads (`GET`, `HEAD`), or write operations protected by an idempotency key or natural deduplication.
  - Never blindly retry non-idempotent mutations (`POST` without idempotency key) on read timeouts—the server may have already processed the request.
- **Exponential backoff with jitter**:
  - Add randomized jitter to backoff delays to avoid thundering-herd retries during recovery.
  - Cap maximum retry attempts and total retry budget so upstream callers do not hang indefinitely.
  - Respect `Retry-After` headers on `429 Too Many Requests` and `503 Service Unavailable`.

## 3. Error Classification

Classify external failures explicitly instead of treating every error as `500`:
- **Transient / Retryable**: Network timeouts, connection resets, `429`, `502`, `503`, `504`.
- **Permanent / Non-retryable**: `400` validation errors, `401`/`403` auth/config errors, `404` missing remote resource, `422` business rule rejections.
- Map external errors to safe internal domain errors; never leak raw upstream credentials, URLs, or sensitive payloads to end users.

## 4. Handling Outages & Partial Failures

- **Fail fast when degraded**: Consider circuit breakers or bounded concurrency/bulkheads for flaky dependencies so a slow third party does not exhaust worker threads or DB connection pools.
- **Decouple non-critical side effects**:
  - Do not fail a committed core business action because an optional notification (e.g., analytics event or welcome email) failed—use background queues or the **transactional outbox pattern** when reliable eventual delivery is required.
- **Partial failure handling**: When a workflow spans local DB writes and external calls, define explicitly how partial failures are detected, surfaced, retried, or compensated.

## 5. Observability & Operational Visibility

- **Correlation IDs**: Propagate a request/correlation ID across inbound requests, internal logs, background jobs, and outbound API headers (`X-Request-ID` / trace context).
- **Structured logging**: Log integration calls with target service, operation, duration_ms, outcome/status, attempt count, and correlation ID—never log auth headers, tokens, or sensitive PII.
- **Metrics & Health**: Track outbound latency histograms, error rates by classification, retry counts, and queue depths. Expose liveness vs readiness checks (do not fail liveness checks solely because an optional third-party vendor is down).
