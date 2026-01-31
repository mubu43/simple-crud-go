// Package models defines the data structures used throughout the application.
// In Go, models are typically simple structs with JSON tags for serialization.
//
// Key concepts demonstrated:
// - Struct definition with JSON tags
// - Exported (public) vs unexported (private) fields
// - Time handling with the time package
package models

import "time"

// User represents a user entity in our system.
//
// IMPORTANT Go Concepts:
//
// 1. Struct Tags (the `json:"..."` parts):
//    - Tell the JSON encoder/decoder what field names to use
//    - Format: `tagname:"value,option1,option2"`
//    - Common options: omitempty (skip if zero value), - (never include)
//
// 2. Field Visibility:
//    - Capitalized fields (ID, Name) are EXPORTED (public)
//    - lowercase fields would be unexported (private)
//    - JSON encoding only works with exported fields!
//
// 3. Zero Values:
//    - If you create User{}, all fields get their zero values:
//      ID=0, Name="", Email="", CreatedAt=time.Time{}, UpdatedAt=time.Time{}
type User struct {
	// ID is the unique identifier for the user.
	// In a real app, this might be a UUID or database-generated ID.
	ID int `json:"id"`

	// Name is the user's display name.
	Name string `json:"name"`

	// Email is the user's email address.
	Email string `json:"email"`

	// CreatedAt stores when the user was created.
	// time.Time is Go's standard time type.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt stores when the user was last modified.
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserRequest represents the data needed to create a new user.
//
// Why separate from User?
// - User has fields set by the server (ID, CreatedAt, UpdatedAt)
// - Request only contains what the client should send
// - This separation is a common API design pattern
type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// UpdateUserRequest represents the data for updating an existing user.
//
// Note: In a more complete implementation, you might want:
// - Pointer fields (*string) to distinguish "not provided" from "empty string"
// - A separate validation method
type UpdateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Validate checks if the CreateUserRequest has valid data.
//
// This is a METHOD on CreateUserRequest.
// The (r CreateUserRequest) is called the RECEIVER.
// It's like 'this' in other languages, but explicit.
//
// We use a value receiver (not pointer) because:
// - We don't need to modify the struct
// - The struct is small (just two strings)
func (r CreateUserRequest) Validate() error {
	if r.Name == "" {
		return ErrNameRequired
	}
	if r.Email == "" {
		return ErrEmailRequired
	}
	return nil
}

// Validate checks if the UpdateUserRequest has valid data.
func (r UpdateUserRequest) Validate() error {
	if r.Name == "" {
		return ErrNameRequired
	}
	if r.Email == "" {
		return ErrEmailRequired
	}
	return nil
}
