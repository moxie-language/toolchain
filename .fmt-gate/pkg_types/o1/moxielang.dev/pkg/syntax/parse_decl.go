package syntax

import (
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
	"unsafe"
)

func (p *Parser) fileOrNil() (f *File) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).fileOrNil called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("file")))
	}
	f = (*File)(p.nodeAlloc(unsafe.Sizeof(File{})))
	f.pos = p.pos()

	f.GoVersion = []byte(p.GoVersion)
	p.Top = false
	if !p.got(token.Package) {
		p.syntaxError(moxierun.Lit("package statement must be first"))
		return nil
	}
	f.Pragma = p.takePragma()
	f.PkgName = p.name()
	p.want(token.Semi)

	if p.First != nil {
		return nil
	}

	prev := token.Import
	_ = prev
	for p.Tok != token.EOF {
		if p.Tok == token.Import && prev != token.Import {
			p.syntaxError(moxierun.Lit("imports must appear before other declarations"))
		}
		prev = p.Tok
		switch p.Tok {
		case token.Import:
			p.Next()
			f.DeclList = p.appendGroup(f.DeclList, declImport)
		case token.Const:

			p.errorAt(p.pos(), moxierun.Lit("const is not a declaration: a positional constant block is enum ( ... ), and a value is a binding"))
			p.Next()
			f.DeclList = p.appendGroup(f.DeclList, declConst)
		case token.Enum:
			pos := p.pos()
			p.Next()
			f.DeclList = p.enumGroup(f.DeclList, pos)
		case token.TypeType:
			p.Next()
			f.DeclList = p.appendGroup(f.DeclList, declType)
		case token.Var:

			p.errorAt(p.pos(), moxierun.Lit("var is not a declaration at package scope: write Name Type, Name = Expr or Name Type = Expr"))
			p.Next()
			f.DeclList = p.appendGroup(f.DeclList, declVar)
		case token.NameType:

			f.DeclList = p.bindingDecl(f.DeclList)
		case token.Func:
			p.Next()
			if d := p.funcDeclOrNil(); d != nil {
				p.growDecls(&f.DeclList, declOf(unsafe.Pointer(d), DeclFunc))
			}
		case token.Semi:

			p.Next()
		default:
			if p.Tok == token.Lbrace && int32(len(f.DeclList)) > 0 && isEmptyFuncDecl(f.DeclList[int32(len(f.DeclList))-1]) {

				p.syntaxError(moxierun.Lit("unexpected semicolon or newline before {"))
			} else {
				p.syntaxError(moxierun.Lit("non-declaration statement outside function body"))
			}
			p.advance(token.Import, token.Const, token.Enum, token.TypeType, token.Var, token.Func, token.NameType)
			continue
		}

		p.clearPragma()
		if p.Tok != token.EOF && !p.got(token.Semi) {
			p.syntaxError(moxierun.Lit("after top level declaration"))
			p.advance(token.Import, token.Const, token.Enum, token.TypeType, token.Var, token.Func, token.NameType)
		}
	}

	p.clearPragma()
	f.EOF = p.pos()
	f.Comments = p.Comments
	return f
}

func isEmptyFuncDecl(dcl Decl) (ok bool) {
	f, ok := AsFuncDecl(dcl)
	_ = f
	_ = ok
	return ok && f.Body == nil
}

func (p *Parser) list(context []byte, sep token.Token, closeTok token.Token, f func() bool) (pv token.Pos) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).list called on nil"))
	}
	if debug && (sep != token.Comma && sep != token.Semi || closeTok != token.Rparen && closeTok != token.Rbrace && closeTok != token.Rbrack) {
		moxierun.Fatal(moxierun.Lit("invalid sep or close argument for list"))
	}
	done := false
	_ = done
	for p.Tok != token.EOF && p.Tok != closeTok && !done {
		done = f()

		if !p.got(sep) && p.Tok != closeTok {
			p.syntaxError(moxierun.ConcatN([][]byte{moxierun.Lit("in "), []byte(context), moxierun.Lit("; possibly missing "), []byte(tokstring(sep)), moxierun.Lit(" or "), []byte(tokstring(closeTok))}))
			p.advance(token.Rparen, token.Rbrack, token.Rbrace)
			if p.Tok != closeTok {

				return p.pos()
			}
		}
	}
	pos := p.pos()
	_ = pos
	p.want(closeTok)
	return pos
}

func (p *Parser) listSep(context []byte, sep token.Token, closeTok token.Token) (more bool, ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).listSep called on nil"))
	}

	if !p.got(sep) && p.Tok != closeTok {
		p.syntaxError(moxierun.ConcatN([][]byte{moxierun.Lit("in "), []byte(context), moxierun.Lit("; possibly missing "), []byte(tokstring(sep)), moxierun.Lit(" or "), []byte(tokstring(closeTok))}))
		p.advance(token.Rparen, token.Rbrack, token.Rbrace)
		if p.Tok != closeTok {
			return false, false
		}
	}
	return p.Tok != token.EOF && p.Tok != closeTok, true
}

func (p *Parser) pushDecl(out *[]Decl, x Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).pushDecl called on nil"))
	}
	p.growDecls(out, x)
}

const (
	declImport int32 = 0 + 1
	declConst        = int32(1 + 1)
	declType         = int32(2 + 1)
	declVar          = int32(3 + 1)
)

func (p *Parser) declOfKind(kind int32, g *Group) (d Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).declOfKind called on nil"))
	}
	switch kind {
	case declImport:
		return p.importDecl(g)
	case declConst:
		return p.constDecl(g)
	case declType:
		return p.typeDecl(g)
	case declVar:
		return p.varDecl(g)
	}
	return Decl{}
}

func (p *Parser) appendGroup(list []Decl, kind int32) (ds []Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).appendGroup called on nil"))
	}
	if p.Tok != token.Lparen {
		if x := p.declOfKind(kind, nil); !x.IsNil() {
			p.pushDecl(&list, x)
		}
		return list
	}
	g := (*Group)(p.nodeAlloc(unsafe.Sizeof(Group{})))
	_ = g
	p.clearPragma()
	p.Next()
	for p.Tok != token.EOF && p.Tok != token.Rparen {
		if x := p.declOfKind(kind, g); x.p != nil {
			p.pushDecl(&list, x)
		}

		if !p.got(token.Semi) && p.Tok != token.Rparen {
			p.syntaxError(moxierun.Lit("in grouped declaration; possibly missing ; or )"))
			p.advance(token.Rparen, token.Rbrack, token.Rbrace)
			if p.Tok != token.Rparen {

				return list
			}
		}
	}
	p.want(token.Rparen)
	return list
}

func (p *Parser) bindingDecl(list []Decl) (ds []Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).bindingDecl called on nil"))
	}
	d := p.varDecl(nil)
	_ = d
	if v, ok := AsVarDecl(d); ok {
		if int32(len(v.NameList)) > 1 {
			p.errorAt(v.NameList[1].Pos(), moxierun.Lit("a binding declares one name"))
		}
	}
	p.pushDecl(&list, d)
	return list
}

func (p *Parser) enumGroup(list []Decl, pos token.Pos) (ds []Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).enumGroup called on nil"))
	}
	if p.Tok != token.Lparen {
		p.errorAt(pos, moxierun.Lit("enum is a block: write enum ( ... )"))
	}
	p.enumDepth++
	p.enumIota = false
	p.enumText = false
	list = p.appendGroup(list, declConst)
	p.enumDepth--
	if !p.enumIota {
		p.errorAt(pos, moxierun.Lit("enum block must contain iota: without it the block is a list of bindings"))
	}
	if p.enumText {
		p.errorAt(pos, moxierun.Lit("text is not allowed in an enum block: a text value is a binding, built with |"))
	}
	return list
}

func (p *Parser) enumStmt() (d *DeclStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).enumStmt called on nil"))
	}
	s := (*DeclStmt)(p.nodeAlloc(unsafe.Sizeof(DeclStmt{})))
	_ = s
	s.pos = p.pos()
	p.Next()
	s.DeclList = p.enumGroup(nil, s.pos)
	return s
}

func (p *Parser) importDecl(group *Group) (ret Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).importDecl called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("importDecl")))
	}
	d := (*ImportDecl)(p.nodeAlloc(unsafe.Sizeof(ImportDecl{})))
	_ = d
	d.pos = p.pos()
	d.Group = group
	d.Pragma = p.takePragma()
	switch p.Tok {
	case token.NameType:
		n := p.name()

		d.LocalPkgName = n
	case token.Dot:
		d.LocalPkgName = p.NewName(p.pos(), moxierun.Lit("."))
		p.Next()
	}
	d.Path = p.oliteral()
	if d.Path == nil {
		p.syntaxError(moxierun.Lit("missing import path"))
		p.advance(token.Semi, token.Rparen)
		return declOf(unsafe.Pointer(d), DeclImport)
	}
	if !d.Path.Bad && d.Path.Kind != token.StringLit {
		p.syntaxErrorAt(d.Path.Pos(), moxierun.Lit("import path must be a string"))
		d.Path.Bad = true
	}

	return declOf(unsafe.Pointer(d), DeclImport)
}

func (p *Parser) constDecl(group *Group) (ret Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).constDecl called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("constDecl")))
	}
	d := (*ConstDecl)(p.nodeAlloc(unsafe.Sizeof(ConstDecl{})))
	_ = d
	d.pos = p.pos()
	d.Group = group
	d.Pragma = p.takePragma()
	d.Enum = p.enumDepth > 0
	d.NameList = p.nameList(p.name())
	if p.Tok != token.EOF && p.Tok != token.Semi && p.Tok != token.Rparen {
		d.Type = p.typeOrNil()
		if p.gotAssign() {
			d.Values = p.exprList()
		} else {
		}
	} else {
	}
	return declOf(unsafe.Pointer(d), DeclConst)
}

func (p *Parser) typeDecl(group *Group) (ret Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).typeDecl called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("typeDecl")))
	}
	d := (*TypeDecl)(p.nodeAlloc(unsafe.Sizeof(TypeDecl{})))
	_ = d
	d.pos = p.pos()
	d.Group = group
	d.Pragma = p.takePragma()
	d.Name = p.name()
	if p.Tok == token.Lbrack {

		pos := p.pos()
		_ = pos
		p.Next()
		switch p.Tok {
		case token.NameType:

			var x Expr = exprOf(unsafe.Pointer(p.name()), ExprName)
			if p.Tok != token.Lbrack {

				p.Xnest++
				x = p.binaryExpr(p.pexpr(x, false), 0)
				p.Xnest--
			}

			if pname, ptype := extractName(x, p.Tok == token.Comma); pname != nil && (ptype.p != nil || p.Tok != token.Rbrack) {

				d.TParamList = p.paramList(pname, ptype, token.Rbrack, true, false)
				d.Alias = p.gotAssign()
				d.Type = p.typeOrNil()
			} else {

				d.Type = p.arrayType(pos, x)
			}
		case token.Rbrack:

			p.Next()
			d.Type = p.sliceType(pos)
		default:

			d.Type = p.arrayType(pos, Expr{})
		}
	} else {
		d.Alias = p.gotAssign()
		d.Type = p.typeOrNil()
	}
	if d.Type.IsNil() {
		d.Type = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
		p.syntaxError(moxierun.Lit("in type declaration"))
		p.advance(token.Semi, token.Rparen)
	}
	return declOf(unsafe.Pointer(d), DeclType)
}

func extractName(x Expr, force bool) (nm *Name, ex Expr) {
	switch x.KindOf() {
	case ExprName:
		xn, _ := AsName(x)
		return xn, Expr{}
	case ExprOperation:
		xn, _ := AsOperation(x)
		if xn.Y.IsNil() {
			break
		}
		switch xn.Op {
		case token.Mul:
			if name, _ := AsName(xn.X); name != nil && (force || isTypeElem(xn.Y)) {

				op := *xn
				_ = op
				op.X, op.Y = op.Y, Expr{}
				return name, exprOf(unsafe.Pointer(&op), ExprOperation)
			}
		case token.Or:
			if name, lhs := extractName(xn.X, force || isTypeElem(xn.Y)); name != nil && !lhs.IsNil() {

				op := *xn
				_ = op
				op.X = lhs
				return name, exprOf(unsafe.Pointer(&op), ExprOperation)
			}
		}
	case ExprCall:
		xn, _ := AsCallExpr(x)
		if name, _ := AsName(xn.Fun); name != nil {
			if int32(len(xn.ArgList)) == 1 && !xn.HasDots && (force || isTypeElem(xn.ArgList[0])) {

				var keep_parens = false
				_ = keep_parens
				if keep_parens {

					px := &ParenExpr{}
					_ = px
					px.pos = xn.pos
					px.X = xn.ArgList[0]
					return name, exprOf(unsafe.Pointer(px), ExprParen)
				} else {

					return name, Unparen(xn.ArgList[0])
				}
			}
		}
	}
	return nil, x
}

func isTypeElem(x Expr) (ok bool) {
	switch x.KindOf() {
	case ExprArrayType, ExprStructType, ExprFuncType, ExprInterfaceType, ExprSliceType, ExprMapType, ExprChanType:
		return true
	case ExprOperation:
		xn, _ := AsOperation(x)
		return isTypeElem(xn.X) || (!xn.Y.IsNil() && isTypeElem(xn.Y)) || xn.Op == token.Tilde
	case ExprParen:
		xn, _ := AsParenExpr(x)
		return isTypeElem(xn.X)
	}
	return false
}

func (p *Parser) varDecl(group *Group) (ret Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).varDecl called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("varDecl")))
	}
	d := (*VarDecl)(p.nodeAlloc(unsafe.Sizeof(VarDecl{})))
	_ = d
	d.pos = p.pos()
	d.Group = group
	d.Pragma = p.takePragma()
	d.NameList = p.nameList(p.name())
	if p.gotAssign() {
		d.Values = p.exprList()
	} else {
		d.Type = p.type_()
		if p.gotAssign() {
			d.Values = p.exprList()
		}
	}
	return declOf(unsafe.Pointer(d), DeclVar)
}

func (p *Parser) funcDeclOrNil() (f *FuncDecl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).funcDeclOrNil called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("funcDecl")))
	}
	f = (*FuncDecl)(p.nodeAlloc(unsafe.Sizeof(FuncDecl{})))
	f.pos = p.pos()
	f.Pragma = p.takePragma()
	var context []byte
	_ = context
	if p.got(token.Lparen) {
		context = moxierun.Lit("method")
		rcvr := p.paramList(nil, Expr{}, token.Rparen, false, false)
		_ = rcvr
		switch int32(len(rcvr)) {
		case 0:
			p.error(moxierun.Lit("method has no receiver"))
		default:
			p.error(moxierun.Lit("method has multiple receivers"))
			f.Recv = rcvr[0]
		case 1:
			f.Recv = rcvr[0]
		}
	}
	if p.Tok == token.NameType {
		f.Name = p.name()
		f.TParamList, f.Type = p.funcType([]byte(context))
	} else {
		f.Name = p.NewName(p.pos(), moxierun.Lit("_"))
		f.Type = (*FuncType)(p.nodeAlloc(unsafe.Sizeof(FuncType{})))
		f.Type.pos = p.pos()
		msg := moxierun.Lit("expected name or (")
		_ = msg
		if int32(len(context)) != 0 {
			msg = moxierun.Lit("expected name")
		}
		p.syntaxError(msg)
		p.advance(token.Lbrace, token.Semi)
	}
	if p.Tok == token.Lbrace {
		f.Body = p.funcBody()
	}
	return f
}

func (p *Parser) funcBody() (b *BlockStmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).funcBody called on nil"))
	}
	p.Fnest++
	body := p.blockStmt(moxierun.Lit(""))
	_ = body
	p.Fnest--
	return body
}
