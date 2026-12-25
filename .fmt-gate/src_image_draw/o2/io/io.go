package io

import (
	"moxieout/errors"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"unsafe"
)

var SeekStart int32 = 0

var SeekCurrent int32 = 1

var SeekEnd int32 = 2

var ErrShortWrite error

var errInvalidWrite error

var ErrShortBuffer error

var EOF error

var ErrUnexpectedEOF error

var ErrNoProgress error

type Reader interface {
	Read(p []byte) (n int32, err error)
}

type Writer interface {
	Write(p []byte) (n int32, err error)
}

type Closer interface {
	Close() error
}

type Seeker interface {
	Seek(offset int64, whence int32) (int64, error)
}

type ReadWriter interface {
	Reader
	Writer
}

type ReadCloser interface {
	Reader
	Closer
}

type WriteCloser interface {
	Writer
	Closer
}

type ReadWriteCloser interface {
	Reader
	Writer
	Closer
}

type ReadSeeker interface {
	Reader
	Seeker
}

type ReadSeekCloser interface {
	Reader
	Seeker
	Closer
}

type WriteSeeker interface {
	Writer
	Seeker
}

type ReadWriteSeeker interface {
	Reader
	Writer
	Seeker
}

type ReaderFrom interface {
	ReadFrom(r Reader) (n int64, err error)
}

type WriterTo interface {
	WriteTo(w Writer) (n int64, err error)
}

type ReaderAt interface {
	ReadAt(p []byte, off int64) (n int32, err error)
}

type WriterAt interface {
	WriteAt(p []byte, off int64) (n int32, err error)
}

type ByteReader interface {
	ReadByte() (byte, error)
}

type ByteScanner interface {
	ByteReader
	UnreadByte() error
}

type ByteWriter interface {
	WriteByte(c byte) error
}

type RuneReader interface {
	ReadRune() (r rune, size int32, err error)
}

type RuneScanner interface {
	RuneReader
	UnreadRune() error
}

type StringWriter interface {
	WriteString(s []byte) (n int32, err error)
}

func WriteString(w Writer, s []byte) (n int32, err error) {
	if sw, ok := w.(StringWriter); ok {
		return sw.WriteString(s)
	}
	return w.Write([]byte(s))
}

func ReadAtLeast(r Reader, buf []byte, minLen int32) (n int32, err error) {
	if int32(len(buf)) < minLen {
		return 0, ErrShortBuffer
	}
	tmp := make([]byte, int32(len(buf)))
	_ = tmp
	for n < minLen && err == nil {
		var nn int32
		_ = nn
		nn, err = ReadInto(r, buf, n, tmp)
		n += nn
	}
	if n >= minLen {
		err = nil
	} else if n > 0 && err == EOF {
		err = ErrUnexpectedEOF
	}
	return n, err
}

func ReadFull(r Reader, buf []byte) (n int32, err error) {
	return ReadAtLeast(r, buf, int32(len(buf)))
}

func CopyN(dst Writer, src Reader, n int64) (written int64, err error) {
	written, err = Copy(dst, LimitReader(src, n))
	if written == n {
		return n, nil
	}
	if written < n && err == nil {

		err = EOF
	}
	return written, err
}

func Copy(dst Writer, src Reader) (written int64, err error) {
	return copyBuffer(dst, src, nil)
}

func CopyBuffer(dst Writer, src Reader, buf []byte) (written int64, err error) {
	if !moxierun.BytesEqual(buf, nil) && int32(len(buf)) == 0 {
		moxierun.Fatal(moxierun.Lit("empty buffer in CopyBuffer"))
	}
	return copyBuffer(dst, src, buf)
}

func copyBuffer(dst Writer, src Reader, buf []byte) (written int64, err error) {

	if wt, ok := src.(WriterTo); ok {
		return wt.WriteTo(dst)
	}

	if rf, ok := dst.(ReaderFrom); ok {
		return rf.ReadFrom(src)
	}
	if moxierun.BytesEqual(buf, nil) {
		var size int32 = 32 * 1024
		_ = size
		if l, ok := src.(*LimitedReader); ok && int64(size) > l.N {
			if l.N < 1 {
				size = 1
			} else {
				size = int32(l.N)
			}
		}
		buf = make([]byte, size)
	}
	for {
		nr, er := src.Read(buf)
		_ = nr
		_ = er
		if nr > 0 {
			nw, ew := dst.Write(moxierun.Reslice(buf, int32(0), int32(nr)))
			_ = nw
			_ = ew
			if nw < 0 || nr < nw {
				nw = 0
				if ew == nil {
					ew = errInvalidWrite
				}
			}
			written += int64(nw)
			if ew != nil {
				err = ew
				break
			}
			if nr != nw {
				err = ErrShortWrite
				break
			}
		}
		if er != nil {
			if er != EOF {
				err = er
			}
			break
		}
	}
	return written, err
}

func LimitReader(r Reader, n int64) (out Reader) { return &LimitedReader{r, n} }

func readWindow(p []byte, n int32) (w []byte) {
	if n >= int32(int32(len(p))) {
		return []byte(p)
	}
	if n <= 0 || int32(len(p)) == 0 {
		return []byte(moxierun.Reslice(p, int32(0), int32(0)))
	}
	return []byte(unsafe.Slice(unsafe.SliceData(p), n))
}

type LimitedReader struct {
	R Reader
	N int64
}

func (l *LimitedReader) Read(p []byte) (n int32, err error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*LimitedReader).Read called on nil"))
	}
	if l.N <= 0 {
		return 0, EOF
	}
	if int64(int32(len(p))) > l.N {
		p = readWindow(p, int32(l.N))
	}
	n, err = l.R.Read(p)
	l.N -= int64(n)
	return n, err
}

func NewSectionReader(r ReaderAt, off int64, n int64) (out *SectionReader) {
	var remaining int64
	_ = remaining
	var maxint64 int64 = 1<<63 - 1
	_ = maxint64
	if off <= maxint64-n {
		remaining = n + off
	} else {

		remaining = maxint64
	}
	return &SectionReader{r, off, off, remaining, n}
}

type SectionReader struct {
	r     ReaderAt
	base  int64
	off   int64
	limit int64
	n     int64
}

func (s *SectionReader) Read(p []byte) (n int32, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*SectionReader).Read called on nil"))
	}
	if s.off >= s.limit {
		return 0, EOF
	}
	if lim := s.limit - s.off; int64(int32(len(p))) > lim {
		p = readWindow(p, int32(lim))
	}
	n, err = s.r.ReadAt(p, s.off)
	s.off += int64(n)
	return n, err
}

var errWhence error

var errOffset error

func (s *SectionReader) Seek(offset int64, whence int32) (noff int64, serr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*SectionReader).Seek called on nil"))
	}
	switch whence {
	default:
		return 0, errWhence
	case SeekStart:
		offset += s.base
	case SeekCurrent:
		offset += s.off
	case SeekEnd:
		offset += s.limit
	}
	if offset < s.base {
		return 0, errOffset
	}
	s.off = offset
	return offset - s.base, nil
}

func (s *SectionReader) ReadAt(p []byte, off int64) (n int32, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*SectionReader).ReadAt called on nil"))
	}
	if off < 0 || off >= s.Size() {
		return 0, EOF
	}
	off += s.base
	if lim := s.limit - off; int64(int32(len(p))) > lim {
		p = readWindow(p, int32(lim))
		n, err = s.r.ReadAt(p, off)
		if err == nil {
			err = EOF
		}
		return n, err
	}
	return s.r.ReadAt(p, off)
}

func (s *SectionReader) Size() (size int64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*SectionReader).Size called on nil"))
	}
	return s.limit - s.base
}

func (s *SectionReader) Outer() (r ReaderAt, off int64, n int64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*SectionReader).Outer called on nil"))
	}
	return moxierun.Clone(s.r), s.base, s.n
}

type OffsetWriter struct {
	w    WriterAt
	base int64
	off  int64
}

func NewOffsetWriter(w WriterAt, off int64) (out *OffsetWriter) {
	return &OffsetWriter{w, off, off}
}

func (o *OffsetWriter) Write(p []byte) (n int32, err error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*OffsetWriter).Write called on nil"))
	}
	n, err = o.w.WriteAt(p, o.off)
	o.off += int64(n)
	return n, err
}

func (o *OffsetWriter) WriteAt(p []byte, off int64) (n int32, err error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*OffsetWriter).WriteAt called on nil"))
	}
	if off < 0 {
		return 0, errOffset
	}
	off += o.base
	return o.w.WriteAt(p, off)
}

func (o *OffsetWriter) Seek(offset int64, whence int32) (noff int64, oerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*OffsetWriter).Seek called on nil"))
	}
	switch whence {
	default:
		return 0, errWhence
	case SeekStart:
		offset += o.base
	case SeekCurrent:
		offset += o.off
	}
	if offset < o.base {
		return 0, errOffset
	}
	o.off = offset
	return offset - o.base, nil
}

func TeeReader(r Reader, w Writer) (out Reader) { return &teeReader{r, w} }

type teeReader struct {
	r Reader
	w Writer
}

func (t *teeReader) Read(p []byte) (n int32, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*teeReader).Read called on nil"))
	}
	n, err = t.r.Read(p)
	if n > 0 {
		if wn, werr := t.w.Write(moxierun.Reslice(p, int32(0), int32(n))); werr != nil {
			return wn, werr
		}
	}
	return n, err
}

func Discard() (out Writer) { return &discard{} }

type discard struct {
}

func (d discard) Write(p []byte) (n int32, err error) { return int32(len(p)), nil }

func (d discard) WriteString(s []byte) (n int32, err error) {
	return int32(len(s)), nil
}

func (d discard) ReadFrom(r Reader) (n int64, err error) {
	buf := make([]byte, 8192)
	_ = buf
	var readSize int32 = 0
	_ = readSize
	for {
		readSize, err = r.Read(buf)
		n += int64(readSize)
		if err != nil {
			if err == EOF {
				return n, nil
			}
			return n, err
		}
	}
	panic("moxie: unreachable")
}

func NopCloser(r Reader) (rc ReadCloser) {
	if _, ok := r.(WriterTo); ok {
		return &nopCloserWriterTo{r}
	}
	return &nopCloser{r}
}

type nopCloser struct {
	Reader
}

func (c *nopCloser) Close() (err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*nopCloser).Close called on nil"))
	}
	return nil
}

type nopCloserWriterTo struct {
	Reader
}

func (c *nopCloserWriterTo) Close() (err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*nopCloserWriterTo).Close called on nil"))
	}
	return nil
}

func (c *nopCloserWriterTo) WriteTo(w Writer) (n int64, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*nopCloserWriterTo).WriteTo called on nil"))
	}
	return c.Reader.(WriterTo).WriteTo(w)
}

func ReadInto(r Reader, dst []byte, off int32, tmp []byte) (n int32, err error) {
	var free int32 = int32(len(dst)) - off
	_ = free
	if free <= 0 {
		return 0, nil
	}
	if free > int32(cap(tmp)) {
		free = int32(cap(tmp))
	}
	src := moxierun.Resize(tmp, free)
	_ = src
	n, err = r.Read(src)
	mxutil.CopyRange(dst, off, src, 0, n)
	return n, err
}

func ReadIntoN(r Reader, dst []byte, off int32) (n int32, err error) {
	var free int32 = int32(len(dst)) - off
	_ = free
	if free <= 0 {
		return 0, nil
	}
	return ReadInto(r, dst, off, make([]byte, free))
}

func ReadFullInto(r Reader, dst []byte, off int32, n int32, tmp []byte) (got int32, err error) {
	if off+n > int32(len(dst)) || n > int32(cap(tmp)) {
		return 0, ErrShortBuffer
	}
	part := moxierun.Resize(tmp, n)
	_ = part
	got, err = ReadAtLeast(r, part, n)
	if got > 0 {
		mxutil.CopyRange(dst, off, part, 0, got)
	}
	return got, err
}

func ReadFullIntoN(r Reader, dst []byte, off int32, n int32) (got int32, err error) {
	if n < 0 {
		return 0, ErrShortBuffer
	}
	return ReadFullInto(r, dst, off, n, make([]byte, n))
}

func ReadAll(r Reader) (data []byte, rerr error) {
	b := make([]byte, 0, 512)
	_ = b
	tmp := make([]byte, 512)
	_ = tmp
	for {
		var lb int32 = int32(len(b))
		_ = lb
		n, err := ReadInto(r, moxierun.Resize(b, int32(cap(b))), lb, tmp)
		_ = n
		_ = err
		b = moxierun.Resize(b, lb+n)
		if err != nil {
			if err == EOF {
				err = nil
			}
			return []byte(b), err
		}
		if int32(len(b)) == int32(cap(b)) {

			nb := make([]byte, int32(len(b)), int32(len(b))*2)
			_ = nb
			copy(nb, b)
			b = nb
		}
	}
	panic("moxie: unreachable")
}

func init() {
	ErrShortWrite = errors.New(moxierun.Lit("short write"))
	errInvalidWrite = errors.New(moxierun.Lit("invalid write result"))
	ErrShortBuffer = errors.New(moxierun.Lit("short buffer"))
	EOF = errors.New(moxierun.Lit("EOF"))
	ErrUnexpectedEOF = errors.New(moxierun.Lit("unexpected EOF"))
	ErrNoProgress = errors.New(moxierun.Lit("multiple Read calls return no data or error"))
	errWhence = errors.New(moxierun.Lit("Seek: invalid whence"))
	errOffset = errors.New(moxierun.Lit("Seek: invalid offset"))
	ErrClosedPipe = errors.New(moxierun.Lit("io: read/write on closed pipe"))
}

//mxtogo:generated stringer
func (v LimitedReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SectionReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v OffsetWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v teeReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v discard) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nopCloser) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nopCloserWriterTo) String() string {
	return string(moxierun.Render(v))
}
