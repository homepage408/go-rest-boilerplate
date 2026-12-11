# Documentation, Changelog & Handover

Use this guide to keep project documentation accurate and deliver clear, evidence-backed handovers at the end of a task.

## 1. Keeping Documentation Aligned

Update documentation when changes meaningfully affect system behavior, contracts, operations, or architecture. Skip documentation updates for trivial internal edits (e.g., minor typo fixes or internal helper cleanup with no contract/config change).

When meaningful changes occur, check and update as applicable:
- **Target repo docs / README / API specs**: New or changed endpoints, request/response contracts, error codes, or behavioral guarantees.
- **Environment & config docs** (e.g., `.env.example`, deployment notes): New env vars, secrets, feature flags, external webhook URLs, or migration commands required before/after deploy.
- **`docs/plan-be/YYYY-MM-DD-<task-slug>.md`**: Mark completed checklist items, record deviations from the original plan, and note deferred items.
- **`docs/project-context/`** (if present in the target repository): Update `architecture.md`, `implementation-status.md`, or `technical-debt.md` to reflect new modules, resolved gaps, or newly introduced debt.
- **Changelog / release notes** (if the repository maintains one): Summarize what changed, why it changed, breaking changes, and migration/config steps.

## 2. What to Record for Meaningful Changes

- **What changed**: Modules, endpoints, schemas, jobs, or integrations added or modified.
- **Why it changed**: Requirement, bug root cause, or architectural rationale.
- **Key decisions**: Trade-offs made and alternatives not taken.
- **Operational requirements**: Migrations to run, backfill scripts, new env vars, or rollout order (e.g., expand-then-contract).
- **Verification**: Exact checks executed and remaining unverified paths.
- **Remaining risks / follow-up**: Known edge cases, tech debt accepted intentionally, or follow-up tasks.

## 3. End-of-Task Handover Format

Provide a concise, factual handover at the conclusion of implementation or investigation:

1. **Summary of Changes**: 2–5 bullets describing what was built, fixed, or analyzed and why.
2. **Files & Components Affected**: Exact file paths and brief description of each change (distinguish created vs modified).
3. **Verification Performed & Outcome**:
   - Exact commands run (tests, typechecks, linters, migrations, manual checks) and observed results.
   - Explicitly state what was **not** run or could **not** be verified (and why).
4. **Known Limitations, Risks & Assumptions**: Any remaining edge cases, unverified assumptions, or non-blocking debt.
5. **Required Next Steps** (if any): Migrations to apply, env vars to configure, manual smoke tests, or follow-up tickets.
