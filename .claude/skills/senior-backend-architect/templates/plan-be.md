# Backend Plan: `<Task Title>`

> **Usage**: Save in the **target project repository** as `docs/plan-be/YYYY-MM-DD-<task-slug>.md` before implementing non-trivial backend work. Omit sections marked "if applicable" when irrelevant.

- **Date**: `<YYYY-MM-DD>`
- **Status**: `<Draft / Approved / In Progress / Completed>`
- **Related Context**: `<links to docs/project-context/ or relevant files>`

## 1. Goal & Scope

- **Objective**: `<clear statement of what must work when done>`
- **In Scope**: `<endpoints, jobs, schema changes, integrations>`
- **Out of Scope**: `<explicit non-goals to prevent scope creep>`

## 2. Current Implementation & Findings

- **Verified Facts**: `<existing modules, flows, reusable utilities observed in code>`
- **Gaps / Broken Behavior**: `<what is missing, partial, or inconsistent>`
- **Assumptions & Unknowns**: `<items needing confirmation>`

## 3. Proposed Design & Rationale

- `<Describe chosen approach following existing project architecture>`
- **Trade-offs & Alternatives**: `<why this design over simpler/alternative options>`

## 4. Affected Files & Components

| File / Component | Action (`Create` / `Modify` / `Delete`) | Purpose |
| :--- | :--- | :--- |
| `<path/to/file>` | `<Modify>` | `<summary of change>` |

## 5. API & Contract Changes *(if applicable)*

- `<New/changed endpoints, request/response schemas, status codes, error codes, backward-compatibility notes>`

## 6. Database Changes & Migration Strategy *(if applicable)*

- **Schema Changes**: `<tables, columns, constraints, indexes>`
- **Migration Safety & Rollback**: `<reversibility, expand-and-contract steps, backfill plan, lock impact>`

## 7. Security & Authorization Considerations

- `<AuthN requirements, role/permission checks, tenant/IDOR scoping, input validation, secret/logging hygiene>`

## 8. Transaction, Concurrency & Idempotency Considerations *(if applicable)*

- `<Transaction boundaries, locking/optimistic concurrency, idempotency keys, webhook deduplication, state transitions>`

## 9. Testing & Verification Matrix

| Risk / Behavior | Test Type | Verification Method / Case |
| :--- | :--- | :--- |
| `<core business rule>` | `<Unit>` | `<cases>` |
| `<auth / tenant isolation>` | `<Integration / API>` | `<cross-tenant negative test>` |
| `<migration / concurrency>` | `<Integration>` | `<cases>` |

## 10. Implementation Checklist

- [ ] `<Step 1: incremental, verifiable unit of work>`
- [ ] `<Step 2: ...>`
- [ ] `<Step N: run verification suite and update docs>`

## 11. Risks, Assumptions & Open Questions

- **Risks & Mitigations**: `<failure modes and safeguards>`
- **Open Questions**: `<decisions needed before or during implementation>`
