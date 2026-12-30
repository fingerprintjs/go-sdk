// Package argerr creates the errors returned when an argument passed to the SDK is invalid.
//
// It is written by hand and shared by the generated code and the root package.
package argerr

import "errors"

// ErrInvalidArgument matches every error created by [New].
var ErrInvalidArgument = errors.New("invalid argument")

// invalidArgumentError matches ErrInvalidArgument without wrapping it, so the sentinel's text is not
// printed along with the message.
type invalidArgumentError struct {
	msg string
}

func (e *invalidArgumentError) Error() string { return e.msg }

func (e *invalidArgumentError) Is(target error) bool { return target == ErrInvalidArgument }

// New returns an error with the given message that matches [ErrInvalidArgument].
func New(msg string) error {
	return &invalidArgumentError{msg: msg}
}
