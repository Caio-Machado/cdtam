package apperr

import (
	"errors"
	"fmt"
)

type Kind int

const (
	Unknown Kind = iota
	Usage
	NotFound
	Busy
	IO
	Platform
)

func (k Kind) String() string {
	switch k {
	case Usage:
		return "usage"
	case NotFound:
		return "not_found"
	case Busy:
		return "busy"
	case IO:
		return "io"
	case Platform:
		return "platform"
	default:
		return "unknown"
	}
}

type Error struct {
	Kind Kind
	Op   string
	Msg  string
	Err  error
}

func (e *Error) Error() string {
	msg := e.Msg
	if e.Err != nil {
		if msg == "" {
			msg = e.Err.Error()
		} else {
			msg += ": " + e.Err.Error()
		}
	}
	switch {
	case e.Op == "":
		return msg
	case msg == "":
		return e.Op
	default:
		return e.Op + ": " + msg
	}
}

func (e *Error) Unwrap() error {
	return e.Err
}

func New(kind Kind, op, msg string) *Error {
	return &Error{Kind: kind, Op: op, Msg: msg}
}

func Newf(kind Kind, op, format string, args ...any) *Error {
	return &Error{Kind: kind, Op: op, Msg: fmt.Sprintf(format, args...)}
}

func Wrap(kind Kind, op string, err error) *Error {
	if err == nil {
		return nil
	}
	var inner *Error
	if errors.As(err, &inner) {
		kind = inner.Kind
	}
	return &Error{Kind: kind, Op: op, Err: err}
}

func WrapAs(kind Kind, op string, err error) *Error {
	if err == nil {
		return nil
	}
	return &Error{Kind: kind, Op: op, Err: err}
}

func KindOf(err error) Kind {
	var e *Error
	if errors.As(err, &e) {
		return e.Kind
	}
	return Unknown
}

func UserMessage(err error) string {
	if err == nil {
		return ""
	}
	var e *Error
	if !errors.As(err, &e) {
		return err.Error()
	}
	detail := ""
	for x := err; x != nil; x = errors.Unwrap(x) {
		if ae, ok := x.(*Error); ok && ae.Msg != "" {
			detail = ae.Msg
		}
	}
	switch e.Kind {
	case Usage, NotFound, Busy, IO:
		if detail != "" {
			return detail
		}
	}
	switch e.Kind {
	case Usage:
		return "invalid usage"
	case NotFound:
		return "not found"
	case Busy:
		return "resource is busy"
	case IO:
		return "input/output error"
	case Platform:
		return "operation failed"
	default:
		return "unexpected error"
	}
}
