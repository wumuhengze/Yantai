// Package errors provides the business error types and error codes for Yantai.
//
// This is a Tier 0 package — it must not import any other Yantai package.
// Users can import it standalone for error construction and inspection.
package errors

import "fmt"

// ---------------------------------------------------------------------------
// Error codes (5-digit: first 3 = HTTP status, last 2 = sub-code)
// ---------------------------------------------------------------------------

const (
	// CodeOK indicates success.
	CodeOK = 0

	// CodeBadRequest is the generic bad request bucket (HTTP 400).
	CodeBadRequest = 40000

	// CodeUnauthorized indicates missing or invalid authentication (HTTP 401).
	CodeUnauthorized = 40100

	// CodeForbidden indicates insufficient permissions (HTTP 403).
	CodeForbidden = 40300

	// CodeNotFound indicates the requested resource does not exist (HTTP 404).
	CodeNotFound = 40400

	// CodeConflict indicates a resource conflict (HTTP 409).
	CodeConflict = 40900

	// CodeInternal is the generic internal server error bucket (HTTP 500).
	CodeInternal = 50000
)

// ---------------------------------------------------------------------------
// FieldError
// ---------------------------------------------------------------------------

// FieldError represents a field-level validation error.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ---------------------------------------------------------------------------
// BusinessError
// ---------------------------------------------------------------------------

// BusinessError represents an application-level business error.
//
// It implements the error interface and is compatible with errors.Is / errors.As
// from the standard library. The Is method compares errors by their Code value.
type BusinessError struct {
	Code    int          `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details"`
}

// Error returns a human-readable string representation and satisfies the error
// interface.
func (e *BusinessError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// Unwrap returns nil. BusinessError does not wrap another error, but this
// method enables compatibility with errors.Is / errors.As from the standard
// library.
func (e *BusinessError) Unwrap() error {
	return nil
}

// Is returns true when target is a *BusinessError with the same Code value.
// This allows callers to use errors.Is for code-based matching.
func (e *BusinessError) Is(target error) bool {
	t, ok := target.(*BusinessError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// HTTPStatus extracts the HTTP status code from the business error code.
// The status code is derived by truncating the last two sub-code digits.
// CodeOK (0) maps to HTTP 200.
func (e *BusinessError) HTTPStatus() int {
	if e.Code == CodeOK {
		return 200
	}
	return e.Code / 100
}

// ---------------------------------------------------------------------------
// Constructors
// ---------------------------------------------------------------------------

// NewBusiness creates a new BusinessError with the given code and message.
// Details is initialised as an empty slice so JSON serialisation produces []
// rather than null.
func NewBusiness(code int, message string) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: message,
		Details: make([]FieldError, 0),
	}
}

// New is an alias for NewBusiness, provided as a shorthand per DESIGN.md
// convention.
func New(code int, message string) *BusinessError {
	return NewBusiness(code, message)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// FromError attempts to extract a *BusinessError from err via type assertion.
// It returns the BusinessError and true on success, or nil and false if err
// is nil or not a *BusinessError.
func FromError(err error) (*BusinessError, bool) {
	be, ok := err.(*BusinessError)
	return be, ok
}
