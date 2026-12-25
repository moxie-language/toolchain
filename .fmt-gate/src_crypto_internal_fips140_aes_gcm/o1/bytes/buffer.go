package bytes

import (
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/unicode/utf8"
	"unsafe"
)

var smallBufferSize int32 = 64

type Buffer struct {
	buf      []byte
	off      int32
	lastRead readOp
}

type readOp int8

var opRead readOp = -1

var opInvalid readOp = 0

var opReadRune1 readOp = 1

var opReadRune2 readOp = 2

var opReadRune3 readOp = 3

var opReadRune4 readOp = 4

var ErrTooLarge error

var errNegativeRead error

var maxInt = int32(2147483647)

func (b *Buffer) Bytes() (ret []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Bytes called on nil"))
	}
	return []byte(moxierun.Reslice(b.buf, int32(b.off), int32(len(b.buf))))
}

func (b *Buffer) String() (ret string) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).String called on nil"))
	}
	if b == nil {

		return string(moxierun.Lit("<nil>"))
	}
	return string(moxierun.Reslice(b.buf, int32(b.off), int32(len(b.buf))))
}

func (b *Buffer) empty() (okay bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).empty called on nil"))
	}
	return int32(len(b.buf)) <= b.off
}

func (b *Buffer) Len() (ret int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Len called on nil"))
	}
	return int32(len(b.buf)) - b.off
}

func (b *Buffer) Cap() (ret int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Cap called on nil"))
	}
	return int32(cap(b.buf))
}

func (b *Buffer) Available() (ret int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Available called on nil"))
	}
	return int32(cap(b.buf)) - int32(len(b.buf))
}

func (b *Buffer) Truncate(n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Truncate called on nil"))
	}
	if n == 0 {
		b.Reset()
		return
	}
	b.lastRead = opInvalid
	if n < 0 || n > b.Len() {
		moxierun.Fatal(moxierun.Lit("bytes.Buffer: truncation out of range"))
	}
	b.buf = moxierun.Resize(b.buf, b.off+n)
}

func (b *Buffer) Reset() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Reset called on nil"))
	}
	b.buf = moxierun.Resize(b.buf, 0)
	b.off = 0
	b.lastRead = opInvalid
}

func (b *Buffer) grow(n int32) (r0 int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).grow called on nil"))
	}
	m := b.Len()
	_ = m

	if m == 0 && b.off != 0 {
		b.Reset()
	}

	if l := int32(int32(len(b.buf))); n <= int32(cap(b.buf))-l {
		b.buf = moxierun.Resize(b.buf, l+n)
		return l
	}
	if moxierun.BytesEqual(b.buf, nil) && n <= smallBufferSize {
		b.buf = make([]byte, n, smallBufferSize)
		return 0
	}

	needed := m + n
	_ = needed
	if needed < smallBufferSize {
		needed = smallBufferSize
	}
	nb := make([]byte, needed)
	_ = nb
	mxutil.CopyFrom(nb, b.buf, b.off)
	b.buf = nb
	b.off = 0
	return m
}

func (b *Buffer) Grow(n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Grow called on nil"))
	}
	if n < 0 {
		moxierun.Fatal(moxierun.Lit("bytes.Buffer.Grow: negative count"))
	}
	m := b.grow(n)
	_ = m
	b.buf = moxierun.Resize(b.buf, m)
}

func (b *Buffer) Write(p []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Write called on nil"))
	}
	b.lastRead = opInvalid
	m := b.grow(int32(len(p)))
	_ = m
	return mxutil.CopyAt(b.buf, m, p), nil
}

func (b *Buffer) WriteString(s []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).WriteString called on nil"))
	}
	b.lastRead = opInvalid
	m := b.grow(int32(len(s)))
	_ = m
	return mxutil.CopyAt(b.buf, m, s), nil
}

var MinRead int32 = 512

func (b *Buffer) ReadFrom(r io.Reader) (n int64, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).ReadFrom called on nil"))
	}
	b.lastRead = opInvalid
	var i int32
	_ = i
	var m int32
	_ = m
	var e error
	_ = e
	for {
		i = b.grow(MinRead)
		b.buf = moxierun.Resize(b.buf, i)
		m, e = io.ReadIntoN(r, moxierun.Resize(b.buf, int32(cap(b.buf))), i)
		if m < 0 {
			moxierun.Fatal(errNegativeRead.Error())
		}
		b.buf = moxierun.Resize(b.buf, i+m)
		n += int64(m)
		if e == io.EOF {
			return n, nil
		}
		if e != nil {
			return n, e
		}
	}
	panic("moxie: unreachable")
}

func (b *Buffer) WriteTo(w io.Writer) (n int64, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).WriteTo called on nil"))
	}
	b.lastRead = opInvalid
	if nBytes := b.Len(); nBytes > 0 {
		m, e := w.Write(moxierun.Reslice(b.buf, int32(b.off), int32(len(b.buf))))
		_ = m
		_ = e
		if m > nBytes {
			moxierun.Fatal(moxierun.Lit("bytes.Buffer.WriteTo: invalid Write count"))
		}
		b.off += m
		n = int64(m)
		if e != nil {
			return n, e
		}

		if m != nBytes {
			return n, io.ErrShortWrite
		}
	}

	b.Reset()
	return n, nil
}

func (b *Buffer) WriteByte(c byte) (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).WriteByte called on nil"))
	}
	b.lastRead = opInvalid
	m := b.grow(1)
	_ = m
	b.buf[m] = c
	return nil
}

func (b *Buffer) WriteRune(r rune) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).WriteRune called on nil"))
	}

	if uint32(r) < uint32(utf8.RuneSelf) {
		b.WriteByte(byte(r))
		return 1, nil
	}
	b.lastRead = opInvalid
	m := b.grow(utf8.UTFMax)
	_ = m
	b.buf = utf8.AppendRune(moxierun.Reslice(b.buf, int32(0), int32(m)), r)
	return int32(len(b.buf)) - m, nil
}

func (b *Buffer) Read(p []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Read called on nil"))
	}
	b.lastRead = opInvalid
	if b.empty() {

		b.Reset()
		if int32(len(p)) == 0 {
			return 0, nil
		}
		return 0, io.EOF
	}
	n = mxutil.CopyFrom(p, b.buf, b.off)
	b.off += n
	if n > 0 {
		b.lastRead = opRead
	}
	return n, nil
}

func (b *Buffer) Next(n int32) (ret []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).Next called on nil"))
	}
	b.lastRead = opInvalid
	m := b.Len()
	_ = m
	if n > m {
		n = m
	}
	data := moxierun.Reslice(b.buf, int32(b.off), int32(b.off+n))
	_ = data
	b.off += n
	if n > 0 {
		b.lastRead = opRead
	}
	return []byte(data)
}

func (b *Buffer) ReadByte() (ret byte, rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).ReadByte called on nil"))
	}
	if b.empty() {

		b.Reset()
		return 0, io.EOF
	}
	c := b.buf[b.off]
	_ = c
	b.off++
	b.lastRead = opRead
	return c, nil
}

func (b *Buffer) ReadRune() (r rune, size int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).ReadRune called on nil"))
	}
	if b.empty() {

		b.Reset()
		return 0, 0, io.EOF
	}
	c := b.buf[b.off]
	_ = c
	if c < utf8.RuneSelf {
		b.off++
		b.lastRead = opReadRune1
		return rune(c), 1, nil
	}
	r, n := utf8.DecodeRune(moxierun.Reslice(b.buf, int32(b.off), int32(len(b.buf))))
	_ = r
	_ = n
	b.off += n
	b.lastRead = readOp(n)
	return r, n, nil
}

func (b *Buffer) UnreadRune() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).UnreadRune called on nil"))
	}
	if b.lastRead <= opInvalid {
		return errors.New(moxierun.Lit("bytes.Buffer: UnreadRune: previous operation was not a successful ReadRune"))
	}
	if b.off >= int32(b.lastRead) {
		b.off -= int32(b.lastRead)
	}
	b.lastRead = opInvalid
	return nil
}

var errUnreadByte error

func (b *Buffer) UnreadByte() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).UnreadByte called on nil"))
	}
	if b.lastRead == opInvalid {
		return errUnreadByte
	}
	b.lastRead = opInvalid
	if b.off > 0 {
		b.off--
	}
	return nil
}

func (b *Buffer) ReadBytes(delim byte) (line []byte, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).ReadBytes called on nil"))
	}
	slice, err := b.readSlice(delim)
	_ = slice
	_ = err

	line = moxierun.Push(line, slice...)
	return []byte(line), err
}

func (b *Buffer) readSlice(delim byte) (line []byte, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).readSlice called on nil"))
	}
	i := IndexByteFrom(b.buf, b.off, delim)
	_ = i
	end := i + 1
	_ = end
	if i < 0 {
		end = int32(len(b.buf))
		err = io.EOF
	}
	line = moxierun.Reslice(b.buf, int32(b.off), int32(end))
	b.off = end
	b.lastRead = opRead
	return []byte(line), err
}

func (b *Buffer) ReadString(delim byte) (line []byte, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*Buffer).ReadString called on nil"))
	}
	slice, err := b.readSlice(delim)
	_ = slice
	_ = err
	return []byte([]byte(slice)), err
}

func NewBuffer(buf []byte) (ret *Buffer) { return &Buffer{buf: buf} }

func NewBufferArena(buf []byte, arena *runtime.Arena) (ret *Buffer) {
	ret = (*Buffer)(runtime.ArenaAlloc(arena, unsafe.Sizeof(Buffer{})))
	ret.buf = buf
	return ret
}

func NewBufferString(s []byte) (ret *Buffer) { return &Buffer{buf: []byte(s)} }

func init() {
	ErrTooLarge = errors.New(moxierun.Lit("bytes.Buffer: too large"))
	errNegativeRead = errors.New(moxierun.Lit("bytes.Buffer: reader returned negative count from Read"))
	errUnreadByte = errors.New(moxierun.Lit("bytes.Buffer: UnreadByte: previous operation was not a successful read"))
}
