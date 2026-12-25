package testpty

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/os"
)

type PtyError struct {
	FuncName    []byte
	ErrorString []byte
	Errno       error
}

func ptyError(name []byte, err error) (out *PtyError) {
	return &PtyError{name, []byte(err.Error()), err}
}

func (e PtyError) Error() (msg string) {
	return string(fmt.Sprintf(moxierun.Lit("%s: %s"), e.FuncName, e.ErrorString))
}

func (e PtyError) String() (msg string) { return string(e.Error()) }

func (e *PtyError) Unwrap() (err error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testpty.(*PtyError).Unwrap called on nil"))
	}
	return e.Errno
}

var ErrNotSupported error

func Open() (pty *os.File, processTTY []byte, err error) { return open() }

func init() {
	ErrNotSupported = errors.New(moxierun.Lit("testpty.Open not implemented on this platform"))
}
