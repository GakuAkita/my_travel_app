package service

type Kind int
type AppError struct {
	Kind    Kind
	Message string
	Err     error
}

// AppError can be returned as generic error because this has Error(), which is generic error's interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

func newError(kind Kind, message string) *AppError {
	return &AppError{Kind: kind, Message: message}
}

const (
	KindInvalid Kind = iota + 1
	KindEmptyEmail
	KindEmptyPassword
	KindConflict
	KindUnauthorized
)

var (
	ErrEmptyEmail      = newError(KindEmptyEmail, "email is required")
	ErrEmptyPassword   = newError(KindEmptyPassword, "password is required")
	ErrInvalidEmail    = newError(KindInvalid, "invalid email")
	ErrInvalidPassword = newError(KindInvalid, "password must be 8-72 characters")
	ErrEmailTaken      = newError(KindConflict, "email already registered")
)
