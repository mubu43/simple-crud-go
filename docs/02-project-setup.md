# Project Setup - Starting a Go Project from Scratch

This guide walks you through setting up a Go project from zero, explaining each step and decision.

## Table of Contents
1. [Prerequisites](#prerequisites)
2. [Initialize the Project](#initialize-the-project)
3. [Go Modules Explained](#go-modules-explained)
4. [Project Structure Decisions](#project-structure-decisions)
5. [Creating Your First File](#creating-your-first-file)
6. [Running and Building](#running-and-building)

---

## Prerequisites

### Install Go

```bash
# Check if Go is installed
go version

# Should output something like: go version go1.21.0 linux/amd64
```

If not installed, download from [golang.org/dl](https://golang.org/dl/)

### Set Up Your Environment

Go 1.11+ uses **Go Modules** for dependency management. You no longer need to work in `$GOPATH`.

```bash
# Check your Go environment
go env GOPATH    # Your Go workspace
go env GOROOT    # Where Go is installed
go env GO111MODULE  # Should be "on" or ""
```

---

## Initialize the Project

### Step 1: Create Project Directory

```bash
mkdir basic-crud-go
cd basic-crud-go
```

### Step 2: Initialize Go Module

```bash
go mod init github.com/yourusername/basic-crud-go
```

This creates a `go.mod` file:

```go
module github.com/yourusername/basic-crud-go

go 1.21
```

### What is the Module Path?

The module path (`github.com/yourusername/basic-crud-go`) is:
1. **Unique identifier** for your project
2. **Import path** for your packages
3. Usually your **repository URL** (but doesn't have to be)

For local-only projects, you can use any path:
```bash
go mod init myproject
go mod init example.com/myproject
```

---

## Go Modules Explained

### go.mod File

```go
module github.com/yourusername/basic-crud-go

go 1.21

require (
    github.com/some/dependency v1.2.3
)
```

- `module` - Your project's module path
- `go` - Minimum Go version
- `require` - Dependencies (added automatically)

### go.sum File

Auto-generated file containing checksums of dependencies for security. **Always commit this file**.

### Key Commands

```bash
# Add a dependency
go get github.com/some/package

# Add a specific version
go get github.com/some/package@v1.2.3

# Remove unused dependencies
go mod tidy

# Download dependencies
go mod download

# Verify dependencies
go mod verify

# Show dependency graph
go mod graph
```

### Importing Your Own Packages

```go
// In main.go, import your internal packages like this:
import (
    "github.com/yourusername/basic-crud-go/internal/models"
    "github.com/yourusername/basic-crud-go/internal/handlers"
)
```

---

## Project Structure Decisions

### Common Go Project Layouts

#### Minimal (Fine for small projects)
```
myproject/
├── go.mod
├── main.go
└── helpers.go
```

#### Standard (This project)
```
myproject/
├── go.mod
├── main.go
├── internal/      # Private packages
│   ├── models/
│   ├── handlers/
│   └── storage/
└── pkg/           # Public packages (optional)
```

#### Large Project
```
myproject/
├── go.mod
├── cmd/           # Entry points
│   ├── server/
│   │   └── main.go
│   └── cli/
│       └── main.go
├── internal/      # Private packages
├── pkg/           # Public packages
├── api/           # API specs (OpenAPI, protobuf)
├── web/           # Web assets
└── scripts/       # Build scripts
```

### Why `internal/`?

The `internal` directory is special in Go:

```
project/
├── internal/
│   └── secret/
│       └── code.go    # Package "secret"
└── main.go
```

- Code in `internal/` can only be imported by code **within the same module**
- External projects **cannot** import your internal packages
- This enforces encapsulation at the module level

### Package Naming Conventions

```go
// DO - short, lowercase, single word
package models
package handlers
package storage

// DON'T
package myModels      // No camelCase
package user_handlers // No underscores
package httpHandlers  // No mixed case
```

### File Naming Conventions

```go
// DO - lowercase with underscores
user.go
user_test.go
memory_storage.go

// DON'T
User.go           // No uppercase
userHandler.go    // No camelCase
```

---

## Creating Your First File

### main.go - The Entry Point

Every Go executable needs a `main` package with a `main` function:

```go
package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    // This is where your program starts
    fmt.Println("Starting server...")
    
    // Set up routes
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello, World!")
    })
    
    // Start server
    log.Println("Server running on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### Understanding the Imports

```go
import (
    "fmt"      // Formatted I/O (like printf)
    "log"      // Logging with timestamps
    "net/http" // HTTP client and server
)
```

Standard library packages:
- No need to `go get` them
- Well-documented at [pkg.go.dev](https://pkg.go.dev/std)
- Highly optimized and stable

### http.HandleFunc Explained

```go
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    // w - Write the response here
    // r - Read the request from here
    fmt.Fprintf(w, "Hello!")
})
```

- `http.HandleFunc` - Registers a handler for a URL pattern
- `w http.ResponseWriter` - Interface to write HTTP response
- `r *http.Request` - Struct containing request data (method, headers, body, URL)

---

## Running and Building

### Running Directly

```bash
# Run without building a binary
go run main.go

# Run with multiple files
go run main.go helpers.go

# Run all Go files in directory
go run .
```

### Building a Binary

```bash
# Build for current OS/architecture
go build -o server

# Run the binary
./server
```

### Cross-Compilation

Go can easily build for different platforms:

```bash
# Build for Linux (from any OS)
GOOS=linux GOARCH=amd64 go build -o server-linux

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o server.exe

# Build for Mac
GOOS=darwin GOARCH=amd64 go build -o server-mac
```

### Build Flags

```bash
# Strip debug info (smaller binary)
go build -ldflags="-s -w" -o server

# Include version info
go build -ldflags="-X main.Version=1.0.0" -o server
```

### Other Useful Commands

```bash
# Format code (always do this!)
go fmt ./...

# Lint code
go vet ./...

# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...

# See documentation
go doc fmt.Println
```

---

## Setting Up VS Code

### Recommended Extensions

1. **Go** (golang.go) - Official Go extension
   - Auto-completion
   - Debugging
   - Auto-formatting on save

### settings.json

```json
{
    "[go]": {
        "editor.formatOnSave": true,
        "editor.codeActionsOnSave": {
            "source.organizeImports": true
        }
    },
    "go.lintTool": "golangci-lint",
    "go.lintOnSave": "package"
}
```

---

## Common Gotchas for New Go Developers

### 1. Unused Imports Are Errors

```go
import "fmt"  // Error if you don't use fmt!
```

Use the blank identifier to ignore:
```go
import _ "fmt"  // Won't error, but still executes init()
```

### 2. Unused Variables Are Errors

```go
x := 5  // Error: x declared but not used
```

### 3. No Semicolons (Usually)

Go automatically inserts semicolons. This matters for brace placement:

```go
// CORRECT
func main() {
    // ...
}

// WRONG - won't compile!
func main()
{
    // Go inserts semicolon after main(), causing syntax error
}
```

### 4. Capitalization = Visibility

```go
type User struct { }  // Public (exported)
type user struct { }  // Private (unexported)
```

---

## Next Steps

Now that your project is set up, proceed to:
- [03-building-blocks.md](03-building-blocks.md) - Build the CRUD API step by step
