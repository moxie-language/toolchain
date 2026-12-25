package textproto

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/strconv"
)

var errMessageTooLarge error

type Reader struct {
	R   *bufio.Reader
	dot *dotReader
	buf []byte
}

func NewReader(r *bufio.Reader) (rreader *Reader) { return &Reader{R: r} }

func (r *Reader) ReadLine() (rs []byte, rerr2 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).ReadLine called on nil"))
	}
	line, err := r.readLineSlice(-1)
	_ = line
	_ = err
	return []byte(line), err
}

func (r *Reader) ReadLineBytes() (rb []byte, rerr2 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).ReadLineBytes called on nil"))
	}
	line, err := r.readLineSlice(-1)
	_ = line
	_ = err
	if !moxierun.BytesEqual(line, nil) {
		line = bytes.Clone(line)
	}
	return []byte(line), err
}

func (r *Reader) readLineSlice(lim int64) (rb []byte, rerr2 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).readLineSlice called on nil"))
	}
	r.closeDot()
	var line []byte
	_ = line
	for {
		l, more, err := r.R.ReadLine()
		_ = l
		_ = more
		_ = err
		if err != nil {
			return nil, err
		}
		if lim >= 0 && int64(int32(len(line)))+int64(int32(len(l))) > lim {
			return nil, errMessageTooLarge
		}

		if moxierun.BytesEqual(line, nil) && !more {
			return []byte(l), nil
		}
		line = moxierun.Push(line, l...)
		if !more {
			break
		}
	}
	return []byte(line), nil
}

func (r *Reader) ReadContinuedLine() (rs []byte, rerr2 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).ReadContinuedLine called on nil"))
	}
	line, err := r.readContinuedLineSlice(-1, noValidation)
	_ = line
	_ = err
	return []byte(line), err
}

func trim(s []byte) (rb []byte) {
	var i int32 = 0
	_ = i
	for i < int32(len(s)) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	var n int32 = int32(len(s))
	_ = n
	for n > i && (s[n-1] == ' ' || s[n-1] == '\t') {
		n--
	}
	return []byte(moxierun.Reslice(s, int32(i), int32(n)))
}

func (r *Reader) ReadContinuedLineBytes() (rb []byte, rerr2 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).ReadContinuedLineBytes called on nil"))
	}
	line, err := r.readContinuedLineSlice(-1, noValidation)
	_ = line
	_ = err
	if !moxierun.BytesEqual(line, nil) {
		line = bytes.Clone(line)
	}
	return []byte(line), err
}

func (r *Reader) readContinuedLineSlice(lim int64, validateFirstLine func([]byte) error) (rb []byte, rerr2 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).readContinuedLineSlice called on nil"))
	}
	if validateFirstLine == nil {
		return nil, fmt.Errorf(moxierun.Lit("missing validateFirstLine func"))
	}
	line, err := r.readLineSlice(lim)
	_ = line
	_ = err
	if err != nil {
		return nil, err
	}
	if int32(len(line)) == 0 {
		return []byte(line), nil
	}
	if verr := validateFirstLine(line); verr != nil {
		return nil, verr
	}

	if r.R.Buffered() > 1 {
		peek, _ := r.R.Peek(2)
		_ = peek
		if int32(len(peek)) > 0 && (isASCIILetter(peek[0]) || peek[0] == '\n') || int32(len(peek)) == 2 && peek[0] == '\r' && peek[1] == '\n' {
			return []byte(trim(line)), nil
		}
	}

	r.buf = moxierun.Push(moxierun.Resize(r.buf, 0), trim(line)...)
	if lim < 0 {
		lim = math.MaxInt64
	}
	lim -= int64(int32(len(r.buf)))

	var cont []byte
	_ = cont
	var rerr error
	_ = rerr
	for r.skipSpace() > 0 {
		r.buf = moxierun.Push(r.buf, ' ')
		if int64(int32(len(r.buf))) >= lim {
			return nil, errMessageTooLarge
		}
		cont, rerr = r.readLineSlice(lim - int64(int32(len(r.buf))))
		if rerr != nil {
			return nil, rerr
		}
		r.buf = moxierun.Push(r.buf, trim(cont)...)
	}
	return []byte(r.buf), nil
}

func (r *Reader) skipSpace() (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).skipSpace called on nil"))
	}
	var n int32 = 0
	_ = n
	var c byte
	_ = c
	var err error
	_ = err
	for {
		c, err = r.R.ReadByte()
		if err != nil {

			break
		}
		if c != ' ' && c != '\t' {
			r.R.UnreadByte()
			break
		}
		n++
	}
	return n
}

func (r *Reader) readCodeLine(expectCode int32) (code int32, continued bool, message []byte, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).readCodeLine called on nil"))
	}
	line, err := r.ReadLine()
	_ = line
	_ = err
	if err != nil {
		return code, continued, message, err
	}
	return parseCodeLine([]byte(line), expectCode)
}

func parseCodeLine(line []byte, expectCode int32) (code int32, continued bool, message []byte, err error) {
	if int32(len(line)) < 4 || line[3] != ' ' && line[3] != '-' {
		err = &ProtocolError{Msg: moxierun.Concat(moxierun.Lit("short response: "), []byte(line))}
		return code, continued, message, err
	}
	continued = line[3] == '-'
	code, err = strconv.Atoi([]byte(line[0:3]))
	if err != nil || code < 100 {
		err = &ProtocolError{Msg: moxierun.Concat(moxierun.Lit("invalid response code: "), []byte(line))}
		return code, continued, message, err
	}
	message = []byte(line[4:])
	if 1 <= expectCode && expectCode < 10 && code/100 != expectCode || 10 <= expectCode && expectCode < 100 && code/10 != expectCode || 100 <= expectCode && expectCode < 1000 && code != expectCode {
		err = &Error{code, []byte(message)}
	}
	return code, continued, message, err
}

func (r *Reader) ReadCodeLine(expectCode int32) (code int32, message []byte, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).ReadCodeLine called on nil"))
	}
	code, continued, message, err := r.readCodeLine(expectCode)
	_ = code
	_ = continued
	_ = message
	_ = err
	if err == nil && continued {
		err = &ProtocolError{Msg: moxierun.Concat(moxierun.Lit("unexpected multi-line response: "), []byte(message))}
	}
	return code, message, err
}

func (r *Reader) ReadResponse(expectCode int32) (code int32, message []byte, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).ReadResponse called on nil"))
	}
	code, continued, first, err := r.readCodeLine(expectCode)
	_ = code
	_ = continued
	_ = first
	_ = err
	multi := continued
	_ = multi
	var messageBuilder bytes.Buffer
	_ = messageBuilder
	messageBuilder.WriteString([]byte(first))
	for continued {
		line, rerr := r.ReadLine()
		_ = line
		_ = rerr
		if rerr != nil {
			return 0, moxierun.Lit(""), rerr
		}
		var code2 int32
		_ = code2
		var moreMessage []byte
		_ = moreMessage
		code2, continued, moreMessage, rerr = parseCodeLine([]byte(line), 0)
		if rerr != nil || code2 != code {
			messageBuilder.WriteByte('\n')
			messageBuilder.WriteString(bytes.TrimRight([]byte(line), moxierun.Lit("\r\n")))
			continued = true
			continue
		}
		messageBuilder.WriteByte('\n')
		messageBuilder.WriteString([]byte(moreMessage))
	}
	message = []byte(messageBuilder.String())
	if err != nil && multi && int32(len(message)) != 0 {

		err = &Error{code, []byte(message)}
	}
	return code, message, err
}

func (r *Reader) DotReader() (rreader io.Reader) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).DotReader called on nil"))
	}
	r.closeDot()
	r.dot = &dotReader{r: r}
	return r.dot
}

type dotReader struct {
	r     *Reader
	state int32
}

func (d *dotReader) Read(b []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*dotReader).Read called on nil"))
	}

	const (
		stateBeginLine = 0
		stateDot       = 1
		stateDotCR     = 2
		stateCR        = 3
		stateData      = 4
		stateEOF       = 5
	)
	_ = stateBeginLine
	_ = stateDot
	_ = stateDotCR
	_ = stateCR
	_ = stateData
	_ = stateEOF

	br := d.r.R
	_ = br

	var c byte
	_ = c
	for n < int32(len(b)) && d.state != stateEOF {
		c, err = br.ReadByte()
		if err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			break
		}
		switch d.state {
		case stateBeginLine:
			if c == '.' {
				d.state = stateDot
				continue
			}
			if c == '\r' {
				d.state = stateCR
				continue
			}
			d.state = stateData
		case stateDot:
			if c == '\r' {
				d.state = stateDotCR
				continue
			}
			if c == '\n' {
				d.state = stateEOF
				continue
			}
			d.state = stateData
		case stateDotCR:
			if c == '\n' {
				d.state = stateEOF
				continue
			}

			br.UnreadByte()
			c = '\r'
			d.state = stateData
		case stateCR:
			if c == '\n' {
				d.state = stateBeginLine
				break
			}

			br.UnreadByte()
			c = '\r'
			d.state = stateData
		case stateData:
			if c == '\r' {
				d.state = stateCR
				continue
			}
			if c == '\n' {
				d.state = stateBeginLine
			}
		}
		b[n] = c
		n++
	}
	if err == nil && d.state == stateEOF {
		err = io.EOF
	}
	if err != nil && d.r.dot == d {
		d.r.dot = nil
	}
	return n, err
}

func (r *Reader) closeDot() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).closeDot called on nil"))
	}
	if r.dot == nil {
		return
	}
	buf := make([]byte, 128)
	_ = buf
	for r.dot != nil {

		r.dot.Read(buf)
	}
}

func (r *Reader) ReadDotBytes() (rb []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).ReadDotBytes called on nil"))
	}
	return io.ReadAll(r.DotReader())
}

func (r *Reader) ReadDotLines() (rbyte [][]byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).ReadDotLines called on nil"))
	}

	var v [][]byte
	_ = v
	var err error
	_ = err
	for {
		var line []byte
		_ = line
		line, err = r.ReadLine()
		if err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			break
		}

		if int32(len(line)) > 0 && line[0] == '.' {
			if int32(len(line)) == 1 {
				break
			}
			line = []byte(line[1:])
		}
		v = moxierun.Push(v, []byte(line))
	}
	return moxierun.Clone(v), err
}

var colon = moxierun.Lit(":")

func (r *Reader) ReadMIMEHeader() (rmIMEHeader MIMEHeader, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).ReadMIMEHeader called on nil"))
	}
	return readMIMEHeader(r, math.MaxInt64, math.MaxInt64)
}

func readMIMEHeader(r *Reader, maxMemory int64, maxHeaders int64) (rmIMEHeader MIMEHeader, rerr error) {
	var strs [][]byte
	_ = strs
	hint := r.upcomingHeaderKeys()
	_ = hint
	if hint > 0 {
		if hint > 1000 {
			hint = 1000
		}
		strs = make([][]byte, hint)
	}
	_ = strs

	if maxMemory < 0 {
		return nil, errMessageTooLarge
	}
	m := MIMEHeader{}
	_ = m
	if buf, err := r.R.Peek(1); err == nil && (buf[0] == ' ' || buf[0] == '\t') {
		var errorLimit int64 = 80
		_ = errorLimit
		line, lerr := r.readLineSlice(errorLimit)
		_ = line
		_ = lerr
		if lerr != nil {
			return moxierun.Clone(m), lerr
		}
		return moxierun.Clone(m), &ProtocolError{Msg: moxierun.Concat(moxierun.Lit("malformed MIME header initial line: "), []byte(line))}
	}
	for {
		kv, err := r.readContinuedLineSlice(maxMemory, mustHaveFieldNameColon)
		_ = kv
		_ = err
		if int32(len(kv)) == 0 {
			return moxierun.Clone(m), err
		}

		k, v, ok := bytes.Cut(kv, colon)
		_ = k
		_ = v
		_ = ok
		if !ok {
			return moxierun.Clone(m), &ProtocolError{Msg: moxierun.Concat(moxierun.Lit("malformed MIME header line: "), []byte(kv))}
		}
		key, ok := canonicalMIMEHeaderKey(k)
		_ = key
		_ = ok
		if !ok {
			return moxierun.Clone(m), &ProtocolError{Msg: moxierun.Concat(moxierun.Lit("malformed MIME header line: "), []byte(kv))}
		}
		for _, c := range v {
			_ = c
			if !validHeaderValueByte(c) {
				return moxierun.Clone(m), &ProtocolError{Msg: moxierun.Concat(moxierun.Lit("malformed MIME header line: "), []byte(kv))}
			}
		}
		maxHeaders--
		if maxHeaders < 0 {
			return nil, errMessageTooLarge
		}

		value := bytes.TrimLeft(v, moxierun.Lit(" \t"))
		_ = value
		vv := m[string(key)]
		_ = vv
		if vv == nil {

			maxMemory -= int64(int32(len(key)))
			maxMemory -= 200
		}
		maxMemory -= int64(int32(len(value)))
		if maxMemory < 0 {
			return moxierun.Clone(m), errMessageTooLarge
		}
		if vv == nil && int32(len(strs)) > 0 {

			vv, strs = moxierun.Reslice3(strs, int32(0), int32(1), int32(1)), moxierun.Reslice(strs, int32(1), int32(len(strs)))
			vv[0] = []byte(value)
			m[string(key)] = vv
		} else {
			m[string(key)] = moxierun.Push(vv, []byte(value))
		}
		if err != nil {
			return moxierun.Clone(m), err
		}
	}
	panic("moxie: unreachable")
}

func noValidation(_ []byte) (rerr error) { return nil }

func mustHaveFieldNameColon(line []byte) (rerr error) {
	if bytes.IndexByte(line, ':') < 0 {
		return &ProtocolError{Msg: fmt.Sprintf(moxierun.Lit("malformed MIME header: missing colon: %q"), line)}
	}
	return nil
}

var nl = moxierun.Lit("\n")

func (r *Reader) upcomingHeaderKeys() (n int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Reader).upcomingHeaderKeys called on nil"))
	}

	r.R.Peek(1)
	s := r.R.Buffered()
	_ = s
	if s == 0 {
		return
	}
	peek, _ := r.R.Peek(s)
	_ = peek
	for int32(len(peek)) > 0 && n < 1000 {
		var line []byte
		_ = line
		line, peek, _ = bytes.Cut(peek, nl)
		if int32(len(line)) == 0 || (int32(len(line)) == 1 && line[0] == '\r') {

			break
		}
		if line[0] == ' ' || line[0] == '\t' {

			continue
		}
		n++
	}
	return n
}

func CanonicalMIMEHeaderKey(s []byte) (rs []byte) {

	upper := true
	_ = upper
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if !validHeaderFieldByte(c) {
			return []byte(s)
		}
		if upper && 'a' <= c && c <= 'z' {
			s, _ = canonicalMIMEHeaderKey([]byte(s))
			return []byte(s)
		}
		if !upper && 'A' <= c && c <= 'Z' {
			s, _ = canonicalMIMEHeaderKey([]byte(s))
			return []byte(s)
		}
		upper = c == '-'
	}
	return []byte(s)
}

var toLower = 'a' - 'A'

var validHeaderFieldLo uint64 = (1<<(10)-1)<<'0' | 1<<'!' | 1<<'#' | 1<<'$' | 1<<'%' | 1<<'&' | 1<<'\'' | 1<<'*' | 1<<'+' | 1<<'-' | 1<<'.'

var validHeaderFieldHi uint64 = (1<<(26)-1)<<('a'-64) | (1<<(26)-1)<<('A'-64) | 1<<('^'-64) | 1<<('_'-64) | 1<<('`'-64) | 1<<('|'-64) | 1<<('~'-64)

func validHeaderFieldByte(c byte) (rok bool) {

	if c < 64 {
		return validHeaderFieldLo&(uint64(1)<<c) != 0
	}
	if c < 128 {
		return validHeaderFieldHi&(uint64(1)<<(c-64)) != 0
	}
	return false
}

func validHeaderValueByte(c byte) (rok bool) {
	if c == '\t' {
		return true
	}
	if c >= 0x20 && c <= 0x7e {
		return true
	}
	if c >= 0x80 {
		return true
	}
	return false
}

func canonicalMIMEHeaderKey(a []byte) (_ []byte, ok bool) {
	if int32(len(a)) == 0 {
		return moxierun.Lit(""), false
	}

	noCanon := false
	_ = noCanon
	for _, c := range a {
		_ = c
		if validHeaderFieldByte(c) {
			continue
		}

		if c == ' ' {

			noCanon = true
			continue
		}
		return []byte(a), false
	}
	if noCanon {
		return []byte(a), true
	}
	upper := true
	_ = upper
	for __moxie_i, c := range a {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i

		if upper && 'a' <= c && c <= 'z' {
			c -= byte(toLower)
		} else if !upper && 'A' <= c && c <= 'Z' {
			c += byte(toLower)
		}
		a[i] = c
		upper = c == '-'
	}
	if !commonHeaderDone.done {
		commonHeaderDone.done = true
		initCommonHeader()
	}

	if v := []byte(commonHeader[string(a)]); int32(len(v)) != 0 {
		return []byte(v), true
	}
	return []byte(a), true
}

var commonHeader map[string][]byte

type commonHeaderDoneState struct {
	done bool
}

var commonHeaderDone = &commonHeaderDoneState{}

func initCommonHeader() {

	commonHeader = map[string][]byte{}
	for _, v := range [][]byte{moxierun.Lit("Accept"), moxierun.Lit("Accept-Charset"), moxierun.Lit("Accept-Encoding"), moxierun.Lit("Accept-Language"), moxierun.Lit("Accept-Ranges"), moxierun.Lit("Cache-Control"), moxierun.Lit("Cc"), moxierun.Lit("Connection"), moxierun.Lit("Content-Id"), moxierun.Lit("Content-Language"), moxierun.Lit("Content-Length"), moxierun.Lit("Content-Transfer-Encoding"), moxierun.Lit("Content-Type"), moxierun.Lit("Cookie"), moxierun.Lit("Date"), moxierun.Lit("Dkim-Signature"), moxierun.Lit("Etag"), moxierun.Lit("Expires"), moxierun.Lit("From"), moxierun.Lit("Host"), moxierun.Lit("If-Modified-Since"), moxierun.Lit("If-None-Match"), moxierun.Lit("In-Reply-To"), moxierun.Lit("Last-Modified"), moxierun.Lit("Location"), moxierun.Lit("Message-Id"), moxierun.Lit("Mime-Version"), moxierun.Lit("Pragma"), moxierun.Lit("Received"), moxierun.Lit("Return-Path"), moxierun.Lit("Server"), moxierun.Lit("Set-Cookie"), moxierun.Lit("Subject"), moxierun.Lit("To"), moxierun.Lit("User-Agent"), moxierun.Lit("Via"), moxierun.Lit("X-Forwarded-For"), moxierun.Lit("X-Imforwards"), moxierun.Lit("X-Powered-By")} {
		_ = v
		commonHeader[string(v)] = v
	}
}

func init() { errMessageTooLarge = errors.New(moxierun.Lit("message too large")) }

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dotReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v commonHeaderDoneState) String() string {
	return string(moxierun.Render(v))
}
