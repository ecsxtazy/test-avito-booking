package appErrors

import "errors"

var (
	ErrUserNotFound          = errors.New("user not found")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrUserAlreadyExists     = errors.New("user already exists")
	ErrRoomAlreadyExists     = errors.New("room already exists")
	ErrInvalidRequest        = errors.New("invalid request")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrInternalError         = errors.New("internal error")
	ErrSlotAlreadyExists     = errors.New("slot already exist")
	ErrScheduleAlreadyExists = errors.New("schedule already exists")
	ErrRoomNotFound          = errors.New("room not found")
	ErrBookingAlredyExists   = errors.New("booking already exists")
)

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *APIError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *APIError) Unwrap() error {
	return e.Err
}
func NewInvalidRequest(msg string) *APIError {
	return &APIError{
		Code:    "INVALID_REQUEST",
		Message: msg,
	}
}

func NewUnauthorized(msg string) *APIError {
	return &APIError{
		Code:    "UNAUTHORIZED",
		Message: msg,
	}
}

func NewNotFound(code, msg string) *APIError {
	return &APIError{
		Code:    code,
		Message: msg,
	}
}

func NewForbidden(msg string) *APIError {
	return &APIError{
		Code:    "FORBIDDEN",
		Message: msg,
	}
}

func NewInternalError(err error) *APIError {
	return &APIError{
		Code:    "INTERNAL_ERROR",
		Message: "internal server error",
		Err:     err,
	}
}

func NewAlreadyExists(msg string) *APIError {
	return &APIError{
		Code:    "ALREADY_EXISTS",
		Message: msg,
	}
}
