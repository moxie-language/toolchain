package syntax

import (
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
	"unsafe"
)

func (p *Parser) simpleStmt(lhs Expr, keyword token.Token) (ss Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).simpleStmt called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("simpleStmt")))
	}
	if keyword == token.For && p.Tok == token.Range {

		if debug && lhs.p != nil {
			moxierun.Fatal(moxierun.Lit("invalid call of simpleStmt"))
		}
		return stmtOf(unsafe.Pointer(p.newRangeClause(Expr{}, false)), StmtRange)
	}
	if lhs.p == nil {
		lhs = p.exprList()
	}
	if _, ok := AsListExpr(lhs); !ok && p.Tok != token.Assign && p.Tok != token.Define {

		pos := p.pos()
		_ = pos
		switch p.Tok {
		case token.AssignOp:

			op := p.Op
			p.Next()
			return stmtOf(unsafe.Pointer(p.newAssignStmt(pos, op, lhs, p.expr())), StmtAssign)
		case token.IncOp:

			op := p.Op
			p.Next()
			return stmtOf(unsafe.Pointer(p.newAssignStmt(pos, op, lhs, Expr{})), StmtAssign)
		case token.Arrow:

			sc := (*SendStmt)(p.nodeAlloc(unsafe.Sizeof(SendStmt{})))
			sc.pos = pos
			p.Next()
			sc.Chan = lhs
			sc.Value = p.expr()
			return stmtOf(unsafe.Pointer(sc), StmtSend)
		default:

			sc := (*ExprStmt)(p.nodeAlloc(unsafe.Sizeof(ExprStmt{})))
			sc.pos = lhs.Pos()
			sc.X = lhs
			return stmtOf(unsafe.Pointer(sc), StmtExpr)
		}
	}

	switch p.Tok {
	case token.Assign, token.Define:
		pos := p.pos()
		var op token.Operator
		if p.Tok == token.Define {
			op = token.Def
		}
		p.Next()
		if keyword == token.For && p.Tok == token.Range {

			return stmtOf(unsafe.Pointer(p.newRangeClause(lhs, op == token.Def)), StmtRange)
		}

		rhs := p.exprList()
		if x, ok := AsTypeSwitchGuard(rhs); ok && keyword == token.Switch && op == token.Def {
			if lhsName, ok2 := AsName(lhs); ok2 {

				x.Lhs = lhsName
				sc := (*ExprStmt)(p.nodeAlloc(unsafe.Sizeof(ExprStmt{})))
				_ = sc
				sc.pos = x.Pos()
				sc.X = exprOf(unsafe.Pointer(x), ExprTypeSwitchGuard)
				return stmtOf(unsafe.Pointer(sc), StmtExpr)
			}
		}
		if op == token.Def {
			p.checkShortVarDeclLhs(lhs)
		}
		return stmtOf(unsafe.Pointer(p.newAssignStmt(pos, op, lhs, rhs)), StmtAssign)
	default:
		p.syntaxError(moxierun.Lit("expected := or = or comma"))
		p.advance(token.Semi, token.Rbrace)

		if x, ok := AsListExpr(lhs); ok {
			lhs = x.ElemList[0]
		}
		sc := (*ExprStmt)(p.nodeAlloc(unsafe.Sizeof(ExprStmt{})))
		sc.pos = lhs.Pos()
		sc.X = lhs
		return stmtOf(unsafe.Pointer(sc), StmtExpr)
	}
	panic("moxie: unreachable")
}

func (p *Parser) checkShortVarDeclLhs(lhs Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).checkShortVarDeclLhs called on nil"))
	}
	if list, isList := AsListExpr(lhs); isList {
		for _, x := range list.ElemList {
			_ = x
			p.checkShortVarDeclName(x)
		}
		return
	}
	p.checkShortVarDeclName(lhs)
}

func (p *Parser) checkShortVarDeclName(x Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).checkShortVarDeclName called on nil"))
	}
	if x.p == nil {
		return
	}
	if _, isName := AsName(x); isName {
		return
	}
	p.errorAt(x.Pos(), moxierun.ConcatN([][]byte{moxierun.Lit("non-name "), []byte(ExprKindName(x.KindOf())), moxierun.Lit(" on left side of :=")}))
}

func (p *Parser) newRangeClause(lhs Expr, def bool) (r *RangeClause) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).newRangeClause called on nil"))
	}
	r = (*RangeClause)(p.nodeAlloc(unsafe.Sizeof(RangeClause{})))
	r.pos = p.pos()
	p.Next()
	r.Lhs = lhs
	r.Def = def
	r.X = p.expr()
	return r
}

func (p *Parser) newAssignStmt(pos token.Pos, op token.Operator, lhs Expr, rhs Expr) (a *AssignStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).newAssignStmt called on nil"))
	}
	a = (*AssignStmt)(p.nodeAlloc(unsafe.Sizeof(AssignStmt{})))
	a.pos = pos
	a.Op = op
	a.Lhs = lhs
	a.Rhs = rhs
	return a
}

func (p *Parser) labeledStmtOrNil(label *Name) (st Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).labeledStmtOrNil called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("labeledStmt")))
	}
	s := (*LabeledStmt)(p.nodeAlloc(unsafe.Sizeof(LabeledStmt{})))
	_ = s
	s.pos = p.pos()
	s.Label = label
	p.want(token.Colon)
	if p.Tok == token.Rbrace {

		e := (*EmptyStmt)(p.nodeAlloc(unsafe.Sizeof(EmptyStmt{})))
		_ = e
		e.pos = p.pos()
		s.Stmt = stmtOf(unsafe.Pointer(e), StmtEmpty)
		return stmtOf(unsafe.Pointer(s), StmtLabeled)
	}
	s.Stmt = p.stmtOrNil()
	if !s.Stmt.IsNil() {
		return stmtOf(unsafe.Pointer(s), StmtLabeled)
	}

	p.syntaxErrorAt(s.pos, moxierun.Lit("missing statement after label"))

	return Stmt{}
}

func (p *Parser) blockStmt(context []byte) (b *BlockStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).blockStmt called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("blockStmt")))
	}
	s := (*BlockStmt)(p.nodeAlloc(unsafe.Sizeof(BlockStmt{})))
	_ = s
	s.pos = p.pos()
	ncomments := int32(int32(len(p.Comments)))
	_ = ncomments

	if !p.got(token.Lbrace) {
		p.syntaxError(moxierun.Concat(moxierun.Lit("expected { after "), []byte(context)))
		p.advance(token.NameType, token.Rbrace)
		s.Rbrace = p.pos()
		if p.got(token.Rbrace) {
			return s
		}
	}
	s.List = p.stmtList()
	s.Rbrace = p.pos()
	p.want(token.Rbrace)
	s.HasComment = int32(int32(len(p.Comments))) > ncomments
	return s
}

func (p *Parser) declStmt(kind int32) (d *DeclStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).declStmt called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("declStmt")))
	}
	s := (*DeclStmt)(p.nodeAlloc(unsafe.Sizeof(DeclStmt{})))
	_ = s
	s.pos = p.pos()
	p.Next()
	s.DeclList = p.appendGroup(nil, kind)
	return s
}

func (p *Parser) forStmt() (st Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).forStmt called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("forStmt")))
	}
	s := (*ForStmt)(p.nodeAlloc(unsafe.Sizeof(ForStmt{})))
	_ = s
	s.pos = p.pos()
	s.Init, s.Cond, s.Post = p.header(token.For)
	s.Body = p.blockStmt(moxierun.Lit("for clause"))
	return stmtOf(unsafe.Pointer(s), StmtFor)
}

func (p *Parser) header(keyword token.Token) (init Stmt, cond Expr, post Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).header called on nil"))
	}
	p.want(keyword)
	if p.Tok == token.Lbrace {
		if keyword == token.If {
			p.syntaxError(moxierun.Lit("missing condition in if statement"))
			cond = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
		}
		return init, cond, post
	}

	outer := p.Xnest
	_ = outer
	p.Xnest = -1
	if p.Tok != token.Semi {

		if p.got(token.Var) {
			p.syntaxError(moxierun.ConcatN([][]byte{moxierun.Lit("var declaration not allowed in "), []byte(keyword.String()), moxierun.Lit(" initializer")}))
		}
		init = p.simpleStmt(Expr{}, keyword)

		if _, ok := AsRangeClause(init); ok {
			p.Xnest = outer
			return init, cond, post
		}
	}
	var condStmt Stmt
	_ = condStmt
	var semi struct {
		pos token.Pos
		lit []byte
	}
	_ = semi

	if p.Tok != token.Lbrace {
		if p.Tok == token.Semi {
			semi.pos = p.pos()
			semi.lit = []byte(p.Lit)
			p.Next()
		} else {

			p.want(token.Lbrace)
			if p.Tok != token.Lbrace {
				p.advance(token.Lbrace, token.Rbrace)
			}
		}
		if keyword == token.For {
			if p.Tok != token.Semi {
				if p.Tok == token.Lbrace {
					p.syntaxError(moxierun.Lit("expected for loop condition"))
					goto done
				}
				condStmt = p.simpleStmt(Expr{}, 0)
			}
			p.want(token.Semi)
			if p.Tok != token.Lbrace {
				post = p.simpleStmt(Expr{}, 0)
				if a, ok := AsAssignStmt(post); ok && a.Op == token.Def {
					p.syntaxErrorAt(a.pos, moxierun.Lit("cannot declare in post statement of for loop"))
				}
			}
		} else if p.Tok != token.Lbrace {
			condStmt = p.simpleStmt(Expr{}, keyword)
		}
	} else {
		condStmt = init
		init = Stmt{}
	}
done:
	switch condStmt.KindOf() {

	case StmtNone:
		if keyword == token.If && semi.pos.IsKnown() {
			if !moxierun.BytesEqual([]byte(semi.lit), moxierun.Lit("semicolon")) {
				p.syntaxErrorAt(semi.pos, moxierun.ConcatN([][]byte{moxierun.Lit("unexpected "), []byte(semi.lit), moxierun.Lit(", expected { after if clause")}))
			} else {
				p.syntaxErrorAt(semi.pos, moxierun.Lit("missing condition in if statement"))
			}
			b := (*BadExpr)(p.nodeAlloc(unsafe.Sizeof(BadExpr{})))
			_ = b
			b.pos = semi.pos
			cond = exprOf(unsafe.Pointer(b), ExprBad)
		}
	case StmtExpr:
		s, _ := AsExprStmt(condStmt)
		cond = s.X
	default:

		var str []byte
		if as, ok := AsAssignStmt(condStmt); ok && as.Op == 0 {

			str = moxierun.ConcatN([][]byte{moxierun.Lit("assignment "), []byte(emphasize(as.Lhs)), moxierun.Lit(" = "), []byte(emphasize(as.Rhs))})
		} else {
			str = []byte(StmtKindName(condStmt.KindOf()))
		}
		p.syntaxErrorAt(condStmt.Pos(), moxierun.ConcatN([][]byte{moxierun.Lit("cannot use "), []byte(str), moxierun.Lit(" as value")}))
	}
	p.Xnest = outer
	return init, cond, post
}

func emphasize(x Expr) (s []byte) {
	s = []byte(ExprKindName(x.KindOf()))
	if op, _ := AsOperation(x); op != nil && op.Y.p != nil {

		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("("), []byte(s), moxierun.Lit(")")}))
	}
	return []byte(s)
}

func (p *Parser) ifStmt() (i *IfStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).ifStmt called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("ifStmt")))
	}
	s := (*IfStmt)(p.nodeAlloc(unsafe.Sizeof(IfStmt{})))
	_ = s
	s.pos = p.pos()
	s.Init, s.Cond, _ = p.header(token.If)
	s.Then = p.blockStmt(moxierun.Lit("if clause"))
	if p.got(token.Else) {
		switch p.Tok {
		case token.If:
			s.Else = stmtOf(unsafe.Pointer(p.ifStmt()), StmtIf)
		case token.Lbrace:
			s.Else = stmtOf(unsafe.Pointer(p.blockStmt(moxierun.Lit(""))), StmtBlock)
		default:
			p.syntaxError(moxierun.Lit("else must be followed by if or statement block"))
			p.advance(token.NameType, token.Rbrace)
		}
	}
	return s
}

func (p *Parser) switchStmt() (s *SwitchStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).switchStmt called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("switchStmt")))
	}
	s = (*SwitchStmt)(p.nodeAlloc(unsafe.Sizeof(SwitchStmt{})))
	s.pos = p.pos()
	s.Init, s.Tag, _ = p.header(token.Switch)
	if !p.got(token.Lbrace) {
		p.syntaxError(moxierun.Lit("missing { after switch clause"))
		p.advance(token.Case, token.Default, token.Rbrace)
	}
	for p.Tok != token.EOF && p.Tok != token.Rbrace {
		p.growCaseClauses(&s.Body, p.caseClause())
	}
	s.Rbrace = p.pos()
	p.want(token.Rbrace)
	return s
}

func (p *Parser) selectStmt() (s *SelectStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).selectStmt called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("selectStmt")))
	}
	s = (*SelectStmt)(p.nodeAlloc(unsafe.Sizeof(SelectStmt{})))
	s.pos = p.pos()
	p.want(token.Select)
	if !p.got(token.Lbrace) {
		p.syntaxError(moxierun.Lit("missing { after select clause"))
		p.advance(token.Case, token.Default, token.Rbrace)
	}
	for p.Tok != token.EOF && p.Tok != token.Rbrace {
		p.growCommClauses(&s.Body, p.commClause())
	}
	s.Rbrace = p.pos()
	p.want(token.Rbrace)
	return s
}

func (p *Parser) caseClause() (c *CaseClause) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).caseClause called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("caseClause")))
	}
	c = (*CaseClause)(p.nodeAlloc(unsafe.Sizeof(CaseClause{})))
	c.pos = p.pos()
	switch p.Tok {
	case token.Case:
		p.Next()
		c.Cases = p.exprList()
	case token.Default:
		p.Next()
	default:
		p.syntaxError(moxierun.Lit("expected case or default or }"))
		p.advance(token.Colon, token.Case, token.Default, token.Rbrace)
	}
	c.Colon = p.pos()
	p.want(token.Colon)
	c.Body = p.stmtList()
	return c
}

func (p *Parser) commClause() (c *CommClause) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).commClause called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("commClause")))
	}
	c = (*CommClause)(p.nodeAlloc(unsafe.Sizeof(CommClause{})))
	c.pos = p.pos()
	switch p.Tok {
	case token.Case:
		p.Next()
		c.Comm = p.simpleStmt(Expr{}, 0)

	case token.Default:
		p.Next()
	default:
		p.syntaxError(moxierun.Lit("expected case or default or }"))
		p.advance(token.Colon, token.Case, token.Default, token.Rbrace)
	}
	c.Colon = p.pos()
	p.want(token.Colon)
	c.Body = p.stmtList()
	return c
}

func (p *Parser) stmtOrNil() (st Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).stmtOrNil called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Concat(moxierun.Lit("stmt "), []byte(p.Tok.String()))))
	}

	if p.Tok == token.NameType {
		p.clearPragma()
		lhs := p.exprList()
		_ = lhs
		if label, ok := AsName(lhs); ok && p.Tok == token.Colon {
			return p.labeledStmtOrNil(label)
		}
		return p.simpleStmt(lhs, 0)
	}
	switch p.Tok {
	case token.Var:
		return stmtOf(unsafe.Pointer(p.declStmt(declVar)), StmtDecl)
	case token.Enum:
		return stmtOf(unsafe.Pointer(p.enumStmt()), StmtDecl)
	case token.Const:

		p.errorAt(p.pos(), moxierun.Lit("const is not a declaration: a positional constant block is enum ( ... ), and a value is a binding"))
		return stmtOf(unsafe.Pointer(p.declStmt(declConst)), StmtDecl)
	case token.TypeType:
		return stmtOf(unsafe.Pointer(p.declStmt(declType)), StmtDecl)
	}
	p.clearPragma()
	switch p.Tok {
	case token.Lbrace:
		return stmtOf(unsafe.Pointer(p.blockStmt(moxierun.Lit(""))), StmtBlock)
	case token.OperatorType, token.Star:
		switch p.Op {
		case token.Add, token.Sub, token.Mul, token.And, token.Xor, token.Not:
			return p.simpleStmt(Expr{}, 0)
		}
	case token.Literal, token.Func, token.Lparen, token.Lbrack, token.Struct, token.Map, token.Chan, token.Interface, token.Arrow:

		return p.simpleStmt(Expr{}, 0)
	case token.For:
		return p.forStmt()
	case token.Switch:
		return stmtOf(unsafe.Pointer(p.switchStmt()), StmtSwitch)
	case token.Select:
		return stmtOf(unsafe.Pointer(p.selectStmt()), StmtSelect)
	case token.If:
		return stmtOf(unsafe.Pointer(p.ifStmt()), StmtIf)
	case token.Break, token.Continue:
		sc := (*BranchStmt)(p.nodeAlloc(unsafe.Sizeof(BranchStmt{})))
		sc.pos = p.pos()
		sc.Tok = p.Tok
		p.Next()
		if p.Tok == token.NameType {
			sc.Label = p.name()
		}
		return stmtOf(unsafe.Pointer(sc), StmtBranch)
	case token.Defer:
		return stmtOf(unsafe.Pointer(p.callStmt()), StmtCall)
	case token.Goto:
		sc := (*BranchStmt)(p.nodeAlloc(unsafe.Sizeof(BranchStmt{})))
		sc.pos = p.pos()
		sc.Tok = token.Goto
		p.Next()
		sc.Label = p.name()
		return stmtOf(unsafe.Pointer(sc), StmtBranch)
	case token.Return:
		sc := (*ReturnStmt)(p.nodeAlloc(unsafe.Sizeof(ReturnStmt{})))
		sc.pos = p.pos()
		p.Next()
		if p.Tok != token.Semi && p.Tok != token.Rbrace {
			sc.Results = p.exprList()
		}
		return stmtOf(unsafe.Pointer(sc), StmtReturn)
	case token.Semi:
		sc := (*EmptyStmt)(p.nodeAlloc(unsafe.Sizeof(EmptyStmt{})))
		sc.pos = p.pos()
		return stmtOf(unsafe.Pointer(sc), StmtEmpty)
	}
	return Stmt{}
}

func (p *Parser) pushStmt(out *[]Stmt, s Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).pushStmt called on nil"))
	}
	p.growStmts(out, s)
}

func (p *Parser) stmtList() (l []Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).stmtList called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("stmtList")))
	}
	for p.Tok != token.EOF && p.Tok != token.Rbrace && p.Tok != token.Case && p.Tok != token.Default {
		s := p.stmtOrNil()
		_ = s
		p.clearPragma()
		if s.IsNil() {
			break
		}
		p.pushStmt(&l, s)

		if !p.got(token.Semi) && p.Tok != token.Rbrace {
			p.syntaxError(moxierun.Lit("at end of statement"))
			p.advance(token.Semi, token.Rbrace, token.Case, token.Default)
			p.got(token.Semi)
		}
	}
	return
}
