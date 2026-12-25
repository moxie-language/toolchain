package main

import (
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
)

func (p *printer) hasNextComment(pos token.Pos) (yes bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).hasNextComment called on nil"))
	}
	if p.next >= int32(int32(len(p.comments))) {
		return false
	}
	return !later(p.comments[p.next].Slash, pos)
}

func (p *printer) hasCommentOnLine(line uint32) (yes bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).hasCommentOnLine called on nil"))
	}
	for i := p.next; i < int32(int32(len(p.comments))); i++ {
		l := p.comments[i].Slash.Line()
		_ = l
		if l > line {
			return false
		}
		if l == line {
			return true
		}
	}
	return false
}

func (p *printer) nextCommentLine() (l uint32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).nextCommentLine called on nil"))
	}
	if p.next >= int32(int32(len(p.comments))) {
		return 0
	}
	return p.comments[p.next].Slash.Line()
}

func (p *printer) hasCommentBetween(a token.Pos, b token.Pos) (yes bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).hasCommentBetween called on nil"))
	}
	for i := p.next; i < int32(int32(len(p.comments))); i++ {
		c := p.comments[i].Slash
		_ = c
		if later(c, b) {
			return false
		}
		if later(c, a) {
			return true
		}
	}
	return false
}

func (p *printer) canInline(s syntax.Stmt, limit token.Pos) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).canInline called on nil"))
	}
	if p.hasCommentBetween(s.Pos(), limit) {
		return false
	}
	switch s.KindOf() {
	case syntax.StmtExpr, syntax.StmtSend, syntax.StmtBranch, syntax.StmtCall, syntax.StmtAssign, syntax.StmtReturn:
		return true
	}
	return false
}

func (p *printer) block(b *syntax.BlockStmt, forceMulti bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).block called on nil"))
	}

	inline := false
	_ = inline
	if !forceMulti && int32(int32(len(b.List))) == 1 && !b.HasComment {
		inline = p.canInline(b.List[0], b.List[0].Pos())
	}
	if inline {
		q := newSub(p)
		_ = q
		q.out(moxierun.Lit("{ "))
		q.stmtInline(b.List[0])
		q.out(moxierun.Lit(" }"))

		if q.col <= maxWidth && q.next == p.next {
			p.out(q.buf.Bytes())
			p.releaseSub(q)
			return
		}
		p.releaseSub(q)
	}
	p.out(moxierun.Lit("{"))
	p.newline()
	p.indent++

	if int32(int32(len(b.List))) > 0 {
		p.before(b.List[0].Pos())
	} else {
		p.before(b.Rbrace)
	}
	for i := int32(0); i < int32(int32(len(b.List))); i++ {
		p.stmt(b.List[i])
	}

	p.before(b.Rbrace)
	p.indent--
	p.indentTo(p.indent)
	p.out(moxierun.Lit("}"))
}

func (p *printer) stmt(s syntax.Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).stmt called on nil"))
	}
	if s.IsNil() {
		return
	}
	p.before(s.Pos())
	p.indentTo(p.indent)
	p.stmtInline(s)
	p.trailingComment(func() uint32 {
		__moxie_recv := s.Pos()
		_ = __moxie_recv
		return __moxie_recv.Line()
	}())
	p.newline()

	p.cmtLine = 0
}

func (p *printer) stmtInline(s syntax.Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).stmtInline called on nil"))
	}
	if s.IsNil() {
		return
	}
	switch s.KindOf() {
	case syntax.StmtEmpty:
		return
	case syntax.StmtExpr:
		v, _ := syntax.AsExprStmt(s)
		p.expr(v.X)
	case syntax.StmtSend:
		v, _ := syntax.AsSendStmt(s)
		p.expr(v.Chan)
		p.out(moxierun.Lit(" <- "))
		p.expr(v.Value)
	case syntax.StmtAssign:
		v, _ := syntax.AsAssignStmt(s)
		p.assignStmt(v)
	case syntax.StmtReturn:
		v, _ := syntax.AsReturnStmt(s)
		p.out(moxierun.Lit("return"))
		if !v.Results.IsNil() {
			p.out([]byte{' '})
			p.expr(v.Results)
		}
	case syntax.StmtBranch:
		v, _ := syntax.AsBranchStmt(s)
		p.out([]byte(v.Tok.String()))
		if v.Label != nil {
			p.out([]byte{' '})
			p.name(v.Label)
		}
	case syntax.StmtCall:
		v, _ := syntax.AsCallStmt(s)
		p.out([]byte(v.Tok.String()))
		p.out([]byte{' '})
		p.expr(v.Call)
	case syntax.StmtBlock:
		v, _ := syntax.AsBlockStmt(s)
		p.block(v, false)
	case syntax.StmtLabeled:
		v, _ := syntax.AsLabeledStmt(s)
		p.name(v.Label)
		p.out(moxierun.Lit(": "))
		p.stmtInline(v.Stmt)
	case syntax.StmtDecl:
		v, _ := syntax.AsDeclStmt(s)
		p.declStmt(v)
	case syntax.StmtIf:
		v, _ := syntax.AsIfStmt(s)
		p.ifStmt(v)
	case syntax.StmtFor:
		v, _ := syntax.AsForStmt(s)
		p.forStmt(v)
	case syntax.StmtSwitch:
		v, _ := syntax.AsSwitchStmt(s)
		p.switchStmt(v)
	case syntax.StmtSelect:
		v, _ := syntax.AsSelectStmt(s)
		p.selectStmt(v)
	case syntax.StmtRange:
		v, _ := syntax.AsRangeClause(s)
		p.rangeHead(v)
	default:
		moxierun.Fatal(moxierun.Lit("moxiefmt: unsupported statement kind"))
	}
}

func (p *printer) assignStmt(v *syntax.AssignStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).assignStmt called on nil"))
	}
	p.expr(v.Lhs)
	if v.Rhs.IsNil() {
		if v.Op == token.Add {
			p.out(moxierun.Lit("++"))
			return
		}
		if v.Op == token.Sub {
			p.out(moxierun.Lit("--"))
			return
		}
		moxierun.Fatal(moxierun.Lit("moxiefmt: assignment with no operand and no increment"))
	}
	if v.Op == 0 {
		p.out(moxierun.Lit(" = "))
		p.expr(v.Rhs)
		return
	}
	if v.Op == token.Def {
		p.out(moxierun.Lit(" := "))
		p.expr(v.Rhs)
		return
	}
	p.out([]byte{' '})
	p.out([]byte(v.Op.String()))
	p.out(moxierun.Lit("= "))
	p.expr(v.Rhs)
}

func (p *printer) declStmt(d *syntax.DeclStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).declStmt called on nil"))
	}
	if int32(int32(len(d.DeclList))) == 0 {
		return
	}
	first := d.DeclList[0]
	_ = first
	p.out(keyword(first))
	if int32(int32(len(d.DeclList))) == 1 {
		p.out([]byte{' '})
		p.spec(first)
		p.trailingComment(func() uint32 {
			__moxie_recv := first.Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
		return
	}
	p.out(moxierun.Lit(" ("))
	p.newline()
	p.indent++
	for i := int32(0); i < int32(int32(len(d.DeclList))); i++ {
		p.before(d.DeclList[i].Pos())
		p.indentTo(p.indent)
		p.spec(d.DeclList[i])
		p.trailingComment(func() uint32 {
			__moxie_recv := d.DeclList[i].Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
		p.newline()
	}
	p.indent--
	p.indentTo(p.indent)
	p.out([]byte{')'})
}

func (p *printer) ifStmt(v *syntax.IfStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).ifStmt called on nil"))
	}
	p.out(moxierun.Lit("if "))
	if !v.Init.IsNil() {
		p.stmtInline(v.Init)
		p.out(moxierun.Lit("; "))
	}
	p.expr(v.Cond)
	p.out([]byte{' '})
	p.block(v.Then, false)
	if !v.Else.IsNil() {
		p.out(moxierun.Lit(" else "))
		if v.Else.KindOf() == syntax.StmtBlock {
			b, _ := syntax.AsBlockStmt(v.Else)
			_ = b
			p.block(b, false)
		} else {
			p.stmtInline(v.Else)
		}
	}
}

func (p *printer) forStmt(v *syntax.ForStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).forStmt called on nil"))
	}
	p.out(moxierun.Lit("for "))
	if !v.Init.IsNil() && v.Init.KindOf() == syntax.StmtRange {
		rc, _ := syntax.AsRangeClause(v.Init)
		_ = rc
		p.rangeHead(rc)
		p.out([]byte{' '})
		p.block(v.Body, false)
		return
	}

	three := !v.Init.IsNil() || !v.Post.IsNil()
	_ = three
	if three {
		if !v.Init.IsNil() {
			p.stmtInline(v.Init)
		}
		p.out(moxierun.Lit("; "))
		if !v.Cond.IsNil() {
			p.expr(v.Cond)
		}

		if !v.Post.IsNil() {
			p.out(moxierun.Lit("; "))
			p.stmtInline(v.Post)
		} else {
			p.out([]byte{';'})
		}
	} else if !v.Cond.IsNil() {
		p.expr(v.Cond)
	}
	p.out([]byte{' '})
	p.block(v.Body, false)
}

func (p *printer) rangeHead(rc *syntax.RangeClause) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).rangeHead called on nil"))
	}
	if !rc.Lhs.IsNil() {
		p.expr(rc.Lhs)
		if rc.Def {
			p.out(moxierun.Lit(" := "))
		} else {
			p.out(moxierun.Lit(" = "))
		}
	}
	p.out(moxierun.Lit("range "))
	p.expr(rc.X)
}

func (p *printer) switchStmt(v *syntax.SwitchStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).switchStmt called on nil"))
	}
	p.out(moxierun.Lit("switch "))
	if !v.Init.IsNil() {
		p.stmtInline(v.Init)
		p.out(moxierun.Lit("; "))
	}
	if !v.Tag.IsNil() {
		p.expr(v.Tag)
		p.out([]byte{' '})
	}
	p.out(moxierun.Lit("{"))
	p.newline()

	for i := int32(0); i < int32(int32(len(v.Body))); i++ {
		p.caseClause(v.Body[i])
	}
	p.indentTo(p.indent)
	p.out(moxierun.Lit("}"))
}

func (p *printer) caseClause(c *syntax.CaseClause) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).caseClause called on nil"))
	}
	p.before(c.Pos())
	p.indentTo(p.indent)
	if !c.Cases.IsNil() {
		p.out(moxierun.Lit("case "))
		p.expr(c.Cases)
	} else {
		p.out(moxierun.Lit("default"))
	}
	p.out([]byte{':'})
	p.trailingComment(func() uint32 {
		__moxie_recv := c.Pos()
		_ = __moxie_recv
		return __moxie_recv.Line()
	}())
	p.newline()
	p.indent++
	for i := int32(0); i < int32(int32(len(c.Body))); i++ {
		p.stmt(c.Body[i])
	}
	p.indent--
}

func (p *printer) selectStmt(v *syntax.SelectStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).selectStmt called on nil"))
	}
	p.out(moxierun.Lit("select {"))
	p.newline()
	for i := int32(0); i < int32(int32(len(v.Body))); i++ {
		p.commClause(v.Body[i])
	}
	p.indentTo(p.indent)
	p.out(moxierun.Lit("}"))
}

func (p *printer) commClause(c *syntax.CommClause) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).commClause called on nil"))
	}
	p.before(c.Pos())
	p.indentTo(p.indent)
	if !c.Comm.IsNil() {
		p.out(moxierun.Lit("case "))
		p.stmtInline(c.Comm)
	} else {
		p.out(moxierun.Lit("default"))
	}
	p.out([]byte{':'})
	p.trailingComment(func() uint32 {
		__moxie_recv := c.Pos()
		_ = __moxie_recv
		return __moxie_recv.Line()
	}())
	p.newline()
	p.indent++
	for i := int32(0); i < int32(int32(len(c.Body))); i++ {
		p.stmt(c.Body[i])
	}
	p.indent--
}
