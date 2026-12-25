package poll

import (
	"moxieout/errors"
	"moxieout/moxierun"
)

type errNetClosing struct {
}

func (e errNetClosing) Error() (msg string) {
	return string(moxierun.Lit("use of closed network connection"))
}

func (e errNetClosing) String() (msg string) { return string(e.Error()) }

func (e errNetClosing) Timeout() (okay bool) { return false }

func (e errNetClosing) Temporary() (okay bool) { return false }

func ErrNetClosing() (rerr error) { return &errNetClosing{} }

var ErrFileClosing error

var ErrNoDeadline error

func errClosing(isFile bool) (rerr error) {
	if isFile {
		return ErrFileClosing
	}
	return ErrNetClosing()
}

func ErrDeadlineExceeded() (rerr error) { return &DeadlineExceededError{} }

type DeadlineExceededError struct {
}

func (e DeadlineExceededError) Error() (msg string) { return string(moxierun.Lit("i/o timeout")) }

func (e DeadlineExceededError) String() (msg string) { return string(e.Error()) }

func (e DeadlineExceededError) Timeout() (okay bool) { return true }

func (e DeadlineExceededError) Temporary() (okay bool) { return true }

var ErrNotPollable error

func consume(v *[][]byte, n int64) {
	for int32(len(*v)) > 0 {
		ln0 := int64(int32(len((*v)[0])))
		_ = ln0
		if ln0 > n {
			(*v)[0] = moxierun.Reslice((*v)[0], int32(n), int32(len((*v)[0])))
			return
		}
		n -= ln0
		(*v)[0] = nil
		*v = moxierun.Reslice((*v), int32(1), int32(len((*v))))
	}
}

func init() {
	ErrFileClosing = errors.New(moxierun.Lit("use of closed file"))
	ErrNoDeadline = errors.New(moxierun.Lit("file type does not support deadline"))
	ErrNotPollable = errors.New(moxierun.Lit("not pollable"))
}
