# Map Internals Deep Dive (Go 1.26)

## Hash Table Structure

Go maps use hash tables with bucket-based collision resolution. The map header holds:

- `count` — number of entries
- `B` — log₂ of bucket count (2^B buckets total)
- `buckets` — pointer to bucket array
- `oldbuckets` — pointer to old buckets during growth

Each bucket holds 8 key-value pairs. Keys and values are stored in separate arrays within buckets to minimize padding waste.

## Green Tea GC Impact (Go 1.26)

The Green Tea garbage collector (default in Go 1.26) brings improved memory locality. For maps:

- **Less GC pause impact** during map scanning — the GC handles large maps more efficiently
- **Better cache behavior** due to improved memory layout awareness
- Maps with pointer values (`map[K]*V`) benefit most from reduced GC overhead
- For value maps (`map[K]V` with small structs), the performance difference is minimal

## Memory Growth and Capacity

- **Load factor threshold**: 6.5 entries per bucket triggers growth
- **Overflow bucket chains** also trigger growth if too long
- **Bucket count doubles**: 2^B → 2^(B+1)
- **Incremental evacuation**: Old and new buckets coexist during growth; entries move lazily
- **No `cap()` function**: Preallocation (`make(map[string]int, expectedSize)`) is worthwhile for large maps

## Preallocation

```go
// Without preallocation — multiple growths as entries are added
m := map[string]int{}

// With preallocation — allocates enough buckets upfront
m := make(map[string]int, expectedSize)
```

Preallocation avoids repeated growths. The hint is approximate — Go allocates 2^B buckets where 2^B \* 6.5 >= hint.

## Practical Patterns for Gin + sqlc

### Building Lookup Maps from sqlc Results

```go
// User lookup by ID — common for joining data across queries
func buildUserMap(users []postgres.User) map[uuid.UUID]postgres.User {
    m := make(map[uuid.UUID]postgres.User, len(users))
    for _, u := range users {
        m[u.ID] = u
    }
    return m
}

// For large structs (> 128 bytes), use pointer map
func buildOrderMap(orders []postgres.Order) map[uuid.UUID]*postgres.Order {
    m := make(map[uuid.UUID]*postgres.Order, len(orders))
    for i := range orders {
        m[orders[i].ID] = &orders[i]
    }
    return m
}
```

### Permission/Role Checking with Sets

```go
// Build permission set from sqlc query results
func buildPermissionSet(perms []postgres.Permission) map[string]struct{} {
    s := make(map[string]struct{}, len(perms))
    for _, p := range perms {
        s[p.Code] = struct{}{}
    }
    return s
}

// Use in Gin middleware
func RequirePermission(perm string) gin.HandlerFunc {
    return func(c *gin.Context) {
        perms := getPermissions(c) // from auth middleware
        if _, ok := perms[perm]; !ok {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
            return
        }
        c.Next()
    }
}
```

### Grouping Query Results

```go
// Group order items by order ID
func groupItemsByOrder(items []postgres.OrderItem) map[uuid.UUID][]postgres.OrderItem {
    m := make(map[uuid.UUID][]postgres.OrderItem, len(items)/4) // estimate
    for _, item := range items {
        m[item.OrderID] = append(m[item.OrderID], item)
    }
    return m
}
```

## Pointers vs Values

For large value types, storing pointers reduces copy overhead:

```go
// Large struct — copied on every read/write
m := map[string]BigStruct{}  // copies large struct

// Pointer — only pointer is copied
m := map[string]*BigStruct{} // copies 8-byte pointer
```

Trade-off: pointer maps add GC pressure. For small structs (< 128 bytes), value maps are typically faster.

**sqlc models guideline:** Most sqlc-generated structs (like `User`, `Order`) are > 128 bytes due to many fields. Use `map[uuid.UUID]*postgres.User` for lookup maps of these large models.

## `maps` Package (Go 1.21+)

| Function | Description |
| --- | --- |
| `Clone`, `Equal`, `EqualFunc` | Shallow copy and equality comparison |
| `Keys`, `Values`, `All` (1.23+) | Iterators over keys, values, or pairs |
| `Collect`, `Insert` (1.23+) | Build maps from iterators or insert entries |

```go
// Get all keys from a permission set
permCodes := slices.Collect(maps.Keys(permissionSet))
slices.Sort(permCodes) // sorted for consistent output
```

## Map Key Requirements

Map keys must be comparable (`==` must work). This includes:

- All numeric types, `string`, `bool`
- Pointers, channels, interfaces (compared by identity)
- Arrays of comparable types (e.g., `uuid.UUID` which is `[16]byte`)
- Structs where all fields are comparable

Slices, maps, and functions **cannot** be map keys.

### Composite Map Keys

```go
// Using uuid.UUID (which is [16]byte) as map key — works because arrays are comparable
userMap := make(map[uuid.UUID]*postgres.User)

// Composite key with struct
type VariantKey struct {
    ProductID uuid.UUID
    SKU       string
}
variantMap := make(map[VariantKey]*postgres.ProductVariant)
```
