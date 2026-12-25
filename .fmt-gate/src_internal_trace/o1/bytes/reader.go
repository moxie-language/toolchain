package bytes

import (
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

type Reader struct {
	s        []byte
	i        int64
	prevRune int32
}

func (r *Reader) Len() (ret int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).Len called on nil"))
	}
	if r.i >= int64(int32(len(r.s))) {
		return 0
	}
	return int32(int64(int32(len(r.s))) - r.i)
}

func (r *Reader) Size() (ret int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).Size called on nil"))
	}
	return int64(int32(len(r.s)))
}

func (r *Reader) Read(b []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).Read called on nil"))
	}
	if r.i >= int64(int32(len(r.s))) {
		return 0, io.EOF
	}
	r.prevRune = -1
	n = mxutil.CopyFrom(b, r.s, int32(r.i))
	r.i += int64(n)
	return n, err
}

func (r *Reader) Next(n int32) (b []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).Next called on nil"))
	}
	r.prevRune = -1
	if r.i >= int64(int32(len(r.s))) || n <= 0 {
		return nil
	}
	off := int32(r.i)
	_ = off
	end := off + n
	_ = end
	if end > int32(len(r.s)) {
		end = int32(len(r.s))
	}
	b = moxierun.Reslice(r.s, int32(off), int32(end))
	r.i = int64(end)
	return
}

func (r *Reader) Peek(n int32) (b []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).Peek called on nil"))
	}
	r.prevRune = -1
	if r.i >= int64(int32(len(r.s))) || n <= 0 {
		return nil
	}
	off := int32(r.i)
	_ = off
	end := off + n
	_ = end
	if end > int32(len(r.s)) {
		end = int32(len(r.s))
	}
	return []byte(moxierun.Reslice(r.s, int32(off), int32(end)))
}

func (r *Reader) ReadAt(b []byte, off int64) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).ReadAt called on nil"))
	}

	if off < 0 {
		return 0, errors.New(moxierun.Lit("bytes.Reader.ReadAt: negative offset"))
	}
	if off >= int64(int32(len(r.s))) {
		return 0, io.EOF
	}
	n = mxutil.CopyFrom(b, r.s, int32(off))
	if n < int32(len(b)) {
		err = io.EOF
	}
	return n, err
}

func (r *Reader) ReadByte() (ret byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).ReadByte called on nil"))
	}
	r.prevRune = -1
	if r.i >= int64(int32(len(r.s))) {
		return 0, io.EOF
	}
	b := r.s[r.i]
	_ = b
	r.i++
	return b, nil
}

func (r *Reader) UnreadByte() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).UnreadByte called on nil"))
	}
	if r.i <= 0 {
		return errors.New(moxierun.Lit("bytes.Reader.UnreadByte: at beginning of slice"))
	}
	r.prevRune = -1
	r.i--
	return nil
}

func (r *Reader) ReadRune() (ch rune, size int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).ReadRune called on nil"))
	}
	if r.i >= int64(int32(len(r.s))) {
		r.prevRune = -1
		return 0, 0, io.EOF
	}
	r.prevRune = int32(r.i)
	if c := r.s[r.i]; c < utf8.RuneSelf {
		r.i++
		return rune(c), 1, nil
	}
	ch, size = utf8.DecodeRune(moxierun.Reslice(r.s, int32(r.i), int32(len(r.s))))
	r.i += int64(size)
	return ch, size, err
}

func (r *Reader) UnreadRune() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).UnreadRune called on nil"))
	}
	if r.i <= 0 {
		return errors.New(moxierun.Lit("bytes.Reader.UnreadRune: at beginning of slice"))
	}
	if r.prevRune < 0 {
		return errors.New(moxierun.Lit("bytes.Reader.UnreadRune: previous operation was not ReadRune"))
	}
	r.i = int64(r.prevRune)
	r.prevRune = -1
	return nil
}

func (r *Reader) Seek(offset int64, whence int32) (ret int64, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).Seek called on nil"))
	}
	r.prevRune = -1
	var abs int64
	_ = abs
	switch whence {
	case io.SeekStart:
		abs = offset
	case io.SeekCurrent:
		abs = r.i + offset
	case io.SeekEnd:
		abs = int64(int32(len(r.s))) + offset
	default:
		return 0, errors.New(moxierun.Lit("bytes.Reader.Seek: invalid whence"))
	}
	if abs < 0 {
		return 0, errors.New(moxierun.Lit("bytes.Reader.Seek: negative position"))
	}
	r.i = abs
	return abs, nil
}

func (r *Reader) WriteTo(w io.Writer) (n int64, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).WriteTo called on nil"))
	}
	r.prevRune = -1
	if r.i >= int64(int32(len(r.s))) {
		return 0, nil
	}
	b := moxierun.Reslice(r.s, int32(r.i), int32(len(r.s)))
	_ = b
	m, err := w.Write(b)
	_ = m
	_ = err
	if m > int32(len(b)) {
		moxierun.Fatal(moxierun.Lit("bytes.Reader.WriteTo: invalid Write count"))
	}
	r.i += int64(m)
	n = int64(m)
	if m != int32(len(b)) && err == nil {
		err = io.ErrShortWrite
	}
	return n, err
}

func (r *Reader) Reset(b []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Reader).Reset called on nil"))
	}
	*r = Reader{b, 0, -1}
}

func NewReader(b []byte) (ret *Reader) { return &Reader{b, 0, -1} }

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}
