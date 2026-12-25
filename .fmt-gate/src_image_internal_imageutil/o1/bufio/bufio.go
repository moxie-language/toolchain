package bufio

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

var defaultBufSize int32 = 4096

var ErrInvalidUnreadByte error

var ErrInvalidUnreadRune error

var ErrBufferFull error

var ErrNegativeCount error

type Reader struct {
	buf          []byte
	tmp          []byte
	rd           io.Reader
	r            int32
	w            int32
	err          error
	lastByte     int32
	lastRuneSize int32
}

var minReadBufferSize int32 = 16

var maxConsecutiveEmptyReads int32 = 100

func NewReaderSize(rd io.Reader, size int32) (out *Reader) {

	b, ok := rd.(*Reader)
	_ = b
	_ = ok
	if ok && int32(len(b.buf)) >= size {
		return b
	}
	r := &Reader{}
	_ = r
	r.reset(make([]byte, max(size, minReadBufferSize)), rd)
	return r
}

func NewReader(rd io.Reader) (out *Reader) {
	return NewReaderSize(rd, defaultBufSize)
}

func (b *Reader) Size() (size int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).Size called on nil"))
	}
	return int32(len(b.buf))
}

func (b *Reader) Reset(r io.Reader) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).Reset called on nil"))
	}

	if b == r {
		return
	}
	if moxierun.BytesEqual(b.buf, nil) {
		b.buf = make([]byte, defaultBufSize)
	}
	b.reset(b.buf, r)
}

func (b *Reader) reset(buf []byte, r io.Reader) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).reset called on nil"))
	}
	*b = Reader{buf: buf, tmp: make([]byte, int32(len(buf))), rd: r, lastByte: -1, lastRuneSize: -1}
}

var errNegativeRead error

func (b *Reader) fill() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).fill called on nil"))
	}

	if b.r > 0 {
		copy(b.buf, moxierun.Reslice(b.buf, int32(b.r), int32(b.w)))
		b.w -= b.r
		b.r = 0
	}
	if b.w >= int32(len(b.buf)) {
		moxierun.Fatal(moxierun.Lit("bufio: tried to fill full buffer"))
	}

	var n int32
	_ = n
	var err error
	_ = err
	for i := int32(maxConsecutiveEmptyReads); i > 0; i-- {
		n, err = io.ReadInto(b.rd, b.buf, b.w, b.tmp)
		if n < 0 {
			moxierun.Fatal(errNegativeRead.Error())
		}
		b.w += n
		if err != nil {
			b.err = err
			return
		}
		if n > 0 {
			return
		}
	}
	b.err = io.ErrNoProgress
}

func (b *Reader) readErr() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).readErr called on nil"))
	}
	err := b.err
	_ = err
	b.err = nil
	return err
}

func (b *Reader) Peek(n int32) (data []byte, perr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).Peek called on nil"))
	}
	if n < 0 {
		return nil, ErrNegativeCount
	}
	b.lastByte = -1
	b.lastRuneSize = -1
	for b.w-b.r < n && b.w-b.r < int32(len(b.buf)) && b.err == nil {
		b.fill()
	}
	if n > int32(len(b.buf)) {
		return []byte(moxierun.Reslice(b.buf, int32(b.r), int32(b.w))), ErrBufferFull
	}

	var err error
	_ = err
	if avail := b.w - b.r; avail < n {

		n = avail
		err = b.readErr()
		if err == nil {
			err = ErrBufferFull
		}
	}
	return []byte(moxierun.Reslice(b.buf, int32(b.r), int32(b.r+n))), err
}

func (b *Reader) Discard(n int32) (discarded int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).Discard called on nil"))
	}
	if n < 0 {
		return 0, ErrNegativeCount
	}
	if n == 0 {
		return discarded, err
	}
	b.lastByte = -1
	b.lastRuneSize = -1
	remain := n
	_ = remain
	var skip int32
	_ = skip
	for {
		skip = b.Buffered()
		if skip == 0 {
			b.fill()
			skip = b.Buffered()
		}
		if skip > remain {
			skip = remain
		}
		b.r += skip
		remain -= skip
		if remain == 0 {
			return n, nil
		}
		if b.err != nil {
			return n - remain, b.readErr()
		}
	}
	panic("moxie: unreachable")
}

func (b *Reader) Read(p []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).Read called on nil"))
	}
	n = int32(len(p))
	if n == 0 {
		if b.Buffered() > 0 {
			return 0, nil
		}
		return 0, b.readErr()
	}
	if b.r == b.w {
		if b.err != nil {
			return 0, b.readErr()
		}
		if int32(len(p)) >= int32(len(b.buf)) {

			n, b.err = b.rd.Read(p)
			if n < 0 {
				moxierun.Fatal(errNegativeRead.Error())
			}
			if n > 0 {
				b.lastByte = int32(p[n-1])
				b.lastRuneSize = -1
			}
			return n, b.readErr()
		}

		b.r = 0
		b.w = 0
		n, b.err = b.rd.Read(b.buf)
		if n < 0 {
			moxierun.Fatal(errNegativeRead.Error())
		}
		if n == 0 {
			return 0, b.readErr()
		}
		b.w += n
	}

	n = int32(copy(p, moxierun.Reslice(b.buf, int32(b.r), int32(b.w))))
	b.r += n
	b.lastByte = int32(b.buf[b.r-1])
	b.lastRuneSize = -1
	return n, nil
}

func (b *Reader) ReadByte() (val byte, rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).ReadByte called on nil"))
	}
	b.lastRuneSize = -1
	for b.r == b.w {
		if b.err != nil {
			return 0, b.readErr()
		}
		b.fill()
	}
	c := b.buf[b.r]
	_ = c
	b.r++
	b.lastByte = int32(c)
	return c, nil
}

func (b *Reader) UnreadByte() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).UnreadByte called on nil"))
	}
	if b.lastByte < 0 || b.r == 0 && b.w > 0 {
		return ErrInvalidUnreadByte
	}

	if b.r > 0 {
		b.r--
	} else {

		b.w = 1
	}
	b.buf[b.r] = byte(b.lastByte)
	b.lastByte = -1
	b.lastRuneSize = -1
	return nil
}

func (b *Reader) ReadRune() (r rune, size int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).ReadRune called on nil"))
	}
	for b.r+utf8.UTFMax > b.w && !utf8.FullRune(moxierun.Reslice(b.buf, int32(b.r), int32(b.w))) && b.err == nil && b.w-b.r < int32(len(b.buf)) {
		b.fill()
	}
	b.lastRuneSize = -1
	if b.r == b.w {
		return 0, 0, b.readErr()
	}
	r, size = rune(b.buf[b.r]), 1
	if r >= rune(utf8.RuneSelf) {
		r, size = utf8.DecodeRune(moxierun.Reslice(b.buf, int32(b.r), int32(b.w)))
	}
	b.r += size
	b.lastByte = int32(b.buf[b.r-1])
	b.lastRuneSize = size
	return r, size, nil
}

func (b *Reader) UnreadRune() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).UnreadRune called on nil"))
	}
	if b.lastRuneSize < 0 || b.r < b.lastRuneSize {
		return ErrInvalidUnreadRune
	}
	b.r -= b.lastRuneSize
	b.lastByte = -1
	b.lastRuneSize = -1
	return nil
}

func (b *Reader) Buffered() (n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).Buffered called on nil"))
	}
	return b.w - b.r
}

func (b *Reader) ReadSlice(delim byte) (line []byte, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).ReadSlice called on nil"))
	}
	var s int32 = 0
	_ = s
	for {

		if i := bytes.IndexByte(moxierun.Reslice(b.buf, int32(b.r+s), int32(b.w)), delim); i >= 0 {
			i += s
			line = moxierun.Reslice(b.buf, int32(b.r), int32(b.r+i+1))
			b.r += i + 1
			break
		}

		if b.err != nil {
			line = moxierun.Reslice(b.buf, int32(b.r), int32(b.w))
			b.r = b.w
			err = b.readErr()
			break
		}

		if b.Buffered() >= int32(len(b.buf)) {
			b.r = b.w
			line = b.buf
			err = ErrBufferFull
			break
		}
		s = b.w - b.r
		b.fill()
	}

	if i := int32(int32(len(line)) - 1); i >= 0 {
		b.lastByte = int32(line[i])
		b.lastRuneSize = -1
	}
	return line, err
}

func (b *Reader) ReadLine() (line []byte, isPrefix bool, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).ReadLine called on nil"))
	}
	line, err = b.ReadSlice('\n')
	if err == ErrBufferFull {

		if int32(len(line)) > 0 && line[int32(len(line))-1] == '\r' {

			if b.r == 0 {
				moxierun.Fatal(moxierun.Lit("bufio: tried to rewind past start of buffer"))
			}
			b.r--
			line = moxierun.Resize(line, int32(len(line))-1)
		}
		return []byte(line), true, nil
	}
	if int32(len(line)) == 0 {
		if err != nil {
			line = nil
		}
		return line, isPrefix, err
	}
	err = nil
	if line[int32(len(line))-1] == '\n' {
		var drop int32 = 1
		_ = drop
		if int32(len(line)) > 1 && line[int32(len(line))-2] == '\r' {
			drop = 2
		}
		line = moxierun.Resize(line, int32(len(line))-drop)
	}
	return line, isPrefix, err
}

func (b *Reader) collectFragments(delim byte) (fullBuffers [][]byte, finalFragment []byte, totalLen int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).collectFragments called on nil"))
	}
	var frag []byte
	_ = frag
	var e error
	_ = e

	for {
		frag, e = b.ReadSlice(delim)
		if e == nil {

			break
		}
		if e != ErrBufferFull {

			err = e
			break
		}

		fullBuffers = cloneInto(fullBuffers, frag)
		totalLen += int32(len(frag))
	}
	totalLen += int32(len(frag))
	return moxierun.Clone(fullBuffers), []byte(frag), totalLen, err
}

func cloneInto(frags [][]byte, frag []byte) (out [][]byte) {
	out = frags
	return moxierun.Push(frags, bytes.Clone(frag))
}

func (b *Reader) ReadBytes(delim byte) (data []byte, rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).ReadBytes called on nil"))
	}
	full, frag, n, err := b.collectFragments(delim)
	_ = full
	_ = frag
	_ = n
	_ = err

	buf := make([]byte, n)
	_ = buf
	n = 0

	for __moxie_i := range full {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		n += mxutil.CopyAt(buf, n, full[i])
	}
	mxutil.CopyAt(buf, n, frag)
	return []byte(buf), err
}

func (b *Reader) ReadString(delim byte) (str []byte, rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).ReadString called on nil"))
	}
	full, frag, n, err := b.collectFragments(delim)
	_ = full
	_ = frag
	_ = n
	_ = err

	var buf bytes.Buffer
	_ = buf
	buf.Grow(n)

	for _, fb := range full {
		_ = fb
		buf.Write(fb)
	}
	buf.Write(frag)
	return []byte(buf.String()), err
}

func (b *Reader) WriteTo(w io.Writer) (n int64, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).WriteTo called on nil"))
	}
	b.lastByte = -1
	b.lastRuneSize = -1
	if b.r < b.w {
		n, err = b.writeBuf(w)
		if err != nil {
			return n, err
		}
	}
	if wt, ok := b.rd.(io.WriterTo); ok {
		wtn, werr := wt.WriteTo(w)
		_ = wtn
		_ = werr
		n += wtn
		return n, werr
	}
	if rf, ok := w.(io.ReaderFrom); ok {
		rfn, rerr := rf.ReadFrom(b.rd)
		_ = rfn
		_ = rerr
		n += rfn
		return n, rerr
	}
	if b.w-b.r < int32(len(b.buf)) {
		b.fill()
	}

	var wn int64
	_ = wn
	for b.r < b.w {

		wn, err = b.writeBuf(w)
		n += wn
		if err != nil {
			return n, err
		}
		b.fill()
	}
	if b.err == io.EOF {
		b.err = nil
	}
	return n, b.readErr()
}

var errNegativeWrite error

func (b *Reader) writeBuf(w io.Writer) (written int64, rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Reader).writeBuf called on nil"))
	}
	n, err := w.Write(moxierun.Reslice(b.buf, int32(b.r), int32(b.w)))
	_ = n
	_ = err
	if n < 0 {
		moxierun.Fatal(errNegativeWrite.Error())
	}
	b.r += n
	return int64(n), err
}

type Writer struct {
	err error
	buf []byte
	tmp []byte
	n   int32
	wr  io.Writer
}

func NewWriterSize(w io.Writer, size int32) (out *Writer) {

	b, ok := w.(*Writer)
	_ = b
	_ = ok
	if ok && int32(len(b.buf)) >= size {
		return b
	}
	if size <= 0 {
		size = defaultBufSize
	}
	return &Writer{buf: make([]byte, size), tmp: make([]byte, size), wr: w}
}

func NewWriter(w io.Writer) (out *Writer) {
	return NewWriterSize(w, defaultBufSize)
}

func (b *Writer) Size() (size int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).Size called on nil"))
	}
	return int32(len(b.buf))
}

func (b *Writer) Reset(w io.Writer) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).Reset called on nil"))
	}

	if b == w {
		return
	}
	if moxierun.BytesEqual(b.buf, nil) {
		b.buf = make([]byte, defaultBufSize)
		b.tmp = make([]byte, defaultBufSize)
	}
	b.err = nil
	b.n = 0
	b.wr = w
}

func (b *Writer) Flush() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).Flush called on nil"))
	}
	if b.err != nil {
		return b.err
	}
	if b.n == 0 {
		return nil
	}
	n, err := b.wr.Write(moxierun.Reslice(b.buf, int32(0), int32(b.n)))
	_ = n
	_ = err
	if n < b.n && err == nil {
		err = io.ErrShortWrite
	}
	if err != nil {
		if n > 0 && n < b.n {

			for k := int32(0); k < b.n-n; k++ {
				b.buf[k] = b.buf[n+k]
			}
		}
		b.n -= n
		b.err = err
		return err
	}
	b.n = 0
	return nil
}

func (b *Writer) Available() (n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).Available called on nil"))
	}
	return int32(len(b.buf)) - b.n
}

func (b *Writer) Buffered() (n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).Buffered called on nil"))
	}
	return b.n
}

func (b *Writer) Write(p []byte) (nn int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).Write called on nil"))
	}

	var n int32
	_ = n
	off := int32(0)
	_ = off
	for int32(len(p))-off > b.Available() && b.err == nil {
		if b.Buffered() == 0 {

			if off == 0 {
				n, b.err = b.wr.Write(p)
			} else {
				n, b.err = b.wr.Write(moxierun.Reslice(p, int32(off), int32(len(p))))
			}
		} else {
			n = mxutil.CopyRange(b.buf, b.n, p, off, int32(len(p))-off)
			b.n += n
			b.Flush()
		}
		nn += n
		off += n
	}
	if b.err != nil {
		return nn, b.err
	}
	n = mxutil.CopyRange(b.buf, b.n, p, off, int32(len(p))-off)
	b.n += n
	nn += n
	return nn, nil
}

func (b *Writer) WriteByte(c byte) (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).WriteByte called on nil"))
	}
	if b.err != nil {
		return b.err
	}
	if b.Available() <= 0 && b.Flush() != nil {
		return b.err
	}
	b.buf[b.n] = c
	b.n++
	return nil
}

func (b *Writer) WriteRune(r rune) (size int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).WriteRune called on nil"))
	}

	if uint32(r) < uint32(utf8.RuneSelf) {
		err = b.WriteByte(byte(r))
		if err != nil {
			return 0, err
		}
		return 1, nil
	}
	if b.err != nil {
		return 0, b.err
	}
	n := b.Available()
	_ = n
	if n < utf8.UTFMax {
		if b.Flush(); b.err != nil {
			return 0, b.err
		}
		n = b.Available()
		if n < utf8.UTFMax {

			return b.WriteString([]byte(string(r)))
		}
	}
	size = utf8.EncodeRuneAt(b.buf, b.n, r)
	b.n += size
	return size, nil
}

func (b *Writer) WriteString(s []byte) (written int32, rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).WriteString called on nil"))
	}
	var sw io.StringWriter
	_ = sw
	tryStringWriter := true
	_ = tryStringWriter
	var nn int32 = 0
	_ = nn
	var n int32
	_ = n
	off := int32(0)
	_ = off
	for int32(len(s))-off > b.Available() && b.err == nil {
		if b.Buffered() == 0 && sw == nil && tryStringWriter {

			sw, tryStringWriter = b.wr.(io.StringWriter)
		}
		if b.Buffered() == 0 && tryStringWriter {

			if off == 0 {
				n, b.err = sw.WriteString(s)
			} else {
				n, b.err = sw.WriteString(moxierun.Reslice(s, int32(off), int32(len(s))))
			}
		} else {
			n = mxutil.CopyRange(b.buf, b.n, s, off, int32(len(s))-off)
			b.n += n
			b.Flush()
		}
		nn += n
		off += n
	}
	if b.err != nil {
		return nn, b.err
	}
	n = mxutil.CopyRange(b.buf, b.n, s, off, int32(len(s))-off)
	b.n += n
	nn += n
	return nn, nil
}

func (b *Writer) ReadFrom(r io.Reader) (n int64, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Writer).ReadFrom called on nil"))
	}
	if b.err != nil {
		return 0, b.err
	}
	readerFrom, readerFromOK := b.wr.(io.ReaderFrom)
	_ = readerFrom
	_ = readerFromOK
	var m int32
	_ = m
	var nn int64
	_ = nn
	var nr int32
	_ = nr
	for {
		if b.Available() == 0 {
			if err1 := b.Flush(); err1 != nil {
				return n, err1
			}
		}
		if readerFromOK && b.Buffered() == 0 {
			nn, err = readerFrom.ReadFrom(r)
			b.err = err
			n += nn
			return n, err
		}
		nr = 0
		for nr < maxConsecutiveEmptyReads {
			m, err = io.ReadInto(r, b.buf, b.n, b.tmp)
			if m != 0 || err != nil {
				break
			}
			nr++
		}
		if nr == maxConsecutiveEmptyReads {
			return n, io.ErrNoProgress
		}
		b.n += m
		n += int64(m)
		if err != nil {
			break
		}
	}
	if err == io.EOF {

		if b.Available() == 0 {
			err = b.Flush()
		} else {
			err = nil
		}
	}
	return n, err
}

type ReadWriter struct {
	*Reader
	*Writer
}

func init() {
	ErrInvalidUnreadByte = errors.New(moxierun.Lit("bufio: invalid use of UnreadByte"))
	ErrInvalidUnreadRune = errors.New(moxierun.Lit("bufio: invalid use of UnreadRune"))
	ErrBufferFull = errors.New(moxierun.Lit("bufio: buffer full"))
	ErrNegativeCount = errors.New(moxierun.Lit("bufio: negative count"))
	errNegativeRead = errors.New(moxierun.Lit("bufio: reader returned negative count from Read"))
	errNegativeWrite = errors.New(moxierun.Lit("bufio: writer returned negative count from Write"))
	ErrTooLong = errors.New(moxierun.Lit("bufio.Scanner: token too long"))
	ErrNegativeAdvance = errors.New(moxierun.Lit("bufio.Scanner: SplitFunc returns negative advance count"))
	ErrAdvanceTooFar = errors.New(moxierun.Lit("bufio.Scanner: SplitFunc returns advance count beyond input"))
	ErrBadReadCount = errors.New(moxierun.Lit("bufio.Scanner: Read returned impossible count"))
	ErrFinalToken = errors.New(moxierun.Lit("final token"))
}

func NewReadWriter(r *Reader, w *Writer) (out *ReadWriter) {
	return &ReadWriter{r, w}
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ReadWriter) String() string {
	return string(moxierun.Render(v))
}
