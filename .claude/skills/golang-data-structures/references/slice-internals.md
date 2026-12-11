# Slice Internals (Go 1.26)

## Memory Layout

A slice is a 24-byte header (3 machine words on 64-bit):

- **Pointer** — points to backing array (heap- or stack-allocated)
- **Length** — number of elements in use
- **Capacity** — allocated size of backing array

Assigning or passing a slice copies the 24-byte header, not the backing array. Both the original and copy point to the same underlying data—mutations are visible to both.

## Stack-Allocated Slice Backing Stores (Go 1.26)

Starting with Go 1.26, the compiler allocates the backing store for slices directly on the stack in a broader set of scenarios. This means small, short-lived slices (e.g., building a temporary list inside a function) may incur **zero heap allocations**.

**What enables stack allocation:**
- The slice does not escape the function (no return, no storing in a struct that outlives the function)
- The compiler can prove the capacity is bounded at compile time

**What defeats stack allocation:**
- Returning the slice from the function
- Storing the slice in a struct field that escapes
- Using `append` in a way that the compiler can't bound

Use `go build -gcflags="-m"` to verify escape analysis decisions.

## Capacity Growth

When `append` exceeds capacity:

- `oldCap < 256`: double capacity
- `oldCap ≥ 256`: grow ~25% (`oldCap + (oldCap + 3*256) / 4`)

### Growth Cost

Each growth is O(n) — the entire array is copied to a new location. For a slice growing from 0 to N elements one at a time, the amortized cost per append is O(1), but the total copies are roughly 2N. **Preallocation eliminates all intermediate copies:**

```go
// Known size — direct indexing (preferred for sqlc result conversion)
out := make([]UserDTO, len(users))
for i, u := range users {
    out[i] = userToDTO(u)
}

// Approximate size
out := make([]Result, 0, len(input)*2)
for _, v := range input {
    out = append(out, transform(v))
}
```

## Preallocation Patterns for Gin + sqlc

```go
// Converting sqlc query results to DTOs — always preallocate
func productsToDTO(products []postgres.Product) []ProductDTO {
    result := make([]ProductDTO, len(products))
    for i, p := range products {
        result[i] = ProductDTO{
            ID:   p.ID,
            Name: p.Name,
            Slug: p.Slug,
        }
    }
    return result
}

// Building filter slices dynamically
func buildFilters(params ListParams) []string {
    // Estimate: most queries have 2-4 filters
    filters := make([]string, 0, 4)
    if params.Status != "" {
        filters = append(filters, fmt.Sprintf("status = '%s'", params.Status))
    }
    // ...
    return filters
}

// Pre-grow before bulk append (Go 1.21+)
s = slices.Grow(s, additionalNeeded)
```

## `slices` Package (Go 1.21+, expanded through 1.23)

| Category | Key Functions |
| --- | --- |
| **Sort** | `Sort`, `SortFunc`, `SortStableFunc`, `IsSorted` |
| **Search** | `BinarySearch`, `BinarySearchFunc`, `Contains`, `Index`, `IndexFunc` |
| **Mutate** | `Insert`, `Delete`, `Replace`, `Compact`, `Reverse`, `Grow`, `Clip` |
| **Create** | `Concat` (1.22+), `Repeat` (1.23+), `Chunk` (1.23+) |
| **Compare** | `Clone`, `Equal`, `EqualFunc`, `Compare`, `DeleteFunc` |

### Useful in Gin handlers

```go
// Check if a role is allowed
allowedRoles := []string{"admin", "manager"}
if slices.Contains(allowedRoles, user.Role) { ... }

// Sort products by price
slices.SortFunc(products, func(a, b ProductDTO) int {
    return cmp.Compare(a.Price, b.Price)
})

// Chunk results for batch processing
for _, chunk := range slices.Chunk(orderItems, 100) {
    if err := processBatch(ctx, chunk); err != nil { ... }
}

// Deduplicate sorted IDs
ids = slices.Compact(slices.Sorted(slices.Values(ids)))
```

## Nil Slice vs Empty Slice in JSON

```go
// nil slice → JSON: null
var items []ProductDTO
json.Marshal(items) // "null"

// empty slice → JSON: []
items := []ProductDTO{}
json.Marshal(items) // "[]"

// Always use empty slice for API responses
items := make([]ProductDTO, 0)
// or check after query
if items == nil {
    items = []ProductDTO{}
}
```

## `copy()` vs `append()` vs `slices.Clone()`

| Operation             | Use When                         |
| --------------------- | -------------------------------- |
| `copy(dst, src)`      | Copying into pre-allocated slice |
| `append(dst, src...)` | Appending to a slice             |
| `slices.Clone(s)`     | Creating independent copy        |
| `s[:len(s):len(s)]`   | Preventing append aliasing       |
