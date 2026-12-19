package errorspkg

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound       = errors.New("not_found")
	ErrAlreadyExists  = errors.New("already_exists")
	ErrAlreadyVoted   = errors.New("already_voted")
	ErrInvalidInput   = errors.New("invalid_input")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrInternalServer = errors.New("internal_server_error")
)

type AppError struct {
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewAppError(code, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

func ErrCandidateNotFound(id interface{}) *AppError {
	return NewAppError("CANDIDATE_NOT_FOUND", fmt.Sprintf("candidate with id %v not found", id), ErrNotFound)
}

func ErrVoterNotFound(id interface{}) *AppError {
	return NewAppError("VOTER_NOT_FOUND", fmt.Sprintf("voter with id %v not found", id), ErrNotFound)
}

func ErrAdminNotFound(id interface{}) *AppError {
	return NewAppError("ADMIN_NOT_FOUND", fmt.Sprintf("admin %v not found", id), ErrNotFound)
}

func ErrRefreshTokenNotFound(id interface{}) *AppError {
	return NewAppError("REFRESH_TOKEN_NOT_FOUND", fmt.Sprintf("refresh token %v not found", id), ErrNotFound)
}

func ErrAlreadyVotedError() *AppError {
	return NewAppError("ALREADY_VOTED", "voter has already voted", ErrAlreadyVoted)
}

func ErrInvalidInputError(msg string) *AppError {
	return NewAppError("INVALID_INPUT", msg, ErrInvalidInput)
}

func ErrUnauthorizedError() *AppError {
	return NewAppError("UNAUTHORIZED", "authentication required", ErrUnauthorized)
}

func ErrForbiddenError(msg string) *AppError {
	return NewAppError("FORBIDDEN", msg, ErrForbidden)
}

func ErrAlreadyExistsError(msg string) *AppError {
	return NewAppError("ALREADY_EXISTS", msg, ErrAlreadyExists)
}

func Is(err, target error) bool {
	return errors.Is(err, target)
}
