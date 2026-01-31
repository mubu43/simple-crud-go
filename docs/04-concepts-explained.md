# Concepts Explained - Deep Dive

This document provides detailed explanations of Go concepts used in this project.

## Table of Contents
1. [HTTP Server Deep Dive](#http-server-deep-dive)
2. [JSON Handling](#json-handling)
3. [Concurrency and Mutexes](#concurrency-and-mutexes)
4. [Context](#context)
5. [Interface Design](#interface-design)
6. [Error Handling Patterns](#error-handling-patterns)
7. [Testing in Go](#testing-in-go)

---

## HTTP Server Deep Dive

### How net/http Works

The `net/http` package provides everything you need for HTTP:

```go
// Basic server
http.HandleFunc("/", handler)
http.ListenAndServe(":8080", nil)
```

### The http.Handler Interface

```go
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}
```

This single method is the foundation of Go's HTTP handling. Any type that implements `ServeHTTP` can handle HTTP requests.

### http.HandlerFunc - The Adapter

```go
// HandlerFunc is a function type that implements Handler
type HandlerFunc func(ResponseWriter, *Request)

func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) {
    f(w, r)
}
```

This adapter lets you use regular functions as handlers:

```go
// These are equivalent:
http.Handle("/", http.HandlerFunc(myHandler))
http.HandleFunc("/", myHandler)
```

### Request Lifecycle

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // r.Method     - GET, POST, PUT, DELETE, etc.
    // r.URL        - Parsed URL
    // r.URL.Path   - "/users/123"
    // r.URL.Query() - Query parameters
    // r.Header     - HTTP headers
    // r.Body       - Request body (io.ReadCloser)
    
    // w.Header().Set("Key", "Value")  - Set response header
    // w.WriteHeader(statusCode)       - Set status code
    // w.Write([]byte)                 - Write response body
}
```

### Important: Order Matters!

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // CORRECT order:
    w.Header().Set("Content-Type", "application/json")  // 1. Headers
    w.WriteHeader(http.StatusCreated)                    // 2. Status
    w.Write([]byte(`{"id": 1}`))                        // 3. Body
    
    // WRONG - headers after WriteHeader are ignored!
    w.WriteHeader(http.StatusOK)
    w.Header().Set("X-Custom", "value")  // Too late!
}
```

### Default ServeMux vs Custom Router

```go
// Default ServeMux (global)
http.HandleFunc("/", handler)
http.ListenAndServe(":8080", nil)  // nil = use default

// Custom router
mux := http.NewServeMux()
mux.HandleFunc("/", handler)
http.ListenAndServe(":8080", mux)

// Or any custom type implementing http.Handler
router := NewMyRouter()
http.ListenAndServe(":8080", router)
```

---

## JSON Handling

### Struct Tags

```go
type User struct {
    ID        int       `json:"id"`
    FirstName string    `json:"first_name"`
    Email     string    `json:"email,omitempty"`
    Password  string    `json:"-"`
    CreatedAt time.Time `json:"created_at"`
}
```

Tag options:
- `json:"name"` - Use this name in JSON
- `json:"name,omitempty"` - Omit if zero value
- `json:"-"` - Never include in JSON

### Encoding (Go → JSON)

```go
// Method 1: To io.Writer (like http.ResponseWriter)
json.NewEncoder(w).Encode(user)

// Method 2: To []byte
data, err := json.Marshal(user)

// Method 3: Pretty printed
data, err := json.MarshalIndent(user, "", "  ")
```

### Decoding (JSON → Go)

```go
// Method 1: From io.Reader (like http.Request.Body)
var user User
err := json.NewDecoder(r.Body).Decode(&user)

// Method 2: From []byte
var user User
err := json.Unmarshal(data, &user)
```

### Common Gotchas

```go
// 1. Fields must be exported (capitalized)
type User struct {
    name string  // Won't be encoded - not exported!
    Name string  // Will be encoded
}

// 2. Decoding to interface{}
var data interface{}
json.Unmarshal([]byte(`{"id": 1}`), &data)
// data is map[string]interface{}, numbers are float64

// 3. Request body can only be read once
body1, _ := io.ReadAll(r.Body)
body2, _ := io.ReadAll(r.Body)  // body2 is empty!
```

### Working with Unknown JSON

```go
// Decode into map
var data map[string]interface{}
json.Unmarshal(jsonBytes, &data)

// Access fields (with type assertions)
id := data["id"].(float64)  // JSON numbers are float64
name := data["name"].(string)

// Safer with comma-ok idiom
if id, ok := data["id"].(float64); ok {
    fmt.Println("ID:", int(id))
}
```

---

## Concurrency and Mutexes

### Why Concurrency Matters

HTTP servers handle requests concurrently:

```go
// Each request runs in its own goroutine
func handler(w http.ResponseWriter, r *http.Request) {
    // This runs concurrently with other requests
}
```

### The Problem: Data Races

```go
// DANGEROUS - data race!
var counter int

func increment() {
    counter++  // Not atomic! Read + Modify + Write
}

// Two goroutines:
// Goroutine 1: Read counter (0)
// Goroutine 2: Read counter (0)
// Goroutine 1: Write counter (1)
// Goroutine 2: Write counter (1)
// Expected: 2, Got: 1
```

### Solution: sync.Mutex

```go
var (
    counter int
    mu      sync.Mutex
)

func increment() {
    mu.Lock()
    defer mu.Unlock()
    counter++  // Safe now
}
```

### sync.RWMutex for Better Performance

```go
var (
    data map[string]string
    mu   sync.RWMutex
)

// Multiple readers can run simultaneously
func read(key string) string {
    mu.RLock()
    defer mu.RUnlock()
    return data[key]
}

// Writers get exclusive access
func write(key, value string) {
    mu.Lock()
    defer mu.Unlock()
    data[key] = value
}
```

Use `RWMutex` when reads are much more frequent than writes.

### In Our Project

```go
type MemoryStorage struct {
    users  map[int]models.User
    nextID int
    mu     sync.RWMutex
}

func (s *MemoryStorage) GetUserByID(id int) (*models.User, error) {
    s.mu.RLock()         // Allow concurrent reads
    defer s.mu.RUnlock()
    
    user, exists := s.users[id]
    if !exists {
        return nil, errors.New("not found")
    }
    return &user, nil
}

func (s *MemoryStorage) CreateUser(user *models.User) error {
    s.mu.Lock()          // Exclusive access for write
    defer s.mu.Unlock()
    
    user.ID = s.nextID
    s.users[user.ID] = *user
    s.nextID++
    return nil
}
```

---

## Context

### What is Context?

`context.Context` carries:
- Cancellation signals
- Deadlines
- Request-scoped values

```go
func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()  // Each request has a context
    
    // Context is cancelled when:
    // - Client disconnects
    // - Request times out
    // - Parent context is cancelled
}
```

### Passing Values via Context

```go
// Store a value
type contextKey string
const userIDKey contextKey = "userID"

ctx := context.WithValue(r.Context(), userIDKey, 123)
r = r.WithContext(ctx)

// Retrieve the value
userID := r.Context().Value(userIDKey).(int)
```

### In Our Router (Path Parameters)

```go
// Store path params in context
type paramsKey struct{}

func contextWithParams(ctx context.Context, params map[string]string) context.Context {
    return context.WithValue(ctx, paramsKey{}, params)
}

// Retrieve path params
func ParamsFromContext(ctx context.Context) map[string]string {
    params, _ := ctx.Value(paramsKey{}).(map[string]string)
    return params
}

// Usage in handler
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
    params := router.ParamsFromContext(r.Context())
    id := params["id"]
    // ...
}
```

### Timeouts with Context

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // Create timeout context
    ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
    defer cancel()  // Always call cancel!
    
    // Pass to long-running operation
    result, err := doSlowOperation(ctx)
    if err == context.DeadlineExceeded {
        http.Error(w, "timeout", http.StatusGatewayTimeout)
        return
    }
}

func doSlowOperation(ctx context.Context) (string, error) {
    select {
    case <-time.After(10 * time.Second):
        return "done", nil
    case <-ctx.Done():
        return "", ctx.Err()  // Cancelled or timed out
    }
}
```

---

## Interface Design

### Small Interfaces Are Better

```go
// Good - small, focused
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// Compose when needed
type ReadWriter interface {
    Reader
    Writer
}
```

### Accept Interfaces, Return Structs

```go
// Good - accepts interface
func NewUserHandler(s Storage) *UserHandler {
    return &UserHandler{storage: s}
}

// Allows any Storage implementation:
handler := NewUserHandler(NewMemoryStorage())
handler := NewUserHandler(NewPostgresStorage())
handler := NewUserHandler(NewMockStorage())
```

### Interface Segregation

```go
// Too big - forces implementation of everything
type Storage interface {
    GetAllUsers() []User
    GetUserByID(id int) (*User, error)
    CreateUser(user *User) error
    UpdateUser(user *User) error
    DeleteUser(id int) error
    GetAllProducts() []Product
    CreateProduct(p *Product) error
    // ... many more
}

// Better - separate interfaces
type UserStorage interface {
    GetAllUsers() []User
    GetUserByID(id int) (*User, error)
    CreateUser(user *User) error
    UpdateUser(user *User) error
    DeleteUser(id int) error
}

type ProductStorage interface {
    GetAllProducts() []Product
    CreateProduct(p *Product) error
}
```

### The Empty Interface

```go
// interface{} accepts any type (like void* in C or Object in Java)
func printAny(v interface{}) {
    fmt.Println(v)
}

// Go 1.18+ has 'any' as alias
func printAny(v any) {
    fmt.Println(v)
}

// Use type assertion to get actual type
func process(v interface{}) {
    switch val := v.(type) {
    case int:
        fmt.Println("int:", val)
    case string:
        fmt.Println("string:", val)
    default:
        fmt.Println("unknown type")
    }
}
```

---

## Error Handling Patterns

### Sentinel Errors

```go
// Define package-level error variables
var (
    ErrNotFound     = errors.New("not found")
    ErrUnauthorized = errors.New("unauthorized")
    ErrInvalidInput = errors.New("invalid input")
)

// Check with ==
if err == ErrNotFound {
    // handle not found
}
```

### Custom Error Types

```go
type NotFoundError struct {
    Resource string
    ID       int
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("%s with ID %d not found", e.Resource, e.ID)
}

// Check with type assertion
if nf, ok := err.(*NotFoundError); ok {
    fmt.Println("Resource:", nf.Resource)
}

// Or with errors.As (Go 1.13+)
var nf *NotFoundError
if errors.As(err, &nf) {
    fmt.Println("Resource:", nf.Resource)
}
```

### Wrapping Errors

```go
// Wrap with context
if err != nil {
    return fmt.Errorf("failed to get user %d: %w", id, err)
}

// Unwrap to check original error
if errors.Is(err, ErrNotFound) {
    // handles both direct ErrNotFound and wrapped ErrNotFound
}
```

### HTTP Error Responses

```go
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
    user, err := h.storage.GetUserByID(id)
    if err != nil {
        // Map errors to HTTP status codes
        switch {
        case errors.Is(err, storage.ErrNotFound):
            http.Error(w, err.Error(), http.StatusNotFound)
        case errors.Is(err, storage.ErrInvalidInput):
            http.Error(w, err.Error(), http.StatusBadRequest)
        default:
            http.Error(w, "internal error", http.StatusInternalServerError)
        }
        return
    }
    // ...
}
```

---

## Testing in Go

### Basic Test

```go
// File: user_test.go (must end with _test.go)
package models

import "testing"

func TestUserValidation(t *testing.T) {
    user := User{Name: "", Email: "test@test.com"}
    
    if err := user.Validate(); err == nil {
        t.Error("expected error for empty name")
    }
}
```

### Table-Driven Tests

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive", 2, 3, 5},
        {"negative", -1, 1, 0},
        {"zero", 0, 0, 0},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d",
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

### HTTP Handler Tests

```go
import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestGetAllUsers(t *testing.T) {
    // Setup
    store := NewMockStorage()
    handler := NewUserHandler(store)
    
    // Create request
    req := httptest.NewRequest("GET", "/users", nil)
    rec := httptest.NewRecorder()
    
    // Call handler
    handler.GetAllUsers(rec, req)
    
    // Check response
    if rec.Code != http.StatusOK {
        t.Errorf("got status %d; want %d", rec.Code, http.StatusOK)
    }
    
    // Check body
    expected := `[{"id":1,"name":"Test"}]`
    if rec.Body.String() != expected {
        t.Errorf("got body %s; want %s", rec.Body.String(), expected)
    }
}
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run specific test
go test -run TestGetAllUsers ./...

# With coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

---

## Summary

This project demonstrates core Go patterns:

| Pattern | Why It's Important |
|---------|-------------------|
| Interfaces | Decoupling, testability |
| Dependency Injection | Flexibility, testing |
| Mutex for concurrency | Safe concurrent access |
| Context for request values | Clean parameter passing |
| Explicit error handling | Predictable flow |
| Small interfaces | Composability |
| Table-driven tests | Comprehensive testing |

These patterns apply to any Go project, not just web APIs!
