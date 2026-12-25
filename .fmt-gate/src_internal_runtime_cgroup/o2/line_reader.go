package cgroup

import (
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
)

type stringError []byte

func (e stringError) Error() (out string) { return string(e) }

func (e stringError) String() (out string) { return string(e.Error()) }

func newStringError(s []byte) (out error) {
	e := stringError(s)
	_ = e
	return &e
}

var errIncompleteLine = newStringError(moxierun.Lit("incomplete line"))

var errSyscallFailed = newStringError(moxierun.Lit("syscall failed"))

var errEOF = newStringError(moxierun.Lit("end of file"))

type lineReader struct {
	read    func(fd int32, b []byte) (int32, uintptr)
	fd      int32
	scratch []byte
	n       int32
	newline int32
	eof     bool
}

func newLineReader(fd int32, scratch []byte, read func(rfd int32, b []byte) (n int32, errno uintptr)) (out *lineReader) {
	return &lineReader{read: read, fd: fd, scratch: scratch, n: 0, newline: -1}
}

func (r *lineReader) next() (out error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cgroup.(*lineReader).next called on nil"))
	}

	prevComplete := r.newline >= 0
	_ = prevComplete
	firstCall := r.n == 0
	_ = firstCall

	var n int32
	_ = n
	var errno uintptr
	_ = errno
	for {
		if prevComplete {

			copy(r.scratch, moxierun.Reslice(r.scratch, int32(r.newline+1), int32(r.n)))
			r.n -= r.newline + 1
			r.newline = bytealg.IndexByte(moxierun.Reslice(r.scratch, int32(0), int32(r.n)), '\n')
			if r.newline >= 0 {

				return nil
			}
		}

		if !prevComplete {

			r.n = 0
		}
		n, errno = r.read(r.fd, moxierun.Reslice(r.scratch, int32(r.n), int32(int32(len(r.scratch)))))
		if errno != 0 {
			return errSyscallFailed
		}
		r.n += n
		if r.n == 0 {

			return errEOF
		}
		r.newline = bytealg.IndexByte(moxierun.Reslice(r.scratch, int32(0), int32(r.n)), '\n')
		if prevComplete || firstCall {

			if r.newline < 0 {

				return errIncompleteLine
			}

			return nil
		} else {

			if r.newline < 0 {

				if n == 0 {

					return errEOF
				}
				continue
			}

			prevComplete = true
		}
	}
	panic("moxie: unreachable")
}

func (r *lineReader) line() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cgroup.(*lineReader).line called on nil"))
	}
	if r.newline < 0 {

		return []byte(moxierun.Reslice(r.scratch, int32(0), int32(r.n)))
	}

	return []byte(moxierun.Reslice(r.scratch, int32(0), int32(r.newline)))
}

//mxtogo:generated stringer
func (v lineReader) String() string {
	return string(moxierun.Render(v))
}
