// Package handlers - tests
//
// This file demonstrates Go testing patterns:
// - Table-driven tests
// - HTTP handler testing with httptest
// - Mock implementations
//
// FILE NAMING:
// Test files must end with _test.go
// They're excluded from compiled binaries
//
// RUN TESTS:
// go test ./...                    - Run all tests
// go test -v ./...                 - Verbose output
// go test -cover ./...             - With coverage
// go test -run TestCreateUser ./...  - Run specific test
package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yourusername/basic-crud-go/internal/models"
	"github.com/yourusername/basic-crud-go/internal/storage"
)

// ============================================================================
// TESTING HTTP HANDLERS
// ============================================================================

// TestGetAllUsers tests the GetAllUsers handler.
//
// HTTPTEST PACKAGE:
// - httptest.NewRecorder() - Records HTTP response
// - httptest.NewRequest() - Creates test HTTP request
//
// No actual network is involved!
func TestGetAllUsers(t *testing.T) {
	// ARRANGE: Set up test fixtures
	store := storage.NewMemoryStorage()
	handler := NewUserHandler(store)

	// Add some test data
	store.CreateUser(&models.User{Name: "Alice", Email: "alice@test.com"})
	store.CreateUser(&models.User{Name: "Bob", Email: "bob@test.com"})

	// Create test request
	req := httptest.NewRequest("GET", "/users", nil)
	rec := httptest.NewRecorder()

	// ACT: Call the handler
	handler.GetAllUsers(rec, req)

	// ASSERT: Check the response

	// Check status code
	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	// Check Content-Type header
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	// Parse response body
	var users []models.User
	if err := json.NewDecoder(rec.Body).Decode(&users); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Check we got 2 users
	if len(users) != 2 {
		t.Errorf("expected 2 users, got %d", len(users))
	}
}

// TestCreateUser tests the CreateUser handler.
func TestCreateUser(t *testing.T) {
	// ARRANGE
	store := storage.NewMemoryStorage()
	handler := NewUserHandler(store)

	// Create request body
	body := `{"name": "Test User", "email": "test@example.com"}`
	req := httptest.NewRequest("POST", "/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	// ACT
	handler.CreateUser(rec, req)

	// ASSERT
	if rec.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	// Parse response
	var user models.User
	if err := json.NewDecoder(rec.Body).Decode(&user); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Verify user data
	if user.ID == 0 {
		t.Error("expected user to have an ID")
	}
	if user.Name != "Test User" {
		t.Errorf("expected name 'Test User', got '%s'", user.Name)
	}
	if user.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", user.Email)
	}
}

// ============================================================================
// TABLE-DRIVEN TESTS
// ============================================================================

// TestCreateUser_Validation tests validation with multiple cases.
//
// TABLE-DRIVEN TESTS:
// A common Go pattern where test cases are defined in a slice.
// Benefits:
// - Easy to add new cases
// - DRY (Don't Repeat Yourself)
// - Clear structure
func TestCreateUser_Validation(t *testing.T) {
	// Define test cases
	tests := []struct {
		name           string // Test name
		body           string // Request body
		expectedStatus int    // Expected HTTP status
		expectedError  string // Expected error message (substring)
	}{
		{
			name:           "empty body",
			body:           "",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid JSON",
		},
		{
			name:           "invalid JSON",
			body:           "{not valid json}",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid JSON",
		},
		{
			name:           "missing name",
			body:           `{"email": "test@example.com"}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "name is required",
		},
		{
			name:           "missing email",
			body:           `{"name": "Test User"}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "email is required",
		},
		{
			name:           "valid request",
			body:           `{"name": "Test User", "email": "test@example.com"}`,
			expectedStatus: http.StatusCreated,
			expectedError:  "", // No error expected
		},
	}

	// Run each test case
	for _, tt := range tests {
		// t.Run creates a sub-test
		// Each sub-test runs independently
		// Output shows which specific test failed
		t.Run(tt.name, func(t *testing.T) {
			// Fresh storage for each test
			store := storage.NewMemoryStorage()
			handler := NewUserHandler(store)

			req := httptest.NewRequest("POST", "/users", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.CreateUser(rec, req)

			// Check status
			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			// Check error message if expected
			if tt.expectedError != "" {
				if !bytes.Contains(rec.Body.Bytes(), []byte(tt.expectedError)) {
					t.Errorf("expected error containing '%s', got '%s'",
						tt.expectedError, rec.Body.String())
				}
			}
		})
	}
}

// ============================================================================
// TESTING TIP: MOCKS
// ============================================================================

// MockStorage is a mock implementation of storage.Storage for testing.
//
// WHY MOCK?
// - Control the behavior (simulate errors, specific responses)
// - No side effects (no actual data changes)
// - Fast (no database connections)
//
// Because Storage is an interface, we can easily create a mock!
type MockStorage struct {
	users     map[int]models.User
	createErr error // Set this to simulate creation error
	getErr    error // Set this to simulate get error
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		users: make(map[int]models.User),
	}
}

func (m *MockStorage) GetAllUsers() []models.User {
	users := make([]models.User, 0, len(m.users))
	for _, u := range m.users {
		users = append(users, u)
	}
	return users
}

func (m *MockStorage) GetUserByID(id int) (*models.User, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	user, ok := m.users[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return &user, nil
}

func (m *MockStorage) CreateUser(user *models.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	user.ID = len(m.users) + 1
	m.users[user.ID] = *user
	return nil
}

func (m *MockStorage) UpdateUser(id int, user *models.User) error {
	if _, ok := m.users[id]; !ok {
		return storage.ErrNotFound
	}
	user.ID = id
	m.users[id] = *user
	return nil
}

func (m *MockStorage) DeleteUser(id int) error {
	if _, ok := m.users[id]; !ok {
		return storage.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

// TestGetUserByID_NotFound tests the not found case using a mock.
func TestGetUserByID_NotFound(t *testing.T) {
	// Use mock storage
	store := NewMockStorage()
	handler := NewUserHandler(store)

	// We need to simulate the router extracting the ID
	// Since we're testing the handler directly, we need to create
	// a request with the context that our handler expects
	req := httptest.NewRequest("GET", "/users/999", nil)
	rec := httptest.NewRecorder()

	// Normally the router would add params to context
	// For this test, we'll just verify the storage returns not found
	// when GetUserByID is called with a non-existent ID

	// Actually call the handler (it will try to get param "id" which is empty)
	// This demonstrates that we need integration tests for full coverage
	handler.GetUserByID(rec, req)

	// Without router context, we'll get a bad request (invalid ID)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}
