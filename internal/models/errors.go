// Package models defines shared data structures used across the application.
package models

// ValidationError describes a single validation failure.
type ValidationError struct {
	Loc  []any  `json:"loc"`
	Msg  string `json:"msg"`
	Type string `json:"type"`
}

// HTTPValidationError wraps a list of validation errors.
type HTTPValidationError struct {
	Detail []ValidationError `json:"detail"`
}

// AuthResponse is the standard authentication response body.
type AuthResponse struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}
