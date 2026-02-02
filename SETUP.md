# Setup Instructions

## Prerequisites

- Go 1.21 or higher
- Git

## Quick Start

### 1. Verify Go Installation

```bash
go version
# Should output: go version go1.21.x or higher
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Run Tests

```bash
# Run all tests
go test ./... -v

# Run with race detector (IMPORTANT for concurrency testing)
go test -race ./... -v

# Run with coverage
go test ./... -cover -coverprofile=coverage.out
go tool cover -html=coverage.out  # View coverage report

# Run specific test file
go test ./tests/fraud_service_test.go -v
```

### 4. Run the API

```bash
go run cmd/server/main.go
```

The API will be available at `http://localhost:8080`

### 5. Test the API

```bash
# Health check
curl http://localhost:8080/health

# Low-risk transaction (should succeed)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -H "X-User-Id: user_trusted" \
  -d '{"amount": 50.00, "merchant": "Local Store", "category": "retail"}'

# High-risk transaction (should return 403 once implemented)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -H "X-User-Id: user_blocked" \
  -d '{"amount": 1000.00, "merchant": "Suspicious Vendor", "category": "crypto"}'
```

## Project Structure

```
neo-financial-backend-go/
├── cmd/
│   └── server/
│       └── main.go                      # Application entry point
├── internal/
│   ├── models/
│   │   └── models.go                    # Data structures
│   ├── services/
│   │   └── fraud_service.go             # TODO: Implement
│   ├── middleware/
│   │   └── fraud_middleware.go          # TODO: Implement
│   └── repositories/
│       └── risk_profile_repository.go   # PROVIDED - DO NOT MODIFY
├── tests/
│   ├── fraud_service_test.go            # TODO: Implement tests
│   └── fraud_middleware_test.go         # TODO: Implement tests
├── go.mod
├── README.md
└── SETUP.md
```

## Troubleshooting

### Import Errors

Make sure you're running from the project root directory:
```bash
cd neo-financial-backend-go
go build ./...
```

### Race Detector Issues

If the race detector fails, you have a concurrency bug. Common issues:
- Accessing shared state without mutex
- Writing to a map from multiple goroutines
- Missing synchronization on velocity tracking

### Module Issues

If you see module errors:
```bash
go mod tidy
```

## Tips

1. **Start with tests** - Implement the test cases first to understand the requirements
2. **Use sync.RWMutex** - Read-write mutex is great for cache access patterns (many reads, few writes)
3. **Think about caching** - A `sync.Map` or `map` with mutex can serve as a simple cache
4. **Velocity tracking** - Consider using a sliding window or ring buffer for transaction timestamps
5. **Atomic operations** - `sync/atomic` package can help with counters
6. **Context cancellation** - Respect context for timeouts and cancellation

## Common Go Concurrency Patterns

### Mutex-Protected Cache
```go
type Cache struct {
    mu    sync.RWMutex
    items map[string]interface{}
}

func (c *Cache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    val, ok := c.items[key]
    return val, ok
}
```

### Atomic Counter
```go
var counter int64
atomic.AddInt64(&counter, 1)
```

### sync.Map for Concurrent Access
```go
var m sync.Map
m.Store("key", value)
val, ok := m.Load("key")
```
