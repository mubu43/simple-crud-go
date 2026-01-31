// Package handlers contains HTTP request handlers.
//
// Handlers are responsible for:
// - Parsing HTTP requests (reading JSON, path params, query params)
// - Calling business logic or storage
// - Formatting HTTP responses
//
// Handlers should NOT contain business logic - they're the "glue"
// between HTTP and your application.
//
// Key concepts demonstrated:
// - Struct with methods as handlers
// - Dependency injection (storage passed to constructor)
// - JSON encoding/decoding
// - HTTP response writing
// - Error handling in HTTP context
package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/yourusername/basic-crud-go/internal/models"
	"github.com/yourusername/basic-crud-go/internal/router"
	"github.com/yourusername/basic-crud-go/internal/storage"
)

// UserHandler handles HTTP requests for user operations.
//
// STRUCT FIELDS:
// - storage: interface type, not concrete type
//
// WHY INTERFACE?
// UserHandler doesn't know (or care) about MemoryStorage.
// It just knows it has something that can store users.
// This allows us to:
// - Test with mock storage
// - Swap to PostgreSQL without changing handlers
type UserHandler struct {
	storage storage.Storage
}

// NewUserHandler creates a new UserHandler with the given storage.
//
// DEPENDENCY INJECTION:
// The handler receives its dependencies through the constructor.
// It doesn't create them itself. This pattern:
// - Makes dependencies explicit
// - Makes testing easy (inject mocks)
// - Follows "composition over inheritance"
//
// Parameter type is storage.Storage (interface), not *storage.MemoryStorage
// This allows any storage implementation to be passed in.
func NewUserHandler(s storage.Storage) *UserHandler {
	return &UserHandler{
		storage: s,
	}
}

// GetAllUsers handles GET /users
//
// HTTP HANDLER SIGNATURE:
// func(w http.ResponseWriter, r *http.Request)
//
// - w: Where you write the response (body, headers, status)
// - r: The incoming request (method, URL, headers, body)
//
// This is a METHOD on UserHandler (note the receiver).
// This allows us to access h.storage inside the handler.
func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	// Get all users from storage
	users := h.storage.GetAllUsers()

	// Write JSON response
	// writeJSON is a helper function defined below
	writeJSON(w, http.StatusOK, users)
}

// GetUserByID handles GET /users/{id}
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	// Get the "id" parameter from the URL path
	// Our router stores path params in the request context
	idStr := router.GetParam(r, "id")

	// Convert string to int
	// strconv.Atoi returns (int, error)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return // IMPORTANT: Stop execution after error!
	}

	// Get user from storage
	user, err := h.storage.GetUserByID(id)
	if err != nil {
		// Check if it's a "not found" error
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
		} else {
			// Log internal errors, don't expose details to client
			log.Printf("error getting user: %v", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// Decode JSON request body
	var req models.CreateUserRequest

	// json.NewDecoder reads from r.Body (an io.Reader)
	// Decode unmarshals JSON into the struct
	// We pass &req (pointer) so Decode can modify it
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// Validate the request
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Create user model from request
	user := &models.User{
		Name:  req.Name,
		Email: req.Email,
	}

	// Save to storage
	// CreateUser sets ID and timestamps
	if err := h.storage.CreateUser(user); err != nil {
		log.Printf("error creating user: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	// Return created user with 201 status
	writeJSON(w, http.StatusCreated, user)
}

// UpdateUser handles PUT /users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	// Get and validate ID
	idStr := router.GetParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Decode request body
	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// Validate
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Create user model for update
	user := &models.User{
		Name:  req.Name,
		Email: req.Email,
	}

	// Update in storage
	if err := h.storage.UpdateUser(id, user); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
		} else {
			log.Printf("error updating user: %v", err)
			writeError(w, http.StatusInternalServerError, "failed to update user")
		}
		return
	}

	// Return updated user
	writeJSON(w, http.StatusOK, user)
}

// DeleteUser handles DELETE /users/{id}
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	// Get and validate ID
	idStr := router.GetParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Delete from storage
	if err := h.storage.DeleteUser(id); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
		} else {
			log.Printf("error deleting user: %v", err)
			writeError(w, http.StatusInternalServerError, "failed to delete user")
		}
		return
	}

	// 204 No Content - successful deletion, no body
	w.WriteHeader(http.StatusNoContent)
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// Response represents a standard API response.
// Used for error responses to provide consistent format.
type Response struct {
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// writeJSON writes a JSON response with the given status code.
//
// RESPONSE WRITING ORDER:
// 1. Set headers (Content-Type)
// 2. Write status code (WriteHeader)
// 3. Write body (Encode)
//
// This order is CRITICAL! Headers must be set before WriteHeader,
// and WriteHeader must be called before writing the body.
// (Though in Go, writing to body auto-sends a 200 if no status was set)
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// json.NewEncoder(w) creates an encoder that writes to w
	// Encode(data) marshals data to JSON and writes it
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// At this point, headers are already sent
		// We can only log the error
		log.Printf("error encoding response: %v", err)
	}
}

// writeError writes an error response in JSON format.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, Response{Error: message})
}
