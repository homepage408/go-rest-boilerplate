# Project Onboarding & Discovery

Use this guide when entering an unfamiliar, inherited, partially implemented, or newly initialized backend repository.

## 1. Proportional Discovery

Match discovery depth to the task:
- **Focused task** (e.g., bugfix in a known module, adding an endpoint to an existing resource): Inspect only the entry point, router/controller, service, repository/query layer, relevant config, and adjacent tests. Do **not** perform a full-repo audit unnecessarily.
- **Broad or unfamiliar task** (e.g., first time in repo, cross-cutting feature, inherited partially-built system): Perform structured system discovery below.

## 2. Structured Discovery Checklist

1. **Runtime & Stack**:
   - Inspect root manifests, lockfiles, and build configs to identify language(s), runtime versions, frameworks, package managers, and task runners.
   - Check environment templates (`.env.example`, config schemas) to see required databases, caches, queues, and external services—never inspect or echo real secret values unless explicitly needed for debugging.
2. **Entry Points & Execution Flow**:
   - Locate application startup files (HTTP server, gRPC server, worker/queue consumers, cron jobs, CLI commands).
   - Trace an actual request end-to-end: `transport/middleware -> validation -> auth -> business logic -> persistence/external call -> response/error mapping`.
   - Do not assume directory names accurately reflect runtime architecture; verify imports and call sites in code.
3. **Data & State**:
   - Locate schema definitions, migrations, ORM models, or query files.
   - Check how transactions, connections, and migrations are managed.
4. **Existing Conventions & Reusable Utilities**:
   - Identify existing error types, response envelopes, logging helpers, auth middleware, validation utilities, pagination helpers, and test fixtures.
   - **Rule**: Reuse existing abstractions and patterns; never reimplement functionality that already exists in the codebase.
5. **Partially Implemented or Broken Work**:
   - Look for `TODO`/`FIXME` comments, stubbed handlers, unreferenced migrations, feature flags, or failing/skipped tests near the target area.
6. **Concerns Scan**:
   - Note obvious security, data-integrity, concurrency, or operational risks in the affected path (e.g., missing auth checks, unvalidated input, missing timeouts, non-atomic multi-step writes).

## 3. Evidence Classification

Always separate discovery findings into three explicit buckets before proposing changes:
- **Verified Facts**: Directly observed in source files, schema/migrations, config, or command output (cite file paths and symbols).
- **Reasonable Assumptions**: Inferred from conventions, naming, or partial context—flag clearly as unverified until confirmed.
- **Unknowns**: Runtime behaviors, production data states, external webhook contracts, or undocumented business rules requiring user input or further inspection.

## 4. Conditional `docs/project-context/` Documentation

Create or update `docs/project-context/` **inside the target project's repository** (never inside the skill directory) using the templates in `templates/project-context/`:

```text
docs/project-context/
├── project-overview.md
├── architecture.md
├── implementation-status.md
└── technical-debt.md
```

### When to Create or Update
- **Create/update when**:
  - Onboarding onto an inherited or poorly documented repository where multi-session backend work is expected.
  - Major architectural boundaries, data models, or feature completion status materially change.
  - The user asks for codebase understanding, architectural mapping, or handover preparation.
- **Skip when**:
  - Performing a small, localized bugfix or single-file change.
  - The repository already maintains equivalent up-to-date architecture/status documentation elsewhere (in that case, update the existing docs if appropriate instead of duplicating them).

### Rules for `docs/project-context/`
1. Ground every statement in verified evidence from the current repository; cite key file paths or modules.
2. Mark assumptions and open questions explicitly rather than guessing.
3. Describe responsibilities and data flows concisely; avoid pasting large blocks of source code.
4. Keep them synchronized when relevant architecture or status changes.
5. **Code over docs**: If `docs/project-context/` contradicts the actual code, treat the code as authoritative and fix the documentation.

## 5. Starting a Brand-New Backend Project

When initializing a new backend service from scratch:
1. Confirm constraints (language/framework preference if any, deployment model, database, expected scale/compliance) before scaffolding.
2. Start with the simplest viable structure that supports clear boundaries (transport, domain/service, data/integrations, config).
3. Establish baseline operational hygiene early: typed/validated config on startup, structured logging, health/readiness endpoints, graceful shutdown, and a runnable test setup.
4. Avoid importing speculative infrastructure (message brokers, microservices, CQRS frameworks, complex DI containers) until a concrete requirement justifies them.
