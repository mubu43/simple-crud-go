# Building Blocks - Step-by-Step Guide

This document explains the **order** in which to build a Go CRUD API and **why** each piece comes before the next.

## The Building Order

```
1. Models (Data Structures)
       ↓
2. Storage (Data Layer)
       ↓
3. Handlers (HTTP Logic)
       ↓
4. Router (URL Mapping)
       ↓
5. Main (Wire Everything)
```

This order follows the **dependency direction**:
- Models depend on nothing
- Storage depends on Models
- Handlers depend on Storage and Models
- Router depends on Handlers
- Main depends on everything

---

## Step 1: Define Your Models

**File: `internal/models/user.go`**

### Why First?

Models represent your data. Everything else manipulates this data, so define it first.

### What to Include

```go
package models

import "time"

// User represents a user in our system
type User struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### Key Concepts Here

1. **Struct Tags** (`json:"id"`)
   - Tell the JSON encoder/decoder what field names to use
   - Without tags, JSON uses the Go field name (ID, Name, Email)
   
2. **Exported Fields**
   - All fields are capitalized (public)
   - Required for JSON encoding to work

### Optional: Request/Response Types

```go
// CreateUserRequest represents the data needed to create a user
type CreateUserRequest struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

// UpdateUserRequest represents data for updating a user
type UpdateUserRequest struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}
```

Separating request types from entity types is good practice:
- Entity has ID, timestamps (set by server)
- Request only has user-provided data

---

## Step 2: Build the Storage Layer

**File: `internal/storage/memory.go`**

### Why Second?

Storage needs to know what data to store (Models), but handlers need storage to exist.

### Start with an Interface

```go
package storage

import "github.com/yourusername/basic-crud-go/internal/models"

// Storage defines the interface for data operations
type Storage interface {
    GetAllUsers() []models.User
    GetUserByID(id int) (*models.User, error)
    CreateUser(user *models.User) error
    UpdateUser(user *models.User) error
    DeleteUser(id int) error
}
```

### Why an Interface?

1. **Swappable implementations** - Start with memory, swap to database later
2. **Testable** - Easy to mock in tests
3. **Dependency Injection** - Handlers don't care about implementation

### In-Memory Implementation

```go
import (
    "errors"
    "sync"
)

// MemoryStorage stores users in memory
type MemoryStorage struct {
    users  map[int]models.User
    nextID int
    mu     sync.RWMutex  // For thread safety
}

// NewMemoryStorage creates a new in-memory storage
func NewMemoryStorage() *MemoryStorage {
    return &MemoryStorage{
        users:  make(map[int]models.User),
        nextID: 1,
    }
}
```

### Key Concepts Here

1. **Constructor Function** (`NewMemoryStorage`)
   - Go doesn't have constructors
   - Convention: `NewTypeName()` function
   - Returns pointer to properly initialized struct

2. **sync.RWMutex**
   - HTTP server handles requests concurrently
   - Multiple goroutines may access storage simultaneously
   - Mutex prevents data races

### Implementing CRUD Operations

```go
func (s *MemoryStorage) CreateUser(user *models.User) error {
    s.mu.Lock()         // Lock for writing
    defer s.mu.Unlock() // Always unlock when done
    
    user.ID = s.nextID
    user.CreatedAt = time.Now()
    user.UpdatedAt = time.Now()
    s.users[user.ID] = *user
    s.nextID++
    
    return nil
}

func (s *MemoryStorage) GetUserByID(id int) (*models.User, error) {
    s.mu.RLock()         // Read lock (allows multiple readers)
    defer s.mu.RUnlock()
    
    user, exists := s.users[id]
    if !exists {
        return nil, errors.New("user not found")
    }
    return &user, nil
}
```

### The `defer` Keyword

```go
s.mu.Lock()
defer s.mu.Unlock()  // Will run when function returns
```

- `defer` schedules a function call to run when the surrounding function returns
- Useful for cleanup (closing files, unlocking mutexes)
- Runs even if the function panics

---

## Step 3: Create HTTP Handlers

**File: `internal/handlers/user.go`**

### Why Third?

Handlers need:
- Models (to serialize/deserialize)
- Storage (to persist data)

Both are now ready.

### Handler Structure

```go
package handlers

import (
    "encoding/json"
    "net/http"
    
    "github.com/yourusername/basic-crud-go/internal/storage"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
    storage storage.Storage
}

// NewUserHandler creates a new user handler
func NewUserHandler(s storage.Storage) *UserHandler {
    return &UserHandler{storage: s}
}
```

### Key Concepts: Dependency Injection

```go
func NewUserHandler(s storage.Storage) *UserHandler {
    return &UserHandler{storage: s}
}
```

- Handler receives storage as a parameter (interface type)
- Doesn't create storage itself
- Benefits:
  - Testable (pass mock storage in tests)
  - Flexible (swap implementations)
  - Clear dependencies

### Implementing Handlers

```go
// GetAllUsers handles GET /users
func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
    users := h.storage.GetAllUsers()
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users)
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
    var req models.CreateUserRequest
    
    // Decode JSON body
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }
    
    // Create user
    user := &models.User{
        Name:  req.Name,
        Email: req.Email,
    }
    
    if err := h.storage.CreateUser(user); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    // Return created user
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(user)
}
```

### Key Concepts: JSON Encoding/Decoding

```go
// Decode JSON from request body
json.NewDecoder(r.Body).Decode(&req)

// Encode JSON to response
json.NewEncoder(w).Encode(user)
```

- `json.NewDecoder` - Creates a decoder that reads from an io.Reader
- `json.NewEncoder` - Creates an encoder that writes to an io.Writer
- Both `http.Request.Body` and `http.ResponseWriter` implement these interfaces

### Error Handling in Handlers

```go
if err != nil {
    http.Error(w, "message", http.StatusBadRequest)
    return  // IMPORTANT: Stop execution!
}
```

- Always `return` after sending an error response
- Without return, code continues and may write more to response

---

## Step 4: Build a Router

**File: `internal/router/router.go`**

### Why a Custom Router?

The standard library's `http.ServeMux`:
- Doesn't support path parameters (`/users/{id}`)
- Doesn't support method-based routing

Building one teaches you how frameworks work.

### Simple Router Implementation

```go
package router

import (
    "net/http"
    "strings"
)

// Route represents a single route
type Route struct {
    Method  string
    Pattern string
    Handler http.HandlerFunc
}

// Router is a simple HTTP router
type Router struct {
    routes []Route
}

// NewRouter creates a new router
func NewRouter() *Router {
    return &Router{}
}

// Handle registers a new route
func (r *Router) Handle(method, pattern string, handler http.HandlerFunc) {
    r.routes = append(r.routes, Route{
        Method:  method,
        Pattern: pattern,
        Handler: handler,
    })
}

// ServeHTTP implements the http.Handler interface
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
    for _, route := range r.routes {
        if matches, params := matchRoute(route.Pattern, req.URL.Path); matches {
            if route.Method == req.Method {
                // Store params in context (we'll cover this)
                ctx := contextWithParams(req.Context(), params)
                route.Handler(w, req.WithContext(ctx))
                return
            }
        }
    }
    http.NotFound(w, req)
}
```

### Key Concept: http.Handler Interface

```go
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}
```

- Any type that implements `ServeHTTP` can handle HTTP requests
- Our Router implements this interface
- Can be passed to `http.ListenAndServe`

### Pattern Matching

```go
func matchRoute(pattern, path string) (bool, map[string]string) {
    patternParts := strings.Split(pattern, "/")
    pathParts := strings.Split(path, "/")
    
    if len(patternParts) != len(pathParts) {
        return false, nil
    }
    
    params := make(map[string]string)
    for i, part := range patternParts {
        if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
            // This is a parameter
            paramName := part[1 : len(part)-1]
            params[paramName] = pathParts[i]
        } else if part != pathParts[i] {
            return false, nil
        }
    }
    
    return true, params
}
```

This allows routes like `/users/{id}` to match `/users/123`.

---

## Step 5: Wire Everything in Main

**File: `main.go`**

### Why Last?

Main depends on all other packages. It:
1. Creates storage
2. Creates handlers with storage
3. Sets up router with handlers
4. Starts the server

```go
package main

import (
    "log"
    "net/http"
    
    "github.com/yourusername/basic-crud-go/internal/handlers"
    "github.com/yourusername/basic-crud-go/internal/router"
    "github.com/yourusername/basic-crud-go/internal/storage"
)

func main() {
    // 1. Create storage
    store := storage.NewMemoryStorage()
    
    // 2. Create handlers
    userHandler := handlers.NewUserHandler(store)
    
    // 3. Set up router
    r := router.NewRouter()
    
    // Health check
    r.Handle("GET", "/health", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte(`{"status": "ok"}`))
    })
    
    // User routes
    r.Handle("GET", "/users", userHandler.GetAllUsers)
    r.Handle("GET", "/users/{id}", userHandler.GetUserByID)
    r.Handle("POST", "/users", userHandler.CreateUser)
    r.Handle("PUT", "/users/{id}", userHandler.UpdateUser)
    r.Handle("DELETE", "/users/{id}", userHandler.DeleteUser)
    
    // 4. Start server
    log.Println("Server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}
```

### The Dependency Graph

```
main
 ├── storage.NewMemoryStorage()
 │        └── (implements storage.Storage interface)
 │
 ├── handlers.NewUserHandler(store)
 │        ├── receives: storage.Storage
 │        └── uses: models.User
 │
 └── router.NewRouter()
          └── receives: handler functions
```

---

## Summary: The Full Picture

### Data Flow for a Request

```
HTTP Request
     ↓
[Router] - Matches URL pattern, extracts params
     ↓
[Handler] - Validates input, calls storage
     ↓
[Storage] - Performs CRUD operation
     ↓
[Handler] - Formats response
     ↓
HTTP Response
```

### Package Dependencies

```
           ┌─────────┐
           │  main   │
           └────┬────┘
                │ imports
    ┌───────────┼───────────┐
    ↓           ↓           ↓
┌───────┐ ┌─────────┐ ┌────────┐
│router │ │handlers │ │storage │
└───────┘ └────┬────┘ └────┬───┘
               │           │
               ↓           ↓
          ┌────────────────────┐
          │       models       │
          └────────────────────┘
```

---

## Next Steps

Now you understand the architecture! Proceed to:
- [04-concepts-explained.md](04-concepts-explained.md) - Deep dive into each concept
