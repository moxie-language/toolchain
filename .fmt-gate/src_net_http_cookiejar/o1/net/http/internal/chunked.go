package internal

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
)

var maxLineLength int32 = 4096

var ErrLineTooLong error

func NewChunkedReader(r io.Reader) (rreader io.Reader) {
	br, ok := r.(*bufio.Reader)
	_ = br
	_ = ok
	if !ok {
		br = bufio.NewReader(r)
	}
	return &chunkedReader{r: br, buf: make([]byte, 2)}
}

type chunkedReader struct {
	r        *bufio.Reader
	n        uint64
	err      error
	buf      []byte
	checkEnd bool
	excess   int64
}

func (cr *chunkedReader) beginChunk() {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: internal.(*chunkedReader).beginChunk called on nil"))
	}

	var line []byte
	_ = line
	line, cr.err = readChunkLine(cr.r)
	if cr.err != nil {
		return
	}
	cr.excess += int64(int32(len(line))) + 2
	line = trimTrailingWhitespace(line)
	line, cr.err = removeChunkExtension(line)
	if cr.err != nil {
		return
	}
	cr.n, cr.err = parseHexUint(line)
	if cr.err != nil {
		return
	}

	cr.excess -= 16 + (2 * int64(cr.n))
	cr.excess = max(cr.excess, 0)
	if cr.excess > 16*1024 {
		cr.err = errors.New(moxierun.Lit("chunked encoding contains too much non-data"))
	}
	if cr.n == 0 {
		cr.err = io.EOF
	}
}

func (cr *chunkedReader) chunkHeaderAvailable() (rok bool) {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: internal.(*chunkedReader).chunkHeaderAvailable called on nil"))
	}
	n := cr.r.Buffered()
	_ = n
	if n > 0 {
		peek, _ := cr.r.Peek(n)
		_ = peek
		return bytes.IndexByte(peek, '\n') >= 0
	}
	return false
}

func (cr *chunkedReader) Read(b []uint8) (n int32, err error) {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: internal.(*chunkedReader).Read called on nil"))
	}

	var rbuf []uint8
	_ = rbuf
	var n0 int32
	_ = n0
	for cr.err == nil {
		if cr.checkEnd {
			if n > 0 && cr.r.Buffered() < 2 {

				break
			}
			if _, cr.err = io.ReadFull(cr.r, cr.buf); cr.err == nil {
				if !moxierun.BytesEqual(cr.buf, moxierun.Lit("\r\n")) {
					cr.err = errors.New(moxierun.Lit("malformed chunked encoding"))
					break
				}
			} else {
				if cr.err == io.EOF {
					cr.err = io.ErrUnexpectedEOF
				}
				break
			}
			cr.checkEnd = false
		}
		if cr.n == 0 {
			if n > 0 && !cr.chunkHeaderAvailable() {

				break
			}
			cr.beginChunk()
			continue
		}
		if int32(len(b)) == 0 {
			break
		}
		rbuf = b
		if uint64(int32(len(rbuf))) > cr.n {
			rbuf = moxierun.Resize(rbuf, int32(cr.n))
		}
		n0, cr.err = cr.r.Read(rbuf)
		n += n0
		b = moxierun.Reslice(b, int32(n0), int32(len(b)))
		cr.n -= uint64(n0)

		if cr.n == 0 && cr.err == nil {
			cr.checkEnd = true
		} else if cr.err == io.EOF {
			cr.err = io.ErrUnexpectedEOF
		}
	}
	return n, cr.err
}

func readChunkLine(b *bufio.Reader) (rb []byte, rerr error) {
	p, err := b.ReadSlice('\n')
	_ = p
	_ = err
	if err != nil {

		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		} else if err == bufio.ErrBufferFull {
			err = ErrLineTooLong
		}
		return nil, err
	}

	if idx := bytes.IndexByte(p, '\r'); idx == -1 {
		return nil, errors.New(moxierun.Lit("chunked line ends with bare LF"))
	} else if idx != int32(len(p))-2 {
		return nil, errors.New(moxierun.Lit("invalid CR in chunked line"))
	}
	p = moxierun.Reslice(p, int32(0), int32(int32(len(p))-2))
	if int32(len(p)) >= maxLineLength {
		return nil, ErrLineTooLong
	}
	return []byte(p), nil
}

func trimTrailingWhitespace(b []byte) (rb []byte) {
	for int32(len(b)) > 0 && isOWS(b[int32(len(b))-1]) {
		b = moxierun.Resize(b, int32(len(b))-1)
	}
	return []byte(b)
}

func isOWS(b byte) (rok bool) { return b == ' ' || b == '\t' }

var semi = moxierun.Lit(";")

func removeChunkExtension(p []byte) (rb []byte, rerr error) {
	p, _, _ = bytes.Cut(p, semi)

	return []byte(p), nil
}

func NewChunkedWriter(w io.Writer) (rwriteCloser io.WriteCloser) {
	return &chunkedWriter{w}
}

type chunkedWriter struct {
	Wire io.Writer
}

func (cw *chunkedWriter) Write(data []byte) (n int32, err error) {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: internal.(*chunkedWriter).Write called on nil"))
	}

	if int32(len(data)) == 0 {
		return 0, nil
	}
	if _, err = fmt.Fprintf(cw.Wire, moxierun.Lit("%x\r\n"), int32(len(data))); err != nil {
		return 0, err
	}
	if n, err = cw.Wire.Write(data); err != nil {
		return n, err
	}
	if n != int32(len(data)) {
		err = io.ErrShortWrite
		return n, err
	}
	if _, err = io.WriteString(cw.Wire, moxierun.Lit("\r\n")); err != nil {
		return n, err
	}
	if bw, ok := cw.Wire.(*FlushAfterChunkWriter); ok {
		err = bw.Flush()
	}
	return n, err
}

func (cw *chunkedWriter) Close() (rerr error) {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: internal.(*chunkedWriter).Close called on nil"))
	}
	_, err := io.WriteString(cw.Wire, moxierun.Lit("0\r\n"))
	_ = err
	return err
}

type FlushAfterChunkWriter struct {
	*bufio.Writer
}

func parseHexUint(v []byte) (n uint64, err error) {
	if int32(len(v)) == 0 {
		return 0, errors.New(moxierun.Lit("empty hex number for chunk length"))
	}
	for __moxie_i, b := range v {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		switch {
		case '0' <= b && b <= '9':
			b = b - '0'
		case 'a' <= b && b <= 'f':
			b = b - 'a' + 10
		case 'A' <= b && b <= 'F':
			b = b - 'A' + 10
		default:
			return 0, errors.New(moxierun.Lit("invalid byte in chunk length"))
		}
		if i == 16 {
			return 0, errors.New(moxierun.Lit("http chunk length too large"))
		}
		n <<= 4
		n |= uint64(b)
	}
	return n, err
}

func init() { ErrLineTooLong = errors.New(moxierun.Lit("header line too long")) }

//mxtogo:generated stringer
func (v chunkedReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v chunkedWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v FlushAfterChunkWriter) String() string {
	return string(moxierun.Render(v))
}
