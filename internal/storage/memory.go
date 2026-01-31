// Package storage provides data persistence implementations.
//
// This file contains an in-memory storage implementation.
// In a real application, you might have:
// - storage/memory.go (this file)
// - storage/postgres.go
// - storage/mysql.go
// - storage/redis.go
//
// Key concepts demonstrated:
// - Interface definition for abstraction
// - In-memory data storage with maps
// - Mutex for thread-safe access
// - Constructor functions (New...)
// - Pointer receivers for methods that modify state
package storage

import (
	"errors"
	"sync"
	"time"

	"github.com/yourusername/basic-crud-go/internal/models"
)

// Package-level errors for storage operations.
// These are "sentinel errors" - predefined values that callers can check.
var (
	// ErrNotFound is returned when a requested resource doesn't exist
	ErrNotFound = errors.New("resource not found")
)

// Storage defines the interface for user data operations.
//
// WHY AN INTERFACE?
//
// 1. Decoupling: Handlers don't know (or care) if data is in memory,
//    PostgreSQL, MongoDB, or anywhere else.
//
// 2. Testing: We can create a mock implementation for unit tests.
//
// 3. Flexibility: Easy to swap implementations without changing handlers.
//
// INTERFACE DESIGN TIPS:
//
// - Keep interfaces small (1-5 methods is ideal)
// - Define interfaces where they're used, not where they're implemented
// - "Accept interfaces, return structs"
type Storage interface {
	// GetAllUsers returns all users in storage
	GetAllUsers() []models.User

	// GetUserByID returns a user by their ID
	// Returns ErrNotFound if user doesn't exist
	GetUserByID(id int) (*models.User, error)

	// CreateUser adds a new user to storage
	// The user's ID will be set by the storage implementation
	CreateUser(user *models.User) error

	// UpdateUser updates an existing user
	// Returns ErrNotFound if user doesn't exist
	UpdateUser(id int, user *models.User) error

	// DeleteUser removes a user from storage
	// Returns ErrNotFound if user doesn't exist
	DeleteUser(id int) error
}

// MemoryStorage implements Storage using an in-memory map.
//
// STRUCT FIELDS:
//
// - users: map to store users by ID
// - nextID: auto-incrementing ID counter
// - mu: mutex for thread-safe access
//
// WHY sync.RWMutex?
//
// HTTP servers handle multiple requests concurrently (in goroutines).
// If two requests try to modify the map at the same time, we get a
// "data race" - undefined behavior that can crash the program.
//
// RWMutex allows:
// - Multiple readers at once (RLock)
// - Only one writer at a time (Lock)
// - No readers while writing
//
// This is better than sync.Mutex when reads are more common than writes.
type MemoryStorage struct {
	users  map[int]models.User
	nextID int
	mu     sync.RWMutex
}

// NewMemoryStorage creates and initializes a new MemoryStorage.
//
// WHY A CONSTRUCTOR FUNCTION?
//
// Go doesn't have constructors like other languages. Instead, we use
// "constructor functions" by convention, usually named New<Type>.
//
// This ensures:
// - The map is initialized (nil maps cause panics when written to)
// - nextID starts at 1
// - All fields are properly set up
//
// RETURN TYPE: *MemoryStorage
// We return a pointer because:
// 1. The struct is modified by its methods
// 2. Avoids copying the struct (with its mutex) on each call
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		users:  make(map[int]models.User), // Initialize the map!
		nextID: 1,
	}
}

// GetAllUsers returns all users as a slice.
//
// RECEIVER: (s *MemoryStorage)
// - s is the receiver variable (like 'this' or 'self')
// - *MemoryStorage means it's a pointer receiver
// - Even though we're only reading, we use pointer for consistency
//
// MUTEX: RLock/RUnlock
// - RLock allows multiple readers simultaneously
// - defer ensures unlock happens even if we panic
func (s *MemoryStorage) GetAllUsers() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Create a slice to hold all users
	// make([]Type, length, capacity)
	// length=0, capacity=len(s.users) for efficiency
	users := make([]models.User, 0, len(s.users))

	// range over map gives key, value pairs
	for _, user := range s.users {
		users = append(users, user)
	}

	return users
}

// GetUserByID returns a single user by ID.
//
// RETURN TYPE: (*models.User, error)
// - Pointer to User allows returning nil when not found
// - error for the failure case
// - This is idiomatic Go: (result, error)
func (s *MemoryStorage) GetUserByID(id int) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Map access with comma-ok idiom
	// user: the value (or zero value if not found)
	// exists: boolean indicating if key was found
	user, exists := s.users[id]
	if !exists {
		return nil, ErrNotFound
	}

	// Return pointer to a COPY of the user
	// &user creates a pointer to the local variable
	return &user, nil
}

// CreateUser adds a new user to storage.
//
// PARAMETER: *models.User
// - Pointer because we modify it (set ID, timestamps)
// - Caller sees these changes after the function returns
//
// MUTEX: Lock (not RLock)
// - We're modifying data, need exclusive access
func (s *MemoryStorage) CreateUser(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Set server-controlled fields
	user.ID = s.nextID
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	// Store a COPY of the user in the map
	// *user dereferences the pointer to get the value
	s.users[user.ID] = *user

	// Increment ID for next user
	s.nextID++

	return nil
}

// UpdateUser modifies an existing user.
func (s *MemoryStorage) UpdateUser(id int, user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if user exists
	existing, exists := s.users[id]
	if !exists {
		return ErrNotFound
	}

	// Update fields, preserving server-controlled ones
	user.ID = id
	user.CreatedAt = existing.CreatedAt // Keep original creation time
	user.UpdatedAt = time.Now()

	s.users[id] = *user

	return nil
}

// DeleteUser removes a user from storage.
func (s *MemoryStorage) DeleteUser(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if exists first
	if _, exists := s.users[id]; !exists {
		return ErrNotFound
	}

	// delete is a built-in function for maps
	delete(s.users, id)

	return nil
}
