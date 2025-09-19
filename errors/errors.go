// Package errors defines custom error types for the news-chat application.
//
// This package contains specific error types that provide type-safe error handling
// across the application layers. Each error type represents a specific error condition
// and can carry relevant context information.
package errors

// Error codes for consistent error identification across frontend and backend
const (
	CodePreferenceVectorRequired = "PREFERENCE_VECTOR_REQUIRED"
	CodeUserNotFound             = "USER_NOT_FOUND"
	CodeInvalidInput             = "INVALID_INPUT"
	CodeUnauthorized             = "UNAUTHORIZED"
	CodeForbidden                = "FORBIDDEN"
)

// ErrorResponse provides a consistent structure for API error responses
type ErrorResponse struct {
	Error struct {
		Code    string         `json:"code"`
		Message string         `json:"message"`
		Context map[string]any `json:"context,omitempty"`
	} `json:"error"`
}

// NewErrorResponse creates a standardized error response
func NewErrorResponse(code, message string, context map[string]any) ErrorResponse {
	resp := ErrorResponse{}
	resp.Error.Code = code
	resp.Error.Message = message
	resp.Error.Context = context
	return resp
}