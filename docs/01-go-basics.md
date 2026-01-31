# Go Basics - What You Need to Know First

Before diving into the code, let's understand the fundamental concepts that make Go different from other languages.

## Table of Contents
1. [Go's Philosophy](#gos-philosophy)
2. [Variables and Types](#variables-and-types)
3. [Functions](#functions)
4. [Structs and Methods](#structs-and-methods)
5. [Pointers](#pointers)
6. [Interfaces](#interfaces)
7. [Error Handling](#error-handling)
8. [Packages and Visibility](#packages-and-visibility)

---

## Go's Philosophy

Go was designed at Google to be:
- **Simple** - Easy to read and write
- **Fast** - Compiles quickly, runs efficiently
- **Concurrent** - Built-in support for parallel execution
- **Practical** - Designed for real-world software engineering

### The Go Mantra
> "Clear is better than clever"

Go intentionally leaves out many features (inheritance, generics until 1.18, exceptions) to keep the language simple. This might feel limiting at first, but it leads to more maintainable code.

---

## Variables and Types

### Declaration Styles

```go
// Method 1: var keyword with explicit type
var name string = "John"

// Method 2: var with type inference
var name = "John"

// Method 3: Short declaration (most common, only inside functions)
name := "John"

// Method 4: Declare without value (gets zero value)
var count int  // count is 0
```

### Zero Values

Every type has a default "zero value":

```go
var i int       // 0
var f float64   // 0.0
var s string    // "" (empty string)
var b bool      // false
var p *int      // nil (null pointer)
var sl []int    // nil (empty slice)
var m map[string]int // nil (empty map)
```

### Common Types

```go
// Basic types
int, int8, int16, int32, int64
uint, uint8, uint16, uint32, uint64
float32, float64
string
bool
byte    // alias for uint8
rune    // alias for int32 (represents a Unicode code point)

// Composite types
[]int           // slice (dynamic array)
[5]int          // array (fixed size)
map[string]int  // map (dictionary/hashmap)
struct { }      // struct (custom type)
```

---

## Functions

### Basic Function

```go
// Function with parameters and return value
func add(a int, b int) int {
    return a + b
}

// Same types can be grouped
func add(a, b int) int {
    return a + b
}
```

### Multiple Return Values

This is a key Go feature, especially for error handling:

```go
// Returns two values
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("cannot divide by zero")
    }
    return a / b, nil
}

// Using the function
result, err := divide(10, 2)
if err != nil {
    log.Fatal(err)
}
fmt.Println(result)
```

### Named Return Values

```go
func getUser(id int) (user User, found bool) {
    // user and found are already declared
    user = User{ID: id, Name: "John"}
    found = true
    return  // naked return - returns user and found
}
```

---

## Structs and Methods

Go doesn't have classes. It has **structs** with **methods**.

### Defining a Struct

```go
type User struct {
    ID        int       `json:"id"`         // struct tags for JSON
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}
```

### Creating Instances

```go
// Method 1: Named fields (preferred)
user := User{
    ID:    1,
    Name:  "John",
    Email: "john@example.com",
}

// Method 2: Positional (not recommended - fragile)
user := User{1, "John", "john@example.com", time.Now()}

// Method 3: Using new (returns pointer)
user := new(User)  // *User with zero values

// Method 4: Empty then fill
var user User
user.ID = 1
user.Name = "John"
```

### Methods

Methods are functions with a **receiver**:

```go
// Value receiver - gets a COPY of the struct
func (u User) FullInfo() string {
    return fmt.Sprintf("%s <%s>", u.Name, u.Email)
}

// Pointer receiver - gets the ACTUAL struct (can modify it)
func (u *User) UpdateEmail(email string) {
    u.Email = email  // This modifies the original
}

// Usage
user := User{Name: "John", Email: "old@example.com"}
fmt.Println(user.FullInfo())  // "John <old@example.com>"
user.UpdateEmail("new@example.com")
fmt.Println(user.Email)  // "new@example.com"
```

### When to Use Pointer Receiver

Use pointer receiver `(u *User)` when:
1. You need to **modify** the receiver
2. The struct is **large** (avoid copying)
3. **Consistency** - if one method needs pointer, use pointer for all

---

## Pointers

Pointers hold the memory address of a value.

```go
x := 10
p := &x   // p is a pointer to x (type *int)
fmt.Println(*p)  // 10 - dereference to get value
*p = 20   // Change value through pointer
fmt.Println(x)   // 20 - x is changed!
```

### Why Pointers Matter

```go
// Without pointer - changes don't persist
func updateWrong(u User) {
    u.Name = "Changed"  // Modifies a COPY
}

// With pointer - changes persist  
func updateRight(u *User) {
    u.Name = "Changed"  // Modifies the ORIGINAL
}

user := User{Name: "Original"}
updateWrong(user)
fmt.Println(user.Name)  // "Original" - unchanged!

updateRight(&user)      // Pass address
fmt.Println(user.Name)  // "Changed"
```

### Pointer Shortcuts

Go automatically handles some pointer operations:

```go
user := &User{Name: "John"}  // user is *User
user.Name = "Jane"           // Go auto-dereferences (no need for (*user).Name)
```

---

## Interfaces

Interfaces define behavior. Any type that has the required methods **implicitly** implements the interface.

```go
// Define an interface
type Storage interface {
    Save(user User) error
    Get(id int) (User, error)
    Delete(id int) error
}

// MemoryStorage implements Storage (no "implements" keyword needed!)
type MemoryStorage struct {
    users map[int]User
}

func (m *MemoryStorage) Save(user User) error {
    m.users[user.ID] = user
    return nil
}

func (m *MemoryStorage) Get(id int) (User, error) {
    user, ok := m.users[id]
    if !ok {
        return User{}, errors.New("user not found")
    }
    return user, nil
}

func (m *MemoryStorage) Delete(id int) error {
    delete(m.users, id)
    return nil
}

// Now MemoryStorage can be used anywhere Storage is expected
func ProcessUser(s Storage, id int) {
    user, err := s.Get(id)
    // ...
}
```

### The Empty Interface

`interface{}` (or `any` in Go 1.18+) accepts any type:

```go
func printAnything(v interface{}) {
    fmt.Println(v)
}

printAnything(42)
printAnything("hello")
printAnything(User{Name: "John"})
```

---

## Error Handling

Go doesn't have exceptions. Errors are values that you check explicitly.

### The error Type

```go
// error is a built-in interface
type error interface {
    Error() string
}
```

### Creating Errors

```go
import "errors"

// Simple error
err := errors.New("something went wrong")

// Formatted error
err := fmt.Errorf("user %d not found", userID)

// With wrapped error (Go 1.13+)
err := fmt.Errorf("failed to get user: %w", originalErr)
```

### Error Handling Pattern

```go
result, err := someFunction()
if err != nil {
    // Handle error - several options:
    
    // Option 1: Return the error (propagate up)
    return nil, err
    
    // Option 2: Wrap with context
    return nil, fmt.Errorf("failed to process: %w", err)
    
    // Option 3: Log and continue
    log.Printf("warning: %v", err)
    
    // Option 4: Fatal (stops program)
    log.Fatal(err)
}
// Continue with result...
```

### Custom Errors

```go
type NotFoundError struct {
    ID int
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("user with ID %d not found", e.ID)
}

// Usage
func GetUser(id int) (User, error) {
    // ...
    return User{}, &NotFoundError{ID: id}
}

// Checking error type
if err != nil {
    var notFound *NotFoundError
    if errors.As(err, &notFound) {
        // Handle not found specifically
        http.Error(w, err.Error(), http.StatusNotFound)
    }
}
```

---

## Packages and Visibility

### Package Declaration

Every Go file starts with a package declaration:

```go
package main      // Executable package (has main function)
package handlers  // Library package
```

### Visibility Rules

Go uses **capitalization** for visibility:

```go
// Public (exported) - Capitalized
type User struct { }     // Can be used outside package
func GetUser() { }       // Can be called outside package

// Private (unexported) - lowercase
type userHelper struct { }  // Only usable in this package
func validateUser() { }     // Only callable in this package
```

### Importing Packages

```go
import (
    "fmt"                                    // Standard library
    "net/http"                               // Standard library (nested)
    "github.com/yourusername/project/internal/models"  // Your packages
)

// Usage
fmt.Println("hello")
http.ListenAndServe(":8080", nil)
user := models.User{}
```

### The internal Directory

Go has a special rule: packages under `internal/` can only be imported by packages in the parent tree.

```
project/
├── cmd/
│   └── server/
│       └── main.go      # Can import internal/*
├── internal/
│   └── models/
│       └── user.go      # Cannot be imported by outside projects
└── pkg/
    └── utils/
        └── helpers.go   # Can be imported by anyone
```

---

## Next Steps

Now that you understand the basics, proceed to:
- [02-project-setup.md](02-project-setup.md) - How to set up a Go project from scratch
