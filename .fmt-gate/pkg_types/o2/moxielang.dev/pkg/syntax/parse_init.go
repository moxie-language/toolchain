package syntax

import (
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

//export write

var debug = false

var trace = false

type Parser struct {
	File     *token.PosBase
	Errh     ErrorHandler
	Mode     Mode
	Pragh    PragmaHandler
	Comments []*Comment
	Scanner
	Base      *token.PosBase
	First     error
	Errcnt    int32
	Pragma    Pragma
	GoVersion []byte
	Top       bool
	Fnest     int32
	Xnest     int32
	Indent    []byte
	Arena     *runtime.Arena
	enumDepth int32
	enumIota  bool
	enumText  bool
}

func (p *Parser) nodeAlloc(size uintptr) (ptr unsafe.Pointer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).nodeAlloc called on nil"))
	}
	return runtime.ArenaAlloc(p.Arena, size)
}

func (p *Parser) init(file *token.PosBase, r io.Reader, Errh ErrorHandler, Pragh PragmaHandler, mode Mode) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).init called on nil"))
	}
	p.Top = true
	p.File = file
	p.Errh = Errh
	p.Mode = mode
	p.Pragh = Pragh
	p.Scanner.Init(r, p, comments)

	p.Base = file
	p.First = nil
	p.Errcnt = 0
	p.Pragma = nil
	p.Fnest = 0
	p.Xnest = 0
	p.Indent = nil
}

func (p *Parser) initBytes(file *token.PosBase, src []byte, Errh ErrorHandler, Pragh PragmaHandler, mode Mode) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).initBytes called on nil"))
	}
	p.Top = true
	p.File = file
	p.Errh = Errh
	p.Mode = mode
	p.Pragh = Pragh
	p.Scanner.arena = p.Arena
	p.Scanner.InitBytes(src, p, comments)
	p.Base = file
	p.First = nil
	p.Errcnt = 0
	p.Pragma = nil
	p.Fnest = 0
	p.Xnest = 0
	p.Indent = nil
}

func (p *Parser) scanError(line uint32, col uint32, msg []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).scanError called on nil"))
	}
	if msg[0] != '/' {
		p.errorAt(p.posAt(line, col), []byte(msg))
		return
	}

	cline, ccol := commentStart(line, col, []byte(msg))
	_ = cline
	_ = ccol
	text := []byte(commentText([]byte(msg)))
	_ = text
	if (ccol == Colbase || msg[1] == '*') && hasPrefix([]byte(text), moxierun.Lit("line ")) {
		var pos token.Pos
		_ = pos
		if msg[1] == '/' {

			pos = token.MakePos(p.File, line+1, Colbase)
		} else {

			pos = token.MakePos(p.File, line, col+uint32(int32(len(msg))))
		}
		p.updateBase(pos, line, ccol+2+5, []byte(text[5:]))
		return
	}

	if p.Mode&KeepComments != 0 {
		c := (*Comment)(p.nodeAlloc(unsafe.Sizeof(Comment{})))
		_ = c
		c.Slash = p.posAt(cline, ccol)
		c.Text = []byte(msg)
		p.Comments = moxierun.Push(p.Comments, c)
	}

	if hasPrefix([]byte(text), moxierun.Lit("go:")) || hasPrefix([]byte(text), moxierun.Lit(":")) {
		if p.Pragh != nil {
			p.Pragma = p.Pragh(p.posAt(cline, ccol), p.Scanner.Blank, text, p.Pragma)
		}
	} else if hasPrefix([]byte(text), moxierun.Lit("export ")) {
		if p.Pragh != nil {
			p.Pragma = p.Pragh(p.posAt(cline, ccol), p.Scanner.Blank, text, p.Pragma)
		}
	}
}

func (p *Parser) takePragma() (pv Pragma) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).takePragma called on nil"))
	}
	prag := p.Pragma
	_ = prag
	p.Pragma = nil
	return prag
}

func (p *Parser) clearPragma() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).clearPragma called on nil"))
	}
	if p.Pragma != nil {
		p.Pragh(p.pos(), p.Scanner.Blank, moxierun.Lit(""), p.Pragma)
		p.Pragma = nil
	}
}

func (p *Parser) updateBase(pos token.Pos, tline uint32, tcol uint32, text []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).updateBase called on nil"))
	}
	i, n, ok := trailingDigits([]byte(text))
	_ = i
	_ = n
	_ = ok
	if i == 0 {
		return
	}

	if !ok {

		p.errorAt(p.posAt(tline, tcol+i), moxierun.Concat(moxierun.Lit("invalid line number: "), []byte(text[i:])))
		return
	}
	var line, col uint32
	_ = line
	_ = col
	i2, n2, ok2 := trailingDigits([]byte(text[:i-1]))
	_ = i2
	_ = n2
	_ = ok2
	if ok2 {

		i, i2 = i2, i
		line, col = n2, n
		if col == 0 || col > token.PosMax {
			p.errorAt(p.posAt(tline, tcol+i2), moxierun.Concat(moxierun.Lit("invalid column number: "), []byte(text[i2:])))
			return
		}
		text = []byte(text[:i2-1])
	} else {

		line = n
	}
	if line == 0 || line > token.PosMax {
		p.errorAt(p.posAt(tline, tcol+i), moxierun.Concat(moxierun.Lit("invalid line number: "), []byte(text[i:])))
		return
	}

	filename := []byte(text[:i-1])
	_ = filename
	trimmed := false
	_ = trimmed
	if int32(len(filename)) == 0 && ok2 {
		filename = []byte(p.Base.Filename())
		trimmed = p.Base.Trimmed()
	}
	p.Base = token.NewLineBase(pos, []byte(filename), trimmed, line, col)
}

func min32(a int32, b int32) (m int32) {
	if a < b {
		return a
	}
	return b
}

func commentStart(line uint32, col uint32, msg []byte) (l uint32, c uint32) {
	var nl uint32
	_ = nl
	for i := int32(0); i < int32(int32(len(msg))); i++ {
		if msg[i] == '\n' {
			nl++
		}
	}
	if nl == 0 {
		if uint32(int32(len(msg))) < col {
			return line, col - uint32(int32(len(msg)))
		}
		return line, Colbase
	}
	return line - nl, Colbase
}

func commentText(s []byte) (sv []byte) {
	if moxierun.BytesEqual([]byte(s[:2]), moxierun.Lit("/*")) {
		return []byte(s[2 : int32(len(s))-2])
	}
	var i int32 = int32(len(s))
	_ = i
	if s[i-1] == '\r' {
		i--
	}
	return []byte(s[2:i])
}

func trailingDigits(text []byte) (idx uint32, num uint32, ok bool) {
	i := lastIndexByte([]byte(text), ':')
	_ = i
	if i < 0 {
		return 0, 0, false
	}
	s := []byte(text[i+1:])
	_ = s
	if int32(len(s)) == 0 {
		return 0, 0, false
	}
	var n uint32
	_ = n
	for j := int32(0); j < int32(len(s)); j++ {
		c := s[j]
		_ = c
		if c < '0' || c > '9' {
			return 0, 0, false
		}
		n = n*10 + uint32(c-'0')
	}
	return uint32(i | 1), n, true
}

func (p *Parser) got(tok token.Token) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).got called on nil"))
	}
	if p.Tok == tok {
		p.Next()
		return true
	}
	return false
}

func (p *Parser) want(tok token.Token) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).want called on nil"))
	}
	if !p.got(tok) {
		p.syntaxError(moxierun.Concat(moxierun.Lit("expected "), []byte(tokstring(tok))))
		p.advance()
	}
}

func (p *Parser) gotAssign() (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).gotAssign called on nil"))
	}
	switch p.Tok {
	case token.Define:
		p.syntaxError(moxierun.Lit("expected ="))
		p.Next()
		return true
	case token.Assign:
		p.Next()
		return true
	}
	return false
}

func (p *Parser) posAt(line uint32, col uint32) (pv token.Pos) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).posAt called on nil"))
	}
	return token.MakePos(p.Base, line, col)
}

func (p *Parser) errorAt(pos token.Pos, msg []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).errorAt called on nil"))
	}
	if int32(len(msg)) == 0 {
		return
	}
	err := &Error{pos, []byte(msg)}
	_ = err
	if p.First == nil {
		p.First = err
	}
	p.Errcnt++
	if p.Errh == nil {
		moxierun.Fatal(p.First.Error())
	}
	p.Errh(err)
}

func (p *Parser) syntaxErrorAt(pos token.Pos, msg []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).syntaxErrorAt called on nil"))
	}
	if trace {
		p.print(moxierun.Concat(moxierun.Lit("syntax error: "), []byte(msg)))
	}
	if p.Tok == token.EOF && p.First != nil {
		return
	}

	switch {
	case moxierun.BytesEqual([]byte(msg), moxierun.Lit("")):

	case hasPrefix([]byte(msg), moxierun.Lit("in ")), hasPrefix([]byte(msg), moxierun.Lit("at ")), hasPrefix([]byte(msg), moxierun.Lit("after ")):
		msg = moxierun.Concat(moxierun.Lit(" "), []byte(msg))
	case hasPrefix([]byte(msg), moxierun.Lit("expected ")):
		msg = moxierun.Concat(moxierun.Lit(", "), []byte(msg))
	default:
		p.errorAt(pos, moxierun.Concat(moxierun.Lit("syntax error: "), []byte(msg)))
		return
	}

	var tok []byte
	_ = tok
	switch p.Tok {
	case token.NameType:
		tok = moxierun.Concat(moxierun.Lit("name "), []byte(p.Lit))
	case token.Semi:
		tok = []byte(p.Lit)
	case token.Literal:
		tok = moxierun.Concat(moxierun.Lit("literal "), []byte(p.Lit))
	case token.OperatorType:
		tok = []byte(p.Op.String())
	case token.AssignOp:
		tok = moxierun.Concat([]byte(p.Op.String()), moxierun.Lit("="))
	case token.IncOp:
		tok = []byte(p.Op.String())
		tok = moxierun.Concat([]byte(tok), []byte(tok))
	default:
		tok = []byte(tokstring(p.Tok))
	}
	p.errorAt(pos, moxierun.ConcatN([][]byte{moxierun.Lit("syntax error: unexpected "), []byte(tok), []byte(msg)}))
}

func tokstring(tok token.Token) (s []byte) {
	switch tok {
	case token.Comma:
		return moxierun.Lit("comma")
	case token.Semi:
		return moxierun.Lit("semicolon or newline")
	}
	s = []byte(tok.String())
	if token.Break <= tok && tok <= token.Var {
		return []byte(moxierun.Concat(moxierun.Lit("keyword "), []byte(s)))
	}
	return []byte(s)
}

func (p *Parser) pos() (pv token.Pos) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).pos called on nil"))
	}
	return p.posAt(p.Line, p.Col)
}

func (p *Parser) error(msg []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).error called on nil"))
	}
	p.errorAt(p.pos(), []byte(msg))
}

func (p *Parser) syntaxError(msg []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).syntaxError called on nil"))
	}
	p.syntaxErrorAt(p.pos(), []byte(msg))
}

var stopset uint64 = 1<<token.Break | 1<<token.Const | 1<<token.Continue | 1<<token.Defer | 1<<token.Enum | 1<<token.For | 1<<token.Goto | 1<<token.If | 1<<token.Return | 1<<token.Select | 1<<token.Switch | 1<<token.TypeType | 1<<token.Var

func (p *Parser) advance(followlist ...token.Token) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).advance called on nil"))
	}
	if trace {
		p.print(moxierun.Lit("advance"))
	}

	var followset uint64 = 1 << token.EOF
	_ = followset
	if int32(len(followlist)) > 0 {
		if p.Fnest > 0 {
			followset |= stopset
		}
		for _, tok := range followlist {
			_ = tok
			var bit uint64 = 1
			_ = bit
			followset |= bit << tok
		}
	}
	for !token.Contains(followset, p.Tok) {
		if trace {
			p.print(moxierun.Concat(moxierun.Lit("skip "), []byte(p.Tok.String())))
		}
		p.Next()
		if int32(len(followlist)) == 0 {
			break
		}
	}
	if trace {
		p.print(moxierun.Concat(moxierun.Lit("next "), []byte(p.Tok.String())))
	}
}

func (p *Parser) trace(msg []byte) (prev int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).trace called on nil"))
	}
	p.print(moxierun.Concat([]byte(msg), moxierun.Lit(" (")))
	prev = int32(int32(len(p.Indent)))
	var tab = moxierun.Lit(". ")
	_ = tab
	p.Indent = moxierun.Concat([]byte(p.Indent), []byte(tab))
	return
}

func (p *Parser) traceEnd(prev int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).traceEnd called on nil"))
	}
	p.Indent = moxierun.Resize(p.Indent, prev)
	p.print(moxierun.Lit(")"))
}

func (p *Parser) print(msg []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).print called on nil"))
	}
	s := moxierun.ConcatN([][]byte{[]byte(token.SimpleItoaU32(p.line)), moxierun.Lit(": "), []byte(p.Indent), []byte(msg), moxierun.Lit("\n")})
	_ = s
	if int32(len(s)) > 0 {
		cWrite(2, unsafe.Pointer(unsafe.SliceData(s)), uint32(int32(len(s))))
	}
}

func hasPrefix(s []byte, prefix []byte) (ok bool) {
	if int32(len(prefix)) > int32(len(s)) {
		return false
	}
	for i := int32(0); i < int32(len(prefix)); i++ {
		if s[i] != prefix[i] {
			return false
		}
	}
	return true
}

func lastIndexByte(s []byte, c byte) (i int32) {
	for i = int32(len(s)) - 1; i >= 0; i-- {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func (v Parser) String() string {
	return string(moxierun.Render(v))
}
