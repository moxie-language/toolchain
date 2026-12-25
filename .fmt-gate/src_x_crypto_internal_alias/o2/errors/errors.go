package errors

import "moxieout/moxierun"

func New(text []byte) (err error) { return &errorString{[]byte(text)} }

type errorString struct {
	s []byte
}

func (e errorString) Error() (msg string) { return string(e.s) }

func (e errorString) String() (msg string) { return string(e.s) }

var ErrUnsupported error

func init() { ErrUnsupported = New(moxierun.Lit("unsupported operation")) }
