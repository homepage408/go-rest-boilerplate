# Container Packages and String Builders (Go 1.26)

## container/list — Doubly-Linked List

A general-purpose doubly-linked list. Elements hold `any` values (no type safety).

### Time Complexity

| Operation | Complexity | Notes |
| --- | --- | --- |
| **Insert at front/back** | O(1) | `PushFront()`, `PushBack()` |
| **Remove front/back** | O(1) | `l.Remove(l.Front())`, `l.Remove(l.Back())` |
| **Insert at arbitrary position** | O(1) | If you have the element reference (`*Element`) |
| **Remove at arbitrary position** | O(1) | If you have the element reference |
| **Access by index** | O(n) | Must walk the chain — no random access |
| **Search for value** | O(n) | Linear scan required |

### When to Use

- LRU cache implementations (O(1) move-to-front)
- Ordered collections with frequent insertion/removal at arbitrary positions
- When you need stable iterators that survive insertions

### When NOT to Use

Slices outperform linked lists for most use cases due to cache locality. If you only append/remove from the ends, use a slice or a deque. Also avoid if you need O(1) random access by index.

### Use Cases in a REST API

- **LRU cache** for frequently accessed data (rate limiting, session cache)
- **Request queue** with priority reordering
- **Middleware chain** management (though Gin handles this internally)

### Generic Wrapper Example

```go
// Type-safe linked list wrapper
type TypedList[T any] struct {
    list *list.List
}

func NewTypedList[T any]() *TypedList[T] {
    return &TypedList[T]{list: list.New()}
}

func (l *TypedList[T]) PushBack(v T) *list.Element {
    return l.list.PushBack(v)
}

func (l *TypedList[T]) Front() (T, bool) {
    if e := l.list.Front(); e != nil {
        return e.Value.(T), true
    }
    var zero T
    return zero, false
}
```

## container/heap — Priority Queue

An interface-based min-heap. You provide a type implementing `heap.Interface` (which embeds `sort.Interface` plus `Push`/`Pop`).

### Time Complexity

| Operation | Complexity | Notes |
| --- | --- | --- |
| **heap.Push** | O(log n) | Appends and bubbles up |
| **heap.Pop** | O(log n) | Removes root, moves last to root, bubbles down |
| **heap.Init** | O(n) | Builds heap from unsorted slice in linear time |
| **heap.Fix** | O(log n) | Re-heapifies after priority change |
| **Peek (access root)** | O(1) | Direct access to `pq[0]` |

### Use Cases in a REST API

- **Task scheduling** — process background jobs by priority
- **Rate limiting** — track request timestamps with min-heap for sliding window
- **Top-K queries** — when sqlc results need in-memory ranking

```go
// Priority queue for background job processing
type Job struct {
    ID       uuid.UUID
    Priority int
    Payload  []byte
}

type JobQueue []Job

func (q JobQueue) Len() int            { return len(q) }
func (q JobQueue) Less(i, j int) bool  { return q[i].Priority > q[j].Priority }
func (q JobQueue) Swap(i, j int)       { q[i], q[j] = q[j], q[i] }
func (q *JobQueue) Push(x any)         { *q = append(*q, x.(Job)) }
func (q *JobQueue) Pop() any {
    old := *q
    n := len(old)
    job := old[n-1]
    *q = old[:n-1]
    return job
}
```

## container/ring — Circular Buffer

A fixed-size circular linked list. Useful for rolling windows and round-robin scheduling.

```go
// Rolling average of last 5 response times
r := ring.New(5)
for _, v := range responseTimes {
    r.Value = v
    r = r.Next()
}

sum := 0.0
r.Do(func(v any) {
    if v != nil {
        sum += v.(float64)
    }
})
avg := sum / float64(r.Len())
```

### Use Cases in a REST API

- **Rolling metrics** — track last N request durations for health endpoints
- **Round-robin load balancing** — distribute requests across backend services
- **Circuit breaker** — track last N error/success outcomes

## bufio — Buffered I/O

`bufio` wraps `io.Reader` and `io.Writer` with an internal buffer, reducing system call overhead for frequent small reads/writes. Use `NewReader()` / `NewWriter()` for default 4096-byte buffers.

**bufio.Scanner:** Convenient line-by-line reading with `scanner.Scan()` and `scanner.Text()`. Default max token size is 64 KB; call `scanner.Buffer()` to increase for larger lines.

### Practical Use: CSV/Bulk Import Endpoints

```go
// Gin handler for bulk CSV import
func (h *ImportHandler) BulkImport(c *gin.Context) {
    file, _, err := c.Request.FormFile("file")
    if err != nil { ... }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    items := make([]CreateProductParams, 0, 100)
    for scanner.Scan() {
        item := parseLine(scanner.Text())
        items = append(items, item)
    }
    if err := scanner.Err(); err != nil { ... }
    // process items...
}
```

## strings.Builder vs bytes.Buffer

**strings.Builder:** Optimized for building strings by concatenating parts — `String()` returns the accumulated string without copying. `Reset()` discards the buffer.

**bytes.Buffer:** Implements both `io.Reader` and `io.Writer`. Use for I/O operations, encoding/decoding, or when you need both read and write. `Reset()` reuses the allocated memory. **Go 1.26 adds `Peek` method** — read buffer contents without advancing the reader state.

**Choose Builder for string concatenation, Buffer for I/O operations or buffer reuse in pools.**

### Practical Examples

```go
// Building dynamic SQL (for cases where sqlc can't handle it)
var b strings.Builder
b.Grow(256)
b.WriteString("SELECT * FROM products WHERE 1=1")
if params.Status != "" {
    b.WriteString(" AND status = $1")
}
query := b.String()

// Building a CSV export response in a Gin handler
func (h *ExportHandler) ExportCSV(c *gin.Context) {
    var buf bytes.Buffer
    buf.Grow(4096)
    writer := csv.NewWriter(&buf)
    // write rows...
    writer.Flush()

    c.Header("Content-Type", "text/csv")
    c.Header("Content-Disposition", "attachment; filename=export.csv")
    c.Data(http.StatusOK, "text/csv", buf.Bytes())
}

// Go 1.26: Peek at buffer contents
var buf bytes.Buffer
buf.WriteString("hello world")
peeked := buf.Peek(5) // []byte("hello") — does not advance reader
```
