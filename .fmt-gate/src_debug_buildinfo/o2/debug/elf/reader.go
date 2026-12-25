package elf

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
)

type errorReader struct {
	error
}

func (r *errorReader) Read(p []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*errorReader).Read called on nil"))
	}
	return 0, r.error
}

func (r *errorReader) ReadAt(p []byte, off int64) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*errorReader).ReadAt called on nil"))
	}
	return 0, r.error
}

func (r *errorReader) Seek(offset int64, whence int32) (_r0 int64, _r1 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*errorReader).Seek called on nil"))
	}
	return 0, r.error
}

func (r *errorReader) Close() (_r0 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*errorReader).Close called on nil"))
	}
	return r.error
}

type streamResetter interface {
	reset() (io.Reader, error)
}

type readSeekerFromReader struct {
	reset  streamResetter
	r      io.Reader
	size   int64
	offset int64
}

func (r *readSeekerFromReader) start() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*readSeekerFromReader).start called on nil"))
	}
	x, err := r.reset.reset()
	_ = x
	_ = err
	if err != nil {
		r.r = &errorReader{err}
	} else {
		r.r = x
	}
	r.offset = 0
}

func (r *readSeekerFromReader) Read(p []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*readSeekerFromReader).Read called on nil"))
	}
	if r.r == nil {
		r.start()
	}
	n, err = r.r.Read(p)
	r.offset += int64(n)
	return n, err
}

func (r *readSeekerFromReader) Seek(offset int64, whence int32) (_r0 int64, _r1 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*readSeekerFromReader).Seek called on nil"))
	}
	var newOffset int64
	_ = newOffset
	switch whence {
	case io.SeekStart:
		newOffset = offset
	case io.SeekCurrent:
		newOffset = r.offset + offset
	case io.SeekEnd:
		newOffset = r.size + offset
	default:
		return 0, os.ErrInvalid
	}
	switch {
	case newOffset == r.offset:
		return newOffset, nil
	case newOffset < 0, newOffset > r.size:
		return 0, os.ErrInvalid
	case newOffset == 0:
		r.r = nil
	case newOffset == r.size:
		r.r = &errorReader{io.EOF}
	default:
		if newOffset < r.offset {

			r.start()
		}

		buf := make([]byte, 512)
		var b []byte
		var rerr error
		for r.offset < newOffset {
			b = buf
			if newOffset-r.offset < int64(int32(len(buf))) {
				b = moxierun.Reslice(buf, int32(0), int32(newOffset-r.offset))
			}
			if _, rerr = r.Read(b); rerr != nil {
				return 0, rerr
			}
		}
	}
	r.offset = newOffset
	return r.offset, nil
}

//mxtogo:generated stringer
func (v errorReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v readSeekerFromReader) String() string {
	return string(moxierun.Render(v))
}
