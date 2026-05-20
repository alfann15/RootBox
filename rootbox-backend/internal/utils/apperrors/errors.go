package apperrors

import "fmt"

// AppError adalah error custom dengan HTTP status code dan error code.
type AppError struct {
	Status  int
	Code    string
	Message string
	Details any
	Cause   error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

// Unwrap untuk errors.Is / errors.As compatibility.
func (e *AppError) Unwrap() error {
	return e.Cause
}

// WithDetails menambahkan detail (misal field validation errors) ke AppError.
// Return new AppError supaya pre-defined error tidak ter-mutate.
func (e *AppError) WithDetails(details any) *AppError {
	return &AppError{
		Status:  e.Status,
		Code:    e.Code,
		Message: e.Message,
		Details: details,
		Cause:   e.Cause,
	}
}

// New membuat AppError baru.
func New(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

// Wrap membungkus error existing dengan AppError.
func Wrap(err error, status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message, Cause: err}
}

// =============================================================================
// Predefined Errors (kode mengacu API_SPEC.md)
// =============================================================================

var (
	// 400
	ErrValidation = func(details string) *AppError {
		return New(400, "VALIDATION_ERROR", details)
	}
	ErrInvalidToken = New(400, "INVALID_TOKEN", "Token is invalid or malformed")
	ErrTokenExpired = New(400, "TOKEN_EXPIRED", "Token has expired")
	ErrTokenUsed    = New(400, "TOKEN_USED", "Token has already been used")
	ErrBadRequest   = func(msg string) *AppError {
		return New(400, "BAD_REQUEST", msg)
	}

	// 401
	ErrInvalidCredentials = New(401, "INVALID_CREDENTIALS", "Invalid email/username or password")
	ErrUnauthorized       = New(401, "UNAUTHORIZED", "Authentication required")
	ErrJWTInvalid         = New(401, "TOKEN_INVALID", "JWT is invalid or malformed")
	ErrJWTExpired         = New(401, "TOKEN_EXPIRED", "JWT has expired")

	// 403
	ErrForbidden          = New(403, "FORBIDDEN", "You do not have permission to perform this action")
	ErrAccountUnverified  = New(403, "ACCOUNT_UNVERIFIED", "Please verify your email before logging in")
	ErrAccountSuspended   = New(403, "ACCOUNT_SUSPENDED", "Your account has been suspended")
	ErrCurrentPasswordWrong = New(403, "CURRENT_PASSWORD_WRONG", "Current password is incorrect")

	// 404
	ErrNotFound     = New(404, "NOT_FOUND", "Resource not found")
	ErrUserNotFound = New(404, "NOT_FOUND", "User not found")

	// 409
	ErrUsernameTaken = New(409, "USERNAME_TAKEN", "Username is already taken")
	ErrEmailTaken    = New(409, "EMAIL_TAKEN", "Email is already registered")

	// 429
	ErrAccountLocked = New(429, "ACCOUNT_LOCKED", "Too many failed login attempts. Try again later")
	ErrRateLimit     = New(429, "RATE_LIMIT_EXCEEDED", "Too many requests, please slow down")

	// 500
	ErrInternal = New(500, "INTERNAL_ERROR", "Internal server error")
)
