package syntax

import (
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
	"unsafe"
)

func (p *Parser) type_() (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).type_ called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("type_")))
	}
	typ := p.typeOrNil()
	_ = typ
	if typ.IsNil() {
		typ = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
		p.syntaxError(moxierun.Lit("expected type"))
		p.advance(token.Comma, token.Colon, token.Semi, token.Rparen, token.Rbrack, token.Rbrace)
	}
	return typ
}

func (p *Parser) newIndirect(pos token.Pos, typ Expr) (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).newIndirect called on nil"))
	}
	oc := (*Operation)(p.nodeAlloc(unsafe.Sizeof(Operation{})))
	_ = oc
	oc.pos = pos
	oc.Op = token.Mul
	oc.X = typ
	return exprOf(unsafe.Pointer(oc), ExprOperation)
}

func (p *Parser) typeOrNil() (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).typeOrNil called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("typeOrNil")))
	}
	pos := p.pos()
	_ = pos
	switch p.Tok {
	case token.Star:

		p.Next()
		return p.newIndirect(pos, p.type_())
	case token.Arrow:

		p.Next()
		p.want(token.Chan)
		t := (*ChanType)(p.nodeAlloc(unsafe.Sizeof(ChanType{})))
		t.pos = pos
		t.Dir = RecvOnly
		t.Elem = p.chanElem()
		return exprOf(unsafe.Pointer(t), ExprChanType)
	case token.Func:

		p.Next()
		_, t := p.funcType(moxierun.Lit("function type"))
		return exprOf(unsafe.Pointer(t), ExprFuncType)
	case token.Lbrack:

		p.Next()
		if p.got(token.Rbrack) {
			return p.sliceType(pos)
		}
		return p.arrayType(pos, Expr{})
	case token.Chan:

		p.Next()
		t := (*ChanType)(p.nodeAlloc(unsafe.Sizeof(ChanType{})))
		t.pos = pos
		if p.got(token.Arrow) {
			t.Dir = SendOnly
		}
		t.Elem = p.chanElem()
		return exprOf(unsafe.Pointer(t), ExprChanType)
	case token.Map:

		p.Next()
		p.want(token.Lbrack)
		t := (*MapType)(p.nodeAlloc(unsafe.Sizeof(MapType{})))
		t.pos = pos
		t.Key = p.type_()
		p.want(token.Rbrack)
		t.Value = p.type_()
		return exprOf(unsafe.Pointer(t), ExprMapType)
	case token.Struct:
		return exprOf(unsafe.Pointer(p.structType()), ExprStructType)
	case token.Interface:
		return exprOf(unsafe.Pointer(p.interfaceType()), ExprInterfaceType)
	case token.NameType:
		return p.qualifiedName(nil)
	case token.Lparen:
		p.Next()
		t := p.type_()
		p.want(token.Rparen)

		var keep_parens = false
		if keep_parens {
			px := (*ParenExpr)(p.nodeAlloc(unsafe.Sizeof(ParenExpr{})))
			_ = px
			px.pos = pos
			px.X = t
			t = exprOf(unsafe.Pointer(px), ExprParen)
		}
		return t
	}
	return Expr{}
}

func (p *Parser) typeInstance(typ Expr) (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).typeInstance called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("typeInstance")))
	}
	pos := p.pos()
	_ = pos
	p.want(token.Lbrack)
	x := (*IndexExpr)(p.nodeAlloc(unsafe.Sizeof(IndexExpr{})))
	_ = x
	x.pos = pos
	x.X = typ
	if p.Tok == token.Rbrack {
		p.syntaxError(moxierun.Lit("expected type argument list"))
		x.Index = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
	} else {
		x.Index, _ = p.typeList(true)
	}
	p.want(token.Rbrack)
	return exprOf(unsafe.Pointer(x), ExprIndex)
}

func (p *Parser) funcType(context []byte) (tparams []*Field, ft *FuncType) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).funcType called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("funcType")))
	}
	typ := (*FuncType)(p.nodeAlloc(unsafe.Sizeof(FuncType{})))
	_ = typ
	typ.pos = p.pos()
	var tparamList []*Field
	_ = tparamList
	if p.got(token.Lbrack) {
		if int32(len(context)) != 0 {

			p.syntaxErrorAt(typ.pos, moxierun.Concat([]byte(context), moxierun.Lit(" must have no type parameters")))
		}
		if p.Tok == token.Rbrack {
			p.syntaxError(moxierun.Lit("empty type parameter list"))
			p.Next()
		} else {
			tparamList = p.paramList(nil, Expr{}, token.Rbrack, true, false)
		}
	}
	p.want(token.Lparen)
	typ.ParamList = p.paramList(nil, Expr{}, token.Rparen, false, true)
	typ.ResultList = p.funcResult()
	return moxierun.Clone(tparamList), typ
}

func (p *Parser) arrayType(pos token.Pos, arrLen Expr) (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).arrayType called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("arrayType")))
	}
	if arrLen.IsNil() && !p.got(token.DotDotDot) {
		p.Xnest++
		arrLen = p.expr()
		p.Xnest--
	}
	if p.Tok == token.Comma {

		p.syntaxError(moxierun.Lit("unexpected comma; expected ]"))
		p.Next()
	}
	p.want(token.Rbrack)
	at := (*ArrayType)(p.nodeAlloc(unsafe.Sizeof(ArrayType{})))
	_ = at
	at.pos = pos
	at.Len = arrLen
	at.Elem = p.type_()
	return exprOf(unsafe.Pointer(at), ExprArrayType)
}

func (p *Parser) sliceType(pos token.Pos) (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).sliceType called on nil"))
	}
	tc := (*SliceType)(p.nodeAlloc(unsafe.Sizeof(SliceType{})))
	_ = tc
	tc.pos = pos
	tc.Elem = p.type_()
	return exprOf(unsafe.Pointer(tc), ExprSliceType)
}

func (p *Parser) chanElem() (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).chanElem called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("chanElem")))
	}
	typ := p.typeOrNil()
	_ = typ
	if typ.IsNil() {
		typ = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
		p.syntaxError(moxierun.Lit("missing channel element type"))

	}
	return typ
}

func (p *Parser) structType() (s *StructType) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).structType called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("structType")))
	}
	typ := (*StructType)(p.nodeAlloc(unsafe.Sizeof(StructType{})))
	_ = typ
	typ.pos = p.pos()
	p.want(token.Struct)
	p.want(token.Lbrace)

	for p.Tok != token.EOF && p.Tok != token.Rbrace {
		p.fieldDecl(typ)
		more, ok := p.listSep(moxierun.Lit("struct type"), token.Semi, token.Rbrace)
		_ = more
		_ = ok
		if !ok {
			return typ
		}
		if !more {
			break
		}
	}
	p.want(token.Rbrace)
	return typ
}

func (p *Parser) interfaceType() (i *InterfaceType) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).interfaceType called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("interfaceType")))
	}
	typ := (*InterfaceType)(p.nodeAlloc(unsafe.Sizeof(InterfaceType{})))
	_ = typ
	typ.pos = p.pos()
	p.want(token.Interface)
	p.want(token.Lbrace)

	for p.Tok != token.EOF && p.Tok != token.Rbrace {
		var f *Field
		_ = f
		if p.Tok == token.NameType {
			f = p.methodDecl()
		}
		if f == nil || f.Name == nil {
			f = p.embeddedElem(f)
		}
		p.growFields(&typ.MethodList, f)
		more, ok2 := p.listSep(moxierun.Lit("interface type"), token.Semi, token.Rbrace)
		_ = more
		_ = ok2
		if !ok2 {
			return typ
		}
		if !more {
			break
		}
	}
	p.want(token.Rbrace)
	return typ
}

func (p *Parser) funcResult() (fs []*Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).funcResult called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("funcResult")))
	}
	if p.got(token.Lparen) {
		return p.paramList(nil, Expr{}, token.Rparen, false, false)
	}
	pos := p.pos()
	_ = pos
	if typ := p.typeOrNil(); !typ.IsNil() {
		f := (*Field)(p.nodeAlloc(unsafe.Sizeof(Field{})))
		_ = f
		f.pos = pos
		f.Type = typ

		if p.Tok == token.NameType {

			p.syntaxError(moxierun.Lit("named result values require parentheses: write (name type)"))
			moxierun.Fatal(moxierun.Lit("named result values require parentheses: write (name type)"))
		}
		var one []*Field
		_ = one
		p.growFields(&one, f)
		return one
	}
	return nil
}

func (p *Parser) addField(styp *StructType, pos token.Pos, name *Name, typ Expr, tag *BasicLit) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).addField called on nil"))
	}
	if tag != nil {
		for i := int32(int32(len(styp.FieldList)) - int32(len(styp.TagList))); i > 0; i-- {
			p.growBasicLits(&styp.TagList, nil)
		}
		p.growBasicLits(&styp.TagList, tag)
	}
	f := (*Field)(p.nodeAlloc(unsafe.Sizeof(Field{})))
	_ = f
	f.pos = pos
	f.Name = name
	f.Type = typ
	p.growFields(&styp.FieldList, f)
	if debug && tag != nil && int32(len(styp.FieldList)) != int32(len(styp.TagList)) {
		moxierun.Fatal(moxierun.Lit("inconsistent struct field list"))
	}
}

func (p *Parser) fieldDecl(styp *StructType) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).fieldDecl called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("fieldDecl")))
	}
	pos := p.pos()
	_ = pos
	switch p.Tok {
	case token.NameType:
		name := p.name()
		if p.Tok == token.Dot || p.Tok == token.Literal || p.Tok == token.Semi || p.Tok == token.Rbrace {

			embedTyp := p.qualifiedName(name)
			_ = embedTyp
			embedTag := p.oliteral()
			_ = embedTag
			p.addField(styp, pos, nil, embedTyp, embedTag)
			break
		}

		names := p.nameList(name)
		var typ Expr

		if int32(len(names)) == 1 && p.Tok == token.Lbrack {
			typ = p.arrayOrTArgs()
			if idxTyp, ok := AsIndexExpr(typ); ok {

				idxTyp.X = exprOf(unsafe.Pointer(name), ExprName)
				idxTag := p.oliteral()
				_ = idxTag
				p.addField(styp, pos, nil, exprOf(unsafe.Pointer(idxTyp), ExprIndex), idxTag)
				break
			}
		} else {

			typ = p.type_()
		}
		tag := p.oliteral()
		for _, nm := range names {
			_ = nm
			p.addField(styp, nm.Pos(), nm, typ, tag)
		}
	case token.Star:
		p.Next()
		var typ Expr
		if p.Tok == token.Lparen {

			p.syntaxError(moxierun.Lit("cannot parenthesize embedded type"))
			p.Next()
			typ = p.qualifiedName(nil)
			p.got(token.Rparen)
		} else {

			typ = p.qualifiedName(nil)
		}
		tag := p.oliteral()
		p.addField(styp, pos, nil, p.newIndirect(pos, typ), tag)
	case token.Lparen:
		p.syntaxError(moxierun.Lit("cannot parenthesize embedded type"))
		p.Next()
		var typ Expr
		if p.Tok == token.Star {

			starPos := p.pos()
			_ = starPos
			p.Next()
			typ = p.newIndirect(starPos, p.qualifiedName(nil))
		} else {

			typ = p.qualifiedName(nil)
		}
		p.got(token.Rparen)
		tag := p.oliteral()
		p.addField(styp, pos, nil, typ, tag)
	default:
		p.syntaxError(moxierun.Lit("expected field name or embedded type"))
		p.advance(token.Semi, token.Rbrace)
	}
}

func (p *Parser) arrayOrTArgs() (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).arrayOrTArgs called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("arrayOrTArgs")))
	}
	pos := p.pos()
	_ = pos
	p.want(token.Lbrack)
	if p.got(token.Rbrack) {
		return p.sliceType(pos)
	}

	n, comma := p.typeList(false)
	_ = n
	_ = comma
	p.want(token.Rbrack)
	if !comma {
		if elem := p.typeOrNil(); !elem.IsNil() {

			arrT := (*ArrayType)(p.nodeAlloc(unsafe.Sizeof(ArrayType{})))
			_ = arrT
			arrT.pos = pos
			arrT.Len = n
			arrT.Elem = elem
			return exprOf(unsafe.Pointer(arrT), ExprArrayType)
		}
	}

	idxT := (*IndexExpr)(p.nodeAlloc(unsafe.Sizeof(IndexExpr{})))
	_ = idxT
	idxT.pos = pos

	idxT.Index = n
	return exprOf(unsafe.Pointer(idxT), ExprIndex)
}

func (p *Parser) oliteral() (b *BasicLit) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).oliteral called on nil"))
	}
	if p.Tok == token.Literal {
		if p.enumDepth != 0 && p.Kind == token.StringLit {
			p.enumText = true
		}
		b = (*BasicLit)(p.nodeAlloc(unsafe.Sizeof(BasicLit{})))
		b.pos = p.pos()
		b.Value = p.arenaBytes([]byte(p.Lit))
		b.Kind = p.Kind
		b.Bad = p.Bad
		p.Next()
		return b
	}
	return nil
}

func (p *Parser) methodDecl() (f *Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).methodDecl called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("methodDecl")))
	}
	f = (*Field)(p.nodeAlloc(unsafe.Sizeof(Field{})))
	f.pos = p.pos()
	name := p.name()
	_ = name
	var context = moxierun.Lit("interface method")
	_ = context
	switch p.Tok {
	case token.Lparen:

		f.Name = name
		_, ft := p.funcType(context)
		f.Type = exprOf(unsafe.Pointer(ft), ExprFuncType)
	case token.Lbrack:

		pos := p.pos()
		p.Next()

		if p.Tok == token.Rbrack {

			rbPos := p.pos()
			_ = rbPos
			p.Next()
			if p.Tok == token.Lparen {

				p.errorAt(rbPos, moxierun.Lit("empty type parameter list"))
				f.Name = name
				_, ft := p.funcType(context)
				_ = ft
				f.Type = exprOf(unsafe.Pointer(ft), ExprFuncType)
			} else {
				p.errorAt(rbPos, moxierun.Lit("empty type argument list"))
				f.Type = exprOf(unsafe.Pointer(name), ExprName)
			}
			break
		}

		list := p.paramList(nil, Expr{}, token.Rbrack, false, false)
		if int32(len(list)) == 0 {

			if p.Tok == token.Lparen {
				f.Name = name
				_, ft := p.funcType(context)
				_ = ft
				f.Type = exprOf(unsafe.Pointer(ft), ExprFuncType)
			} else {
				f.Type = exprOf(unsafe.Pointer(name), ExprName)
			}
			break
		}

		if list[0].Name != nil {

			f.Name = name
			_, ft := p.funcType(context)
			_ = ft
			f.Type = exprOf(unsafe.Pointer(ft), ExprFuncType)
			p.errorAt(pos, moxierun.Lit("interface method must have no type parameters"))
			break
		}

		t := (*IndexExpr)(p.nodeAlloc(unsafe.Sizeof(IndexExpr{})))
		t.pos = pos
		t.X = exprOf(unsafe.Pointer(name), ExprName)
		if int32(len(list)) == 1 {
			t.Index = list[0].Type
		} else {

			l := (*ListExpr)(p.nodeAlloc(unsafe.Sizeof(ListExpr{})))
			_ = l
			l.pos = list[0].Pos()
			l.ElemList = p.newExprs(int32(int32(len(list))))
			for __moxie_i := range list {
				_ = __moxie_i
				var i int32 = int32(__moxie_i)
				_ = i
				l.ElemList[i] = list[i].Type
			}
			t.Index = exprOf(unsafe.Pointer(l), ExprList)
		}
		f.Type = exprOf(unsafe.Pointer(t), ExprIndex)
	default:

		f.Type = p.qualifiedName(name)
	}
	return f
}

func (p *Parser) embeddedElem(f *Field) (fv *Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).embeddedElem called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("embeddedElem")))
	}
	if f == nil {
		f = (*Field)(p.nodeAlloc(unsafe.Sizeof(Field{})))
		f.pos = p.pos()
		f.Type = p.embeddedTerm()
	}
	for p.Tok == token.OperatorType && p.Op == token.Or {
		t := (*Operation)(p.nodeAlloc(unsafe.Sizeof(Operation{})))
		_ = t
		t.pos = p.pos()
		t.Op = token.Or
		p.Next()
		t.X = f.Type
		t.Y = p.embeddedTerm()
		f.Type = exprOf(unsafe.Pointer(t), ExprOperation)
	}
	return f
}

func (p *Parser) embeddedTerm() (e Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).embeddedTerm called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("embeddedTerm")))
	}
	if p.Tok == token.OperatorType && p.Op == token.Tilde {
		op := (*Operation)(p.nodeAlloc(unsafe.Sizeof(Operation{})))
		_ = op
		op.pos = p.pos()
		op.Op = token.Tilde
		p.Next()
		op.X = p.type_()
		return exprOf(unsafe.Pointer(op), ExprOperation)
	}
	et := p.typeOrNil()
	_ = et
	if et.IsNil() {
		et = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
		p.syntaxError(moxierun.Lit("expected ~ term or type"))
		p.advance(token.OperatorType, token.Semi, token.Rparen, token.Rbrack, token.Rbrace)
	}
	return et
}

func (p *Parser) paramDeclOrNil(name *Name, follow token.Token) (f *Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).paramDeclOrNil called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("paramDeclOrNil")))
	}

	typeSetsOk := follow == token.Rbrack
	_ = typeSetsOk
	pos := p.pos()
	_ = pos
	if name != nil {
		pos = name.pos
	} else if typeSetsOk && p.Tok == token.OperatorType && p.Op == token.Tilde {

		return p.embeddedElem(nil)
	}
	f = (*Field)(p.nodeAlloc(unsafe.Sizeof(Field{})))
	f.pos = pos
	if p.Tok == token.NameType || name != nil {

		if name == nil {
			name = p.name()
		}
		if p.Tok == token.Lbrack {

			f.Type = p.arrayOrTArgs()
			if typ, ok := AsIndexExpr(f.Type); ok {

				typ.X = exprOf(unsafe.Pointer(name), ExprName)
			} else {

				f.Name = name
			}
			if typeSetsOk && p.Tok == token.OperatorType && p.Op == token.Or {

				f = p.embeddedElem(f)
			}
			return f
		}
		if p.Tok == token.Dot {

			f.Type = p.qualifiedName(name)
			if typeSetsOk && p.Tok == token.OperatorType && p.Op == token.Or {

				f = p.embeddedElem(f)
			}
			return f
		}
		if typeSetsOk && p.Tok == token.OperatorType && p.Op == token.Or {

			f.Type = exprOf(unsafe.Pointer(name), ExprName)
			return p.embeddedElem(f)
		}
		f.Name = name
	}
	if p.Tok == token.DotDotDot {

		t := (*DotsType)(p.nodeAlloc(unsafe.Sizeof(DotsType{})))
		_ = t
		t.pos = p.pos()
		p.Next()
		t.Elem = p.typeOrNil()
		if t.Elem.IsNil() {
			f.Type = exprOf(unsafe.Pointer(p.badExpr()), ExprBad)
			p.syntaxError(moxierun.Lit("... is missing type"))
		} else {
			f.Type = exprOf(unsafe.Pointer(t), ExprDots)
		}
		return f
	}
	if typeSetsOk && p.Tok == token.OperatorType && p.Op == token.Tilde {

		f.Type = p.embeddedElem(nil).Type
		return f
	}
	f.Type = p.typeOrNil()
	if typeSetsOk && p.Tok == token.OperatorType && p.Op == token.Or && !f.Type.IsNil() {

		f = p.embeddedElem(f)
	}
	if f.Name != nil || !f.Type.IsNil() {
		return f
	}
	p.syntaxError(moxierun.Concat(moxierun.Lit("expected "), []byte(tokstring(follow))))
	p.advance(token.Comma, follow)
	return nil
}

func (p *Parser) paramList(name *Name, typ Expr, closeTok token.Token, requireNames bool, dddok bool) (list []*Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).paramList called on nil"))
	}
	if trace {
		defer p.traceEnd(p.trace(moxierun.Lit("paramList")))
	}

	if name != nil && !typ.IsNil() && p.Tok == closeTok {
		p.Next()
		par := (*Field)(p.nodeAlloc(unsafe.Sizeof(Field{})))
		_ = par
		par.pos = name.pos
		par.Name = name
		par.Type = typ
		var one []*Field
		_ = one
		p.growFields(&one, par)
		return one
	}
	var named int32
	_ = named
	var typed int32
	_ = typed
	var end token.Pos
	_ = end

	failed := false
	_ = failed
	for p.Tok != token.EOF && p.Tok != closeTok {
		var par *Field
		_ = par
		if !typ.IsNil() {
			if debug && name == nil {
				moxierun.Fatal(moxierun.Lit("initial type provided without name"))
			}
			par = (*Field)(p.nodeAlloc(unsafe.Sizeof(Field{})))
			par.pos = name.pos
			par.Name = name
			par.Type = typ
		} else {
			par = p.paramDeclOrNil(name, closeTok)
		}
		name = nil
		typ = Expr{}
		if par != nil {
			if debug && par.Name == nil && par.Type.IsNil() {
				moxierun.Fatal(moxierun.Lit("parameter without name or type"))
			}
			if par.Name != nil && !par.Type.IsNil() {
				named++
			}
			if !par.Type.IsNil() {
				typed++
			}
			p.growFields(&list, par)
		}
		more, ok := p.listSep(moxierun.Lit("parameter list"), token.Comma, closeTok)
		_ = more
		_ = ok
		if !ok {
			failed = true
			break
		}
		if !more {
			break
		}
	}
	end = p.pos()
	if !failed {
		p.want(closeTok)
	}
	if int32(len(list)) == 0 {
		return
	}

	if named == 0 && !requireNames {

		for _, par := range list {
			_ = par
			if parTyp := par.Name; parTyp != nil {
				par.Type = exprOf(unsafe.Pointer(parTyp), ExprName)
				par.Name = nil
			}
		}
	} else if named != int32(len(list)) {

		var errPos token.Pos
		_ = errPos
		var curTyp Expr
		_ = curTyp
		for i := int32(int32(len(list)) - 1); i >= 0; i-- {
			par := list[i]
			_ = par
			if !par.Type.IsNil() {
				curTyp = par.Type
				if par.Name == nil {
					errPos = curTyp.Pos()
					par.Name = p.NewName(errPos, moxierun.Lit("_"))
				}
			} else if !curTyp.IsNil() {
				par.Type = curTyp
			} else {

				errPos = par.Name.Pos()
				t := p.badExpr()
				_ = t
				t.pos = errPos
				par.Type = exprOf(unsafe.Pointer(t), ExprBad)
			}
		}
		if errPos.IsKnown() {

			var msg []byte
			_ = msg
			if named == typed {
				errPos = end
				if requireNames {
					msg = moxierun.Lit("missing type constraint")
				} else {
					msg = moxierun.Lit("missing parameter type")
				}
			} else {
				if requireNames {
					msg = moxierun.Lit("missing type parameter name")

					if int32(len(list)) == 1 {
						msg = moxierun.Concat([]byte(msg), moxierun.Lit(" or invalid array length"))
					}
				} else {
					msg = moxierun.Lit("missing parameter name")
				}
			}
			p.syntaxErrorAt(errPos, []byte(msg))
		}
	}

	return
}

func (p *Parser) badExpr() (b *BadExpr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).badExpr called on nil"))
	}
	b = (*BadExpr)(p.nodeAlloc(unsafe.Sizeof(BadExpr{})))
	b.pos = p.pos()
	return b
}
