// Package models - errors.go
// This file defines package-level errors for validation and business logic.
//
// Key concepts demonstrated:
// - Sentinel errors (predefined error values)
// - errors.New for simple errors
// - Package organization (separate file for errors)
package models

import "errors"

// Sentinel errors are predefined error values that can be compared with ==
// or errors.Is(). They're useful for:
// - Consistent error messages
// - Easy error checking in handlers
// - Documentation of possible errors
var (
	// ErrNameRequired is returned when name is empty
	ErrNameRequired = errors.New("name is required")

	// ErrEmailRequired is returned when email is empty
	ErrEmailRequired = errors.New("email is required")
)
