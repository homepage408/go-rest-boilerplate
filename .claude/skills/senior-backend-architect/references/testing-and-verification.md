# Testing & Verification Standards

Use this guide to design a risk-based verification plan, write meaningful backend tests, execute checks accurately, and report truthful results.

## 1. Risk-Based Testing Strategy

Prioritize test coverage by failure impact rather than chasing arbitrary coverage percentages:

| Layer / Risk Area | What to Verify |
| :--- | :--- |
| **Unit tests** | Pure domain logic, pricing/rounding rules, state machine transitions, permission predicates, validation edge cases, error mapping. |
| **Integration tests** | Real query behavior, repository filters, transaction commit/rollback, constraints, serialization, and adapter mapping against test DB/stubs. |
| **API / Contract tests** | Request validation (`400`/`422`), status codes, response shapes, pagination cursors/limits, error envelopes, backward compatibility. |
| **Authorization & Tenant Isolation** | Unauthenticated access (`401`), insufficient role (`403`), **cross-tenant / IDOR negative tests** (User A accessing/mutating User B's or Tenant B's resource fails cleanly). |
| **Database & Migration tests** | Migrations apply cleanly on empty and populated schemas, constraints reject invalid states, rollback/down migrations work if supported. |
| **Concurrency, Idempotency & Failure paths** | Concurrent claims/updates (race condition protection), duplicate request/webhook replay with same & mismatched payloads, invalid webhook signatures, upstream timeouts/5xx handling. |

## 2. Testing Discipline

- **Follow the repository's existing test runner, fixtures, and conventions** (do not introduce a new test framework unless none exists or the user requests it).
- **Test negative paths and boundaries**, not just happy paths: invalid inputs, missing records, boundary values (`0`, negative amounts, empty lists, max page size), expired tokens, duplicate submissions.
- **Avoid brittle mocks**: Mock external third-party HTTP/SDK boundaries, not your own database queries or business logic when integration testing is feasible in the project.
- **Keep tests deterministic**: Inject clocks/IDs or freeze time in tests; avoid arbitrary `sleep()` delays and shared mutable global state across tests.

## 3. Execution & Truthful Reporting

1. **Discover existing checks first**: Check `package.json`, `Makefile`, `pyproject.toml`, `go.mod`, `Cargo.toml`, CI workflows, etc. for test, lint, typecheck, and migration commands.
2. **Run checks after final edits**: Whenever code or config is modified, execute the relevant suite(s) (and broader regression/typecheck/lint checks if fast and available).
3. **Never fabricate or extrapolate verification**:
   - Do **not** claim "all tests pass" if only a filtered subset ran, if tests were skipped, or if integration tests could not run due to missing local services (e.g., no Postgres/Redis running).
   - Report the **exact commands executed**, their **scope**, and **observed results** (passed/failed/skipped counts or errors).
   - Explicitly list anything that **could not be verified** (e.g., live third-party webhook delivery, production migration locks) and why.
