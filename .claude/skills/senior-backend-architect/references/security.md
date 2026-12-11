# Backend Security Standards

Use this guide when implementing or reviewing authentication, authorization, multi-tenancy, input validation, secrets, sensitive data handling, or public/internal endpoints.

## 1. Authentication & Authorization (Zero Trust on Frontend)

- **Enforce on the backend**: Never trust client-supplied user IDs, roles, prices, permissions, or tenant IDs without server-side verification against the authenticated session/token.
- **Deny by default**: Require authentication and explicit authorization on every route/resolver/RPC unless explicitly designated public.
- **Check permissions per operation**: Verify both coarse-grained capability (e.g., role/scope) and fine-grained resource access on every read, write, list, export, and action endpoint.

## 2. IDOR Prevention & Tenant Isolation

- **Prevent IDOR / BOLA**: Never fetch or mutate a resource solely by client-supplied `id`. Always scope queries and mutations by the authenticated actor's `user_id`, `tenant_id`, or `organization_id` (e.g., `WHERE id = $1 AND tenant_id = $2`).
- **Enforce scoping at the data-access or business-logic boundary**: Do not rely on transport middleware alone or post-query filtering in memory when queries can enforce tenant boundaries directly (or use database-level row scoping where established).
- **Consistent failure semantics**: Avoid leaking existence of unauthorized cross-tenant resources when policy requires opaque `404` vs `403`; follow the target project's established security convention consistently.
- **Nested & indirect references**: Validate ownership of all referenced foreign keys (e.g., attaching an existing `file_id`, `address_id`, or `payment_method_id` must verify it belongs to the same actor/tenant).

## 3. Passwords, Tokens, Sessions, and OAuth

- **Passwords**: Hash with a modern memory-hard/adaptive algorithm (`Argon2id`, `bcrypt`, or `scrypt`) with per-password salt; compare secrets/HMACs using constant-time comparison. Never store or log plaintext passwords.
- **JWT / Bearer Tokens**:
  - Verify signature with an explicitly allowed algorithm list (reject `alg: none` and key-confusion).
  - Validate `exp`, `nbf`, `iss`, and `aud`.
  - Keep access tokens short-lived; rotate refresh tokens on use and support server-side revocation on logout, password change, or compromise.
- **Cookie Sessions**:
  - Set `HttpOnly`, `Secure` (in HTTPS environments), and appropriate `SameSite` (`Lax` or `Strict`).
  - Regenerate session IDs upon authentication/privilege change to prevent session fixation.
  - Enforce CSRF protection for state-changing requests when using cookie-based auth.
- **OAuth / OIDC**:
  - Validate `state` (CSRF protection) and use `PKCE` where applicable.
  - Validate `redirect_uri` against an exact allowlist.
  - Verify ID token signatures/claims or fetch verified user identity from the provider's authenticated userinfo endpoint; never trust unverified email claims for automatic account linking unless verified by the provider.

## 4. Secrets & Configuration

- Load secrets from environment variables or a secret manager; never hardcode API keys, signing keys, database passwords, or private certs in source code or tests.
- Fail fast at startup if required security configuration (signing keys, webhook secrets, encryption keys) is missing or weak in non-development environments.
- Scope secrets with least privilege and support key rotation where feasible.

## 5. Input Validation, Injection Defense & Safe Errors

- **Strict schema validation**: Validate types, lengths, formats, numeric bounds, and allowed enum values at entry boundaries. Reject unknown fields or explicitly whitelist writable fields to prevent **mass assignment** (never bind raw request payloads directly to ORM models).
- **Injection prevention**:
  - **SQL**: Use parameterized queries/prepared statements or safe query builders; never concatenate user input into SQL (including `ORDER BY` column names—whitelist sort fields explicitly).
  - **Command / Path / SSRF**: Avoid shell execution with user input; canonicalize and confine file paths to allowed base directories; validate and restrict outbound user-supplied URLs (block loopback, link-local, cloud metadata IPs like `169.254.169.254`, and disallowed schemes) when fetching remote URLs.
- **Safe error responses**: Return generic, safe error messages to clients. Never expose stack traces, SQL queries, file paths, internal hostnames, or raw vendor errors in external API responses.

## 6. Logging & Data-Handling Hygiene

- **Never log sensitive data**: Redact or omit passwords, auth headers, session cookies, JWTs, refresh tokens, API keys, webhook secrets, full payment card numbers, and sensitive PII.
- Enforce rate limiting and abuse controls on sensitive endpoints (login, password reset, OTP verification, token exchange, expensive exports) where applicable.
- Audit-log security-sensitive events (auth failures, role changes, API key creation, permission denials, account recovery) with actor ID, target resource, timestamp, and correlation ID.
