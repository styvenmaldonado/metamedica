package apperror

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// ErrNotImplemented is returned when a feature or method is not yet implemented.
var ErrNotImplemented = errors.New("not implemented")
var ErrConsentRequired = NewAppError(errors.New("consent required"), ErrCodeConsentRequired)
var ErrNoChanges = NewAppError(errors.New("no changes to apply"), ErrCodeNoChanges)

// AppError represents a custom application error with a code, message, and HTTP status.
type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HttpStatus int    `json:"-"`
}

// Error implements the error interface for AppError.
func (e *AppError) Error() string {
	return fmt.Sprintf("Error Code: %s, Message: %s, HTTP Status: %d", e.Code, e.Message, e.HttpStatus)
}

// Predefined error codes
const (
	ErrCodeValidation                  = "VAL-001"
	ErrCodeDB                          = "DB-001"
	ErrCodeDBSave                      = "DB-002"
	ErrCodeDBDelete                    = "DB-003"
	ErrCodeUOWStart                    = "UOW-001"
	ErrCodeUOWCommit                   = "UOW-002"
	ErrCodeRoleNotFound                = "ROL-002"
	ErrCodeRoleInUse                   = "ROL-003"
	ErrCodeUserRoleLimitExceeded       = "USR-011"
	ErrCodeUserRoleAlreadyExists       = "USR-012"
	ErrCodeUserRoleNotAssigned         = "USR-013"
	ErrCodeUserExists                  = "USR-002"
	ErrCodeUserNotFound                = "USR-006"
	ErrCodeInvalidCredentials          = "AUTH-002"
	ErrCodePasswordHash                = "USR-003"
	ErrCodeOutboxSave                  = "OUT-001"
	ErrCodeAuth                        = "AUTH-001"
	ErrCodeMFA                         = "MFA-001"
	ErrCodeMFAAlreadyEnrolled          = "MFA-002"
	ErrCodeMFAGenerationFailed         = "MFA-003"
	ErrCodeMFAPendingEnrollmentExpired = "MFA-004"
	ErrCodeInvalidMFAVerificationCode  = "MFA-005"
	ErrCodeMFAEnrollmentRequired       = "MFA-006"
	ErrCodeOTPGeneration               = "OTP-001"
	ErrCodePasswordReset               = "PR-001"
	ErrCodeTenantNotFound              = "TNT-004"
	ErrCodeTenantInvalidMFAStatus      = "TNT-006"
	ErrCodeTenantMismatch              = "TNT-007"
	ErrCodeJSONMarshal                 = "JSON-001"
	ErrCodeClientNotFound              = "CLI-001"
	ErrCodeGroupExists                 = "GRP-001"
	ErrCodeGroupNotFound               = "GRP-002"
	ErrCodeUserGroupAlreadyExists      = "GRP-003"
	ErrCodeUserGroupNotAssigned        = "GRP-004"
	ErrCodeConsentRequired             = "CON-001"
	ErrCodeInternal                    = "SYS-001"
	ErrCodeNoChanges                   = "NOC-001"
	ErrCodeUnauthorized                = "AUTH-003"
	ErrCodeForbidden                   = "AUTH-004"
	ErrCodeUserDeactivated             = "AUTH-005"
	ErrCodeClientDeactivated           = "CLI-005"
	ErrCodeInvalidToken                = "AUTH-006"
	ErrCodeTokenExpired                = "AUTH-007"
)

var errorStatusMap = map[string]int{
	ErrCodeValidation:                  http.StatusBadRequest,
	ErrCodeDB:                          http.StatusInternalServerError,
	ErrCodeDBSave:                      http.StatusInternalServerError,
	ErrCodeDBDelete:                    http.StatusInternalServerError,
	ErrCodeUOWStart:                    http.StatusInternalServerError,
	ErrCodeUOWCommit:                   http.StatusInternalServerError,
	ErrCodeRoleNotFound:                http.StatusNotFound,
	ErrCodeRoleInUse:                   http.StatusConflict,
	ErrCodeUserRoleLimitExceeded:       http.StatusBadRequest,
	ErrCodeUserRoleAlreadyExists:       http.StatusConflict,
	ErrCodeUserRoleNotAssigned:         http.StatusBadRequest,
	ErrCodeUserExists:                  http.StatusConflict,
	ErrCodeUserNotFound:                http.StatusNotFound,
	ErrCodeInvalidCredentials:          http.StatusUnauthorized,
	ErrCodePasswordHash:                http.StatusInternalServerError,
	ErrCodeOutboxSave:                  http.StatusInternalServerError,
	ErrCodeAuth:                        http.StatusInternalServerError,
	ErrCodeMFA:                         http.StatusInternalServerError,
	ErrCodeMFAAlreadyEnrolled:          http.StatusConflict,
	ErrCodeMFAGenerationFailed:         http.StatusInternalServerError,
	ErrCodeMFAPendingEnrollmentExpired: http.StatusGone, // 410 Gone for expired resources
	ErrCodeInvalidMFAVerificationCode:  http.StatusUnauthorized,
	ErrCodeMFAEnrollmentRequired:       http.StatusForbidden,
	ErrCodeOTPGeneration:               http.StatusInternalServerError, // New: status for OTP generation errors
	ErrCodePasswordReset:               http.StatusInternalServerError,
	ErrCodeTenantNotFound:              http.StatusNotFound,
	ErrCodeTenantInvalidMFAStatus:      http.StatusBadRequest,
	ErrCodeTenantMismatch:              http.StatusBadRequest,
	ErrCodeJSONMarshal:                 http.StatusInternalServerError,
	ErrCodeClientNotFound:              http.StatusNotFound,
	ErrCodeGroupExists:                 http.StatusConflict,
	ErrCodeGroupNotFound:               http.StatusNotFound,
	ErrCodeUserGroupAlreadyExists:      http.StatusConflict,
	ErrCodeUserGroupNotAssigned:        http.StatusBadRequest,
	ErrCodeConsentRequired:             http.StatusFound,
	ErrCodeInternal:                    http.StatusInternalServerError,
	ErrCodeNoChanges:                   http.StatusBadRequest,
	ErrCodeUnauthorized:                http.StatusUnauthorized,
	ErrCodeForbidden:                   http.StatusForbidden,
	ErrCodeUserDeactivated:             http.StatusForbidden,
	ErrCodeClientDeactivated:           http.StatusForbidden,
	ErrCodeInvalidToken:                http.StatusBadRequest,
	ErrCodeTokenExpired:                http.StatusBadRequest,
}

// NewAppError creates a new AppError instance with a predefined message and HTTP status based on the error code.
func NewAppError(err error, code string) *AppError {
	var msg string
	var appErr *AppError
	if errors.As(err, &appErr) {
		// If the input error is already an AppError, use its message directly
		msg = appErr.Message
	} else if err != nil {
		msg = err.Error()
	} else {
		msg = "An unexpected error occurred."
	}

	httpStatus, ok := errorStatusMap[code]
	if !ok {
		httpStatus = http.StatusInternalServerError
	}

	// SECURITY: Mask internal errors in production-like environments
	// We're checking status code >= 500.
	if httpStatus >= 500 {
		// Log the actual error here if you had a logger passed in, or rely on caller logging.
		// For now, we overwrite the message exposed to the client.
		msg = "Internal Server Error"
	}

	// CUSTOM OVERRIDE: Enforce standard message for Unauthorized error as requested
	if code == ErrCodeUnauthorized {
		msg = "Unauthorized"
	}

	return &AppError{
		Code:       code,
		Message:    msg,
		HttpStatus: httpStatus,
	}
}

// RespondWithError writes the error response in JSON format.
func RespondWithError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	var appErr *AppError
	if errors.As(err, &appErr) {
		w.WriteHeader(appErr.HttpStatus)
		_ = json.NewEncoder(w).Encode(appErr)
		return
	}

	w.WriteHeader(http.StatusInternalServerError)
	_ = json.NewEncoder(w).Encode(&AppError{
		Code:       ErrCodeInternal,
		Message:    "Internal Server Error",
		HttpStatus: http.StatusInternalServerError,
	})
}
