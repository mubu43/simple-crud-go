// Package router provides a simple HTTP router implementation.
//
// The standard library's http.ServeMux is limited:
// - No path parameters (/users/{id})
// - No method-based routing (GET vs POST on same path)
//
// Building a custom router teaches you:
// - How the http.Handler interface works
// - How frameworks like Gin, Chi, and Echo handle routing
// - Context for passing request-scoped values
//
// Key concepts demonstrated:
// - Implementing http.Handler interface
// - Context for passing values
// - String manipulation for pattern matching
package router

import (
	"context"
	"net/http"
	"strings"
)

// paramsKey is a custom type for context keys.
//
// WHY A CUSTOM TYPE?
// Using a custom type prevents collisions with other packages
// that might use the same string as a context key.
// This is a Go best practice for context values.
type paramsKey struct{}

// Route represents a single registered route.
type Route struct {
	Method  string           // HTTP method (GET, POST, etc.)
	Pattern string           // URL pattern (e.g., "/users/{id}")
	Handler http.HandlerFunc // Function to handle the request
}

// Router is a simple HTTP router that supports path parameters.
//
// It implements http.Handler, so it can be passed to http.ListenAndServe.
type Router struct {
	routes []Route
}

// NewRouter creates a new Router instance.
func NewRouter() *Router {
	return &Router{
		routes: []Route{},
	}
}

// Handle registers a new route.
//
// Pattern syntax:
// - Static segments: "/users", "/api/v1"
// - Parameters: "{id}", "{name}"
//
// Example:
//
//	r.Handle("GET", "/users/{id}", handler)
func (r *Router) Handle(method, pattern string, handler http.HandlerFunc) {
	r.routes = append(r.routes, Route{
		Method:  method,
		Pattern: pattern,
		Handler: handler,
	})
}

// ServeHTTP implements the http.Handler interface.
//
// THIS IS THE KEY METHOD!
//
// http.Handler interface:
//
//	type Handler interface {
//	    ServeHTTP(ResponseWriter, *Request)
//	}
//
// Any type that has this method can handle HTTP requests.
// http.ListenAndServe accepts an http.Handler as second parameter.
//
// HOW IT WORKS:
// 1. For each registered route, check if it matches the request
// 2. If method and pattern match, extract parameters and call handler
// 3. If no match, return 404
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Try each route in order
	for _, route := range r.routes {
		// Check if pattern matches and extract parameters
		matches, params := matchPattern(route.Pattern, req.URL.Path)

		if matches && route.Method == req.Method {
			// Store params in context so handler can access them
			ctx := context.WithValue(req.Context(), paramsKey{}, params)

			// req.WithContext creates a shallow copy with new context
			route.Handler(w, req.WithContext(ctx))
			return
		}
	}

	// No route matched
	http.NotFound(w, req)
}

// matchPattern checks if a URL path matches a pattern and extracts parameters.
//
// Examples:
//
//	matchPattern("/users/{id}", "/users/123")
//	  -> true, map[string]string{"id": "123"}
//
//	matchPattern("/users/{id}/posts/{postId}", "/users/1/posts/42")
//	  -> true, map[string]string{"id": "1", "postId": "42"}
//
//	matchPattern("/users", "/posts")
//	  -> false, nil
func matchPattern(pattern, path string) (bool, map[string]string) {
	// Split both into segments
	// "/users/{id}" -> ["", "users", "{id}"]
	patternParts := strings.Split(pattern, "/")
	pathParts := strings.Split(path, "/")

	// Must have same number of segments
	if len(patternParts) != len(pathParts) {
		return false, nil
	}

	params := make(map[string]string)

	for i, patternPart := range patternParts {
		pathPart := pathParts[i]

		// Check if this is a parameter (e.g., "{id}")
		if strings.HasPrefix(patternPart, "{") && strings.HasSuffix(patternPart, "}") {
			// Extract parameter name without braces
			paramName := patternPart[1 : len(patternPart)-1]
			params[paramName] = pathPart
		} else if patternPart != pathPart {
			// Static part doesn't match
			return false, nil
		}
	}

	return true, params
}

// GetParam retrieves a path parameter from the request context.
//
// Usage in handlers:
//
//	func GetUser(w http.ResponseWriter, r *http.Request) {
//	    id := router.GetParam(r, "id")
//	    // id is "123" for path "/users/123"
//	}
func GetParam(r *http.Request, name string) string {
	params := GetParams(r)
	return params[name]
}

// GetParams retrieves all path parameters from the request context.
//
// TYPE ASSERTION:
// ctx.Value() returns interface{}, so we need to assert the actual type.
//
//	params, ok := ctx.Value(key).(map[string]string)
//
// If the assertion fails (wrong type or nil), ok is false.
func GetParams(r *http.Request) map[string]string {
	params, ok := r.Context().Value(paramsKey{}).(map[string]string)
	if !ok {
		return make(map[string]string)
	}
	return params
}

// Convenience methods for common HTTP methods

// GET registers a route for GET requests.
func (r *Router) GET(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodGet, pattern, handler)
}

// POST registers a route for POST requests.
func (r *Router) POST(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodPost, pattern, handler)
}

// PUT registers a route for PUT requests.
func (r *Router) PUT(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodPut, pattern, handler)
}

// DELETE registers a route for DELETE requests.
func (r *Router) DELETE(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodDelete, pattern, handler)
}

// PATCH registers a route for PATCH requests.
func (r *Router) PATCH(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodPatch, pattern, handler)
}
