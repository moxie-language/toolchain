package main

import (
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/strconv"
)

var kEOF = int32(0)

var kNL = int32(1)

var kWord = int32(2)

var kLocal = int32(3)

var kGlobal = int32(4)

var kInt = int32(5)

var kFloat = int32(6)

var kStr = int32(7)

var kPunct = int32(8)

type Tok struct {
	kind int32
	off  int32
	len  int32
	ch   byte
	line int32
}

type Lexer struct {
	src  []byte
	n    int32
	pos  int32
	line int32
}

func (lx *Lexer) next() (t Tok) {
	if lx == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Lexer).next called on nil"))
	}
	for lx.pos < lx.n {
		c := lx.src[lx.pos]
		_ = c
		if c == ' ' || c == '\t' || c == '\r' {
			lx.pos++
			continue
		}
		if c == ';' {
			for lx.pos < lx.n && lx.src[lx.pos] != '\n' {
				lx.pos++
			}
			continue
		}
		break
	}
	t.line = lx.line
	if lx.pos >= lx.n {
		t.kind = kEOF
		return
	}
	ch0 := lx.src[lx.pos]
	_ = ch0
	if ch0 == '\n' {
		lx.pos++
		lx.line++
		t.kind = kNL
		return
	}
	if ch0 == '%' || ch0 == '@' {
		sigil := ch0
		_ = sigil
		lx.pos++
		if sigil == '%' {
			t.kind = kLocal
		} else {
			t.kind = kGlobal
		}
		if lx.pos < lx.n && lx.src[lx.pos] == '"' {
			lx.pos++
			t.off = lx.pos
			for lx.pos < lx.n && lx.src[lx.pos] != '"' {
				if lx.src[lx.pos] == '\\' && lx.pos+1 < lx.n {
					lx.pos += 2
					continue
				}
				lx.pos++
			}
			t.len = lx.pos - t.off
			if lx.pos < lx.n {
				lx.pos++
			}
			return
		}
		t.off = lx.pos
		for lx.pos < lx.n && isNameChar(lx.src[lx.pos]) {
			lx.pos++
		}
		t.len = lx.pos - t.off
		return
	}
	if isWordStart(ch0) {
		t.kind = kWord
		t.off = lx.pos
		for lx.pos < lx.n && isWordChar(lx.src[lx.pos]) {
			lx.pos++
		}
		t.len = lx.pos - t.off
		return
	}
	if ch0 == '-' && lx.pos+1 < lx.n && isDigit(lx.src[lx.pos+1]) {
		t.off = lx.pos
		lx.pos++
		t.kind = numberKind(lx, t.off)
		t.len = lx.pos - t.off
		return
	}
	if isDigit(ch0) {
		t.off = lx.pos
		t.kind = numberKind(lx, t.off)
		t.len = lx.pos - t.off
		return
	}
	if ch0 == '"' {
		lx.pos++
		t.kind = kStr
		t.off = lx.pos
		for lx.pos < lx.n && lx.src[lx.pos] != '"' {
			if lx.src[lx.pos] == '\\' && lx.pos+1 < lx.n {
				lx.pos += 2
				continue
			}
			lx.pos++
		}
		t.len = lx.pos - t.off
		if lx.pos < lx.n {
			lx.pos++
		}
		return
	}
	t.kind = kPunct
	t.ch = ch0
	t.off = lx.pos
	t.len = 1
	lx.pos++
	return
}

func numberKind(lx *Lexer, off int32) (kind int32) {
	hex := false
	_ = hex
	p := off
	_ = p
	if p < lx.n && lx.src[p] == '-' {
		p++
	}
	if p+1 < lx.n && lx.src[p] == '0' && (lx.src[p+1] == 'x' || lx.src[p+1] == 'X') {
		hex = true
	}
	prev := byte(0)
	_ = prev
	lx.pos = p
	for lx.pos < lx.n {
		c := lx.src[lx.pos]
		_ = c
		if isDigit(c) || c == '.' || (hex && ((c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F'))) || c == 'x' || c == 'X' || (hex && (c == 'p' || c == 'P')) {
			prev = c
			lx.pos++
			continue
		}
		if hex && (c == '+' || c == '-') && (prev == 'p' || prev == 'P') {
			prev = c
			lx.pos++
			continue
		}
		if !hex && (c == 'e' || c == 'E') {
			prev = c
			lx.pos++
			continue
		}
		if !hex && (c == '+' || c == '-') && (prev == 'e' || prev == 'E') {
			prev = c
			lx.pos++
			continue
		}
		break
	}
	if hex {
		for i := off; i < lx.pos; i++ {
			c := lx.src[i]
			_ = c
			if c == '.' || c == 'p' || c == 'P' {
				return kFloat
			}
		}
		return kInt
	}
	for i := off; i < lx.pos; i++ {
		c := lx.src[i]
		_ = c
		if c == '.' || c == 'e' || c == 'E' {
			return kFloat
		}
	}
	return kInt
}

func isDigit(c byte) (ok bool) { return c >= '0' && c <= '9' }

func isWordStart(c byte) (ok bool) {
	if c >= 'a' && c <= 'z' {
		return true
	}
	if c >= 'A' && c <= 'Z' {
		return true
	}
	return c == '_' || c == '.'
}

func isWordChar(c byte) (ok bool) {
	if isWordStart(c) {
		return true
	}
	if isDigit(c) {
		return true
	}
	return c == '$' || c == '-' || c == '#'
}

func isNameChar(c byte) (ok bool) {
	if isWordChar(c) {
		return true
	}
	return c == ':' || c == '/'
}

func strHasSuffix(s []byte, suf []byte) (ok bool) {
	if int32(len(suf)) > int32(len(s)) {
		return false
	}
	return moxierun.BytesEqual([]byte(s[int32(len(s))-int32(len(suf)):]), []byte(suf))
}

func strHasPrefix(s []byte, pre []byte) (ok bool) {
	if int32(len(pre)) > int32(len(s)) {
		return false
	}
	return moxierun.BytesEqual([]byte(s[:int32(len(pre))]), []byte(pre))
}

func spanHasPrefix(src []byte, off int32, n int32, pre []byte) (ok bool) {
	if int32(int32(len(pre))) > n {
		return false
	}
	for i := int32(0); i < int32(int32(len(pre))); i++ {
		if src[off+i] != pre[i] {
			return false
		}
	}
	return true
}

func spanEq(src []byte, off int32, n int32, lit []byte) (ok bool) {
	if n != int32(int32(len(lit))) {
		return false
	}
	for i := int32(0); i < n; i++ {
		if src[off+i] != lit[i] {
			return false
		}
	}
	return true
}

func spanText(src []byte, off int32, n int32) (s []byte) {
	if n <= 0 {
		return moxierun.Lit("")
	}
	return []byte(moxierun.Reslice(src, int32(off), int32(off+n)))
}

func spanInt(src []byte, off int32, n int32) (v int64) {
	if n <= 0 {
		return 0
	}
	if n > 2 && src[off] == '0' && (src[off+1] == 'x' || src[off+1] == 'X') {
		for i := off + 2; i < off+n; i++ {
			c := src[i]
			_ = c
			d := int64(0)
			_ = d
			if c >= '0' && c <= '9' {
				d = int64(c - '0')
			} else if c >= 'a' && c <= 'f' {
				d = int64(c-'a') + 10
			} else if c >= 'A' && c <= 'F' {
				d = int64(c-'A') + 10
			} else {
				break
			}
			v = v*16 + d
		}
		return v
	}
	for i := off; i < off+n; i++ {
		c := src[i]
		_ = c
		if c < '0' || c > '9' {
			break
		}
		v = v*10 + int64(c-'0')
	}
	return v
}

func spanIntSigned(src []byte, off int32, n int32) (v int64) {
	if n > 0 && src[off] == '-' {
		return -spanInt(src, off+1, n-1)
	}
	if n > 0 && src[off] == '+' {
		return spanInt(src, off+1, n-1)
	}
	return spanInt(src, off, n)
}

func roundUp(v int32, a int32) (r int32) {
	if a <= 1 {
		return v
	}
	return (v + a - 1) / a * a
}

func punctStr(ch byte) (s []byte) {
	if ch == '{' {
		return moxierun.Lit("{")
	}
	if ch == '}' {
		return moxierun.Lit("}")
	}
	if ch == '(' {
		return moxierun.Lit("(")
	}
	if ch == ')' {
		return moxierun.Lit(")")
	}
	if ch == '[' {
		return moxierun.Lit("[")
	}
	if ch == ']' {
		return moxierun.Lit("]")
	}
	if ch == ',' {
		return moxierun.Lit(",")
	}
	if ch == '=' {
		return moxierun.Lit("=")
	}
	if ch == ':' {
		return moxierun.Lit(":")
	}
	if ch == '<' {
		return moxierun.Lit("<")
	}
	return moxierun.Lit("?")
}

type Ctx struct {
	src      []byte
	tt       *TypeTab
	mod      *Mod
	vt       SpanTab
	codegen  bool
	funcs    int32
	declares int32
	globals  int32
	blocks   int32
	instrs   int32
	allocas  int32
	frame    int64
	curFrame int64
}

type P struct {
	lx      Lexer
	tok     Tok
	ok      bool
	errMsg  []byte
	line    int32
	ctx     *Ctx
	curFunc int32
	curBlk  int32
	openBlk int32
}

func (p *P) advance() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).advance called on nil"))
	}
	p.tok = p.lx.next()
}

func (p *P) fail(msg []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).fail called on nil"))
	}
	if !p.ok {
		return
	}
	p.ok = false
	p.errMsg = []byte(msg)
	p.line = p.tok.line
}

func (p *P) atPunct(ch byte) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).atPunct called on nil"))
	}
	return p.tok.kind == kPunct && p.tok.ch == ch
}

func (p *P) atWord(w []byte) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).atWord called on nil"))
	}
	return p.tok.kind == kWord && spanEq(p.lx.src, p.tok.off, p.tok.len, []byte(w))
}

func (p *P) tokText() (s []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).tokText called on nil"))
	}
	if p.tok.kind == kPunct {
		return []byte(punctStr(p.tok.ch))
	}
	if p.tok.kind == kNL {
		return moxierun.Lit("end of line")
	}
	if p.tok.kind == kEOF {
		return moxierun.Lit("end of file")
	}
	return []byte(spanText(p.lx.src, p.tok.off, p.tok.len))
}

func (p *P) expectPunct(ch byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).expectPunct called on nil"))
	}
	if !p.ok {
		return
	}
	if !p.atPunct(ch) {
		p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("expected '"), []byte(punctStr(ch)), moxierun.Lit("'")}))
		return
	}
	p.advance()
}

func (p *P) expectWord(w []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).expectWord called on nil"))
	}
	if !p.ok {
		return
	}
	if !p.atWord([]byte(w)) {
		p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("expected '"), []byte(w), moxierun.Lit("'")}))
		return
	}
	p.advance()
}

func (p *P) skipLine() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).skipLine called on nil"))
	}
	for p.ok && p.tok.kind != kNL && p.tok.kind != kEOF {
		p.advance()
	}
}

func (p *P) skipBalanced(open byte, clos byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).skipBalanced called on nil"))
	}
	if !p.atPunct(open) {
		p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("expected '"), []byte(punctStr(open)), moxierun.Lit("'")}))
		return
	}
	depth := int32(0)
	_ = depth
	for p.ok {
		if p.tok.kind == kEOF {
			p.fail(moxierun.Lit("unterminated bracket"))
			return
		}
		if p.tok.kind == kPunct {
			if p.tok.ch == open {
				depth++
			} else if p.tok.ch == clos {
				depth--
				if depth == 0 {
					p.advance()
					return
				}
			}
		}
		p.advance()
	}
}

func (p *P) isIntWord() (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).isIntWord called on nil"))
	}
	if p.tok.kind != kWord || p.tok.len < 2 || p.tok.len > 4 {
		return false
	}
	if p.lx.src[p.tok.off] != 'i' {
		return false
	}
	for i := p.tok.off + 1; i < p.tok.off+p.tok.len; i++ {
		if !isDigit(p.lx.src[i]) {
			return false
		}
	}
	return true
}

func (p *P) isTypeStart() (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).isTypeStart called on nil"))
	}
	if p.tok.kind == kLocal {
		return true
	}
	if p.tok.kind == kPunct && (p.tok.ch == '{' || p.tok.ch == '[' || p.tok.ch == '<') {
		return true
	}
	if p.tok.kind != kWord {
		return false
	}
	if p.atWord(moxierun.Lit("void")) || p.atWord(moxierun.Lit("ptr")) || p.atWord(moxierun.Lit("float")) || p.atWord(moxierun.Lit("double")) || p.atWord(moxierun.Lit("label")) {
		return true
	}
	return p.isIntWord()
}

func (p *P) parseType() (id int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseType called on nil"))
	}
	if !p.ok {
		return p.ctx.tt.voidID
	}
	if p.tok.kind == kLocal {
		nid := p.typeNamed(p.tok.off, p.tok.len)
		_ = nid
		p.advance()
		return nid
	}
	if p.atPunct('{') {
		p.advance()
		base := p.ctx.tt.fTop
		_ = base
		if p.atPunct('}') {
			p.advance()
			id = p.ctx.tt.structFromStack(base)
			p.ctx.tt.fTop = base
			return id
		}
		for p.ok {
			fid := p.parseType()
			_ = fid
			if !p.ok {
				return p.ctx.tt.voidID
			}
			if p.ctx.tt.fTop >= int32(int32(len(p.ctx.tt.fstack))) {
				p.fail(moxierun.Lit("type field table overflow"))
				return p.ctx.tt.voidID
			}
			p.ctx.tt.fstack[p.ctx.tt.fTop] = fid
			p.ctx.tt.fTop++
			if p.atPunct(',') {
				p.advance()
				continue
			}
			if p.atPunct('}') {
				p.advance()
				break
			}
			p.fail(moxierun.Lit("expected ',' or '}' in struct type"))
			return p.ctx.tt.voidID
		}
		id = p.ctx.tt.structFromStack(base)
		p.ctx.tt.fTop = base
		return id
	}
	if p.atPunct('[') {
		p.advance()
		if p.tok.kind != kInt {
			p.fail(moxierun.Lit("array type needs an integer length"))
			return p.ctx.tt.voidID
		}
		n := int32(spanInt(p.lx.src, p.tok.off, p.tok.len))
		_ = n
		p.advance()
		p.expectWord(moxierun.Lit("x"))
		elem := p.parseType()
		_ = elem
		p.expectPunct(']')
		return p.ctx.tt.arrayType(n, elem)
	}
	if p.atPunct('<') {
		p.fail(moxierun.Lit("vector types are not supported"))
		return p.ctx.tt.voidID
	}
	if p.tok.kind != kWord {
		p.fail(moxierun.Lit("expected a type"))
		return p.ctx.tt.voidID
	}
	if p.atWord(moxierun.Lit("void")) {
		p.advance()
		return p.ctx.tt.voidID
	}
	if p.atWord(moxierun.Lit("ptr")) {
		p.advance()
		return p.ctx.tt.ptrID
	}
	if p.atWord(moxierun.Lit("float")) {
		p.advance()
		return p.ctx.tt.floatID
	}
	if p.atWord(moxierun.Lit("double")) {
		p.advance()
		return p.ctx.tt.doubleID
	}
	if p.atWord(moxierun.Lit("label")) {
		p.fail(moxierun.Lit("'label' is not a value type"))
		return p.ctx.tt.voidID
	}
	if p.isIntWord() {
		bits := int32(0)
		_ = bits
		for i := p.tok.off + 1; i < p.tok.off+p.tok.len; i++ {
			bits = bits*10 + int32(p.lx.src[i]-'0')
		}
		p.advance()
		switch bits {
		case 1:
			return p.ctx.tt.i1ID
		case 8:
			return p.ctx.tt.i8ID
		case 16:
			return p.ctx.tt.i16ID
		case 32:
			return p.ctx.tt.i32ID
		case 64:
			return p.ctx.tt.i64ID
		}
		if bits == 128 {
			p.fail(moxierun.Lit("i128 is not in the supported subset"))
			return p.ctx.tt.voidID
		}
		p.fail(moxierun.Lit("unsupported integer width"))
		return p.ctx.tt.voidID
	}
	p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("unsupported type '"), []byte(p.tokText()), moxierun.Lit("'")}))
	return p.ctx.tt.voidID
}

func typeAt(ctx *Ctx, src []byte, off int32, line int32) (id int32, errMsg []byte, ok bool) {
	sp := P{ok: true, ctx: ctx}
	_ = sp
	sp.lx.src = src
	sp.lx.n = int32(int32(len(src)))
	sp.lx.pos = off
	sp.lx.line = line
	sp.advance()
	id = sp.parseType()
	return id, []byte(sp.errMsg), sp.ok
}

func (p *P) typeNamed(off int32, n int32) (id int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).typeNamed called on nil"))
	}
	tt := p.ctx.tt
	_ = tt
	idx := int32(-1)
	_ = idx
	for i := int32(0); i < tt.nNamed; i++ {
		if tt.nameLen[i] == n && spanEqSpan(p.lx.src, tt.nameOff[i], tt.nameLen[i], off, n) {
			idx = i
			break
		}
	}
	if idx < 0 {
		p.fail(moxierun.Concat(moxierun.Lit("undefined type %"), []byte(spanText(p.lx.src, off, n))))
		return tt.voidID
	}
	if tt.state[idx] == 2 {
		return tt.bodyTy[idx]
	}
	if tt.state[idx] == 1 {
		p.fail(moxierun.Concat(moxierun.Lit("recursive type by value: %"), []byte(spanText(p.lx.src, off, n))))
		return tt.voidID
	}
	tt.state[idx] = 1
	bid, emsg, sok := typeAt(p.ctx, p.lx.src, tt.bodyOff[idx], p.lx.line)
	_ = bid
	_ = emsg
	_ = sok
	if !sok {
		tt.state[idx] = 0
		p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("in type %"), []byte(spanText(p.lx.src, off, n)), moxierun.Lit(": "), []byte(emsg)}))
		return tt.voidID
	}
	tt.bodyTy[idx] = bid
	tt.state[idx] = 2
	return bid
}

func (p *P) makeOp(kind int32, ty int32) (o Operand) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).makeOp called on nil"))
	}
	o.kind = kind
	o.ty = ty
	o.val = 0
	o.fval = 0
	o.aux = 0
	return o
}

func (p *P) addOp(o Operand) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).addOp called on nil"))
	}
	m := p.ctx.mod
	_ = m
	if m.nOps >= int32(int32(len(m.ops))) {
		p.fail(moxierun.Lit("operand table overflow"))
		return
	}
	m.ops[m.nOps] = o
	m.nOps++
}

func (p *P) floatBits(src []byte, off int32, n int32, ty int32) (bits int64, ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).floatBits called on nil"))
	}
	return floatBitsOf(src, off, n, p.ctx.tt.kind(ty) == tkFloat)
}

func floatBitsOf(src []byte, off int32, n int32, isFloat bool) (bits int64, ok bool) {
	if off < 0 || n <= 0 {
		return 0, false
	}
	t := moxierun.Reslice(src, int32(off), int32(off+n))
	_ = t
	if int32(len(t)) > 2 && t[0] == '0' && (t[1] == 'x' || t[1] == 'X') {

		for i := int32(2); i < n; i++ {
			if t[i] == '.' || t[i] == 'p' || t[i] == 'P' {
				return 0, false
			}
		}
		return spanIntSigned(src, off, n), true
	}
	v, err := strconv.ParseFloat(t, 64)
	_ = v
	_ = err
	if err != nil {
		return 0, false
	}
	if isFloat {
		return int64(math.Float32bits(float32(v))), true
	}
	return int64(math.Float64bits(v)), true
}

func (p *P) parseVal(ty int32) (o Operand) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseVal called on nil"))
	}
	o = p.makeOp(okNone, ty)
	if !p.ok {
		return
	}
	switch p.tok.kind {
	case kLocal:
		vid, found := p.ctx.vt.get(p.lx.src, p.tok.off, p.tok.len)
		if !found || vid < 0 {
			p.fail(moxierun.Concat(moxierun.Lit("undefined value %"), []byte(p.tokText())))
			return
		}
		o.kind = okLocal
		o.off = p.tok.off
		o.len = p.tok.len
		o.val = int64(vid)
		p.advance()
		return
	case kGlobal:
		o.kind = okGlobal
		o.off = p.tok.off
		o.len = p.tok.len
		p.advance()
		return
	case kInt:
		if ty == p.ctx.tt.floatID || ty == p.ctx.tt.doubleID {

			o.kind = okFloat
			o.val = spanIntSigned(p.lx.src, p.tok.off, p.tok.len)
			p.advance()
			return
		}
		o.kind = okInt
		o.val = spanIntSigned(p.lx.src, p.tok.off, p.tok.len)
		p.advance()
		return
	case kFloat:
		bits, fok := p.floatBits(p.lx.src, p.tok.off, p.tok.len, ty)
		if !fok {
			p.fail(moxierun.Lit("malformed floating point literal"))
			return
		}
		o.kind = okFloat
		o.val = bits
		p.advance()
		return
	case kWord:
		if p.atWord(moxierun.Lit("null")) {
			o.kind = okInt
			o.val = 0
			p.advance()
			return
		}
		if p.atWord(moxierun.Lit("undef")) || p.atWord(moxierun.Lit("poison")) || p.atWord(moxierun.Lit("zeroinitializer")) {
			o.kind = okInt
			o.val = 0
			p.advance()
			return
		}
		if p.atWord(moxierun.Lit("true")) {
			o.kind = okInt
			o.val = 1
			p.advance()
			return
		}
		if p.atWord(moxierun.Lit("false")) {
			o.kind = okInt
			o.val = 0
			p.advance()
			return
		}

		start := p.tok.off
		w := []byte(p.tokText())
		p.advance()
		if p.atPunct('(') {
			p.skipBalanced('(', ')')
			o.kind = okExpr
			o.off = start
			o.len = p.lx.pos - start
			return
		}
		p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("expected a value, found '"), []byte(w), moxierun.Lit("'")}))
		return
	case kPunct:
		if p.tok.ch == '{' {
			start := p.tok.off
			_ = start
			p.skipBalanced('{', '}')
			o.kind = okAgg
			o.off = start
			o.len = p.lx.pos - start
			return
		}
		if p.tok.ch == '[' {
			start := p.tok.off
			_ = start
			p.skipBalanced('[', ']')
			o.kind = okAgg
			o.off = start
			o.len = p.lx.pos - start
			return
		}
	}
	p.fail(moxierun.Concat(moxierun.Lit("expected a value, found "), []byte(p.tokText())))
	return
}

func (p *P) parseLabelRef() (bid int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseLabelRef called on nil"))
	}
	if p.tok.kind != kLocal {
		p.fail(moxierun.Lit("expected a label"))
		return -1
	}
	id, found := p.ctx.vt.get(p.lx.src, p.tok.off, p.tok.len)
	_ = id
	_ = found
	if !found || id >= 0 {
		p.fail(moxierun.Concat(moxierun.Lit("undefined label %"), []byte(p.tokText())))
		return -1
	}
	p.advance()
	return -(id + 1)
}

func (p *P) parseCallee() (o Operand) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseCallee called on nil"))
	}
	o = p.makeOp(okNone, p.ctx.tt.voidID)
	if p.tok.kind == kGlobal {
		o.kind = okGlobal
		o.off = p.tok.off
		o.len = p.tok.len
		p.advance()
		return
	}
	if p.tok.kind == kLocal {
		vid, found := p.ctx.vt.get(p.lx.src, p.tok.off, p.tok.len)
		_ = vid
		_ = found
		if !found || vid < 0 {
			p.fail(moxierun.Concat(moxierun.Lit("undefined function value %"), []byte(p.tokText())))
			return
		}
		o.kind = okLocal
		o.off = p.tok.off
		o.len = p.tok.len
		o.val = int64(vid)
		p.advance()
		return
	}
	p.fail(moxierun.Lit("expected a callee"))
	return
}

func opcodeOf(name []byte) (op int32) {
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("alloca")) {
		return opAlloca
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("load")) {
		return opLoad
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("store")) {
		return opStore
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("getelementptr")) {
		return opGep
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("add")) {
		return opAdd
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("sub")) {
		return opSub
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("mul")) {
		return opMul
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("udiv")) {
		return opUDiv
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("sdiv")) {
		return opSDiv
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("urem")) {
		return opURem
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("srem")) {
		return opSRem
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("shl")) {
		return opShl
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("lshr")) {
		return opLshr
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("ashr")) {
		return opAshr
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("and")) {
		return opAnd
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("or")) {
		return opOr
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("xor")) {
		return opXor
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("icmp")) {
		return opIcmp
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("trunc")) {
		return opTrunc
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("zext")) {
		return opZext
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("sext")) {
		return opSext
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("bitcast")) {
		return opBitcast
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("ptrtoint")) {
		return opPtrToInt
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("inttoptr")) {
		return opIntToPtr
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("select")) {
		return opSelect
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("phi")) {
		return opPhi
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("br")) {
		return opBr
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("ret")) {
		return opRet
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("unreachable")) {
		return opUnreachable
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("call")) {
		return opCall
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("extractvalue")) {
		return opExtractVal
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("insertvalue")) {
		return opInsertVal
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fadd")) {
		return opFAdd
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fsub")) {
		return opFSub
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fneg")) {
		return opFNeg
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fmul")) {
		return opFMul
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fdiv")) {
		return opFDiv
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fcmp")) {
		return opFcmp
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fptosi")) {
		return opFpToSi
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fptoui")) {
		return opFpToUi
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("sitofp")) {
		return opSiToFp
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("uitofp")) {
		return opUiToFp
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fpext")) {
		return opFpExt
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("fptrunc")) {
		return opFpTrunc
	}
	return opUnsupported
}

func (p *P) addInstr(op int32, line int32) (idx int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).addInstr called on nil"))
	}
	m := p.ctx.mod
	_ = m
	if m.nInstrs >= int32(int32(len(m.instrs))) {
		p.fail(moxierun.Lit("instruction table overflow"))
		return -1
	}
	idx = m.nInstrs
	m.instrs[idx] = Instr{op: op, ty: -1, res: -1, first: m.nOps, n: 0, line: line, pred: -1}
	m.nInstrs++
	p.ctx.instrs++
	return idx
}

func (p *P) parseInstr() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseInstr called on nil"))
	}

	if p.atWord(moxierun.Lit("tail")) || p.atWord(moxierun.Lit("musttail")) || p.atWord(moxierun.Lit("notail")) {
		p.advance()
	}
	res := int32(-1)
	_ = res
	if p.tok.kind == kLocal {
		vid, found := p.ctx.vt.get(p.lx.src, p.tok.off, p.tok.len)
		_ = vid
		_ = found
		if !found || vid < 0 {
			p.fail(moxierun.Concat(moxierun.Lit("undefined result register %"), []byte(p.tokText())))
			return
		}
		res = vid
		p.advance()
		p.expectPunct('=')
	}
	if !p.ok {
		return
	}
	if p.tok.kind != kWord {
		p.fail(moxierun.Lit("expected an instruction opcode"))
		return
	}
	opOff := p.tok.off
	_ = opOff
	opLen := p.tok.len
	_ = opLen
	line := p.tok.line
	_ = line
	op := opcodeOf([]byte(spanText(p.lx.src, opOff, opLen)))
	_ = op
	if op == opUnsupported {
		p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("unsupported instruction: '"), []byte(spanText(p.lx.src, opOff, opLen)), moxierun.Lit("'")}))
		return
	}
	p.advance()
	idx := p.addInstr(op, line)
	_ = idx
	if !p.ok {
		return
	}
	m := p.ctx.mod
	_ = m
	m.instrs[idx].res = res
	start := m.nOps
	_ = start
	switch op {
	case opAlloca:
		objTy := p.parseType()
		m.instrs[idx].ty = objTy
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = p.ctx.tt.ptrID
		}
		p.ctx.allocas++
		dynamic := false
		for p.ok && p.tok.kind != kNL && p.tok.kind != kEOF && !p.atPunct('}') {
			if p.atPunct(',') {
				p.advance()
				if p.atWord(moxierun.Lit("align")) {
					p.advance()
					if p.tok.kind == kInt {
						p.advance()
					}
					continue
				}
				if p.isTypeStart() {
					p.parseType()
				}
				o := p.parseVal(p.ctx.tt.i64ID)
				_ = o
				p.addOp(o)
				dynamic = true
				continue
			}
			if p.atWord(moxierun.Lit("align")) {
				p.advance()
				if p.tok.kind == kInt {
					p.advance()
				}
				continue
			}
			p.advance()
		}
		if !dynamic {
			p.ctx.curFrame += int64(p.ctx.tt.size(objTy))
		}
	case opLoad:
		if p.atWord(moxierun.Lit("volatile")) {
			p.advance()
		}
		ty := p.parseType()
		m.instrs[idx].ty = ty
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = ty
		}
		if p.atPunct(',') {
			p.advance()
		}
		p.parseType()
		p.addOp(p.parseVal(p.ctx.tt.ptrID))
	case opStore:
		if p.atWord(moxierun.Lit("volatile")) {
			p.advance()
		}
		ty := p.parseType()
		m.instrs[idx].ty = ty
		p.addOp(p.parseVal(ty))
		p.expectPunct(',')
		p.parseType()
		p.addOp(p.parseVal(p.ctx.tt.ptrID))
	case opGep:
		for p.ok && p.tok.kind == kWord && (p.atWord(moxierun.Lit("inbounds")) || p.atWord(moxierun.Lit("nuw")) || p.atWord(moxierun.Lit("nusw")) || p.atWord(moxierun.Lit("nneg"))) {
			p.advance()
		}
		baseTy := p.parseType()
		m.instrs[idx].ty = baseTy
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = p.ctx.tt.ptrID
		}
		if p.atPunct(',') {
			p.advance()
		}
		p.parseType()
		p.addOp(p.parseVal(p.ctx.tt.ptrID))
		for p.ok && p.atPunct(',') {
			p.advance()
			if !p.isTypeStart() {

				p.addOp(p.parseVal(p.ctx.tt.i64ID))
				continue
			}
			ity := p.parseType()
			_ = ity
			p.addOp(p.parseVal(ity))
		}
	case opAdd, opSub, opMul, opUDiv, opSDiv, opURem, opSRem, opShl, opLshr, opAshr, opAnd, opOr, opXor:
		ty := p.parseType()
		m.instrs[idx].ty = ty
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = ty
		}
		p.addOp(p.parseVal(ty))
		p.expectPunct(',')
		p.addOp(p.parseVal(ty))
	case opIcmp:
		pred := p.parsePred()
		m.instrs[idx].pred = pred
		ty := p.parseType()
		m.instrs[idx].ty = ty
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = p.ctx.tt.i1ID
		}
		p.addOp(p.parseVal(ty))
		p.expectPunct(',')
		p.addOp(p.parseVal(ty))
	case opTrunc, opZext, opSext, opBitcast, opPtrToInt, opIntToPtr:
		fromTy := p.parseType()
		v := p.parseVal(fromTy)
		p.expectWord(moxierun.Lit("to"))
		toTy := p.parseType()
		m.instrs[idx].ty = toTy
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = toTy
		}
		p.addOp(v)
	case opSelect:
		cty := p.parseType()
		_ = cty
		p.addOp(p.parseVal(p.ctx.tt.i1ID))
		p.expectPunct(',')
		ty := p.parseType()
		m.instrs[idx].ty = ty
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = ty
		}
		p.addOp(p.parseVal(ty))
		p.expectPunct(',')
		p.parseType()
		p.addOp(p.parseVal(ty))
	case opPhi:
		ty := p.parseType()
		m.instrs[idx].ty = ty
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = ty
		}
		for p.ok && p.atPunct('[') {
			p.advance()
			p.addOp(p.parseVal(ty))
			p.expectPunct(',')
			bid := p.parseLabelRef()
			_ = bid
			lo := p.makeOp(okLabel, p.ctx.tt.voidID)
			_ = lo
			lo.aux = bid
			p.addOp(lo)
			p.expectPunct(']')
			if p.atPunct(',') {
				p.advance()
				continue
			}
			break
		}
	case opBr:
		if p.atWord(moxierun.Lit("label")) {
			p.advance()
			bid := p.parseLabelRef()
			_ = bid
			lo := p.makeOp(okLabel, p.ctx.tt.voidID)
			_ = lo
			lo.aux = bid
			p.addOp(lo)
		} else {
			ty := p.parseType()
			_ = ty
			p.addOp(p.parseVal(ty))
			p.expectPunct(',')
			p.expectWord(moxierun.Lit("label"))
			bid := p.parseLabelRef()
			_ = bid
			o1 := p.makeOp(okLabel, p.ctx.tt.voidID)
			_ = o1
			o1.aux = bid
			p.addOp(o1)
			p.expectPunct(',')
			p.expectWord(moxierun.Lit("label"))
			bid2 := p.parseLabelRef()
			_ = bid2
			o2 := p.makeOp(okLabel, p.ctx.tt.voidID)
			_ = o2
			o2.aux = bid2
			p.addOp(o2)
		}
	case opRet:
		if p.tok.kind != kNL && p.tok.kind != kEOF && !p.atPunct('}') {
			if p.atWord(moxierun.Lit("void")) {
				p.advance()
			} else {
				ty := p.parseType()
				_ = ty
				p.addOp(p.parseVal(ty))
			}
		}
	case opUnreachable:

	case opCall:
		retTy := p.parseType()
		m.instrs[idx].ty = retTy
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = retTy
		}
		if p.atWord(moxierun.Lit("asm")) {
			p.advance()
			for p.ok && p.tok.kind == kWord && (p.atWord(moxierun.Lit("sideeffect")) || p.atWord(moxierun.Lit("alignstack")) || p.atWord(moxierun.Lit("inteldialect")) || p.atWord(moxierun.Lit("unwind"))) {
				p.advance()
			}
			ao := p.makeOp(okExpr, p.ctx.tt.voidID)
			_ = ao
			if p.tok.kind == kStr {
				ao.off = p.tok.off
				ao.len = p.tok.len
				p.advance()
			}
			if p.atPunct(',') {
				p.advance()
				if p.tok.kind == kStr {
					p.advance()
				}
			}
			p.addOp(ao)
		} else {
			p.addOp(p.parseCallee())
		}
		p.expectPunct('(')
		if !p.atPunct(')') {
			for p.ok {
				aty := p.parseType()
				_ = aty
				p.addOp(p.parseVal(aty))
				if p.atPunct(',') {
					p.advance()
					continue
				}
				break
			}
		}
		p.expectPunct(')')
	case opExtractVal:
		aty := p.parseType()
		m.instrs[idx].ty = aty
		p.addOp(p.parseVal(aty))
		resTy := aty
		for p.ok && p.atPunct(',') {
			p.advance()
			if p.tok.kind != kInt {
				p.fail(moxierun.Lit("expected an aggregate index"))
				return
			}
			ix := int32(spanInt(p.lx.src, p.tok.off, p.tok.len))
			_ = ix
			io := p.makeOp(okInt, p.ctx.tt.i32ID)
			_ = io
			io.val = int64(ix)
			p.addOp(io)
			resTy = p.indexType(resTy, ix)
			p.advance()
		}
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = resTy
		}
	case opInsertVal:
		aty := p.parseType()
		m.instrs[idx].ty = aty
		p.addOp(p.parseVal(aty))
		p.expectPunct(',')
		ety := p.parseType()
		p.addOp(p.parseVal(ety))
		for p.ok && p.atPunct(',') {
			p.advance()
			if p.tok.kind != kInt {
				p.fail(moxierun.Lit("expected an aggregate index"))
				return
			}
			ix := int32(spanInt(p.lx.src, p.tok.off, p.tok.len))
			_ = ix
			io := p.makeOp(okInt, p.ctx.tt.i32ID)
			_ = io
			io.val = int64(ix)
			p.addOp(io)
			p.advance()
		}
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = aty
		}
	case opFNeg:
		ty := p.parseType()
		m.instrs[idx].ty = ty
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = ty
		}
		p.addOp(p.parseVal(ty))
	case opFAdd, opFSub, opFMul, opFDiv:
		ty := p.parseType()
		m.instrs[idx].ty = ty
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = ty
		}
		p.addOp(p.parseVal(ty))
		p.expectPunct(',')
		p.addOp(p.parseVal(ty))
	case opFcmp:
		pred := p.parseFcmpPred()
		m.instrs[idx].pred = pred
		ty := p.parseType()
		m.instrs[idx].ty = ty
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = p.ctx.tt.i1ID
		}
		p.addOp(p.parseVal(ty))
		p.expectPunct(',')
		p.addOp(p.parseVal(ty))
	case opFpToSi, opFpToUi, opSiToFp, opUiToFp, opFpExt, opFpTrunc:
		fromTy := p.parseType()
		v := p.parseVal(fromTy)
		p.expectWord(moxierun.Lit("to"))
		toTy := p.parseType()
		m.instrs[idx].ty = toTy
		if m.instrs[idx].res >= 0 {
			m.vals[m.instrs[idx].res].ty = toTy
		}
		p.addOp(v)
	}
	m.instrs[idx].n = m.nOps - start
	p.skipLine()
}

func (p *P) indexType(ty int32, idx int32) (next int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).indexType called on nil"))
	}
	k := p.ctx.tt.kind(ty)
	_ = k
	if k == tkStruct {
		return p.ctx.tt.fieldAt(ty, idx)
	}
	if k == tkArray {
		return p.ctx.tt.recs[ty].elem
	}
	p.fail(moxierun.Lit("aggregate index on a non-aggregate type"))
	return ty
}

func (p *P) parseFcmpPred() (pred int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseFcmpPred called on nil"))
	}
	if p.tok.kind != kWord {
		p.fail(moxierun.Lit("expected a floating comparison predicate"))
		return fcmpFalse
	}
	w := []byte(p.tokText())
	_ = w
	p.advance()
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("false")) {
		return fcmpFalse
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("oeq")) {
		return fcmpOeq
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ogt")) {
		return fcmpOgt
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("oge")) {
		return fcmpOge
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("olt")) {
		return fcmpOlt
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ole")) {
		return fcmpOle
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("one")) {
		return fcmpOne
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ord")) {
		return fcmpOrd
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("uno")) {
		return fcmpUno
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ueq")) {
		return fcmpUeq
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ugt")) {
		return fcmpUgt
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("uge")) {
		return fcmpUge
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ult")) {
		return fcmpUlt
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ule")) {
		return fcmpUle
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("une")) {
		return fcmpUne
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("true")) {
		return fcmpTrue
	}
	p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("unsupported floating comparison predicate: '"), []byte(w), moxierun.Lit("'")}))
	return fcmpFalse
}

func (p *P) parsePred() (pred int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parsePred called on nil"))
	}
	if p.tok.kind != kWord {
		p.fail(moxierun.Lit("expected a comparison predicate"))
		return icmpEq
	}
	w := []byte(p.tokText())
	_ = w
	p.advance()
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("eq")) {
		return icmpEq
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ne")) {
		return icmpNe
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("slt")) {
		return icmpSlt
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("sle")) {
		return icmpSle
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("sgt")) {
		return icmpSgt
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("sge")) {
		return icmpSge
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ult")) {
		return icmpUlt
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ule")) {
		return icmpUle
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("ugt")) {
		return icmpUgt
	}
	if moxierun.BytesEqual([]byte(w), moxierun.Lit("uge")) {
		return icmpUge
	}
	p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("unsupported comparison predicate: '"), []byte(w), moxierun.Lit("'")}))
	return icmpEq
}

func (p *P) addVal(off int32, n int32) (vid int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).addVal called on nil"))
	}
	m := p.ctx.mod
	_ = m
	if m.nVals >= int32(int32(len(m.vals))) {
		p.fail(moxierun.Lit("value table overflow"))
		return -1
	}
	vid = m.nVals
	m.vals[vid] = Val{off: off, len: n, ty: -1, slot: 0, objSlot: 0, isArg: 0, argIndex: -1}
	m.nVals++
	return vid
}

func (p *P) addBlock(off int32, n int32) (bid int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).addBlock called on nil"))
	}
	m := p.ctx.mod
	_ = m
	if m.nBlocks >= int32(int32(len(m.blocks))) {
		p.fail(moxierun.Lit("block table overflow"))
		return -1
	}
	bid = m.nBlocks
	m.blocks[bid] = Block{off: off, len: n, first: -1, n: 0, id: bid, label: -1}
	m.nBlocks++
	p.ctx.blocks++
	return bid
}

func (p *P) parseDefine() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseDefine called on nil"))
	}
	m := p.ctx.mod
	_ = m
	p.ctx.funcs++
	p.ctx.vt.clear()
	if m.nFuncs >= int32(int32(len(m.funcs))) {
		p.fail(moxierun.Lit("function table overflow"))
		return
	}
	fi := m.nFuncs
	_ = fi
	m.nFuncs++
	m.funcs[fi] = Func{firstVal: -1, firstBlk: -1, firstIns: -1}
	p.curFunc = fi
	p.advance()
	for p.ok && p.tok.kind == kWord && !p.isTypeStart() {
		if !p.defineModifier() {
			p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("unsupported word in define header: '"), []byte(p.tokText()), moxierun.Lit("'")}))
			return
		}
		p.advance()
	}
	retTy := p.parseType()
	_ = retTy
	if !p.ok {
		return
	}
	m.funcs[fi].retTy = retTy
	if p.tok.kind != kGlobal {
		p.fail(moxierun.Lit("expected a function symbol"))
		return
	}
	m.funcs[fi].nameOff = p.tok.off
	m.funcs[fi].nameLen = p.tok.len
	sidx := m.addSym(symFunc, fi, 0)
	_ = sidx
	if sidx >= 0 {
		m.syms.set(p.lx.src, p.tok.off, p.tok.len, sidx)
	}
	p.advance()
	p.expectPunct('(')
	m.funcs[fi].firstVal = m.nVals
	argIndex := int32(0)
	_ = argIndex
	if !p.atPunct(')') {
		for p.ok {
			aty := p.parseType()
			_ = aty
			if !p.ok {
				return
			}
			for p.ok && p.tok.kind == kWord && p.paramAttr() {
				p.advance()
				if p.atPunct('(') {
					p.skipBalanced('(', ')')
				}
			}
			vid := p.addVal(-1, 0)
			_ = vid
			if !p.ok {
				return
			}
			if p.tok.kind == kLocal {
				m.vals[vid].off = p.tok.off
				m.vals[vid].len = p.tok.len
				p.advance()
			}
			m.vals[vid].ty = aty
			m.vals[vid].isArg = 1
			m.vals[vid].argIndex = argIndex
			argIndex++
			if m.vals[vid].off >= 0 {
				p.ctx.vt.set(p.lx.src, m.vals[vid].off, m.vals[vid].len, vid)
			}
			if p.atPunct(',') {
				p.advance()
				continue
			}
			p.expectPunct(')')
			break
		}
	} else {
		p.advance()
	}
	for p.ok && p.tok.kind != kEOF && p.tok.kind != kNL && !p.atPunct('{') {
		p.advance()
	}
	if !p.atPunct('{') {
		p.fail(moxierun.Lit("expected '{' to open the function body"))
		return
	}
	p.advance()
	m.funcs[fi].firstBlk = m.nBlocks
	m.funcs[fi].firstIns = m.nInstrs

	bodyStart := p.lx.pos
	_ = bodyStart
	saveLine := p.lx.line
	_ = saveLine
	if !p.prescanBody(bodyStart) {
		return
	}
	p.lx.pos = bodyStart
	p.lx.line = saveLine
	p.ctx.curFrame = 0
	p.openBlk = -1
	m.funcs[fi].hasBody = 1
	for p.ok {
		if p.tok.kind == kEOF {
			p.fail(moxierun.Lit("unterminated function body"))
			break
		}
		if p.tok.kind == kNL {
			p.advance()
			continue
		}
		if p.atPunct('}') {
			p.closeBlock()
			p.advance()
			break
		}
		p.parseBodyLine()
	}
	m.funcs[fi].nVal = m.nVals - m.funcs[fi].firstVal
	m.funcs[fi].nBlk = m.nBlocks - m.funcs[fi].firstBlk
	m.funcs[fi].nIns = m.nInstrs - m.funcs[fi].firstIns
	if p.ctx.curFrame > p.ctx.frame {
		p.ctx.frame = p.ctx.curFrame
	}
}

func (p *P) closeBlock() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).closeBlock called on nil"))
	}
	m := p.ctx.mod
	_ = m
	if p.openBlk >= 0 {
		m.blocks[p.openBlk].n = m.nInstrs - m.blocks[p.openBlk].first
		p.openBlk = -1
	}
}

func (p *P) prescanBody(start int32) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).prescanBody called on nil"))
	}
	sc := Lexer{src: p.lx.src, n: int32(int32(len(p.lx.src))), pos: start, line: p.lx.line}
	_ = sc
	depth := int32(0)
	_ = depth
	lineStart := true
	_ = lineStart
	prev := sc.next()
	_ = prev
	lineStart = true
	for {
		if prev.kind == kEOF {
			break
		}
		if prev.kind == kNL {
			lineStart = true
			prev = sc.next()
			continue
		}
		cur := prev
		_ = cur
		prev = sc.next()
		if cur.kind == kPunct {
			if cur.ch == '{' {
				depth++
			} else if cur.ch == '}' {
				if depth == 0 {
					break
				}
				depth--
			}
			lineStart = false
			continue
		}
		if lineStart && cur.kind == kWord && prev.kind == kPunct && prev.ch == ':' {
			bid := p.addBlock(cur.off, cur.len)
			_ = bid
			if !p.ok {
				return false
			}
			p.ctx.vt.set(sc.src, cur.off, cur.len, -(bid + 1))
			lineStart = false
			continue
		}
		if lineStart && cur.kind == kLocal && prev.kind == kPunct && prev.ch == '=' {
			if _, found := p.ctx.vt.get(sc.src, cur.off, cur.len); !found {
				vid := p.addVal(cur.off, cur.len)
				_ = vid
				if !p.ok {
					return false
				}
				p.ctx.vt.set(sc.src, cur.off, cur.len, vid)
			}
			lineStart = false
			continue
		}
		lineStart = false
	}
	return true
}

func (p *P) parseBodyLine() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseBodyLine called on nil"))
	}
	if p.tok.kind == kWord {
		savePos := p.lx.pos
		_ = savePos
		saveTok := p.tok
		_ = saveTok
		saveLine := p.lx.line
		_ = saveLine
		p.advance()
		isLabel := p.atPunct(':')
		_ = isLabel
		p.lx.pos = savePos
		p.tok = saveTok
		p.lx.line = saveLine
		if isLabel {
			off := p.tok.off
			_ = off
			ln := p.tok.len
			_ = ln
			p.advance()
			p.advance()
			id, found := p.ctx.vt.get(p.lx.src, off, ln)
			_ = id
			_ = found
			if !found || id >= 0 {
				p.fail(moxierun.Lit("undefined label"))
				return
			}
			p.closeBlock()
			bid := -(id + 1)
			_ = bid
			p.ctx.mod.blocks[bid].first = p.ctx.mod.nInstrs
			p.openBlk = bid
			p.skipLine()
			return
		}
	}
	p.parseInstr()
}

func (p *P) defineModifier() (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).defineModifier called on nil"))
	}

	if p.atWord(moxierun.Lit("private")) || p.atWord(moxierun.Lit("internal")) {
		if p.curFunc >= 0 && p.curFunc < p.ctx.mod.nFuncs {
			p.ctx.mod.funcs[p.curFunc].linkage = 1
		}
		return true
	}
	if p.atWord(moxierun.Lit("linkonce")) || p.atWord(moxierun.Lit("linkonce_odr")) || p.atWord(moxierun.Lit("weak")) || p.atWord(moxierun.Lit("weak_odr")) || p.atWord(moxierun.Lit("common")) {
		if p.curFunc >= 0 && p.curFunc < p.ctx.mod.nFuncs {
			p.ctx.mod.funcs[p.curFunc].linkage = 2
		}
		return true
	}
	if p.atWord(moxierun.Lit("hidden")) {
		if p.curFunc >= 0 && p.curFunc < p.ctx.mod.nFuncs {
			p.ctx.mod.funcs[p.curFunc].hidden = 1
		}
		return true
	}
	mods := [][]byte{moxierun.Lit("protected"), moxierun.Lit("default"), moxierun.Lit("external"), moxierun.Lit("available_externally"), moxierun.Lit("dso_local"), moxierun.Lit("dso_preemptable"), moxierun.Lit("unnamed_addr"), moxierun.Lit("local_unnamed_addr"), moxierun.Lit("ccc"), moxierun.Lit("fastcc"), moxierun.Lit("coldcc"), moxierun.Lit("noundef"), moxierun.Lit("zeroext"), moxierun.Lit("signext"), moxierun.Lit("noalias"), moxierun.Lit("nonnull")}
	_ = mods
	for i := int32(0); i < int32(int32(len(mods))); i++ {
		if p.atWord([]byte(mods[i])) {
			return true
		}
	}
	return false
}

func (p *P) paramAttr() (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).paramAttr called on nil"))
	}
	attrs := [][]byte{moxierun.Lit("noundef"), moxierun.Lit("zeroext"), moxierun.Lit("signext"), moxierun.Lit("noalias"), moxierun.Lit("nonnull"), moxierun.Lit("readonly"), moxierun.Lit("writeonly"), moxierun.Lit("readnone"), moxierun.Lit("nocapture"), moxierun.Lit("captures"), moxierun.Lit("willreturn"), moxierun.Lit("nounwind"), moxierun.Lit("nofree"), moxierun.Lit("align"), moxierun.Lit("dereferenceable"), moxierun.Lit("byval"), moxierun.Lit("sret"), moxierun.Lit("immarg"), moxierun.Lit("inreg")}
	_ = attrs
	for i := int32(0); i < int32(int32(len(attrs))); i++ {
		if p.atWord([]byte(attrs[i])) {
			return true
		}
	}
	return false
}

func (p *P) parseDeclare() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseDeclare called on nil"))
	}
	m := p.ctx.mod
	_ = m
	p.ctx.declares++
	p.advance()
	weak := int32(0)
	_ = weak
	for p.ok && p.tok.kind != kEOF && p.tok.kind != kNL {
		if p.tok.kind == kWord {
			if p.atWord(moxierun.Lit("extern_weak")) {
				weak = 1
			}
			if p.atWord(moxierun.Lit("global")) || p.atWord(moxierun.Lit("constant")) {
				break
			}
			p.advance()
			continue
		}
		if p.tok.kind == kGlobal {
			sidx := m.addSym(symUndef, -1, weak)
			_ = sidx
			if sidx >= 0 {
				m.syms.set(p.lx.src, p.tok.off, p.tok.len, sidx)
			}
			break
		}
		p.advance()
	}
	p.skipLine()
}

func (p *P) parseTypeDef() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseTypeDef called on nil"))
	}
	off := p.tok.off
	_ = off
	ln := p.tok.len
	_ = ln
	p.advance()
	p.expectPunct('=')
	if !p.atWord(moxierun.Lit("type")) {
		p.fail(moxierun.Lit("expected 'type' after a module-level %name"))
		return
	}
	p.advance()
	bid := p.parseType()
	_ = bid
	if !p.ok {
		return
	}
	tt := p.ctx.tt
	_ = tt
	for i := int32(0); i < tt.nNamed; i++ {
		if tt.nameLen[i] == ln && spanEqSpan(p.lx.src, tt.nameOff[i], tt.nameLen[i], off, ln) {
			tt.bodyTy[i] = bid
			tt.state[i] = 2
			break
		}
	}
	p.skipLine()
}

func (p *P) parseTarget() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseTarget called on nil"))
	}
	p.advance()
	if p.ok && p.atWord(moxierun.Lit("triple")) {
		p.advance()
		if p.atPunct('=') {
			p.advance()
		}
		if p.ok && p.tok.kind == kStr {
			if p.ctx.codegen && !spanEq(p.lx.src, p.tok.off, p.tok.len, moxierun.Lit("x86_64-unknown-linux-musleabihf")) {
				p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("unsupported target triple: '"), []byte(p.tokText()), moxierun.Lit("'")}))
				return
			}
			p.advance()
		}
	}
	p.skipLine()
}

func (p *P) parseGlobal() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*P).parseGlobal called on nil"))
	}
	m := p.ctx.mod
	_ = m
	p.ctx.globals++
	if m.nGlobals >= int32(int32(len(m.globals))) {
		p.fail(moxierun.Lit("global table overflow"))
		return
	}
	gi := m.nGlobals
	_ = gi
	m.nGlobals++
	g := Global{}
	_ = g
	g.nameOff = p.tok.off
	g.nameLen = p.tok.len
	g.ty = p.ctx.tt.voidID
	g.kind = gkZero
	g.sec = gsRodata
	g.local = 0
	g.hidden = 0
	g.tls = 0
	g.weak = 0
	g.align = 1
	g.initOff = -1
	g.initLen = 0
	p.advance()
	p.expectPunct('=')
	constant := int32(0)
	_ = constant
	external := int32(0)
	_ = external
	seen := int32(0)
	_ = seen
	for p.ok && seen < 16 {
		if p.atWord(moxierun.Lit("global")) || p.atWord(moxierun.Lit("constant")) || p.atWord(moxierun.Lit("alias")) {
			if p.atWord(moxierun.Lit("constant")) {
				constant = 1
			}
			if p.atWord(moxierun.Lit("alias")) {
				p.advance()
				p.parseType()
				p.expectPunct(',')
				if p.tok.kind != kLocal && p.tok.kind != kWord {
					p.fail(moxierun.Lit("expected an alias target"))
					return
				}
				tgtTy := p.parseType()
				_ = tgtTy
				_ = tgtTy
				if p.tok.kind != kGlobal {
					p.fail(moxierun.Lit("alias target is not a global"))
					return
				}
				g.kind = gkAlias
				g.aliasOff = p.tok.off
				g.aliasLen = p.tok.len
				g.sec = gsRodata
				g.ty = p.ctx.tt.voidID
				m.globals[gi] = g
				sidx2 := m.addSym(symGlobal, gi, 0)
				_ = sidx2
				if sidx2 >= 0 {
					m.syms.set(p.lx.src, g.nameOff, g.nameLen, sidx2)
				}
				p.skipLine()
				return
			}
			p.advance()
			break
		}
		if p.atWord(moxierun.Lit("private")) || p.atWord(moxierun.Lit("internal")) {
			g.local = 1
		}
		if p.atWord(moxierun.Lit("external")) || p.atWord(moxierun.Lit("available_externally")) || p.atWord(moxierun.Lit("extern_weak")) {
			external = 1
		}
		if p.atWord(moxierun.Lit("appending")) {

			g.weak = 1
		}
		if p.atWord(moxierun.Lit("hidden")) {
			g.hidden = 1
		}
		if p.atWord(moxierun.Lit("linkonce_odr")) || p.atWord(moxierun.Lit("linkonce")) || p.atWord(moxierun.Lit("weak")) || p.atWord(moxierun.Lit("common")) {
			g.weak = 1
		}
		if p.atWord(moxierun.Lit("thread_local")) {
			g.tls = 1
			p.advance()
			if p.atPunct('(') {
				p.skipBalanced('(', ')')
			}
			seen++
			continue
		}
		if p.tok.kind == kNL || p.tok.kind == kEOF {
			break
		}
		p.advance()
		seen++
	}
	if !p.ok {
		return
	}
	ty := p.parseType()
	_ = ty
	if !p.ok {
		return
	}
	g.ty = ty
	g.align = p.ctx.tt.align(ty)
	if external == 1 {

		m.nGlobals--
		usidx := m.addSym(symUndef, -1, g.weak)
		_ = usidx
		if usidx >= 0 {

			m.symRecs[usidx].tls = g.tls
			m.syms.set(p.lx.src, g.nameOff, g.nameLen, usidx)
		}
		p.skipLine()
		return
	}
	sec := gsData
	_ = sec
	if constant == 1 {
		sec = gsRodata
	}
	if g.tls == 1 {
		sec = gsTdata
	}
	if p.atWord(moxierun.Lit("zeroinitializer")) {
		g.kind = gkZero
		if constant != 1 {
			if g.tls == 1 {
				sec = gsTbss
			} else {
				sec = gsBss
			}
		}
		p.advance()
	} else if p.atWord(moxierun.Lit("c")) || p.tok.kind == kStr {
		if p.atWord(moxierun.Lit("c")) {
			p.advance()
		}
		if p.tok.kind != kStr {
			p.fail(moxierun.Lit("expected a string literal initialiser"))
			return
		}
		g.kind = gkBytes
		g.initOff = p.tok.off
		g.initLen = p.tok.len
		p.advance()
	} else if p.atWord(moxierun.Lit("null")) || p.atWord(moxierun.Lit("undef")) || p.atWord(moxierun.Lit("poison")) {
		g.kind = gkZero
		p.advance()
	} else {
		g.kind = gkAgg
		start := p.tok.off
		_ = start
		lastEnd := start
		_ = lastEnd
		for p.ok && p.tok.kind != kNL && p.tok.kind != kEOF {
			if p.tok.kind == kPunct {
				lastEnd = p.tok.off + 1
			} else {
				if p.tok.off >= 0 {
					lastEnd = p.tok.off + p.tok.len
				}
			}
			p.advance()
		}
		g.initOff = start
		g.initLen = lastEnd - start
	}
	g.sec = sec
	m.globals[gi] = g
	sidx := m.addSym(symGlobal, gi, 0)
	_ = sidx
	if sidx >= 0 {
		m.syms.set(p.lx.src, g.nameOff, g.nameLen, sidx)
	}
	p.skipLine()
}

func parseModule(p *P) {
	p.advance()
	for p.ok && p.tok.kind != kEOF {
		if p.tok.kind == kNL {
			p.advance()
			continue
		}
		if p.atPunct('}') {
			p.fail(moxierun.Lit("unbalanced '}'"))
			return
		}
		if p.atWord(moxierun.Lit("target")) {
			p.parseTarget()
		} else if p.atWord(moxierun.Lit("define")) {
			p.parseDefine()
		} else if p.atWord(moxierun.Lit("declare")) {
			p.parseDeclare()
		} else if p.atWord(moxierun.Lit("attributes")) || p.atWord(moxierun.Lit("source_filename")) || p.atWord(moxierun.Lit("module")) {
			p.skipLine()
		} else if p.tok.kind == kLocal {
			p.parseTypeDef()
		} else if p.tok.kind == kGlobal {
			p.parseGlobal()
		} else {
			p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("unsupported top-level construct: '"), []byte(p.tokText()), moxierun.Lit("'")}))
			return
		}
		runtime.SovDrainCompactions(4)
	}

	for i := int32(0); i < p.ctx.tt.nNamed && p.ok; i++ {
		if p.ctx.tt.state[i] == 0 {
			bid, emsg, sok := typeAt(p.ctx, p.lx.src, p.ctx.tt.bodyOff[i], 1)
			_ = bid
			_ = emsg
			_ = sok
			if !sok {
				p.fail(moxierun.ConcatN([][]byte{moxierun.Lit("in type %"), []byte(spanText(p.lx.src, p.ctx.tt.nameOff[i], p.ctx.tt.nameLen[i])), moxierun.Lit(": "), []byte(emsg)}))
				return
			}
			p.ctx.tt.bodyTy[i] = bid
			p.ctx.tt.state[i] = 2
		}
	}
}

func countTypeDefs(src []byte, n int32) (count int32) {
	pos := int32(0)
	_ = pos
	for pos < n {
		le := lineEnd(src, n, pos)
		_ = le
		q := skipBlank(src, pos, le)
		_ = q
		if q < le && src[q] == '%' && typeDefAt(src, q, le) {
			count++
		}
		pos = skipNL(src, n, le)
	}
	return count
}

func collectTypeDefs(src []byte, n int32, c *Ctx) {
	pos := int32(0)
	_ = pos
	for pos < n && c.tt.nNamed < int32(int32(len(c.tt.nameOff))) {
		le := lineEnd(src, n, pos)
		_ = le
		q := skipBlank(src, pos, le)
		_ = q
		if q < le && src[q] == '%' && typeDefAt(src, q, le) {
			nameStart := q + 1
			_ = nameStart
			nameEnd := nameStart
			_ = nameEnd
			for nameEnd < le && isNameChar(src[nameEnd]) {
				nameEnd++
			}
			c.tt.nameOff[c.tt.nNamed] = nameStart
			c.tt.nameLen[c.tt.nNamed] = nameEnd - nameStart
			c.tt.bodyOff[c.tt.nNamed] = typeBodyOffset(src, nameEnd, le)
			c.tt.state[c.tt.nNamed] = 0
			c.tt.bodyTy[c.tt.nNamed] = -1
			c.tt.nNamed++
		}
		pos = skipNL(src, n, le)
	}
}

func countDefines(src []byte, n int32) (count int32) {
	pos := int32(0)
	_ = pos
	for pos < n {
		le := lineEnd(src, n, pos)
		_ = le
		q := skipBlank(src, pos, le)
		_ = q
		if q < le && src[q] == 'd' && wordAt(src, q, le, moxierun.Lit("define")) {
			count++
		}
		pos = skipNL(src, n, le)
	}
	return count
}

func countInstrLines(src []byte, n int32) (count int32) {
	pos := int32(0)
	_ = pos
	for pos < n {
		le := lineEnd(src, n, pos)
		_ = le
		q := skipBlank(src, pos, le)
		_ = q
		if q < le && (src[q] == '%' || src[q] == 'r' || src[q] == 'b' || src[q] == 's' || src[q] == 'c' || src[q] == 'u' || src[q] == 'a' || src[q] == 'i' || src[q] == 'p' || src[q] == 'g' || src[q] == 'l') {
			count++
		}
		pos = skipNL(src, n, le)
	}
	return
}

func countGlobals(src []byte, n int32) (count int32) {
	pos := int32(0)
	_ = pos
	for pos < n {
		le := lineEnd(src, n, pos)
		_ = le
		q := skipBlank(src, pos, le)
		_ = q
		if q < le && src[q] == '@' {
			i := q + 1
			_ = i
			if i < le && src[i] == '"' {
				i++
				for i < le && src[i] != '"' {
					if src[i] == '\\' && i+1 < le {
						i += 2
						continue
					}
					i++
				}
				if i < le {
					i++
				}
			}
			for i < le && isNameChar(src[i]) {
				i++
			}
			for i < le && (src[i] == ' ' || src[i] == '\t') {
				i++
			}
			if i < le && src[i] == '=' {
				count++
			}
		}
		pos = skipNL(src, n, le)
	}
	return
}

func countLabels(src []byte, n int32) (count int32) {
	pos := int32(0)
	_ = pos
	for pos < n {
		le := lineEnd(src, n, pos)
		_ = le
		q := skipBlank(src, pos, le)
		_ = q
		if q < le && isWordStart(src[q]) {
			i := q
			_ = i
			for i < le && isWordChar(src[i]) {
				i++
			}
			if i < le && src[i] == ':' {
				count++
			}
		}
		pos = skipNL(src, n, le)
	}
	return
}

func typeDefAt(src []byte, q int32, le int32) (ok bool) {
	i := q + 1
	_ = i
	for i < le && isNameChar(src[i]) {
		i++
	}
	for i < le && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	if i >= le || src[i] != '=' {
		return false
	}
	i++
	for i < le && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	return wordAt(src, i, le, moxierun.Lit("type"))
}

func typeBodyOffset(src []byte, i int32, le int32) (off int32) {
	for i < le {
		if src[i] == 't' && wordAt(src, i, le, moxierun.Lit("type")) {
			i += 4
			for i < le && (src[i] == ' ' || src[i] == '\t') {
				i++
			}
			return i
		}
		i++
	}
	return le
}

func wordAt(src []byte, i int32, le int32, w []byte) (ok bool) {
	if i+int32(int32(len(w))) > le {
		return false
	}
	return spanEq(src, i, int32(int32(len(w))), []byte(w))
}

func lineEnd(src []byte, n int32, pos int32) (e int32) {
	for pos < n && src[pos] != '\n' {
		pos++
	}
	return pos
}

func skipNL(src []byte, n int32, pos int32) (r int32) {
	if pos < n && src[pos] == '\n' {
		return pos + 1
	}
	return pos
}

func skipBlank(src []byte, pos int32, le int32) (r int32) {
	for pos < le && (src[pos] == ' ' || src[pos] == '\t' || src[pos] == '\r') {
		pos++
	}
	return pos
}

//mxtogo:generated stringer
func (v Tok) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Lexer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Ctx) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v P) String() string {
	return string(moxierun.Render(v))
}
