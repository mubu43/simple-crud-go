// Package main is the entry point for the application.
//
// In Go, the main package is special:
// - It defines an executable program (not a library)
// - Must have a main() function
// - main() is called automatically when the program starts
//
// This file demonstrates:
// - Application initialization and wiring
// - HTTP server setup
// - Graceful shutdown (optional but recommended)
// - Logging
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourusername/basic-crud-go/internal/handlers"
	"github.com/yourusername/basic-crud-go/internal/router"
	"github.com/yourusername/basic-crud-go/internal/storage"
)

// main is the entry point of the application.
//
// WHAT HAPPENS HERE:
// 1. Create dependencies (storage)
// 2. Create handlers with dependencies
// 3. Set up routes
// 4. Start the HTTP server
//
// This is called "composition root" or "main wire-up".
// All the dependency injection happens here.
func main() {
	// ========================================================================
	// STEP 1: Create Storage
	// ========================================================================
	// In a real app, you might:
	// - Read database connection string from environment
	// - Create a database connection pool
	// - Pass that to a database storage implementation
	store := storage.NewMemoryStorage()

	log.Println("Storage initialized")

	// ========================================================================
	// STEP 2: Create Handlers
	// ========================================================================
	// Pass storage to handlers (dependency injection)
	// Handlers don't know about MemoryStorage specifically,
	// they just know they have "something that implements Storage"
	userHandler := handlers.NewUserHandler(store)

	log.Println("Handlers initialized")

	// ========================================================================
	// STEP 3: Set Up Router
	// ========================================================================
	r := router.NewRouter()

	// Health check endpoint
	// This is useful for:
	// - Load balancer health checks
	// - Kubernetes liveness/readiness probes
	// - Quick manual verification
	r.GET("/health", healthCheck)

	// User CRUD routes
	// RESTful conventions:
	// GET    /users      - List all users
	// POST   /users      - Create a user
	// GET    /users/{id} - Get one user
	// PUT    /users/{id} - Update a user (full replacement)
	// DELETE /users/{id} - Delete a user
	r.GET("/users", userHandler.GetAllUsers)
	r.POST("/users", userHandler.CreateUser)
	r.GET("/users/{id}", userHandler.GetUserByID)
	r.PUT("/users/{id}", userHandler.UpdateUser)
	r.DELETE("/users/{id}", userHandler.DeleteUser)

	log.Println("Routes registered")

	// ========================================================================
	// STEP 4: Start Server
	// ========================================================================
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create server with timeouts
	// This is better than http.ListenAndServe for production
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second, // Time to read request
		WriteTimeout: 15 * time.Second, // Time to write response
		IdleTimeout:  60 * time.Second, // Time to keep connection open
	}

	// ========================================================================
	// STEP 5: Graceful Shutdown
	// ========================================================================
	// This ensures in-flight requests complete before shutdown
	//
	// We start the server in a goroutine so we can listen for
	// shutdown signals in the main goroutine

	// Channel to signal when server is done
	done := make(chan bool)

	// Listen for interrupt signals in a goroutine
	go func() {
		// Create channel for OS signals
		sigChan := make(chan os.Signal, 1)

		// Notify on SIGINT (Ctrl+C) and SIGTERM (kill command)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

		// Block until we receive a signal
		sig := <-sigChan
		log.Printf("Received signal: %v", sig)

		// Create context with timeout for shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Graceful shutdown
		// Stops accepting new connections
		// Waits for existing connections to finish
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}

		close(done)
	}()

	// Start server
	log.Printf("Server starting on http://localhost:%s", port)
	log.Println("Press Ctrl+C to stop")
	log.Println("")
	log.Println("Try these commands:")
	log.Printf("  curl http://localhost:%s/health", port)
	log.Printf("  curl http://localhost:%s/users", port)
	log.Printf("  curl -X POST http://localhost:%s/users -H 'Content-Type: application/json' -d '{\"name\":\"John\",\"email\":\"john@example.com\"}'", port)

	// ListenAndServe blocks until server is shut down
	// It returns ErrServerClosed on graceful shutdown
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}

	// Wait for graceful shutdown to complete
	<-done
	log.Println("Server stopped gracefully")
}

// healthCheck handles the /health endpoint.
// This is a simple handler, not tied to any struct.
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "healthy", "service": "basic-crud-go"}`))
}
