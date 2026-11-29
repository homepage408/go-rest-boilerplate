---
name: golang-data-structures
description: "Go 1.26 data structures for a Gin + sqlc + pgx REST API — slices, maps, generics, container/, strings.Builder, pointers (weak.Pointer), copy semantics, plus Gin-specific patterns (gin.H, ShouldBind, context passing) and sqlc-generated struct handling (pgtype nullables, DBTX interface). Use when choosing or optimizing data structures, working with sqlc models/params, binding Gin request/response types, or questioning slice/map/pointer internals."
user-invocable: true
license: MIT
compatibility: Go 1.26, Gin v1, sqlc v2 with pgx/v5
metadata:
  author: homepage408
  version: "2.0.0"
paths:
  - "**/*.go"
---

**Persona:** You are a Go 1.26 engineer building REST APIs with Gin, sqlc, and pgx/v5. You choose the right data structure by reasoning about memory layout, allocation cost, access patterns, and how data flows through the handler → usecase → repository layers.

# Go 1.26 Data Structures — Gin + sqlc REST API

Built-in and standard library data structures, tailored for a Gin + sqlc + pgx/v5 project on Go 1.26.

## Best Practices Summary

1. **Preallocate slices and maps** with `make(T, 0, n)` / `make(map[K]V, n)` when size is known — avoids repeated growth copies and rehashing
2. **Use `new(expr)` (Go 1.26+)** for inline pointer initialization — eliminates temporary variables for optional fields in DTOs and sqlc params
3. **Arrays** SHOULD be preferred over slices only for fixed, compile-time-known sizes (hash digests, UUIDs as `[16]byte`)
4. **NEVER rely on slice capacity growth timing** — the growth algorithm changed between Go versions; your code MUST NOT depend on when a new backing array is allocated
5. **Stack-allocated slices (Go 1.26+)** — the compiler now allocates slice backing stores on the stack in more cases; avoid defeating this by leaking slice references unnecessarily
6. **Use `container/heap`** for priority queues, **`container/list`** only when frequent middle insertions are needed, **`container/ring`** for fixed-size circular buffers
7. **`strings.Builder`** MUST be preferred for building strings; **`bytes.Buffer`** MUST be preferred for bidirectional I/O
8. Generic data structures SHOULD use the **tightest constraint** possible — `comparable` for keys, `cmp.Ordered` for sorting
9. **`unsafe.Pointer`** MUST only follow the 6 valid conversion patterns from the Go spec — NEVER store in a `uintptr` variable across statements
10. **`weak.Pointer[T]`** (Go 1.24+) SHOULD be used for caches and canonicalization maps to allow GC to reclaim entries; pair with `runtime.AddCleanup` (Go 1.24+)

## Go 1.25 & 1.26 Changes Affecting Data Structures

| Feature | Version | Impact |
| --- | --- | --- |
| `new(expr)` — initialize pointer inline | Go 1.26 | Simplifies sqlc param construction & DTO building |
| Self-referential generic constraints | Go 1.26 | Enables recursive generic types (e.g., tree nodes) |
| Green Tea GC (default) | Go 1.26 | Improved memory locality; less GC pause impact on maps/slices |
| Stack-allocated slice backing stores | Go 1.26 | Small slices stay on stack more often; reduces heap pressure |
| `bytes.Buffer.Peek` | Go 1.26 | Read buffer contents without advancing reader state |
| `errors.AsType[T]` | Go 1.26 | Type-safe error unwrapping for custom error types |
| Container-aware `GOMAXPROCS` | Go 1.25 | Runtime auto-tunes to cgroup limits in Docker/K8s |
| `encoding/json/v2` (experimental) | Go 1.25 | Opt-in via `GOEXPERIMENT=jsonv2`; potential Gin integration |
| `go.mod` `ignore` directive | Go 1.25 | Exclude directories from package patterns |

### `new(expr)` — Practical Impact (Go 1.26)

```go
// Before Go 1.26 — temporary variable needed
name := "John"
p := &name

// Go 1.26 — inline initialization
p := new("John")

// Useful for sqlc nullable params (pgtype)
params := postgres.CreateUserParams{
    FullName: "John Doe",
    Phone:    pgtype.Text{String: "08123456", Valid: true},
}

// Useful for optional DTO fields
type UpdateProfileRequest struct {
    Name  *string `json:"name"`
    Phone *string `json:"phone"`
}
// Go 1.26: construct directly
req := UpdateProfileRequest{
    Name: new("John"),
}
```

## Gin-Specific Data Structure Patterns

### Request Binding → DTO Structs

Gin uses `ShouldBindJSON` / `ShouldBindQuery` to populate DTO structs. Design DTOs with proper tags:

```go
// Request DTO — use pointer fields for optional/nullable values
type RegisterUser struct {
    Name     string `json:"name" binding:"required,min=3,max=100"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=8"`
}

// Response DTO — generic success wrapper
type SuccessResponse[T any] struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
    Data    T      `json:"data,omitempty"`
}

// List response — always preallocate the slice
type ListResponse[T any] struct {
    Success bool  `json:"success"`
    Items   []T   `json:"items"`
    Total   int64 `json:"total"`
}

func NewListResponse[T any](items []T, total int64) ListResponse[T] {
    if items == nil {
        items = []T{} // ensures JSON [] not null
    }
    return ListResponse[T]{Success: true, Items: items, Total: total}
}
```

### `gin.H` vs Typed Structs

```go
// gin.H is map[string]any — convenient for one-off responses
c.JSON(http.StatusOK, gin.H{"message": "ok"})

// Typed structs for structured responses — preferred for consistency
c.JSON(http.StatusOK, SuccessResponse[UserDTO]{
    Success: true,
    Message: "User created",
    Data:    userDTO,
})
```

**Rule:** Use `gin.H` only for health checks and simple messages. Use typed structs for all API responses to get compile-time safety.

### Context Passing: `*gin.Context` vs `context.Context`

```go
// Handler layer — receives *gin.Context
func (h *AuthHandler) Register(c *gin.Context) {
    var req dto.RegisterUser
    if err := c.ShouldBindJSON(&req); err != nil { ... }

    // Pass c (which implements context.Context) to usecase
    result, err := h.usecase.Register(c, req)
    ...
}

// Usecase layer — accepts context.Context (not *gin.Context)
func (u *AuthUsecase) Register(ctx context.Context, params dto.RegisterUser) error {
    // ctx carries request deadline/cancellation from Gin
    ...
}

// Repository layer — accepts context.Context, passes to sqlc queries
func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (db.GetUserByEmailRow, error) {
    return r.Queries.GetUserByEmail(ctx, email)
}
```

**Rule:** Only the HTTP handler layer touches `*gin.Context`. Usecase and repository layers accept `context.Context`.

## sqlc-Generated Struct Patterns

### Model Structs & Nullable Types

sqlc generates structs using `pgtype` for nullable PostgreSQL columns:

```go
// sqlc-generated model (DO NOT EDIT)
type User struct {
    ID              uuid.UUID          `json:"id"`
    Email           string             `json:"email"`
    PasswordHash    string             `json:"password_hash"`
    FullName        string             `json:"full_name"`
    Phone           pgtype.Text        `json:"phone"`       // nullable → pgtype.Text
    Status          string             `json:"status"`
    EmailVerifiedAt pgtype.Timestamptz `json:"email_verified_at"` // nullable
    DeletedAt       pgtype.Timestamptz `json:"deleted_at"`        // nullable
    CreatedAt       time.Time          `json:"created_at"`
    UpdatedAt       time.Time          `json:"updated_at"`
}
```

### Converting Between sqlc Models and DTOs

```go
// sqlc model → DTO (repository/usecase boundary)
func UserToDTO(u postgres.GetUserByEmailRow) UserDTO {
    dto := UserDTO{
        ID:    u.ID,
        Email: u.Email,
        Name:  u.FullName,
    }
    if u.Phone.Valid {
        dto.Phone = &u.Phone.String
    }
    return dto
}

// Batch conversion — preallocate the output slice
func UsersToDTO(users []postgres.User) []UserDTO {
    result := make([]UserDTO, len(users))
    for i, u := range users {
        result[i] = UserToDTO(u)
    }
    return result
}
```

### pgtype Nullable Construction

```go
// Constructing pgtype values for sqlc params
phone := pgtype.Text{String: "08123456", Valid: true}
phoneNull := pgtype.Text{Valid: false}  // SQL NULL

ts := pgtype.Timestamptz{Time: time.Now(), Valid: true}
tsNull := pgtype.Timestamptz{Valid: false}

optUUID := pgtype.UUID{Bytes: id, Valid: true}
optUUIDNull := pgtype.UUID{Valid: false}
```

### DBTX Interface & Transactions

```go
// sqlc generates this interface — both *pgxpool.Pool and pgx.Tx satisfy it
type DBTX interface {
    Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
    Query(context.Context, string, ...interface{}) (pgx.Rows, error)
    QueryRow(context.Context, string, ...interface{}) pgx.Row
}

// Transaction pattern with sqlc
func (u *OrderUsecase) PlaceOrder(ctx context.Context, params PlaceOrderParams) error {
    tx, err := u.pool.Begin(ctx)
    if err != nil {
        return fmt.Errorf("begin tx: %w", err)
    }
    defer tx.Rollback(ctx)

    qtx := u.queries.WithTx(tx)
    // use qtx for all operations within the transaction
    ...
    return tx.Commit(ctx)
}
```

## Slice Internals

A slice is a 3-word header: pointer, length, capacity. Multiple slices can share a backing array.

### Capacity Growth

- < 256 elements: capacity doubles
- ≥ 256 elements: grows by ~25% (`newcap += (newcap + 3*256) / 4`)
- Each growth copies the entire backing array — O(n)
- **Go 1.26:** The compiler allocates slice backing stores on the stack in more scenarios, reducing heap allocations for small/short-lived slices

### Preallocation

```go
// Exact size known
users := make([]User, 0, len(ids))

// Approximate size known
results := make([]Result, 0, estimatedCount)

// Pre-grow before bulk append (Go 1.21+)
s = slices.Grow(s, additionalNeeded)

// sqlc query results — preallocate when you know the count
items, err := queries.ListProducts(ctx, ListProductsParams{Limit: 20})
// items is already a properly-sized slice from sqlc
```

### `slices` Package (Go 1.21+)

Key functions: `Sort`/`SortFunc`, `BinarySearch`, `Contains`, `Compact`, `Grow`, `Concat` (1.22+), `Repeat`/`Chunk` (1.23+).

**[Slice Internals Deep Dive](./references/slice-internals.md)** — Full `slices` package reference, growth mechanics, stack allocation (Go 1.26), and backing array aliasing.

## Map Internals

Maps are hash tables with 8-entry buckets and overflow chains. They are reference types.

### Preallocation

```go
m := make(map[string]*User, len(users)) // avoids rehashing during population

// Building a lookup map from sqlc results
func buildUserMap(users []postgres.User) map[uuid.UUID]postgres.User {
    m := make(map[uuid.UUID]postgres.User, len(users))
    for _, u := range users {
        m[u.ID] = u
    }
    return m
}
```

### `maps` Package (Go 1.21+)

| Function          | Purpose                      |
| ----------------- | ---------------------------- |
| `Collect` (1.23+) | Build map from iterator      |
| `Insert` (1.23+)  | Insert entries from iterator |
| `All` (1.23+)     | Iterator over all entries    |
| `Keys`, `Values`  | Iterators over keys/values   |

**[Map Internals Deep Dive](./references/map-internals.md)** — Bucket structure, overflow chains, growth mechanics, Green Tea GC impact, and map performance vs alternatives.

## Arrays

Fixed-size, value types. Copied entirely on assignment:

```go
type Digest [32]byte           // fixed-size, value type
var grid [3][3]int             // multi-dimensional
cache := map[[2]int]Result{}   // arrays are comparable — usable as map keys
```

Prefer slices for everything else — arrays cannot grow and pass by value.

## container/ Standard Library

| Package | Data Structure | Best For |
| --- | --- | --- |
| `container/list` | Doubly-linked list | LRU caches, frequent middle insertion/removal |
| `container/heap` | Min-heap (priority queue) | Top-K, scheduling, Dijkstra |
| `container/ring` | Circular buffer | Rolling windows, round-robin |
| `bufio` | Buffered reader/writer/scanner | Efficient I/O with small reads/writes |

Container types use `any` (no type safety) — consider generic wrappers. **[Container Patterns, bufio, and Examples](./references/containers.md)**

## strings.Builder vs bytes.Buffer

Use `strings.Builder` for pure string concatenation (avoids copy on `String()`), `bytes.Buffer` when you need `io.Reader` or byte manipulation. Both support `Grow(n)`. **Go 1.26:** `bytes.Buffer` gains `Peek` method for reading without advancing. **[Details and comparison](./references/containers.md)**

## Generic Collections (Go 1.18+, enhanced in 1.26)

Use the tightest constraint possible. `comparable` for map keys, `cmp.Ordered` for sorting, custom interfaces for domain-specific ordering.

```go
type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T)          { s[v] = struct{}{} }
func (s Set[T]) Contains(v T) bool { _, ok := s[v]; return ok }
```

### Self-Referential Constraints (Go 1.26+)

```go
// Now valid in Go 1.26 — was previously forbidden
type Addable[A Addable[A]] interface {
    Add(A) A
}

// Useful for domain-specific numeric types
type Money struct { amount int64; currency string }
func (m Money) Add(other Money) Money { ... }
```

**[Writing Generic Data Structures](./references/generics.md)** — Constraints, generic sets, recursive types (1.26), and when NOT to use generics.

## Pointer Types

| Type | Use Case | Zero Value |
| --- | --- | --- |
| `*T` | Normal indirection, mutation, optional values | `nil` |
| `unsafe.Pointer` | FFI, low-level memory layout (6 spec patterns only) | `nil` |
| `weak.Pointer[T]` (1.24+) | Caches, canonicalization, weak references | N/A |

**[Pointer Types Deep Dive](./references/pointers.md)** — `unsafe.Pointer` patterns, `weak.Pointer[T]`, `runtime.AddCleanup`, and `new(expr)` in Go 1.26.

## Copy Semantics Quick Reference

| Type | Copy Behavior | Independence |
| --- | --- | --- |
| `int`, `float`, `bool`, `string` | Value (deep copy) | Fully independent |
| `array`, `struct` | Value (deep copy) | Fully independent |
| `slice` | Header copied, backing array shared | Use `slices.Clone` |
| `map` | Reference copied | Use `maps.Clone` |
| `channel` | Reference copied | Same channel |
| `*T` (pointer) | Address copied | Same underlying value |
| `interface` | Value copied (type + value pair) | Depends on held type |
| `pgtype.Text`, `pgtype.UUID` | Value (struct copy) | Fully independent |
| `uuid.UUID` (`[16]byte`) | Value (array copy) | Fully independent |

## Common Mistakes in Gin + sqlc Projects

| Mistake | Fix |
| --- | --- |
| Growing a slice in a loop without preallocation | Use `make([]T, 0, n)` or `slices.Grow` — each growth copies the entire backing array |
| Returning `nil` slice in JSON response (`null` instead of `[]`) | Initialize with `[]T{}` or check nil before returning |
| Using `gin.H` for all responses | Use typed structs (`SuccessResponse[T]`) for compile-time safety |
| Passing `*gin.Context` to usecase/repository layers | Pass `context.Context` — only handlers should know about Gin |
| Ignoring `pgtype.Valid` field on nullable columns | Always check `.Valid` before using `.String`/`.Time`/etc. |
| Large struct values in maps (copying overhead) | Use `map[K]*V` for large value types (sqlc models > 128 bytes) |
| `bytes.Buffer` for pure string building | `strings.Builder` avoids the copy on `String()` |
| `unsafe.Pointer` stored as `uintptr` across statements | GC can move the object — use `unsafe.Add` (Go 1.17+) instead |
| Not preallocating when converting sqlc results to DTOs | Use `make([]DTO, len(models))` with indexed assignment |
| Creating temporary variable for pointer fields | Use `new(expr)` in Go 1.26 |

## References

- [Go 1.26 Release Notes](https://go.dev/doc/go1.26)
- [Go 1.25 Release Notes](https://go.dev/doc/go1.25)
- [Go Data Structures (Russ Cox)](https://research.swtch.com/godata)
- [The Go Memory Model](https://go.dev/ref/mem)
- [Effective Go](https://go.dev/doc/effective_go)
- [Gin Web Framework](https://gin-gonic.com/docs/)
- [sqlc Documentation](https://docs.sqlc.dev/)
- [pgx/v5 Documentation](https://pkg.go.dev/github.com/jackc/pgx/v5)
