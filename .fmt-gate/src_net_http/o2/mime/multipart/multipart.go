package multipart

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/mime"
	"moxieout/mime/quotedprintable"
	"moxieout/moxierun"
	"moxieout/net/textproto"
	"moxieout/path/filepath"
)

func _emptyParams() (rm map[string][]byte) { return map[string][]byte{} }

var peekBufferSize int32 = 4096

type Part struct {
	Header            textproto.MIMEHeader
	mr                *Reader
	disposition       []byte
	dispositionParams map[string][]byte
	r                 io.Reader
	n                 int32
	total             int64
	err               error
	readErr           error
}

func (p *Part) FormName() (rb []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Part).FormName called on nil"))
	}

	if p.dispositionParams == nil {
		p.parseContentDisposition()
	}
	if !moxierun.BytesEqual(p.disposition, moxierun.Lit("form-data")) {
		return moxierun.Lit("")
	}
	return []byte(p.dispositionParams[string("name")])
}

func (p *Part) FileName() (rb []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Part).FileName called on nil"))
	}
	if p.dispositionParams == nil {
		p.parseContentDisposition()
	}
	filename := p.dispositionParams[string("filename")]
	_ = filename
	if int32(len(filename)) == 0 {
		return moxierun.Lit("")
	}

	return []byte(filepath.Base(filename))
}

func (p *Part) parseContentDisposition() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Part).parseContentDisposition called on nil"))
	}
	v := p.Header.Get(moxierun.Lit("Content-Disposition"))
	_ = v
	var err error
	_ = err
	p.disposition, p.dispositionParams, err = mime.ParseMediaType(v)
	if err != nil {
		p.dispositionParams = _emptyParams()
	}
}

func NewReader(r io.Reader, boundary []byte) (rreader *Reader) {
	b := []byte(moxierun.ConcatN([][]byte{moxierun.Lit("\r\n--"), []byte(boundary), moxierun.Lit("--")}))
	_ = b
	return &Reader{bufReader: bufio.NewReaderSize(&stickyErrorReader{r: r}, peekBufferSize), nl: moxierun.Reslice(b, int32(0), int32(2)), nlDashBoundary: moxierun.Reslice(b, int32(0), int32(int32(len(b))-2)), dashBoundaryDash: moxierun.Reslice(b, int32(2), int32(len(b))), dashBoundary: moxierun.Reslice(b, int32(2), int32(int32(len(b))-2))}
}

type stickyErrorReader struct {
	r   io.Reader
	err error
}

func (r *stickyErrorReader) Read(p []byte) (n int32, _ error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*stickyErrorReader).Read called on nil"))
	}
	if r.err != nil {
		return 0, r.err
	}
	n, r.err = r.r.Read(p)
	return n, r.err
}

func newPart(mr *Reader, rawPart bool, maxMIMEHeaderSize int64, maxMIMEHeaders int64) (rpart *Part, rerr error) {
	bp := &Part{Header: map[string][][]byte{}, mr: mr}
	_ = bp
	if err := bp.populateHeaders(maxMIMEHeaderSize, maxMIMEHeaders); err != nil {
		return nil, err
	}
	bp.r = &partReader{bp}

	if !rawPart {
		var cte = moxierun.Lit("Content-Transfer-Encoding")
		_ = cte
		if bytes.EqualFold(bp.Header.Get(cte), moxierun.Lit("quoted-printable")) {
			bp.Header.Del(cte)
			bp.r = quotedprintable.NewReader(bp.r)
		}
	}
	return bp, nil
}

func (p *Part) populateHeaders(maxMIMEHeaderSize int64, maxMIMEHeaders int64) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Part).populateHeaders called on nil"))
	}
	r := textproto.NewReader(p.mr.bufReader)
	_ = r
	header, err := readMIMEHeader(r, maxMIMEHeaderSize, maxMIMEHeaders)
	_ = header
	_ = err
	if err == nil {
		p.Header = header
	}

	if err != nil && moxierun.BytesEqual([]byte(err.Error()), moxierun.Lit("message too large")) {
		err = ErrMessageTooLarge
	}
	return err
}

func (p *Part) Read(d []byte) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Part).Read called on nil"))
	}
	return p.r.Read(d)
}

type partReader struct {
	p *Part
}

func (pr *partReader) Read(d []byte) (rn int32, rerr error) {
	if pr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*partReader).Read called on nil"))
	}
	p := pr.p
	_ = p
	br := p.mr.bufReader
	_ = br

	var peek []byte
	_ = peek
	for p.n == 0 && p.err == nil {
		peek, _ = br.Peek(br.Buffered())
		p.n, p.err = scanUntilBoundary(peek, p.mr.dashBoundary, p.mr.nlDashBoundary, p.total, p.readErr)
		if p.n == 0 && p.err == nil {

			_, p.readErr = br.Peek(int32(len(peek)) + 1)
			if p.readErr == io.EOF {
				p.readErr = io.ErrUnexpectedEOF
			}
		}
	}

	if p.n == 0 {
		return 0, p.err
	}
	var n int32 = int32(len(d))
	_ = n
	if n > p.n {
		n = p.n
	}
	n, _ = io.ReadIntoN(br, d, 0)
	p.total += int64(n)
	p.n -= n
	if p.n == 0 {
		return n, p.err
	}
	return n, nil
}

func scanUntilBoundary(buf []byte, dashBoundary []byte, nlDashBoundary []byte, total int64, readErr error) (rn int32, rerr error) {
	if total == 0 {

		if bytes.HasPrefix(buf, dashBoundary) {
			switch matchAfterPrefix(buf, dashBoundary, readErr) {
			case -1:
				return int32(len(dashBoundary)), nil
			case 0:
				return 0, nil
			case +1:
				return 0, io.EOF
			}
		}
		if bytes.HasPrefix(dashBoundary, buf) {
			return 0, readErr
		}
	}

	if idx := bytes.Index(buf, nlDashBoundary); idx >= 0 {
		switch matchAfterPrefix(moxierun.Reslice(buf, int32(idx), int32(len(buf))), nlDashBoundary, readErr) {
		case -1:
			return idx + int32(len(nlDashBoundary)), nil
		case 0:
			return idx, nil
		case +1:
			return idx, io.EOF
		}
	}
	if bytes.HasPrefix(nlDashBoundary, buf) {
		return 0, readErr
	}

	i := bytes.LastIndexByte(buf, nlDashBoundary[0])
	_ = i
	if i >= 0 && bytes.HasPrefix(nlDashBoundary, moxierun.Reslice(buf, int32(i), int32(len(buf)))) {
		return i, nil
	}
	return int32(len(buf)), readErr
}

func matchAfterPrefix(buf []byte, prefix []byte, readErr error) (rn int32) {
	if int32(len(buf)) == int32(len(prefix)) {
		if readErr != nil {
			return +1
		}
		return 0
	}
	c := buf[int32(len(prefix))]
	_ = c
	if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
		return +1
	}

	if c == '-' {
		if int32(len(buf)) == int32(len(prefix))+1 {
			if readErr != nil {

				return -1
			}
			return 0
		}
		if buf[int32(len(prefix))+1] == '-' {
			return +1
		}
	}
	return -1
}

func (p *Part) Close() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Part).Close called on nil"))
	}
	io.Copy(io.Discard(), p)
	return nil
}

type Reader struct {
	bufReader        *bufio.Reader
	tempDir          []byte
	currentPart      *Part
	partsRead        int32
	nl               []byte
	nlDashBoundary   []byte
	dashBoundaryDash []byte
	dashBoundary     []byte
}

var defaultMaxMIMEHeaderSize int64 = 10 << 20

func defaultMaxMIMEHeaders() (rn int64) { return 10000 }

func (r *Reader) NextPart() (rpart *Part, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Reader).NextPart called on nil"))
	}
	return r.nextPart(false, defaultMaxMIMEHeaderSize, defaultMaxMIMEHeaders())
}

func (r *Reader) NextRawPart() (rpart *Part, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Reader).NextRawPart called on nil"))
	}
	return r.nextPart(true, defaultMaxMIMEHeaderSize, defaultMaxMIMEHeaders())
}

func (r *Reader) nextPart(rawPart bool, maxMIMEHeaderSize int64, maxMIMEHeaders int64) (rpart *Part, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Reader).nextPart called on nil"))
	}
	if r.currentPart != nil {
		r.currentPart.Close()
	}
	if moxierun.BytesEqual([]byte(r.dashBoundary), moxierun.Lit("--")) {
		return nil, fmt.Errorf(moxierun.Lit("multipart: boundary is empty"))
	}
	expectNewPart := false
	_ = expectNewPart

	var line []byte
	_ = line
	var err error
	_ = err
	var bp *Part
	_ = bp
	for {
		line, err = r.bufReader.ReadSlice('\n')
		if err != nil {
			if err == io.EOF && r.isFinalBoundary(line) {
				return nil, io.EOF
			}
			return nil, err
		}
		if r.isBoundaryDelimiterLine(line) {
			r.partsRead++
			bp, err = newPart(r, rawPart, maxMIMEHeaderSize, maxMIMEHeaders)
			if err != nil {
				return nil, err
			}
			r.currentPart = bp
			return bp, nil
		}
		if r.isFinalBoundary(line) {

			return nil, io.EOF
		}
		if expectNewPart {
			return nil, fmt.Errorf(moxierun.Lit("multipart: expecting a new Part; got line %q"), []byte(line))
		}
		if r.partsRead == 0 {

			continue
		}

		if bytes.Equal(line, r.nl) {
			expectNewPart = true
			continue
		}
		return nil, fmt.Errorf(moxierun.Lit("multipart: unexpected line in Next(): %q"), line)
	}
	panic("moxie: unreachable")
}

func (r *Reader) isFinalBoundary(line []byte) (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Reader).isFinalBoundary called on nil"))
	}
	if !bytes.HasPrefix(line, r.dashBoundaryDash) {
		return false
	}
	rest := moxierun.Reslice(line, int32(int32(len(r.dashBoundaryDash))), int32(len(line)))
	_ = rest
	rest = skipLWSPChar(rest)
	return int32(len(rest)) == 0 || bytes.Equal(rest, r.nl)
}

func (r *Reader) isBoundaryDelimiterLine(line []byte) (ret bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Reader).isBoundaryDelimiterLine called on nil"))
	}

	if !bytes.HasPrefix(line, r.dashBoundary) {
		return false
	}
	rest := moxierun.Reslice(line, int32(int32(len(r.dashBoundary))), int32(len(line)))
	_ = rest
	rest = skipLWSPChar(rest)

	if r.partsRead == 0 && int32(len(rest)) == 1 && rest[0] == '\n' {
		r.nl = moxierun.Reslice(r.nl, int32(1), int32(len(r.nl)))
		r.nlDashBoundary = moxierun.Reslice(r.nlDashBoundary, int32(1), int32(len(r.nlDashBoundary)))
	}
	return bytes.Equal(rest, r.nl)
}

func skipLWSPChar(b []byte) (rb []byte) {
	for int32(len(b)) > 0 && (b[0] == ' ' || b[0] == '\t') {
		b = moxierun.Reslice(b, int32(1), int32(len(b)))
	}
	return []byte(b)
}

//mxtogo:generated stringer
func (v Part) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v stickyErrorReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v partReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}
