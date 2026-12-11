# Backend Architecture & Design

Use this guide when designing new services, adding modules, refactoring existing components, or making structural decisions.

## 1. Respecting Existing Architecture

- Adopt the repository's established style (modular monolith, layered/MVC, vertical slices, hexagonal/clean architecture, serverless handlers) unless it actively blocks correctness, security, or maintainability.
- Match existing naming, folder layout, error-handling patterns, and dependency injection style.
- Do not introduce a second competing pattern in the same codebase unless migrating intentionally under an approved plan.

## 2. Separation of Concerns & Boundaries

Maintain clear responsibilities across three logical concerns (regardless of how folders are named):

1. **Delivery / Transport Layer** (HTTP controllers, gRPC handlers, GraphQL resolvers, queue consumers, CLI):
   - Parse and validate transport input (headers, path/query params, body).
   - Extract authenticated principal/tenant context.
   - Invoke application/use-case logic.
   - Map domain outcomes and errors to transport status codes and safe response payloads.
   - Keep business rules and raw database queries out of transport handlers.
2. **Application & Domain Logic**:
   - Enforce business invariants, authorization decisions, state transitions, and transaction orchestration.
   - Remain independent of HTTP frameworks, request/response objects, and vendor SDK types.
3. **Infrastructure / Adapters** (repositories, SQL/ORM queries, caches, third-party API clients, email/SMS, object storage):
   - Translate between domain models and storage/external wire formats.
   - Encapsulate query details, connection handling, timeouts, and vendor quirks.
   - Keep business decisions out of low-level data-access helpers.

## 3. Dependency Direction & Abstractions

- **Dependency direction**: Delivery and Infrastructure should depend on Application/Domain contracts, not the reverse.
- **Dependency injection**: Inject external dependencies (DB pools, clocks, ID generators, third-party clients, config) at module boundaries so components remain testable and decoupled from global mutable state.
- **Pragmatic interfaces**:
  - Introduce an interface/port when there is a real boundary need: isolating third-party vendors, swapping implementations (e.g., storage/payment providers), or decoupling heavy infrastructure for unit tests.
  - Avoid creating `IFooService` + `FooServiceImpl` boilerplate for every internal class with a single implementation and no boundary benefit.
- **Avoid overengineering**: Prefer clear, cohesive modules and explicit function calls over premature event buses, generic repository frameworks, deep inheritance hierarchies, or speculative microservices.

## 4. API & Contract Design

- Design explicit request/response schemas; avoid exposing internal database entities directly over public APIs.
- Keep contracts backward-compatible for existing clients (additive changes preferred; version or deprecate intentionally for breaking changes).
- Use consistent error envelopes with machine-readable error codes and safe human-readable messages.
- Validate boundary invariants early (types, ranges, enums, lengths, formats) and enforce business-state invariants inside the domain/application layer.

## 5. Evaluating & Communicating Trade-Offs

For non-trivial architectural choices, explicitly document or explain:
- **Options considered** (including the simplest viable option).
- **Trade-offs** across consistency, latency, operational complexity, coupling, and cost.
- **Reversibility**: How hard it is to change later (e.g., public API contract or DB schema vs internal helper).
- **Risks & mitigations**: Failure modes, migration hazards, or scaling bottlenecks.
