package main

import (
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
)

type edgeAffinityCtx struct {
	vars  [][]byte
	moved [][]byte
	msg   []byte
}

func (c *edgeAffinityCtx) fail(m []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).fail called on nil"))
	}
	if int32(len(c.msg)) == 0 {
		c.msg = []byte(m)
	}
}

func edgeAffinityFile(f *syntax.File, pkgName []byte) {
	if f == nil {
		return
	}
	for i := int32(0); i < int32(int32(len(f.DeclList))); i++ {
		fd, ok := syntax.AsFuncDecl(f.DeclList[i])
		_ = fd
		_ = ok
		if !ok || fd == nil || fd.Body == nil {
			continue
		}
		c := &edgeAffinityCtx{}
		_ = c
		c.collectFields(fd.Type.ParamList)
		c.collectFields(fd.Type.ResultList)
		c.collectStmts(fd.Body.List)
		if int32(len(c.vars)) == 0 {
			continue
		}
		c.stmts(fd.Body.List)
		if int32(len(c.msg)) != 0 {

			addCompileError(moxierun.ConcatN([][]byte{[]byte(pkgName), moxierun.Lit(": "), []byte(c.msg)}))
			return
		}
	}
}

func (c *edgeAffinityCtx) collectFields(list []*syntax.Field) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).collectFields called on nil"))
	}
	for i := int32(0); i < int32(int32(len(list))); i++ {
		f := list[i]
		_ = f
		if f == nil || f.Name == nil || f.Type.IsNil() {
			continue
		}
		if c.isEdgeTypeExpr(f.Type) {
			if !hasString(c.vars, []byte(f.Name.Value)) {
				growStrings(&c.vars, []byte(f.Name.Value))
			}
		}
	}
}

func (c *edgeAffinityCtx) collectStmts(list []syntax.Stmt) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).collectStmts called on nil"))
	}
	for i := int32(0); i < int32(int32(len(list))); i++ {
		switch list[i].KindOf() {
		case syntax.StmtBlock:
			s, _ := syntax.AsBlockStmt(list[i])
			c.collectStmts(s.List)
		case syntax.StmtLabeled:
			s, _ := syntax.AsLabeledStmt(list[i])
			c.collectStmts([]syntax.Stmt{s.Stmt})
		case syntax.StmtDecl:
			s, _ := syntax.AsDeclStmt(list[i])
			for j := int32(0); j < int32(int32(len(s.DeclList))); j++ {
				vd, ok := syntax.AsVarDecl(s.DeclList[j])
				_ = vd
				_ = ok
				if !ok || vd.Type.IsNil() {
					continue
				}
				if !c.isEdgeTypeExpr(vd.Type) {
					continue
				}
				for k := int32(0); k < int32(int32(len(vd.NameList))); k++ {
					if !hasString(c.vars, []byte(vd.NameList[k].Value)) {
						growStrings(&c.vars, []byte(vd.NameList[k].Value))
					}
				}
			}
		case syntax.StmtIf:
			s, _ := syntax.AsIfStmt(list[i])
			c.collectStmts([]syntax.Stmt{s.Then.AsStmt()})
			if !s.Else.IsNil() {
				c.collectStmts([]syntax.Stmt{s.Else})
			}
		case syntax.StmtFor:
			s, _ := syntax.AsForStmt(list[i])
			c.collectStmts([]syntax.Stmt{s.Body.AsStmt()})
		case syntax.StmtSwitch:
			s, _ := syntax.AsSwitchStmt(list[i])
			for j := int32(0); j < int32(int32(len(s.Body))); j++ {
				c.collectStmts(s.Body[j].Body)
			}
		case syntax.StmtSelect:
			s, _ := syntax.AsSelectStmt(list[i])
			for j := int32(0); j < int32(int32(len(s.Body))); j++ {
				c.collectStmts(s.Body[j].Body)
			}
		}
	}
}

func (c *edgeAffinityCtx) isEdgeTypeExpr(e syntax.Expr) (ok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).isEdgeTypeExpr called on nil"))
	}
	ix, isIndex := syntax.AsIndexExpr(e)
	_ = ix
	_ = isIndex
	if !isIndex {
		return false
	}
	n, isName := syntax.AsName(ix.X)
	_ = n
	_ = isName
	return isName && moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("Edge"))
}

func (c *edgeAffinityCtx) isEdgeName(name []byte) (ok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).isEdgeName called on nil"))
	}
	return hasString(c.vars, []byte(name))
}

func (c *edgeAffinityCtx) stmts(list []syntax.Stmt) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).stmts called on nil"))
	}
	for i := int32(0); i < int32(int32(len(list))); i++ {
		c.stmt(list[i])
	}
}

func (c *edgeAffinityCtx) stmt(st syntax.Stmt) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).stmt called on nil"))
	}
	switch st.KindOf() {
	case syntax.StmtBlock:
		s, _ := syntax.AsBlockStmt(st)
		c.stmts(s.List)
	case syntax.StmtLabeled:
		s, _ := syntax.AsLabeledStmt(st)
		c.stmt(s.Stmt)
	case syntax.StmtDecl:
		s, _ := syntax.AsDeclStmt(st)
		for i := int32(0); i < int32(int32(len(s.DeclList))); i++ {
			vd, ok := syntax.AsVarDecl(s.DeclList[i])
			_ = vd
			_ = ok
			if !ok || vd.Values.IsNil() {
				continue
			}
			c.expr(vd.Values, false)
		}
	case syntax.StmtAssign:
		s, _ := syntax.AsAssignStmt(st)
		c.expr(s.Lhs, true)

		c.expr(s.Rhs, c.blankTarget(s.Lhs))
	case syntax.StmtExpr:
		s, _ := syntax.AsExprStmt(st)
		c.expr(s.X, false)
	case syntax.StmtSend:
		s, _ := syntax.AsSendStmt(st)
		c.expr(s.Chan, true)
		c.expr(s.Value, false)
	case syntax.StmtReturn:
		s, _ := syntax.AsReturnStmt(st)
		c.expr(s.Results, true)
	case syntax.StmtIf:
		s, _ := syntax.AsIfStmt(st)
		c.simple(s.Init)
		c.expr(s.Cond, false)
		c.stmt(s.Then.AsStmt())
		if !s.Else.IsNil() {
			c.stmt(s.Else)
		}
	case syntax.StmtFor:
		s, _ := syntax.AsForStmt(st)
		c.simple(s.Init)
		c.expr(s.Cond, false)
		c.simple(s.Post)
		c.stmt(s.Body.AsStmt())
	case syntax.StmtSwitch:
		s, _ := syntax.AsSwitchStmt(st)
		c.simple(s.Init)
		c.expr(s.Tag, false)
		for i := int32(0); i < int32(int32(len(s.Body))); i++ {
			c.expr(s.Body[i].Cases, false)
			c.stmts(s.Body[i].Body)
		}
	case syntax.StmtSelect:
		s, _ := syntax.AsSelectStmt(st)
		for i := int32(0); i < int32(int32(len(s.Body))); i++ {
			c.simple(s.Body[i].Comm)
			c.stmts(s.Body[i].Body)
		}
	case syntax.StmtCall:
		s, _ := syntax.AsCallStmt(st)
		c.expr(s.Call, false)
	}
}

func (c *edgeAffinityCtx) blankTarget(e syntax.Expr) (ok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).blankTarget called on nil"))
	}
	n, isName := syntax.AsName(e)
	_ = n
	_ = isName
	return isName && moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("_"))
}

func (c *edgeAffinityCtx) simple(st syntax.Stmt) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).simple called on nil"))
	}
	if st.IsNil() {
		return
	}
	switch st.KindOf() {
	case syntax.StmtAssign:
		s, _ := syntax.AsAssignStmt(st)
		c.expr(s.Lhs, true)
		c.expr(s.Rhs, false)
	case syntax.StmtExpr:
		s, _ := syntax.AsExprStmt(st)
		c.expr(s.X, false)
	case syntax.StmtSend:
		s, _ := syntax.AsSendStmt(st)
		c.expr(s.Chan, true)
		c.expr(s.Value, false)
	case syntax.StmtRange:
		s, _ := syntax.AsRangeClause(st)
		c.expr(s.X, false)
	}
}

func (c *edgeAffinityCtx) expr(e syntax.Expr, allow bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).expr called on nil"))
	}
	if e.IsNil() {
		return
	}
	switch e.KindOf() {
	case syntax.ExprName:
		x, _ := syntax.AsName(e)
		if !c.isEdgeName([]byte(x.Value)) || allow {
			return
		}
		c.fail(moxierun.Lit("an Edge cannot be copied; pass it to one spawn or return it"))
	case syntax.ExprParen:
		x, _ := syntax.AsParenExpr(e)
		c.expr(x.X, allow)
	case syntax.ExprSelector:
		x, _ := syntax.AsSelectorExpr(e)

		c.expr(x.X, true)
	case syntax.ExprOperation:
		x, _ := syntax.AsOperation(e)
		if x.Y.IsNil() && x.Op == token.And {

			c.expr(x.X, true)
			return
		}
		c.expr(x.X, false)
		c.expr(x.Y, false)
	case syntax.ExprCall:
		x, _ := syntax.AsCallExpr(e)
		if isEdgeBuiltinCall(x, moxierun.Lit("spawn")) {
			for i := int32(0); i < int32(int32(len(x.ArgList))); i++ {
				if i == 0 {
					c.expr(x.ArgList[i], false)
					continue
				}
				c.expr(x.ArgList[i], true)
				c.move(x.ArgList[i])
			}
			return
		}
		if isEdgeBuiltinCall(x, moxierun.Lit("__edgealloc")) {

			for i := int32(0); i < int32(int32(len(x.ArgList))); i++ {
				c.expr(x.ArgList[i], true)
			}
			return
		}
		c.expr(x.Fun, false)
		for i := int32(0); i < int32(int32(len(x.ArgList))); i++ {
			c.expr(x.ArgList[i], false)
		}
	case syntax.ExprCompositeLit:
		x, _ := syntax.AsCompositeLit(e)

		for i := int32(0); i < int32(int32(len(x.ElemList))); i++ {
			c.expr(x.ElemList[i], false)
		}
	case syntax.ExprKeyValue:
		x, _ := syntax.AsKeyValueExpr(e)
		c.expr(x.Key, false)
		c.expr(x.Value, false)
	case syntax.ExprList:
		x, _ := syntax.AsListExpr(e)
		for i := int32(0); i < int32(int32(len(x.ElemList))); i++ {
			c.expr(x.ElemList[i], allow)
		}
	case syntax.ExprIndex:
		x, _ := syntax.AsIndexExpr(e)
		c.expr(x.X, false)
		c.expr(x.Index, false)
	case syntax.ExprSlice:
		x, _ := syntax.AsSliceExpr(e)
		c.expr(x.X, false)
		for i := int32(0); i < int32(int32(len(x.Index))); i++ {
			c.expr(x.Index[i], false)
		}
	case syntax.ExprAssert:
		x, _ := syntax.AsAssertExpr(e)
		c.expr(x.X, false)
	}
}

func (c *edgeAffinityCtx) move(e syntax.Expr) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*edgeAffinityCtx).move called on nil"))
	}
	n, ok := syntax.AsName(e)
	_ = n
	_ = ok
	if !ok || !c.isEdgeName([]byte(n.Value)) {
		return
	}
	if hasString(c.moved, []byte(n.Value)) {
		c.fail(moxierun.Lit("this Edge was already passed to spawn; a pair has one child"))
		return
	}
	if !hasString(c.moved, []byte(n.Value)) {
		growStrings(&c.moved, []byte(n.Value))
	}
}

func isEdgeBuiltinCall(c *syntax.CallExpr, name []byte) (ok bool) {
	n, isName := syntax.AsName(c.Fun)
	_ = n
	_ = isName
	return isName && moxierun.BytesEqual([]byte(n.Value), []byte(name))
}

//mxtogo:generated stringer
func (v edgeAffinityCtx) String() string {
	return string(moxierun.Render(v))
}
