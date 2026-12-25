package scanner

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/strconv"
	"moxieout/unicode"
	"moxieout/unicode/utf8"
)

type Position struct {
	Filename []byte
	Offset   int32
	Line     int32
	Column   int32
}

func (pos *Position) IsValid() (ok bool) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Position).IsValid called on nil"))
	}
	return pos.Line > 0
}

func (pos Position) String() (str string) {
	s := pos.Filename
	_ = s
	if int32(len(s)) == 0 {
		s = moxierun.Lit("<input>")
	}
	if pos.IsValid() {
		s = moxierun.Concat([]byte(s), []byte(fmt.Sprintf(moxierun.Lit(":%d:%d"), pos.Line, pos.Column)))
	}
	return string(s)
}

var ScanIdents uint32 = 1 << -Ident

var ScanInts uint32 = 1 << -Int

var ScanFloats uint32 = 1 << -Float

var ScanChars uint32 = 1 << -Char

var ScanStrings uint32 = 1 << -String

var ScanRawStrings uint32 = 1 << -RawString

var ScanComments uint32 = 1 << -Comment

var SkipComments uint32 = 1 << -skipComment

var GoTokens uint32 = ScanIdents | ScanFloats | ScanChars | ScanStrings | ScanRawStrings | ScanComments | SkipComments

const (
	EOF       = -(0 + 1)
	Ident     = -(1 + 1)
	Int       = -(2 + 1)
	Float     = -(3 + 1)
	Char      = -(4 + 1)
	String    = -(5 + 1)
	RawString = -(6 + 1)
	Comment   = -(7 + 1)

	skipComment = -(8 + 1)
)

func _tokenString() (m map[rune][]byte) {
	return map[rune][]byte{-(0 + 1): moxierun.Lit("EOF"), -(1 + 1): moxierun.Lit("Ident"), -(2 + 1): moxierun.Lit("Int"), -(3 + 1): moxierun.Lit("Float"), -(4 + 1): moxierun.Lit("Char"), -(5 + 1): moxierun.Lit("String"), -(6 + 1): moxierun.Lit("RawString"), -(7 + 1): moxierun.Lit("Comment")}
}

func TokenString(tok rune) (out []byte) {
	if s, found := _tokenString()[tok]; found {
		return []byte(s)
	}
	rb := make([]byte, utf8.UTFMax)
	_ = rb
	return []byte(strconv.Quote(moxierun.Reslice(rb, int32(0), int32(utf8.EncodeRune(rb, tok)))))
}

var GoWhitespace int64 = 1<<'\t' | 1<<'\n' | 1<<'\r' | 1<<' '

var bufLen int32 = 1024

type Scanner struct {
	src          io.Reader
	srcBuf       []byte
	srcPos       int32
	srcEnd       int32
	srcBufOffset int32
	line         int32
	column       int32
	lastLineLen  int32
	lastCharLen  int32
	tokBuf       bytes.Buffer
	tokPos       int32
	tokEnd       int32
	ch           rune
	Error        func(s *Scanner, msg []byte)
	ErrorCount   int32
	Mode         uint32
	Whitespace   uint64
	IsIdentRune  func(ch rune, i int32) bool
	Position
}

func (s *Scanner) Init(src io.Reader) (out *Scanner) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).Init called on nil"))
	}
	s.src = src

	s.srcBuf = make([]byte, bufLen+1)
	s.srcBuf[0] = utf8.RuneSelf
	s.srcPos = 0
	s.srcEnd = 0

	s.srcBufOffset = 0
	s.line = 1
	s.column = 0
	s.lastLineLen = 0
	s.lastCharLen = 0

	s.tokPos = -1

	s.ch = -2

	s.Error = nil
	s.ErrorCount = 0
	s.Mode = uint32(GoTokens)
	s.Whitespace = uint64(GoWhitespace)
	s.Line = 0
	return s
}

func (s *Scanner) next() (out rune) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).next called on nil"))
	}
	var (
		ch          = rune(s.srcBuf[s.srcPos])
		width int32 = int32(1)
	)
	_ = ch
	_ = width
	if ch >= rune(utf8.RuneSelf) {

		var i int32
		_ = i
		var n int32
		_ = n
		var err error
		_ = err
		for s.srcPos+utf8.UTFMax > s.srcEnd && !utf8.FullRune(moxierun.Reslice(s.srcBuf, int32(s.srcPos), int32(s.srcEnd))) {

			if s.tokPos >= 0 {
				s.tokBuf.Write(moxierun.Reslice(s.srcBuf, int32(s.tokPos), int32(s.srcPos)))
				s.tokPos = 0

			}

			copy(s.srcBuf, moxierun.Reslice(s.srcBuf, int32(s.srcPos), int32(s.srcEnd)))
			s.srcBufOffset += s.srcPos

			i = s.srcEnd - s.srcPos

			win := moxierun.Reslice(s.srcBuf, int32(i), int32(bufLen))
			_ = win
			n, err = s.src.Read(win)
			mxutil.CopyAt(s.srcBuf, i, moxierun.Reslice(win, int32(0), int32(n)))
			s.srcPos = 0
			s.srcEnd = i + n
			s.srcBuf[s.srcEnd] = utf8.RuneSelf
			if err != nil {
				if err != io.EOF {
					s.error(err.Error())
				}
				if s.srcEnd == 0 {
					if s.lastCharLen > 0 {

						s.column++
					}
					s.lastCharLen = 0
					return EOF
				}

				break
			}
		}

		ch = rune(s.srcBuf[s.srcPos])
		if ch >= rune(utf8.RuneSelf) {

			ch, width = utf8.DecodeRune(moxierun.Reslice(s.srcBuf, int32(s.srcPos), int32(s.srcEnd)))
			if ch == utf8.RuneError && width == 1 {

				s.srcPos += width
				s.lastCharLen = width
				s.column++
				s.error(moxierun.Lit("invalid UTF-8 encoding"))
				return ch
			}
		}
	}

	s.srcPos += width
	s.lastCharLen = width
	s.column++

	switch ch {
	case 0:

		s.error(moxierun.Lit("invalid character NUL"))
	case '\n':
		s.line++
		s.lastLineLen = s.column
		s.column = 0
	}
	return ch
}

func (s *Scanner) Next() (out rune) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).Next called on nil"))
	}
	s.tokPos = -1
	s.Line = 0
	ch := s.Peek()
	_ = ch
	if ch != EOF {
		s.ch = s.next()
	}
	return ch
}

func (s *Scanner) Peek() (out rune) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).Peek called on nil"))
	}
	if s.ch == -2 {

		s.ch = s.next()
		if s.ch == '\uFEFF' {
			s.ch = s.next()
		}
	}
	return s.ch
}

func (s *Scanner) error(msg []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).error called on nil"))
	}
	s.tokEnd = s.srcPos - s.lastCharLen
	s.ErrorCount++
	if s.Error != nil {
		s.Error(s, msg)
		return
	}
	pos := s.Position
	_ = pos
	if !pos.IsValid() {
		pos = s.Pos()
	}
	fmt.Fprintf(os.Stderr, moxierun.Lit("%s: %s\n"), &pos, msg)
}

func (s *Scanner) errorf(format []byte, args ...fmt.Stringer) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).errorf called on nil"))
	}
	s.error(fmt.Sprintf(format, moxierun.AnySlice(args)...))
}

func (s *Scanner) isIdentRune(ch rune, i int32) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).isIdentRune called on nil"))
	}
	if s.IsIdentRune != nil {
		return ch != EOF && s.IsIdentRune(ch, i)
	}
	t := unicode.NewTables()
	_ = t
	return ch == '_' || t.IsLetter(ch) || t.IsDigit(ch) && i > 0
}

func (s *Scanner) scanIdentifier() (out rune) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).scanIdentifier called on nil"))
	}

	ch := s.next()
	_ = ch
	for i := int32(1); s.isIdentRune(ch, i); i++ {
		ch = s.next()
	}
	return ch
}

func lower(ch rune) (out rune) {
	return ('a' - 'A') | ch
}

func isDecimal(ch rune) (ok bool) { return '0' <= ch && ch <= '9' }

func isHex(ch rune) (ok bool) {
	return '0' <= ch && ch <= '9' || 'a' <= lower(ch) && lower(ch) <= 'f'
}

func (s *Scanner) digits(ch0 rune, base int32, invalid *rune) (ch rune, digsep int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).digits called on nil"))
	}
	ch = ch0
	if base <= 10 {
		limit := rune('0' + base)
		_ = limit
		for isDecimal(ch) || ch == '_' {
			var ds int32 = 1
			_ = ds
			if ch == '_' {
				ds = 2
			} else if ch >= limit && *invalid == 0 {
				*invalid = ch
			}
			digsep |= ds
			ch = s.next()
		}
	} else {
		for isHex(ch) || ch == '_' {
			var ds int32 = 1
			_ = ds
			if ch == '_' {
				ds = 2
			}
			digsep |= ds
			ch = s.next()
		}
	}
	return ch, digsep
}

func (s *Scanner) scanNumber(ch rune, seenDot bool) (rtok rune, rch rune) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).scanNumber called on nil"))
	}
	var base int32 = 10
	_ = base
	prefix := rune(0)
	_ = prefix
	var digsep int32 = 0
	_ = digsep
	invalid := rune(0)
	_ = invalid

	var tok rune
	_ = tok
	var ds int32
	_ = ds
	if !seenDot {
		tok = Int
		if ch == '0' {
			ch = s.next()
			switch lower(ch) {
			case 'x':
				ch = s.next()
				base, prefix = 16, 'x'
			case 'o':
				ch = s.next()
				base, prefix = 8, 'o'
			case 'b':
				ch = s.next()
				base, prefix = 2, 'b'
			default:
				base, prefix = 8, '0'
				digsep = 1
			}
		}
		ch, ds = s.digits(ch, base, &invalid)
		digsep |= ds
		if ch == '.' && s.Mode&ScanFloats != 0 {
			ch = s.next()
			seenDot = true
		}
	}

	if seenDot {
		tok = Float
		if prefix == 'o' || prefix == 'b' {
			s.error(moxierun.Concat(moxierun.Lit("invalid radix point in "), []byte(litname(prefix))))
		}
		ch, ds = s.digits(ch, base, &invalid)
		digsep |= ds
	}
	if digsep&1 == 0 {
		s.error(moxierun.Concat([]byte(litname(prefix)), moxierun.Lit(" has no digits")))
	}

	if e := lower(ch); (e == 'e' || e == 'p') && s.Mode&ScanFloats != 0 {
		switch {
		case e == 'e' && prefix != 0 && prefix != '0':
			s.errorf(moxierun.Lit("%q exponent requires decimal mantissa"), moxierun.AsStringerInt32(ch))
		case e == 'p' && prefix != 'x':
			s.errorf(moxierun.Lit("%q exponent requires hexadecimal mantissa"), moxierun.AsStringerInt32(ch))
		}
		ch = s.next()
		tok = Float
		if ch == '+' || ch == '-' {
			ch = s.next()
		}
		ch, ds = s.digits(ch, 10, nil)
		digsep |= ds
		if ds&1 == 0 {
			s.error(moxierun.Lit("exponent has no digits"))
		}
	} else if prefix == 'x' && tok == Float {
		s.error(moxierun.Lit("hexadecimal mantissa requires a 'p' exponent"))
	}
	if tok == Int && invalid != 0 {
		s.errorf(moxierun.Lit("invalid digit %q in %s"), moxierun.AsStringerInt32(invalid), moxierun.AsStringer(litname(prefix)))
	}
	if digsep&2 != 0 {
		s.tokEnd = s.srcPos - s.lastCharLen
		if i := invalidSep(s.TokenText()); i >= 0 {
			s.error(moxierun.Lit("'_' must separate successive digits"))
		}
	}
	return tok, ch
}

func litname(prefix rune) (out []byte) {
	switch prefix {
	default:
		return moxierun.Lit("decimal literal")
	case 'x':
		return moxierun.Lit("hexadecimal literal")
	case 'o', '0':
		return moxierun.Lit("octal literal")
	case 'b':
		return moxierun.Lit("binary literal")
	}
	panic("moxie: unreachable")
}

func invalidSep(x []byte) (idx int32) {
	x1 := ' '
	_ = x1
	d := '.'
	_ = d
	var i int32 = 0
	_ = i

	if int32(len(x)) >= 2 && x[0] == '0' {
		x1 = lower(rune(x[1]))
		if x1 == 'x' || x1 == 'o' || x1 == 'b' {
			d = '0'
			i = 2
		}
	}

	for ; i < int32(len(x)); i++ {
		p := d
		_ = p
		d = rune(x[i])
		switch {
		case d == '_':
			if p != '0' {
				return i
			}
		case isDecimal(d) || x1 == 'x' && isHex(d):
			d = '0'
		default:
			if p == '_' {
				return i - 1
			}
			d = '.'
		}
	}
	if d == '_' {
		return int32(len(x)) - 1
	}
	return -1
}

func digitVal(ch rune) (v int32) {
	switch {
	case '0' <= ch && ch <= '9':
		return int32(ch - '0')
	case 'a' <= lower(ch) && lower(ch) <= 'f':
		return int32(lower(ch) - 'a' + 10)
	}
	return 16
}

func (s *Scanner) scanDigits(ch rune, base int32, n int32) (out rune) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).scanDigits called on nil"))
	}
	for n > 0 && digitVal(ch) < base {
		ch = s.next()
		n--
	}
	if n > 0 {
		s.error(moxierun.Lit("invalid char escape"))
	}
	return ch
}

func (s *Scanner) scanEscape(quote rune) (out rune) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).scanEscape called on nil"))
	}
	ch := s.next()
	_ = ch
	switch ch {
	case 'a', 'b', 'f', 'n', 'r', 't', 'v', '\\', quote:

		ch = s.next()
	case '0', '1', '2', '3', '4', '5', '6', '7':
		ch = s.scanDigits(ch, 8, 3)
	case 'x':
		ch = s.scanDigits(s.next(), 16, 2)
	case 'u':
		ch = s.scanDigits(s.next(), 16, 4)
	case 'U':
		ch = s.scanDigits(s.next(), 16, 8)
	default:
		s.error(moxierun.Lit("invalid char escape"))
	}
	return ch
}

func (s *Scanner) scanString(quote rune) (n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).scanString called on nil"))
	}
	ch := s.next()
	_ = ch
	for ch != quote {
		if ch == '\n' || ch < 0 {
			s.error(moxierun.Lit("literal not terminated"))
			return
		}
		if ch == '\\' {
			ch = s.scanEscape(quote)
		} else {
			ch = s.next()
		}
		n++
	}
	return
}

func (s *Scanner) scanRawString() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).scanRawString called on nil"))
	}
	ch := s.next()
	_ = ch
	for ch != '`' {
		if ch < 0 {
			s.error(moxierun.Lit("literal not terminated"))
			return
		}
		ch = s.next()
	}
}

func (s *Scanner) scanChar() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).scanChar called on nil"))
	}
	if s.scanString('\'') != 1 {
		s.error(moxierun.Lit("invalid char literal"))
	}
}

func (s *Scanner) scanComment(ch rune) (out rune) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).scanComment called on nil"))
	}

	if ch == '/' {

		ch = s.next()
		for ch != '\n' && ch >= 0 {
			ch = s.next()
		}
		return ch
	}

	ch = s.next()
	for {
		if ch < 0 {
			s.error(moxierun.Lit("comment not terminated"))
			break
		}
		ch0 := ch
		_ = ch0
		ch = s.next()
		if ch0 == '*' && ch == '/' {
			ch = s.next()
			break
		}
	}
	return ch
}

func (s *Scanner) Scan() (out rune) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).Scan called on nil"))
	}
	ch := s.Peek()
	_ = ch

	s.tokPos = -1
	s.Line = 0
redo:
	for s.Whitespace&(1<<uint32(ch)) != 0 {
		ch = s.next()
	}

	s.tokBuf.Reset()
	s.tokPos = s.srcPos - s.lastCharLen

	s.Offset = s.srcBufOffset + s.tokPos
	if s.column > 0 {

		s.Line = s.line
		s.Column = s.column
	} else {

		s.Line = s.line - 1
		s.Column = s.lastLineLen
	}

	tok := ch
	_ = tok
	switch {
	case s.isIdentRune(ch, 0):
		if s.Mode&ScanIdents != 0 {
			tok = Ident
			ch = s.scanIdentifier()
		} else {
			ch = s.next()
		}
	case isDecimal(ch):
		if s.Mode&(ScanInts|ScanFloats) != 0 {
			tok, ch = s.scanNumber(ch, false)
		} else {
			ch = s.next()
		}
	default:
		switch ch {
		case EOF:
			break
		case '"':
			if s.Mode&ScanStrings != 0 {
				s.scanString('"')
				tok = String
			}
			ch = s.next()
		case '\'':
			if s.Mode&ScanChars != 0 {
				s.scanChar()
				tok = Char
			}
			ch = s.next()
		case '.':
			ch = s.next()
			if isDecimal(ch) && s.Mode&ScanFloats != 0 {
				tok, ch = s.scanNumber(ch, true)
			}
		case '/':
			ch = s.next()
			if (ch == '/' || ch == '*') && s.Mode&ScanComments != 0 {
				if s.Mode&SkipComments != 0 {
					s.tokPos = -1
					ch = s.scanComment(ch)
					goto redo
				}
				ch = s.scanComment(ch)
				tok = Comment
			}
		case '`':
			if s.Mode&ScanRawStrings != 0 {
				s.scanRawString()
				tok = RawString
			}
			ch = s.next()
		default:
			ch = s.next()
		}
	}

	s.tokEnd = s.srcPos - s.lastCharLen
	s.ch = ch
	return tok
}

func (s *Scanner) Pos() (pos Position) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).Pos called on nil"))
	}
	pos.Filename = s.Filename
	pos.Offset = s.srcBufOffset + s.srcPos - s.lastCharLen
	switch {
	case s.column > 0:

		pos.Line = s.line
		pos.Column = s.column
	case s.lastLineLen > 0:

		pos.Line = s.line - 1
		pos.Column = s.lastLineLen
	default:

		pos.Line = 1
		pos.Column = 1
	}
	return
}

func (s *Scanner) TokenText() (out []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: scanner.(*Scanner).TokenText called on nil"))
	}
	if s.tokPos < 0 {

		return moxierun.Lit("")
	}
	if s.tokEnd < s.tokPos {

		s.tokEnd = s.tokPos
	}

	if s.tokBuf.Len() == 0 {

		return []byte([]byte(moxierun.Reslice(s.srcBuf, int32(s.tokPos), int32(s.tokEnd))))
	}

	s.tokBuf.Write(moxierun.Reslice(s.srcBuf, int32(s.tokPos), int32(s.tokEnd)))
	s.tokPos = s.tokEnd
	return []byte(s.tokBuf.String())
}

//mxtogo:generated stringer
func (v Scanner) String() string {
	return string(moxierun.Render(v))
}
