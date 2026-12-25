package os

import (
	"moxieout/moxierun"
	"moxieout/time"
)

func Chtimes(name []byte, at time.Time, mtime time.Time) (rerr error) {
	return ErrNotImplemented
}

func (f *File) setDeadline(t time.Time) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).setDeadline called on nil"))
	}
	if t.IsZero() {
		return nil
	}
	return ErrNotImplemented
}

func (f *File) setReadDeadline(t time.Time) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).setReadDeadline called on nil"))
	}
	if t.IsZero() {
		return nil
	}
	return ErrNotImplemented
}

func (f *File) setWriteDeadline(t time.Time) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).setWriteDeadline called on nil"))
	}
	if t.IsZero() {
		return nil
	}
	return ErrNotImplemented
}
