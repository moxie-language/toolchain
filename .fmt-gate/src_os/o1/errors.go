package os

import (
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/syscall"
)

var ErrInvalid error

var ErrPermission error

var ErrExist error

var ErrNotExist error

var ErrClosed error

var ErrUnsupported error

var ErrNotImplemented error

var ErrNoDeadline error

func ErrDeadlineExceeded() (rerr error) { return &DeadlineExceededError{} }

type DeadlineExceededError struct {
}

func (e DeadlineExceededError) Error() (rs string) { return string(moxierun.Lit("i/o timeout")) }

func (e DeadlineExceededError) String() (rs string) { return string(e.Error()) }

func (e DeadlineExceededError) Timeout() (rok bool) { return true }

func (e DeadlineExceededError) Temporary() (rok bool) { return true }

func NewSyscallError(call []byte, err error) (rerr error) {
	if err == nil {
		return nil
	}
	return &SyscallError{[]byte(call), err}
}

type PathError = fs.PathError

type SyscallError struct {
	Syscall []byte
	Err     error
}

func (e SyscallError) Error() (rs string) {
	return string(moxierun.ConcatN([][]byte{[]byte(e.Syscall), moxierun.Lit(": "), []byte(e.Err.Error())}))
}

func (e SyscallError) String() (rs string) { return string(e.Error()) }

func (e *SyscallError) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*SyscallError).Unwrap called on nil"))
	}
	return e.Err
}

type timeout interface {
	Timeout() bool
}

func (e *SyscallError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*SyscallError).Timeout called on nil"))
	}
	t, ok := e.Err.(timeout)
	_ = t
	_ = ok
	return ok && t.Timeout()
}

func IsExist(err error) (rok bool) { return underlyingErrorIs(err, ErrExist) }

func IsNotExist(err error) (rok bool) {
	return underlyingErrorIs(err, ErrNotExist)
}

func IsPermission(err error) (rok bool) {
	return underlyingErrorIs(err, ErrPermission)
}

func IsTimeout(err error) (rok bool) {
	terr, ok := underlyingError(err).(timeout)
	_ = terr
	_ = ok
	return ok && terr.Timeout()
}

func underlyingErrorIs(err error, target error) (rok bool) {

	err = underlyingError(err)
	if err == target {
		return true
	}

	e, ok := moxierun.AssertOK[syscall.Errno](err)
	_ = e
	_ = ok
	return ok && e.Is(target)
}

func underlyingError(err error) (rerr error) {
	switch e := err.(type) {
	case *PathError:
		return e.Err
	case *SyscallError:
		return e.Err
	}
	return err
}
