package room

import (
	"errors"
	"fmt"
)

// Error kinds. Use errors.Is on these after unwrapping a *UserError.
var (
	ErrNotFound  = errors.New("not found")
	ErrFull      = errors.New("table full")
	ErrStarted   = errors.New("already started")
	ErrNameTaken = errors.New("name taken")
	ErrForbidden = errors.New("forbidden")
	ErrNotMember = errors.New("not seated")
	ErrInvalid   = errors.New("invalid request")
	ErrConflict  = errors.New("conflict")
)

// UserError carries a message that is safe and helpful to show in the UI.
type UserError struct {
	Kind error
	Msg  string
}

func (e *UserError) Error() string { return e.Msg }
func (e *UserError) Unwrap() error { return e.Kind }

func userErr(kind error, format string, args ...any) error {
	return &UserError{Kind: kind, Msg: fmt.Sprintf(format, args...)}
}
