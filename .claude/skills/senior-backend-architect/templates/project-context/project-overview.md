# Project Overview

> **Usage**: Copy this template to `docs/project-context/project-overview.md` in the **target project repository** when persistent context is helpful. Replace placeholders strictly with verified facts from the codebase, and mark assumptions/unknowns explicitly.

- **Last Verified Against Commit / Date**: `<commit-sha or YYYY-MM-DD>`
- **Primary Purpose**: `<1-2 sentence summary of what the backend service(s) do>`

## Tech Stack (Verified)

| Layer | Technology / Version | Evidence (File Path) |
| :--- | :--- | :--- |
| Language & Runtime | `<e.g., language + version>` | `<manifest / lockfile>` |
| Framework / Transport | `<e.g., web/RPC framework>` | `<entry point / manifest>` |
| Primary Database | `<e.g., RDBMS / NoSQL>` | `<config / migrations>` |
| Cache / Queue / Search | `<if applicable>` | `<config / client>` |
| Testing & Tooling | `<test runner, linter, typechecker>` | `<config / CI workflow>` |

## Entry Points & Runtime Processes

| Process | Entry Point | Purpose |
| :--- | :--- | :--- |
| `<e.g., API Server>` | `<path/to/main>` | `<serves HTTP/gRPC traffic>` |
| `<e.g., Background Worker>` | `<path/to/worker>` | `<processes async jobs/webhooks>` |

## Key Directories

- `<dir/>`: `<responsibility observed in code>`
- `<dir/>`: `<responsibility observed in code>`

## External Dependencies & Integrations

| Service / Provider | Purpose | Adapter Location |
| :--- | :--- | :--- |
| `<provider>` | `<auth / payments / email / storage>` | `<path/to/adapter>` |

## Configuration & Local Verification Commands

- **Required env vars / secrets**: `<reference .env.example or config schema path—never include secret values>`
- **Run locally**: `<exact command>`
- **Run tests / lint / typecheck**: `<exact commands>`

## Assumptions & Open Questions

- **Assumptions**: `<list inferred behavior not yet confirmed>`
- **Open Questions**: `<list unknowns requiring investigation or owner input>`
