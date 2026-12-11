# Technical Debt & Risks

> **Usage**: Copy this template to `docs/project-context/technical-debt.md` in the **target project repository** to track concrete backend risks discovered during onboarding or feature work. Only log verified issues or clearly labeled suspected risks.

- **Last Verified Against Commit / Date**: `<commit-sha or YYYY-MM-DD>`

## Active Risks & Debt Register

| ID | Category | Severity | Location | Description & Impact | Recommended Mitigation | Status |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `TD-01` | `<Security / Data / Concurrency / Resilience / Architecture / Tests>` | `<Critical / High / Medium / Low>` | `<file:symbol>` | `<concrete issue & failure mode>` | `<incremental fix>` | `<Open / Planned / Mitigated>` |

## Categories to Watch During Discovery

- **Security & Authorization**: Missing auth checks, IDOR/cross-tenant gaps, unvalidated input, secret leakage in logs.
- **Data Integrity & Concurrency**: Non-atomic read-modify-write, missing constraints/indexes, transactions held across network calls.
- **Reliability & Integrations**: Missing outbound timeouts, unsafe retries without idempotency, unverified webhooks.
- **Testing & Operability**: Critical paths lacking automated tests, missing health checks, silent error swallowing.

## Intentionally Deferred Items

- `<Item>`: `<why deferred, conditions under which it must be revisited>`
