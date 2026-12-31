package client

import (
	"errors"
	"fmt"

	"github.com/flanksource/gavel/builder/workspace"
)

var (
	// ErrUnreachable means the builder, or the connection to it, went away.
	ErrUnreachable = errors.New("the builder cannot be reached")
	// ErrHostKey means that known_hosts has no key for the builder, or that the server could not prove that it
	// has the one known_hosts says. Nothing was sent to it.
	ErrHostKey = errors.New("the builder's identity is not known")
	// ErrLineTooLong ends a job that writes a longer line than a client could get.
	ErrLineTooLong error = Failure{Code: CodeTooLarge, Message: fmt.Sprintf("the command wrote a line longer than %d MiB", maxLine>>20)}
)

// Error is the builder's own explanation.
func (f Failure) Error() string {
	if f.Message == "" {
		return f.Code
	}
	return f.Message
}

// Unwrap finds the error that the code stands for, if there is one.
func (f Failure) Unwrap() error {
	switch f.Code {
	case workspace.ReasonBusy:
		return workspace.ErrBusy
	case workspace.ReasonGone:
		return workspace.ErrGone
	case workspace.ReasonDenied:
		return workspace.ErrDenied
	case workspace.ReasonTimeout:
		return workspace.ErrTimeout
	case workspace.ReasonOutdated:
		return workspace.ErrOutdated
	case workspace.ReasonBadCommand:
		return workspace.ErrBadCommand
	case CodeInvalid, CodeTooLarge:
		return workspace.ErrInvalid
	case CodeInternal:
		return workspace.ErrInternal
	case CodeStopping:
		return ErrUnreachable
	}
	return nil
}

// unexplained is a failure whose Code is not the builder's, which is too old to give one.
type unexplained struct{ Failure }

func (u unexplained) Unwrap() error { return u.Failure }

// CodeOf is the Code of a Failure that err is or stands for, or "" if the builder gave none.
func CodeOf(err error) string {
	var failure Failure
	switch {
	case errors.As(err, new(unexplained)):
		return ""
	case errors.As(err, &failure):
		return failure.Code
	}
	return workspace.ReasonOf(err)
}

func gone(message string) error { return Failure{Code: workspace.ReasonGone, Message: message} }

func invalid(message string) error { return Failure{Code: CodeInvalid, Message: message} }
