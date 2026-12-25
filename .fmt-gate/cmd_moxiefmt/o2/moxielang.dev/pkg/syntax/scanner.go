package syntax

import (
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
)

const (
	comments   uint32 = 1 << 0
	directives        = uint32(1 << 1)
)

var maxRune uint32 = 0x10FFFF

func isLetter(ch rune) (ok bool) {
	if ch < 0x80 {
		return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
	}
	return ch >= 0xC0
}

func isDigit(ch rune) (ok bool) {
	if ch < 0x80 {
		return ch >= '0' && ch <= '9'
	}
	return false
}

type Scanner struct {
	Source
	mode          uint32
	nlsemi        bool
	Line          uint32
	Col           uint32
	Blank         bool
	Tok           token.Token
	Lit           []byte
	Bad           bool
	Kind          token.LitKind
	Op            token.Operator
	Prec          int32
	keywordMap    []token.Token
	keywordsReady bool
}

func (s *Scanner) Init(src io.Reader, owner *Parser, mode uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).Init called on nil"))
	}
	s.Source.init(src, owner)
	s.mode = mode
	s.nlsemi = false
	s.initKeywords()
}

func (s *Scanner) InitBytes(src []byte, owner *Parser, mode uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).InitBytes called on nil"))
	}
	s.Source.initBytes(src, owner)
	s.mode = mode

	s.nlsemi = false
	s.initKeywords()
}

func (s *Scanner) Errorf(msg []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).Errorf called on nil"))
	}
	s.error([]byte(msg))
}

func (s *Scanner) ErrorAtf(offset int32, msg []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).ErrorAtf called on nil"))
	}

	line, col := s.Source.pos()
	_ = line
	_ = col
	s.Source.owner.scanError(line, col+uint32(offset), []byte(msg))
}

func (s *Scanner) SetLit(kind token.LitKind, ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).SetLit called on nil"))
	}
	s.nlsemi = true
	s.Tok = token.Literal
	s.Lit = s.segmentCopy()
	s.Bad = !ok
	s.Kind = kind
}

func (s *Scanner) Next() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).Next called on nil"))
	}
	nlsemi := s.nlsemi
	_ = nlsemi
	s.nlsemi = false
redo:
	s.stop()
	startLine, startCol := s.pos()
	_ = startLine
	_ = startCol
	for s.ch == ' ' || s.ch == '\t' || s.ch == '\n' && !nlsemi || s.ch == '\r' {
		s.nextch()
	}
	s.Line, s.Col = s.pos()
	s.Blank = s.line > startLine || startCol == Colbase
	s.start()
	if IsLetter(s.ch) || s.ch >= rune(mxutil.RuneSelf) && s.AtIdentChar(true) {
		s.nextch()
		s.Ident()
		return
	}
	switch s.ch {
	case -1:
		if nlsemi {
			s.Lit = moxierun.Lit("EOF")
			s.Tok = token.Semi
			break
		}
		s.Tok = token.EOF
	case '\n':
		s.nextch()
		s.Lit = moxierun.Lit("newline")
		s.Tok = token.Semi
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		s.Number(false)
	case '"':
		s.stdString()
	case '`':
		s.rawString()
	case '\'':
		s.rune()
	case '(':
		s.nextch()
		s.Tok = token.Lparen
	case '[':
		s.nextch()
		s.Tok = token.Lbrack
	case '{':
		s.nextch()
		s.Tok = token.Lbrace
	case ',':
		s.nextch()
		s.Tok = token.Comma
	case ';':
		s.nextch()
		s.Lit = moxierun.Lit("semicolon")
		s.Tok = token.Semi
	case ')':
		s.nextch()
		s.nlsemi = true
		s.Tok = token.Rparen
	case ']':
		s.nextch()
		s.nlsemi = true
		s.Tok = token.Rbrack
	case '}':
		s.nextch()
		s.nlsemi = true
		s.Tok = token.Rbrace
	case ':':
		s.nextch()
		if s.ch == '=' {
			s.nextch()
			s.Tok = token.Define
			break
		}
		s.Tok = token.Colon
	case '.':
		s.nextch()
		if IsDecimal(s.ch) {
			s.Number(true)
			break
		}
		if s.ch == '.' {
			s.nextch()
			if s.ch == '.' {
				s.nextch()
				s.Tok = token.DotDotDot
				break
			}
			s.rewind()
			s.nextch()
		}
		s.Tok = token.Dot
	case '+':
		s.nextch()
		s.Op, s.Prec = token.Add, token.PrecAdd
		if s.ch != '+' {
			s.assignOp()
			return
		}
		s.nextch()
		s.nlsemi = true
		s.Tok = token.IncOp
	case '-':
		s.nextch()
		s.Op, s.Prec = token.Sub, token.PrecAdd
		if s.ch != '-' {
			s.assignOp()
			return
		}
		s.nextch()
		s.nlsemi = true
		s.Tok = token.IncOp
	case '*':
		s.nextch()
		s.Op, s.Prec = token.Mul, token.PrecMul
		if s.ch == '=' {
			s.nextch()
			s.Tok = token.AssignOp
			break
		}
		s.Tok = token.Star
	case '/':
		s.nextch()
		if s.ch == '/' {
			s.nextch()
			s.lineComment()
			goto redo
		}
		if s.ch == '*' {
			s.nextch()
			s.fullComment()
			if line, _ := s.pos(); line > s.Line && nlsemi {
				s.Lit = moxierun.Lit("newline")
				s.Tok = token.Semi
				break
			}
			goto redo
		}
		s.Op, s.Prec = token.Div, token.PrecMul
		if s.ch == '=' {
			s.nextch()
			s.Tok = token.AssignOp
		} else {
			s.Tok = token.OperatorType
		}
	case '%':
		s.nextch()
		s.Op, s.Prec = token.Rem, token.PrecMul
		if s.ch == '=' {
			s.nextch()
			s.Tok = token.AssignOp
		} else {
			s.Tok = token.OperatorType
		}
	case '&':
		s.nextch()
		if s.ch == '&' {
			s.nextch()
			s.Op, s.Prec = token.AndAnd, token.PrecAndAnd
			s.Tok = token.OperatorType
			break
		}
		s.Op, s.Prec = token.And, token.PrecMul
		if s.ch == '^' {
			s.nextch()
			s.Op = token.AndNot
		}
		if s.ch == '=' {
			s.nextch()
			s.Tok = token.AssignOp
		} else {
			s.Tok = token.OperatorType
		}
	case '|':
		s.nextch()
		if s.ch == '|' {
			s.nextch()
			s.Op, s.Prec = token.OrOr, token.PrecOrOr
			s.Tok = token.OperatorType
			break
		}
		s.Op, s.Prec = token.Or, token.PrecAdd
		if s.ch == '=' {
			s.nextch()
			s.Tok = token.AssignOp
		} else {
			s.Tok = token.OperatorType
		}
	case '^':
		s.nextch()
		s.Op, s.Prec = token.Xor, token.PrecAdd
		if s.ch == '=' {
			s.nextch()
			s.Tok = token.AssignOp
		} else {
			s.Tok = token.OperatorType
		}
	case '<':
		s.nextch()
		if s.ch == '=' {
			s.nextch()
			s.Op, s.Prec = token.Leq, token.PrecCmp
			s.Tok = token.OperatorType
			break
		}
		if s.ch == '<' {
			s.nextch()
			s.Op, s.Prec = token.Shl, token.PrecMul
			s.assignOp()
			return
		}
		if s.ch == '-' {
			s.nextch()
			s.Tok = token.Arrow
			break
		}
		s.Op, s.Prec = token.Lss, token.PrecCmp
		s.Tok = token.OperatorType
	case '>':
		s.nextch()
		if s.ch == '=' {
			s.nextch()
			s.Op, s.Prec = token.Geq, token.PrecCmp
			s.Tok = token.OperatorType
			break
		}
		if s.ch == '>' {
			s.nextch()
			s.Op, s.Prec = token.Shr, token.PrecMul
			s.assignOp()
			return
		}
		s.Op, s.Prec = token.Gtr, token.PrecCmp
		s.Tok = token.OperatorType
	case '=':
		s.nextch()
		if s.ch == '=' {
			s.nextch()
			s.Op, s.Prec = token.Eql, token.PrecCmp
			s.Tok = token.OperatorType
			break
		}
		s.Tok = token.Assign
	case '!':
		s.nextch()
		if s.ch == '=' {
			s.nextch()
			s.Op, s.Prec = token.Neq, token.PrecCmp
			s.Tok = token.OperatorType
			break
		}
		s.Op, s.Prec = token.Not, 0
		s.Tok = token.OperatorType
	case '~':
		s.nextch()
		s.Op, s.Prec = token.Tilde, 0
		s.Tok = token.OperatorType
	default:
		s.Errorf(moxierun.Concat(moxierun.Lit("invalid character "), []byte(fmtRuneU(s.ch))))
		s.nextch()
		goto redo
	}
	return
}

func (s *Scanner) assignOp() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).assignOp called on nil"))
	}
	if s.ch == '=' {
		s.nextch()
		s.Tok = token.AssignOp
		return
	}
	s.Tok = token.OperatorType
}

func (s *Scanner) Ident() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).Ident called on nil"))
	}
	for IsLetter(s.ch) || IsDecimal(s.ch) {
		s.nextch()
	}
	if s.ch >= rune(mxutil.RuneSelf) {
		for s.AtIdentChar(false) {
			s.nextch()
		}
	}
	lit := s.segmentCopy()
	_ = lit
	if int32(len(lit)) >= 2 {
		h := (uint32(lit[0]) ^ (uint32(lit[1]) + uint32(int32(len(lit)))*41)) & 127
		_ = h
		if tok := s.keywordMap[h]; tok != 0 && moxierun.BytesEqual([]byte(tokStrFast(tok)), lit) {

			s.nlsemi = token.Contains(1<<token.Break|1<<token.Continue|1<<token.Return|1<<token.Iota, tok)
			s.Tok = tok
			return
		}
	}
	s.nlsemi = true

	s.Lit = lit
	s.Tok = token.NameType
}

func tokStrFast(tok token.Token) (s []byte) {
	idx := []uint8{0, 3, 7, 14, 16, 19, 23, 24, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 47, 51, 55, 60, 68, 75, 80, 84, 88, 91, 95, 99, 101, 107, 116, 120, 123, 130, 135, 141, 147, 153, 159, 163, 166}
	_ = idx
	return []byte(moxierun.Reslice(token.Token_name, int32(idx[tok-1]), int32(idx[tok])))
}

func (s *Scanner) AtIdentChar(first bool) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).AtIdentChar called on nil"))
	}
	switch {
	case isLetter(s.ch) || s.ch == '_':
	case isDigit(s.ch):
		if first {
			s.Errorf(moxierun.Concat(moxierun.Lit("identifier cannot begin with digit "), []byte(fmtRuneU(s.ch))))
		}
	case s.ch >= rune(mxutil.RuneSelf):
		s.Errorf(moxierun.ConcatN([][]byte{moxierun.Lit("invalid character "), []byte(fmtRuneU(s.ch)), moxierun.Lit(" in identifier")}))
	default:
		return false
	}
	return true
}

func (s *Scanner) initKeywords() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).initKeywords called on nil"))
	}
	if s.keywordsReady {
		return
	}
	s.keywordsReady = true

	s.keywordMap = make([]token.Token, 1<<7)
	var b []byte
	_ = b
	var h uint32
	_ = h

	for tok := token.Break; tok <= token.Var; tok++ {
		b = []byte(tok.String())
		h = (uint32(b[0]) ^ (uint32(b[1]) + uint32(int32(len(b)))*41)) & 127
		if s.keywordMap[h] != 0 {
			moxierun.Fatal(moxierun.Lit("imperfect hash"))
		}
		s.keywordMap[h] = tok
	}
}

func Lower(ch rune) (r rune) { return ('a' - 'A') | ch }

func IsLetter(ch rune) (ok bool) {
	return 'a' <= Lower(ch) && Lower(ch) <= 'z' || ch == '_'
}

func IsDecimal(ch rune) (ok bool) { return '0' <= ch && ch <= '9' }

func IsHex(ch rune) (ok bool) {
	return '0' <= ch && ch <= '9' || 'a' <= Lower(ch) && Lower(ch) <= 'f'
}

func (s *Scanner) Digits(base int32, invalid *int32) (digsep int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).Digits called on nil"))
	}
	if base <= 10 {
		hi := rune('0' + base)
		_ = hi
		for IsDecimal(s.ch) || s.ch == '_' {
			ds := int32(1)
			_ = ds
			if s.ch == '_' {
				ds = 2
			} else if s.ch >= hi && *invalid < 0 {
				_, col := s.pos()
				_ = col
				*invalid = int32(col - s.col)
			}
			digsep |= ds
			s.nextch()
		}
	} else {
		for IsHex(s.ch) || s.ch == '_' {
			ds := int32(1)
			_ = ds
			if s.ch == '_' {
				ds = 2
			}
			digsep |= ds
			s.nextch()
		}
	}
	return
}

func (s *Scanner) Number(seenPoint bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).Number called on nil"))
	}
	ok := true
	_ = ok
	kind := token.IntLit
	_ = kind
	base := int32(10)
	_ = base
	prefix := rune(0)
	_ = prefix
	digsep := int32(0)
	_ = digsep
	invalid := int32(-1)
	_ = invalid
	if !seenPoint {
		if s.ch == '0' {
			s.nextch()
			switch Lower(s.ch) {
			case 'x':
				s.nextch()
				base, prefix = 16, 'x'
			case 'o':
				s.nextch()
				base, prefix = 8, 'o'
			case 'b':
				s.nextch()
				base, prefix = 2, 'b'
			default:
				base, prefix = 8, '0'
				digsep = 1
			}
		}
		digsep |= s.Digits(base, &invalid)
		if s.ch == '.' {
			if prefix == 'o' || prefix == 'b' {
				s.Errorf(moxierun.ConcatN([][]byte{moxierun.Lit("invalid radix point in "), []byte(baseName(base)), moxierun.Lit(" literal")}))
				ok = false
			}
			s.nextch()
			seenPoint = true
		}
	}
	if seenPoint {
		kind = token.FloatLit
		digsep |= s.Digits(base, &invalid)
	}
	if digsep&1 == 0 && ok {
		s.Errorf(moxierun.Concat([]byte(baseName(base)), moxierun.Lit(" literal has no digits")))
		ok = false
	}
	if e := Lower(s.ch); e == 'e' || e == 'p' {
		if ok {
			switch {
			case e == 'e' && prefix != 0 && prefix != '0':
				s.Errorf(moxierun.Concat([]byte(fmtQuoteRune(s.ch)), moxierun.Lit(" exponent requires decimal mantissa")))
				ok = false
			case e == 'p' && prefix != 'x':
				s.Errorf(moxierun.Concat([]byte(fmtQuoteRune(s.ch)), moxierun.Lit(" exponent requires hexadecimal mantissa")))
				ok = false
			}
		}
		s.nextch()
		kind = token.FloatLit
		if s.ch == '+' || s.ch == '-' {
			s.nextch()
		}
		digsep = s.Digits(10, nil) | digsep&2
		if digsep&1 == 0 && ok {
			s.Errorf(moxierun.Lit("exponent has no digits"))
			ok = false
		}
	} else if prefix == 'x' && kind == token.FloatLit && ok {
		s.Errorf(moxierun.Lit("hexadecimal mantissa requires a 'p' exponent"))
		ok = false
	}
	if s.ch == 'i' {
		kind = token.ImagLit
		s.nextch()
	}
	s.SetLit(kind, ok)
	if kind == token.IntLit && invalid >= 0 && ok {
		s.ErrorAtf(invalid, moxierun.ConcatN([][]byte{moxierun.Lit("invalid digit "), []byte(fmtQuoteRune(rune(s.Lit[invalid]))), moxierun.Lit(" in "), []byte(baseName(base)), moxierun.Lit(" literal")}))
		ok = false
	}
	if digsep&2 != 0 && ok {
		if i := invalidSep([]byte(s.Lit)); i >= 0 {
			s.ErrorAtf(i, moxierun.Lit("'_' must separate successive digits"))
			ok = false
		}
	}
	s.Bad = !ok
}

func baseName(base int32) (s []byte) {
	switch base {
	case 2:
		return moxierun.Lit("binary")
	case 8:
		return moxierun.Lit("octal")
	case 10:
		return moxierun.Lit("decimal")
	case 16:
		return moxierun.Lit("hexadecimal")
	}
	moxierun.Fatal(moxierun.Lit("invalid base"))
	panic("moxie: unreachable")
}

func invalidSep(x []byte) (n int32) {
	x1 := ' '
	_ = x1
	d := '.'
	_ = d
	i := int32(0)
	_ = i
	if int32(len(x)) >= 2 && x[0] == '0' {
		x1 = Lower(rune(x[1]))
		if x1 == 'x' || x1 == 'o' || x1 == 'b' {
			d = '0'
			i = 2
		}
	}
	for ; i < int32(int32(len(x))); i++ {
		p := d
		_ = p
		d = rune(x[i])
		switch {
		case d == '_':
			if p != '0' {
				return i
			}
		case IsDecimal(d) || x1 == 'x' && IsHex(d):
			d = '0'
		default:
			if p == '_' {
				return i - 1
			}
			d = '.'
		}
	}
	if d == '_' {
		return int32(int32(len(x))) - 1
	}
	return -1
}

func (s *Scanner) rune() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).rune called on nil"))
	}
	ok := true
	_ = ok
	s.nextch()
	var n int32 = 0
	_ = n
	for ; ; n++ {
		if s.ch == '\'' {
			if ok {
				if n == 0 {
					s.Errorf(moxierun.Lit("empty rune literal or unescaped '"))
					ok = false
				} else if n != 1 {
					s.ErrorAtf(0, moxierun.Lit("more than one character in rune literal"))
					ok = false
				}
			}
			s.nextch()
			break
		}
		if s.ch == '\\' {
			s.nextch()
			if !s.escape('\'') {
				ok = false
			}
			continue
		}
		if s.ch == '\n' {
			if ok {
				s.Errorf(moxierun.Lit("newline in rune literal"))
				ok = false
			}
			break
		}
		if s.ch < 0 {
			if ok {
				s.ErrorAtf(0, moxierun.Lit("rune literal not terminated"))
				ok = false
			}
			break
		}
		s.nextch()
	}
	s.SetLit(token.RuneLit, ok)
}

func (s *Scanner) stdString() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).stdString called on nil"))
	}
	ok := true
	_ = ok
	s.nextch()
	for {
		if s.ch == '"' {
			s.nextch()
			break
		}
		if s.ch == '\\' {
			s.nextch()
			if !s.escape('"') {
				ok = false
			}
			continue
		}
		if s.ch == '\n' {
			s.Errorf(moxierun.Lit("newline in string"))
			ok = false
			break
		}
		if s.ch < 0 {
			s.ErrorAtf(0, moxierun.Lit("string not terminated"))
			ok = false
			break
		}
		s.nextch()
	}
	s.SetLit(token.StringLit, ok)
}

func (s *Scanner) rawString() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).rawString called on nil"))
	}
	ok := true
	_ = ok
	s.nextch()
	for {
		if s.ch == '`' {
			s.nextch()
			break
		}
		if s.ch < 0 {
			s.ErrorAtf(0, moxierun.Lit("string not terminated"))
			ok = false
			break
		}
		s.nextch()
	}
	s.SetLit(token.StringLit, ok)
}

func (s *Scanner) comment(text []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).comment called on nil"))
	}
	s.ErrorAtf(0, []byte(text))
}

func (s *Scanner) skipLine() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).skipLine called on nil"))
	}
	for s.ch >= 0 && s.ch != '\n' {
		s.nextch()
	}
}

func (s *Scanner) lineComment() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).lineComment called on nil"))
	}
	if s.mode&comments != 0 {
		s.skipLine()
		s.comment(s.segmentCopy())
		return
	}
	if s.mode&directives == 0 || (s.ch != 'g' && s.ch != 'l') {
		s.stop()
		s.skipLine()
		return
	}
	prefix := moxierun.Lit("go:")
	_ = prefix
	if s.ch == 'l' {
		prefix = moxierun.Lit("line ")
	}
	for _, r := range prefix {
		_ = r
		if s.ch != rune(r) {
			s.stop()
			s.skipLine()
			return
		}
		s.nextch()
	}
	s.skipLine()
	s.comment(s.segmentCopy())
}

func (s *Scanner) skipComment() (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).skipComment called on nil"))
	}
	for s.ch >= 0 {
		for s.ch == '*' {
			s.nextch()
			if s.ch == '/' {
				s.nextch()
				return true
			}
		}
		s.nextch()
	}
	s.ErrorAtf(0, moxierun.Lit("comment not terminated"))
	return false
}

func (s *Scanner) fullComment() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).fullComment called on nil"))
	}
	if s.mode&comments != 0 {
		if s.skipComment() {
			s.comment(s.segmentCopy())
		}
		return
	}
	if s.mode&directives == 0 || s.ch != 'l' {
		s.stop()
		s.skipComment()
		return
	}
	var prefix = moxierun.Lit("line ")
	_ = prefix
	for _, r := range prefix {
		_ = r
		if s.ch != rune(r) {
			s.stop()
			s.skipComment()
			return
		}
		s.nextch()
	}
	if s.skipComment() {
		s.comment(s.segmentCopy())
	}
}

func (s *Scanner) escape(quote rune) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Scanner).escape called on nil"))
	}
	var n int32
	_ = n
	var base, maxVal uint32
	_ = base
	_ = maxVal
	switch s.ch {
	case quote, 'a', 'b', 'f', 'n', 'r', 't', 'v', '\\':
		s.nextch()
		return true
	case '0', '1', '2', '3', '4', '5', '6', '7':
		n, base, maxVal = 3, 8, 255
	case 'x':
		s.nextch()
		n, base, maxVal = 2, 16, 255
	case 'u':
		s.nextch()
		n, base, maxVal = 4, 16, maxRune
	case 'U':
		s.nextch()
		n, base, maxVal = 8, 16, maxRune
	default:
		if s.ch < 0 {
			return true
		}
		s.Errorf(moxierun.Lit("unknown escape"))
		return false
	}
	var x uint32
	_ = x
	for i := n; i > 0; i-- {
		if s.ch < 0 {
			return true
		}
		d := base
		_ = d
		if IsDecimal(s.ch) {
			d = uint32(s.ch) - '0'
		} else if 'a' <= Lower(s.ch) && Lower(s.ch) <= 'f' {
			d = uint32(Lower(s.ch)) - 'a' + 10
		}
		if d >= base {
			s.Errorf(moxierun.ConcatN([][]byte{moxierun.Lit("invalid character "), []byte(fmtQuoteRune(s.ch)), moxierun.Lit(" in "), []byte(baseName(int32(base))), moxierun.Lit(" escape")}))
			return false
		}
		x = x*base + d
		s.nextch()
	}
	if x > maxVal && base == 8 {
		s.Errorf(moxierun.ConcatN([][]byte{moxierun.Lit("octal escape value "), []byte(token.SimpleItoaU32(x)), moxierun.Lit(" > 255")}))
		return false
	}
	if x > maxVal || 0xD800 <= x && x < 0xE000 {
		s.Errorf(moxierun.Concat(moxierun.Lit("escape is invalid Unicode code point "), []byte(fmtRuneU(rune(x)))))
		return false
	}
	return true
}

func fmtRuneU(r rune) (s []byte) {
	hex := []byte(fmtHex32(uint32(r)))
	_ = hex
	s = moxierun.Concat(moxierun.Lit("U+"), []byte(hex))
	if r >= 0x20 && r < 0x7f {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" '"), []byte([]byte{byte(r)}), moxierun.Lit("'")})
	}
	return []byte(s)
}

func fmtQuoteRune(r rune) (s []byte) {
	if r >= 0x20 && r < 0x7f {
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("'"), []byte([]byte{byte(r)}), moxierun.Lit("'")}))
	}
	return []byte(moxierun.Concat(moxierun.Lit("U+"), []byte(fmtHex32(uint32(r)))))
}

func fmtHex32(v uint32) (s []byte) {
	var digits = moxierun.Lit("0123456789ABCDEF")
	_ = digits
	buf := make([]byte, 0, 8)
	_ = buf
	if v == 0 {
		return moxierun.Lit("0000")
	}
	for v > 0 {
		buf = moxierun.Push(buf, digits[v&0xf])
		v >>= 4
	}
	for int32(len(buf)) < 4 {
		buf = moxierun.Push(buf, '0')
	}
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return []byte(buf)
}

//mxtogo:generated stringer
func (v Scanner) String() string {
	return string(moxierun.Render(v))
}
