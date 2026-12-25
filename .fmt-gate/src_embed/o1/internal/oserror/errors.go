package oserror

import (
	"moxieout/errors"
	"moxieout/moxierun"
)

var ErrInvalid error

var ErrPermission error

var ErrExist error

var ErrNotExist error

var ErrClosed error

func init() {
	ErrInvalid = errors.New(moxierun.Lit("invalid argument"))
	ErrPermission = errors.New(moxierun.Lit("permission denied"))
	ErrExist = errors.New(moxierun.Lit("file already exists"))
	ErrNotExist = errors.New(moxierun.Lit("file does not exist"))
	ErrClosed = errors.New(moxierun.Lit("file already closed"))
}
