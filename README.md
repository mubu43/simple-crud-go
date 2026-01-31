# Go CRUD API - Learning Project

A simple CRUD (Create, Read, Update, Delete) API built with Go's standard library. This project is designed to help intermediate developers learn Go by understanding how things work under the hood, without relying on heavy frameworks.

## 🎯 Learning Objectives

By building this project, you will learn:

1. **Go Project Structure** - How to organize a Go project
2. **Go Modules** - Dependency management in Go
3. **HTTP Server** - Using `net/http` standard library
4. **JSON Handling** - Encoding/decoding JSON data
5. **Routing** - Manual routing without external libraries
6. **Error Handling** - Go's explicit error handling pattern
7. **Structs & Interfaces** - Go's type system
8. **Pointers** - When and why to use pointers
9. **Concurrency Basics** - Goroutines and mutexes for safe data access

## 📁 Project Structure

```
basic-crud-go/
├── go.mod              # Go module definition (like package.json)
├── main.go             # Application entry point
├── docs/
│   ├── 01-go-basics.md           # Go language fundamentals
│   ├── 02-project-setup.md       # How to set up a Go project
│   ├── 03-building-blocks.md     # Order of building the project
│   └── 04-concepts-explained.md  # Deep dive into concepts used
├── internal/
│   ├── models/
│   │   └── user.go     # Data structures (entities)
│   ├── handlers/
│   │   └── user.go     # HTTP request handlers
│   ├── storage/
│   │   └── memory.go   # In-memory data storage
│   └── router/
│       └── router.go   # Custom HTTP router
└── README.md           # This file
```

### Why This Structure?

- **`internal/`** - Go has a special `internal` directory. Code here can only be imported by code in the parent directory. This enforces encapsulation.
- **`models/`** - Contains data structures (like User). Separates data definition from logic.
- **`handlers/`** - HTTP handlers that process requests. Keeps HTTP logic separate from business logic.
- **`storage/`** - Data persistence layer. Easy to swap from in-memory to database later.
- **`router/`** - Custom routing logic. Helps understand how frameworks do routing.

## 🚀 Quick Start

```bash
# Clone and enter the project
cd basic-crud-go

# Initialize the module (already done)
go mod init github.com/yourusername/basic-crud-go

# Run the server
go run main.go

# Or build and run
go build -o server
./server
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/users` | Get all users |
| GET | `/users/{id}` | Get user by ID |
| POST | `/users` | Create a new user |
| PUT | `/users/{id}` | Update a user |
| DELETE | `/users/{id}` | Delete a user |
| GET | `/health` | Health check |

## 📖 Documentation (Read in Order)

1. **[Go Basics](docs/01-go-basics.md)** - Essential Go concepts before diving in
2. **[Project Setup](docs/02-project-setup.md)** - How to initialize a Go project
3. **[Building Blocks](docs/03-building-blocks.md)** - Step-by-step guide to building this project
4. **[Concepts Explained](docs/04-concepts-explained.md)** - Deep dive into Go concepts used

## 🧪 Testing the API

```bash
# Health check
curl http://localhost:8080/health

# Create a user
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com"}'

# Get all users
curl http://localhost:8080/users

# Get a specific user
curl http://localhost:8080/users/1

# Update a user
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "John Updated", "email": "john.updated@example.com"}'

# Delete a user
curl -X DELETE http://localhost:8080/users/1
```

## 🎓 Key Go Concepts Demonstrated

### 1. Zero Values
Go initializes variables to their "zero value" if not explicitly set:
- `int` → `0`
- `string` → `""`
- `bool` → `false`
- `pointer` → `nil`

### 2. Error Handling
Go doesn't have exceptions. Functions return errors explicitly:
```go
user, err := storage.GetUser(id)
if err != nil {
    // handle error
}
```

### 3. Structs (Not Classes)
Go uses structs with methods, not classes:
```go
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}
```

### 4. Interfaces
Interfaces are implicit - no `implements` keyword:
```go
type Storage interface {
    GetAll() []User
    GetByID(id int) (*User, error)
}
```

### 5. Pointers
Used to share data and avoid copying:
```go
func (s *MemoryStorage) CreateUser(u *User) // Can modify u
func (s MemoryStorage) GetUser(id int)      // Gets a copy of s
```

## 🔧 Next Steps

After understanding this project, consider:

1. **Add a real database** - Replace in-memory storage with PostgreSQL or SQLite
2. **Add middleware** - Logging, authentication, CORS
3. **Add tests** - Unit tests and integration tests
4. **Add validation** - Input validation
5. **Use context** - For request cancellation and timeouts
6. **Add configuration** - Environment variables, config files

## 📝 Notes for Intermediate Developers

Coming from other languages, here's what's different in Go:

| Concept | Other Languages | Go |
|---------|----------------|-----|
| Exceptions | try/catch | Return error values |
| Classes | class keyword | structs with methods |
| Inheritance | extends | Composition (embedding) |
| Generics | Always available | Added in Go 1.18 |
| Package manager | npm, pip, maven | Go modules (go.mod) |
| Visibility | public/private keywords | Capitalization (Public vs private) |

## License

MIT - Use this project to learn!
