# Architecture

> **Usage**: Copy this template to `docs/project-context/architecture.md` in the **target project repository** when persistent architectural context helps ongoing work. Base all statements on observed code paths; never treat this file as more authoritative than the actual code.

- **Last Verified Against Commit / Date**: `<commit-sha or YYYY-MM-DD>`
- **Architectural Style**: `<e.g., modular monolith, layered MVC, vertical slices, microservices>`

## Request & Execution Flow

Trace the actual runtime path from entry to persistence:

1. **Transport / Middleware**: `<routing, rate limiting, request ID, parsing>` (`<file path>`)
2. **Authentication & Authorization**: `<token/session validation, tenant/ownership checks>` (`<file path>`)
3. **Application / Domain Logic**: `<services, use cases, invariants>` (`<file path>`)
4. **Persistence & External Calls**: `<repositories, transaction boundaries, external adapters>` (`<file path>`)
5. **Error Mapping & Response**: `<error handler, serialization>` (`<file path>`)

## Core Domain Modules

| Module | Responsibilities | Key Files | Dependencies |
| :--- | :--- | :--- | :--- |
| `<module>` | `<what it owns>` | `<paths>` | `<internal/external deps>` |

## Data Architecture & Boundaries

- **Schema & Migrations Location**: `<path/to/migrations>`
- **Transaction Strategy**: `<how transactions are opened/propagated>`
- **Tenancy / Isolation Model**: `<single-tenant vs multi-tenant scoping mechanism>`
- **Async / Event Flows**: `<queues, outbox, webhooks, scheduled jobs, if applicable>`

## Cross-Cutting Conventions

- **Validation**: `<where and how input validation is performed>`
- **Error Handling**: `<domain error types and transport status mapping>`
- **Logging & Observability**: `<logger setup, correlation ID propagation, redaction rules>`
- **Idempotency & Concurrency**: `<mechanisms used for retries, locks, or state transitions>`

## Key Architectural Decisions & Trade-Offs

- `<Decision>`: `<rationale and trade-offs observed in codebase or ADRs>`

## Assumptions & Discrepancies

- `<Note any mismatch between older docs and actual code, or unverified runtime behavior>`
