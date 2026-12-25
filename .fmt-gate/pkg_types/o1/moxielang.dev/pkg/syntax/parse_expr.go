package syntax

import (
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
	"unsafe"
)

func (p *Parser) expr() (ex Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).expr called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("expr")))
	}
	return p.binaryExpr(Expr{}, 0)
}

func (p *Parser) binaryExpr(x Expr, prec int32) (ex Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).binaryExpr called on nil"))
	}

	if x.IsNil() {
		x = p.unaryExpr()
	}
	for (p.Tok == token.OperatorType || p.Tok == token.Star) && p.Prec > prec {
		t := (*Operation)(p.nodeAlloc(unsafe.Sizeof(Operation{})))
		_ = t
		t.pos = p.pos()
		t.Op = p.Op
		tprec := p.Prec
		_ = tprec
		p.Next()
		t.X = x
		t.Y = p.binaryExpr(Expr{}, tprec)
		x = exprOf(unsafe.Pointer(t), ExprOperation)
	}
	return x
}

func (p *Parser) unaryExpr() (ex Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).unaryExpr called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("unaryExpr")))
	}
	switch p.Tok {
	case token.OperatorType, token.Star:
		switch p.Op {
		case token.Mul, token.Add, token.Sub, token.Not, token.Xor, token.Tilde:
			x := (*Operation)(p.nodeAlloc(unsafe.Sizeof(Operation{})))
			x.pos = p.pos()
			x.Op = p.Op
			p.Next()
			x.X = p.unaryExpr()
			return exprOf(unsafe.Pointer(x), ExprOperation)
		case token.And:
			x := (*Operation)(p.nodeAlloc(unsafe.Sizeof(Operation{})))
			x.pos = p.pos()
			x.Op = token.And
			p.Next()

			x.X = Unparen(p.unaryExpr())
			return exprOf(unsafe.Pointer(x), ExprOperation)
		}
	case token.Arrow:

		pos := p.pos()
		p.Next()

		x := p.unaryExpr()

		if _, ok := AsChanType(x); ok {

			dir := SendOnly
			_ = dir
			t := x
			_ = t
			for dir == SendOnly {
				c, ok2 := AsChanType(t)
				_ = c
				_ = ok2
				if !ok2 {
					break
				}
				dir = c.Dir
				if dir == RecvOnly {

					p.syntaxError(moxierun.Lit("unexpected <-, expected chan"))

				}
				c.Dir = RecvOnly
				t = c.Elem
			}
			if dir == SendOnly {

				p.syntaxError(moxierun.ConcatN([][]byte{moxierun.Lit("unexpected "), []byte(ExprKindName(t.KindOf())), moxierun.Lit(", expected chan")}))

			}
			return x
		}

		o := (*Operation)(p.nodeAlloc(unsafe.Sizeof(Operation{})))
		o.pos = pos
		o.Op = token.Recv
		o.X = x
		return exprOf(unsafe.Pointer(o), ExprOperation)
	}

	return p.pexpr(Expr{}, true)
}

func (p *Parser) callStmt() (c *CallStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).callStmt called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("callStmt")))
	}
	s := (*CallStmt)(p.nodeAlloc(unsafe.Sizeof(CallStmt{})))
	_ = s
	s.pos = p.pos()
	s.Tok = p.Tok
	p.Next()
	x := p.pexpr(Expr{}, p.Tok == token.Lparen)
	_ = x
	if t := Unparen(x); t != x {
		p.errorAt(x.Pos(), moxierun.ConcatN([][]byte{moxierun.Lit("expression in "), []byte(s.Tok.String()), moxierun.Lit(" must not be parenthesized")}))

		x = t
	}
	s.Call = x
	return s
}

func (p *Parser) operand(keep_parens bool) (ex Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).operand called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Concat(moxierun.Lit("operand "), []byte(p.Tok.String()))))
	}
	switch p.Tok {
	case token.NameType:
		return exprOf(unsafe.Pointer(p.name()), ExprName)
	case token.Iota:

		if p.enumDepth != 0 {
			p.enumIota = true
		}
		n := p.NewName(p.pos(), moxierun.Lit("iota"))
		p.Next()
		return exprOf(unsafe.Pointer(n), ExprName)
	case token.Literal:
		return exprOf(unsafe.Pointer(p.oliteral()), ExprBasicLit)
	case token.Lparen:
		pos := p.pos()
		p.Next()
		p.Xnest++
		x := p.expr()
		p.Xnest--
		p.want(token.Rparen)

		if p.Tok == token.Lbrace {
			keep_parens = true
		}

		if keep_parens {
			px := (*ParenExpr)(p.nodeAlloc(unsafe.Sizeof(ParenExpr{})))
			_ = px
			px.pos = pos
			px.X = x
			x = exprOf(unsafe.Pointer(px), ExprParen)
		}
		return x
	case token.Func:
		pos := p.pos()
		p.Next()
		_, ftyp := p.funcType(moxierun.Lit("function type"))
		if p.Tok == token.Lbrace {
			p.Xnest++
			f := (*FuncLit)(p.nodeAlloc(unsafe.Sizeof(FuncLit{})))
			_ = f
			f.pos = pos
			f.Type = ftyp
			f.Body = p.funcBody()
			p.Xnest--
			return exprOf(unsafe.Pointer(f), ExprFuncLit)
		}
		return exprOf(unsafe.Pointer(ftyp), ExprFuncType)
	case token.Lbrack, token.Chan, token.Map, token.Struct, token.Interface:
		return p.type_()
	default:
		x := p.badExpr()
		p.syntaxError(moxierun.Lit("expected expression"))
		p.advance(token.Rparen, token.Rbrack, token.Rbrace)
		return exprOf(unsafe.Pointer(x), ExprBad)
	}
	panic("moxie: unreachable")

}

func (p *Parser) pexpr(x Expr, keep_parens bool) (ex Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).pexpr called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("pexpr")))
	}
	if x.IsNil() {
		x = p.operand(keep_parens)
	}
loop:
	for {
		pos := p.pos()
		_ = pos
		switch p.Tok {
		case token.Dot:
			p.Next()
			switch p.Tok {
			case token.NameType:

				t := (*SelectorExpr)(p.nodeAlloc(unsafe.Sizeof(SelectorExpr{})))
				t.pos = x.Pos()
				t.X = x
				t.Sel = p.name()
				x = exprOf(unsafe.Pointer(t), ExprSelector)
			case token.Lparen:
				p.Next()
				if p.got(token.TypeType) {
					t := (*TypeSwitchGuard)(p.nodeAlloc(unsafe.Sizeof(TypeSwitchGuard{})))
					_ = t

					t.pos = x.Pos()
					t.X = x
					x = exprOf(unsafe.Pointer(t), ExprTypeSwitchGuard)
				} else {
					t := (*AssertExpr)(p.nodeAlloc(unsafe.Sizeof(AssertExpr{})))
					_ = t
					t.pos = x.Pos()
					t.X = x
					t.Type = p.type_()
					x = exprOf(unsafe.Pointer(t), ExprAssert)
				}
				p.want(token.Rparen)
			default:
				p.syntaxError(moxierun.Lit("expected name or ("))
				p.advance(token.Semi, token.Rparen)
			}
		case token.Lbrack:
			p.Next()
			var i Expr
			if p.Tok != token.Colon {
				var comma bool
				_ = comma
				if p.Tok == token.Rbrack {

					p.syntaxError(moxierun.Lit("expected operand"))
					i = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
				} else {
					i, comma = p.typeList(false)
				}
				if comma || p.Tok == token.Rbrack {
					p.want(token.Rbrack)

					ie := (*IndexExpr)(p.nodeAlloc(unsafe.Sizeof(IndexExpr{})))
					_ = ie
					ie.pos = x.Pos()
					ie.X = x
					ie.Index = i
					x = exprOf(unsafe.Pointer(ie), ExprIndex)
					break
				}
			}

			if !p.got(token.Colon) {
				p.syntaxError(moxierun.Lit("expected comma, : or ]"))
				p.advance(token.Comma, token.Colon, token.Rbrack)
			}
			p.Xnest++
			t := (*SliceExpr)(p.nodeAlloc(unsafe.Sizeof(SliceExpr{})))
			t.pos = x.Pos()
			t.X = x

			t.Index = p.newExprs(3)
			t.Index[0] = i
			if p.Tok != token.Colon && p.Tok != token.Rbrack {

				t.Index[1] = p.expr()
			}
			if p.Tok == token.Colon {
				t.Full = true

				if t.Index[1].IsNil() {
					p.error(moxierun.Lit("middle index required in 3-index slice"))
					t.Index[1] = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
				}
				p.Next()
				if p.Tok != token.Rbrack {

					t.Index[2] = p.expr()
				} else {
					p.error(moxierun.Lit("final index required in 3-index slice"))
					t.Index[2] = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
				}
			}
			p.Xnest--
			p.want(token.Rbrack)
			x = exprOf(unsafe.Pointer(t), ExprSlice)
		case token.Lparen:
			t := (*CallExpr)(p.nodeAlloc(unsafe.Sizeof(CallExpr{})))
			t.pos = x.Pos()
			p.Next()
			t.Fun = x
			t.ArgList, t.HasDots = p.argList()
			x = exprOf(unsafe.Pointer(t), ExprCall)
		case token.Lbrace:

			t := Unparen(x)

			complit_ok := false
			switch t.KindOf() {
			case ExprName, ExprSelector:
				if p.Xnest >= 0 {

					complit_ok = true
				}
			case ExprIndex:
				if p.Xnest >= 0 && !isValue(t) {

					complit_ok = true
				}
			case ExprArrayType, ExprSliceType, ExprStructType, ExprMapType, ExprChanType:

				complit_ok = true
			}
			if !complit_ok {
				break loop
			}

			if _, parenthesized := AsParenExpr(x); parenthesized {
				p.syntaxError(moxierun.Lit("cannot parenthesize type in composite literal"))

			}
			n := p.complitexpr()
			n.Type = x
			if !n.Alloc && x.KindOf() == ExprChanType {

				if int32(int32(len(n.ElemList))) > 1 || n.NKeys != 0 {
					p.syntaxError(moxierun.Lit("a channel literal takes at most one depth"))
				}
				if int32(int32(len(n.ElemList))) == 1 {
					n.AllocLen = n.ElemList[0]
				} else {
					n.AllocLen = p.intLit(n.pos, moxierun.Lit("1"))
				}
				n.Alloc = true
			}
			if n.Alloc {

				x = p.sliceAllocCall(n)
				continue
			}
			x = exprOf(unsafe.Pointer(n), ExprCompositeLit)
		default:
			break loop
		}
	}
	return x
}

func isValue(x Expr) (ok bool) {
	switch x.KindOf() {
	case ExprBasicLit, ExprCompositeLit, ExprFuncLit, ExprSlice, ExprAssert, ExprTypeSwitchGuard, ExprCall:
		return true
	case ExprOperation:
		v, _ := AsOperation(x)
		return v.Op != token.Mul || !v.Y.IsNil()
	case ExprParen:
		v, _ := AsParenExpr(x)
		return isValue(v.X)
	case ExprIndex:
		v, _ := AsIndexExpr(x)
		return isValue(v.X) || isValue(v.Index)
	}
	return false
}

func (p *Parser) intLit(pos token.Pos, text []byte) (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).intLit called on nil"))
	}
	lit := (*BasicLit)(p.nodeAlloc(unsafe.Sizeof(BasicLit{})))
	_ = lit
	lit.pos = pos
	lit.Value = []byte(text)
	lit.Kind = token.IntLit
	return exprOf(unsafe.Pointer(lit), ExprBasicLit)
}

func (p *Parser) sliceAllocCall(c *CompositeLit) (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).sliceAllocCall called on nil"))
	}
	cx := (*CallExpr)(p.nodeAlloc(unsafe.Sizeof(CallExpr{})))
	_ = cx
	cx.pos = c.pos
	nm := (*Name)(p.nodeAlloc(unsafe.Sizeof(Name{})))
	_ = nm
	nm.pos = c.pos
	nm.Value = moxierun.Lit("__slicealloc")
	cx.Fun = exprOf(unsafe.Pointer(nm), ExprName)
	p.growExprs(&cx.ArgList, c.Type)
	p.growExprs(&cx.ArgList, c.AllocLen)
	if !c.AllocCap.IsNil() {
		p.growExprs(&cx.ArgList, c.AllocCap)
	}
	cx.Alloc = true
	return exprOf(unsafe.Pointer(cx), ExprCall)
}

func (p *Parser) bare_complitexpr() (ex Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).bare_complitexpr called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("bare_complitexpr")))
	}
	if p.Tok == token.Lbrace {

		return exprOf(unsafe.Pointer(p.complitexpr()), ExprCompositeLit)
	}
	return p.expr()
}

func (p *Parser) complitexpr() (c *CompositeLit) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).complitexpr called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("complitexpr")))
	}
	x := (*CompositeLit)(p.nodeAlloc(unsafe.Sizeof(CompositeLit{})))
	_ = x
	x.pos = p.pos()
	p.Xnest++
	p.want(token.Lbrace)
	if p.Tok == token.Colon {

		p.Next()
		x.AllocLen = p.expr()
		if p.Tok == token.Colon {
			p.Next()
			x.AllocCap = p.expr()
		}
		x.Alloc = true
		p.Xnest--
		p.want(token.Rbrace)
		return x
	}

	for p.Tok != token.EOF && p.Tok != token.Rbrace {

		e := p.bare_complitexpr()
		_ = e
		if p.Tok == token.Colon {

			l := (*KeyValueExpr)(p.nodeAlloc(unsafe.Sizeof(KeyValueExpr{})))
			_ = l
			l.pos = p.pos()
			p.Next()
			l.Key = e
			l.Value = p.bare_complitexpr()
			e = exprOf(unsafe.Pointer(l), ExprKeyValue)
			x.NKeys++
		}
		p.growExprs(&x.ElemList, e)
		more, ok := p.listSep(moxierun.Lit("composite literal"), token.Comma, token.Rbrace)
		_ = more
		_ = ok
		if !ok {
			break
		}
		if !more {
			break
		}
	}
	if p.Tok != token.EOF {
		x.Rbrace = p.pos()
		p.want(token.Rbrace)
	}
	p.Xnest--
	return x
}

func (p *Parser) argList() (list []Expr, hasDots bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).argList called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("argList")))
	}
	p.Xnest++

	for p.Tok != token.EOF && p.Tok != token.Rparen && !hasDots {
		p.growExprs(&list, p.expr())
		hasDots = p.got(token.DotDotDot)
		more, ok := p.listSep(moxierun.Lit("argument list"), token.Comma, token.Rparen)
		_ = more
		_ = ok
		if !ok {
			return list, hasDots
		}
		if !more {
			break
		}
	}
	p.Xnest--
	p.want(token.Rparen)
	return list, hasDots
}

func (p *Parser) name() (n *Name) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).name called on nil"))
	}

	if p.Tok == token.NameType {
		n = p.NewName(p.pos(), []byte(p.Lit))
		p.Next()
		return n
	}
	n = p.NewName(p.pos(), moxierun.Lit("_"))
	p.syntaxError(moxierun.Lit("expected name"))
	p.advance()
	return n
}

func (p *Parser) nameList(First *Name) (ns []*Name) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).nameList called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("nameList")))
	}
	if debug && First == nil {
		moxierun.Fatal(moxierun.Lit("first name not provided"))
	}
	var l []*Name
	_ = l
	p.growNames(&l, First)
	for p.got(token.Comma) {
		p.growNames(&l, p.name())
	}
	return l
}

func (p *Parser) qualifiedName(name *Name) (ex Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).qualifiedName called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("qualifiedName")))
	}
	var x Expr
	_ = x
	switch {
	case name != nil:
		x = exprOf(unsafe.Pointer(name), ExprName)
	case p.Tok == token.NameType:
		x = exprOf(unsafe.Pointer(p.name()), ExprName)
	default:
		x = exprOf(unsafe.Pointer(p.NewName(p.pos(), moxierun.Lit("_"))), ExprName)
		p.syntaxError(moxierun.Lit("expected name"))
		p.advance(token.Dot, token.Semi, token.Rbrace)
	}
	if p.Tok == token.Dot {
		s := (*SelectorExpr)(p.nodeAlloc(unsafe.Sizeof(SelectorExpr{})))
		_ = s
		s.pos = p.pos()
		p.Next()
		s.X = x
		s.Sel = p.name()
		x = exprOf(unsafe.Pointer(s), ExprSelector)
	}
	if p.Tok == token.Lbrack {
		x = p.typeInstance(x)
	}
	return x
}

func (p *Parser) exprList() (ex Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).exprList called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("exprList")))
	}
	x := p.expr()
	_ = x
	if p.got(token.Comma) {
		var list []Expr
		_ = list
		p.growExprs(&list, x)
		p.growExprs(&list, p.expr())
		for p.got(token.Comma) {
			p.growExprs(&list, p.expr())
		}
		t := (*ListExpr)(p.nodeAlloc(unsafe.Sizeof(ListExpr{})))
		_ = t
		t.pos = x.Pos()
		t.ElemList = list
		x = exprOf(unsafe.Pointer(t), ExprList)
	}
	return x
}

func (p *Parser) typeList(strict bool) (x Expr, comma bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).typeList called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("typeList")))
	}
	p.Xnest++
	if strict {
		x = p.type_()
	} else {
		x = p.expr()
	}
	if p.got(token.Comma) {
		comma = true
		if t := p.typeOrNil(); !t.IsNil() {
			var list []Expr
			_ = list
			p.growExprs(&list, x)
			p.growExprs(&list, t)
			for p.got(token.Comma) {
				if t = p.typeOrNil(); t.IsNil() {
					break
				}
				p.growExprs(&list, t)
			}
			l := (*ListExpr)(p.nodeAlloc(unsafe.Sizeof(ListExpr{})))
			_ = l
			l.pos = x.Pos()
			l.ElemList = list
			x = exprOf(unsafe.Pointer(l), ExprList)
		}
	}
	p.Xnest--
	return x, comma
}

func Unparen(x Expr) (ex Expr) {
	for {
		p, ok := AsParenExpr(x)
		_ = p
		_ = ok
		if !ok {
			break
		}
		x = p.X
	}
	return x
}

func UnpackListExpr(x Expr) (es []Expr) {
	switch x.KindOf() {
	case ExprNone:
		return nil
	case ExprList:
		v, _ := AsListExpr(x)
		return v.ElemList
	default:
		return []Expr{x}
	}
	panic("moxie: unreachable")
}
