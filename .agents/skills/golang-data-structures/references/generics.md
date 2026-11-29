# Writing Generic Data Structures (Go 1.18+, enhanced in Go 1.26)

## Type Constraints

Use the tightest constraint that satisfies your needs:

| Constraint | What It Allows | Use For |
| --- | --- | --- |
| `any` | All types | Containers that only store/retrieve |
| `comparable` | Types supporting `==` and `!=` | Map keys, set membership, dedup |
| `cmp.Ordered` | Numeric types + `string` | Sorting, min/max, binary search |
| Custom interface | Domain-specific operations | Specialized containers |

### Custom Constraints

```go
// Union constraint — restrict to specific types
type Number interface {
    ~int | ~int64 | ~float64
}

// Method constraint — require specific behavior
type Stringer interface {
    comparable
    String() string
}
```

The `~` prefix includes all types whose underlying type matches (e.g., `~int` matches `type UserID int`).

## Self-Referential Generic Constraints (Go 1.26)

Go 1.26 lifts the restriction on self-referential generic type constraints:

```go
// Now valid in Go 1.26 — was forbidden before
type Addable[A Addable[A]] interface {
    Add(A) A
}

// Use case: domain money type with type-safe arithmetic
type Money struct {
    Amount   int64
    Currency string
}

func (m Money) Add(other Money) Money {
    if m.Currency != other.Currency {
        panic("currency mismatch")
    }
    return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}
}

// Generic sum function using self-referential constraint
func Sum[T Addable[T]](items []T) T {
    var total T
    for _, item := range items {
        total = total.Add(item)
    }
    return total
}

// Tree node with self-referential constraint
type TreeNode[T TreeNode[T]] interface {
    Children() []T
}
```

## Generic Set Example

```go
type Set[T comparable] map[T]struct{}

func NewSet[T comparable](vals ...T) Set[T] {
    s := make(Set[T], len(vals))
    for _, v := range vals {
        s[v] = struct{}{}
    }
    return s
}

func (s Set[T]) Add(v T)             { s[v] = struct{}{} }
func (s Set[T]) Remove(v T)          { delete(s, v) }
func (s Set[T]) Contains(v T) bool   { _, ok := s[v]; return ok }
func (s Set[T]) Len() int            { return len(s) }

func (s Set[T]) Union(other Set[T]) Set[T] {
    result := NewSet[T]()
    for v := range s {
        result.Add(v)
    }
    for v := range other {
        result.Add(v)
    }
    return result
}
```

### Practical Use in a Gin + sqlc Project

```go
// Permission checking with generic set
type PermissionSet = Set[string]

func buildPermissions(perms []postgres.Permission) PermissionSet {
    s := NewSet[string]()
    for _, p := range perms {
        s.Add(p.Code)
    }
    return s
}

// UUID set for batch operations
type UUIDSet = Set[uuid.UUID]

func extractUniqueIDs(items []postgres.OrderItem) UUIDSet {
    s := NewSet[uuid.UUID]()
    for _, item := range items {
        s.Add(item.VariantID)
    }
    return s
}
```

## Generic Response Wrapper

```go
// Already used in this project's response package
type SuccessResponse[T any] struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
    Data    T      `json:"data,omitempty"`
}

// Paginated list response
type PaginatedResponse[T any] struct {
    Success bool  `json:"success"`
    Items   []T   `json:"items"`
    Total   int64 `json:"total"`
    Page    int   `json:"page"`
    PerPage int   `json:"per_page"`
}

func NewPaginated[T any](items []T, total int64, page, perPage int) PaginatedResponse[T] {
    if items == nil {
        items = []T{}
    }
    return PaginatedResponse[T]{
        Success: true,
        Items:   items,
        Total:   total,
        Page:    page,
        PerPage: perPage,
    }
}
```

## Generic Sorted Slice

```go
func InsertSorted[T cmp.Ordered](s []T, v T) []T {
    i, _ := slices.BinarySearch(s, v)
    return slices.Insert(s, i, v)
}
```

## Generic Mapper/Filter (Useful for sqlc → DTO conversion)

```go
// Map transforms a slice of one type to another
func Map[T, U any](s []T, fn func(T) U) []U {
    result := make([]U, len(s))
    for i, v := range s {
        result[i] = fn(v)
    }
    return result
}

// Filter returns elements that match the predicate
func Filter[T any](s []T, fn func(T) bool) []T {
    result := make([]T, 0, len(s)/2) // estimate half match
    for _, v := range s {
        if fn(v) {
            result = append(result, v)
        }
    }
    return result
}

// Usage: convert sqlc models to DTOs
users := Map(sqlcUsers, func(u postgres.User) UserDTO {
    return UserDTO{ID: u.ID, Email: u.Email, Name: u.FullName}
})

// Filter active products
active := Filter(products, func(p postgres.Product) bool {
    return p.Status == "active" && !p.DeletedAt.Valid
})
```

## Constraint Composition

Combine multiple constraints with embedded interfaces:

```go
type OrderedStringer interface {
    cmp.Ordered
    fmt.Stringer
}
```

## When NOT to Use Generics

- **Single concrete type** — generics add complexity for no benefit
- **`any` constraint with type switches** — you're just reimplementing `interface{}` with extra syntax
- **Two or fewer instantiations** — the abstraction overhead isn't justified
- **Complex type relationships** — Go's type system doesn't support higher-kinded types; if the constraints become convoluted, use interfaces instead

Generics shine for data structures (containers, sets, trees), algorithms (sort, search, transform), response wrappers, and utility functions (min, max, clamp) where the logic is identical across types.
