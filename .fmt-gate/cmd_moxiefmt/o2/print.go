package main

import (
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxielang.dev/src/bytes"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

var maxWidth = int32(80)

var tabWidth = int32(4)

type printer struct {
	buf      *bytes.Buffer
	arena    *runtime.Arena
	indent   int32
	col      int32
	comments []*syntax.Comment
	next     int32
	cmtLine  uint32
	sub      *printer
	subIn    bool
}

func newSub(p *printer) (q *printer) {
	if p.subIn || p.sub == nil {

		q = newPrinterIn(p.arena, 0)
		q.indent = p.indent
		q.col = p.col
		q.comments = p.comments
		q.next = p.next
		return q
	}
	q = p.sub
	q.buf.Reset()
	q.indent = p.indent
	q.col = p.col
	q.comments = p.comments
	q.next = p.next
	q.cmtLine = p.cmtLine
	p.subIn = true
	return q
}

func (p *printer) releaseSub(q *printer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).releaseSub called on nil"))
	}
	if q == p.sub {
		p.subIn = false
	}
}

func newPrinterIn(arena *runtime.Arena, hint int32) (p *printer) {
	storage := []byte{}
	_ = storage
	if hint > 0 {
		raw := runtime.ArenaAlloc(arena, uintptr(hint))
		_ = raw
		storage = moxierun.Resize(unsafe.Slice((*byte)(raw), hint), 0)
	}
	p = (*printer)(runtime.ArenaAlloc(arena, unsafe.Sizeof(printer{})))
	*p = printer{buf: bytes.NewBufferArena(storage, arena), arena: arena}
	return p
}

func newPrinter(f *syntax.File, hint int32, arena *runtime.Arena) (p *printer) {
	p = newPrinterIn(arena, hint)
	p.comments = f.Comments
	return p
}

func (p *printer) out(s []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).out called on nil"))
	}
	p.buf.Write(s)
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == '\n' {
			p.col = 0
		} else if s[i] == '\t' {
			p.col = (p.col/tabWidth + 1) * tabWidth
		} else {
			p.col++
		}
	}
}

func (p *printer) outTab() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).outTab called on nil"))
	}
	p.out([]byte{'\t'})
}

func (p *printer) newline() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).newline called on nil"))
	}
	p.out([]byte{'\n'})
	p.col = 0
}

func (p *printer) indentTo(n int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).indentTo called on nil"))
	}
	for p.col < n*tabWidth {
		p.outTab()
	}
}

func later(a token.Pos, b token.Pos) (yes bool) {
	if a.Line() != b.Line() {
		return a.Line() > b.Line()
	}
	return a.Col() > b.Col()
}

func (p *printer) before(pos token.Pos) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).before called on nil"))
	}
	for p.next < int32(int32(len(p.comments))) {
		c := p.comments[p.next]
		_ = c
		if later(c.Slash, pos) {
			return
		}
		p.emitCommentRun(p.indent, pos)
	}
}

func (p *printer) emitComment(c *syntax.Comment, indent int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).emitComment called on nil"))
	}
	p.indentTo(indent)
	if body, isPara := commentBody([]byte(c.Text)); isPara {
		p.outWrapped(body, indent)
		return
	}
	p.out([]byte(c.Text))
	p.newline()
}

func (p *printer) emitCommentRun(indent int32, limit token.Pos) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).emitCommentRun called on nil"))
	}
	if p.next >= int32(int32(len(p.comments))) {
		return
	}
	c := p.comments[p.next]
	_ = c

	if p.cmtLine != 0 && c.Slash.Line() > p.cmtLine+1 && !p.atBlankLine() {
		p.newline()
	}
	para, isPara := commentBody([]byte(c.Text))
	_ = para
	_ = isPara
	if isPara && int32(len(para)) == 0 {

		p.indentTo(indent)
		p.out(moxierun.Lit("//"))
		p.newline()
		p.cmtLine = c.Slash.Line()
		p.next++
		return
	}
	if !isPara {
		p.emitComment(c, indent)
		p.cmtLine = c.Slash.Line()
		p.next++
		return
	}
	last := c.Slash.Line()
	_ = last

	joinable := !endsSentence(para)
	_ = joinable
	p.next++
	for p.next < int32(int32(len(p.comments))) {
		cc := p.comments[p.next]
		_ = cc
		body, ok := commentBody([]byte(cc.Text))
		_ = body
		_ = ok
		if !ok {
			break
		}

		if later(cc.Slash, limit) || cc.Slash.Line() != last+1 || int32(len(body)) == 0 || !joinable {
			break
		}
		if int32(len(para)) > 0 {
			para = moxierun.Push(para, ' ')
		}
		for i := int32(0); i < int32(int32(len(body))); i++ {
			para = moxierun.Push(para, body[i])
		}
		last = cc.Slash.Line()
		joinable = !endsSentence(body)
		p.next++
	}
	p.cmtLine = last
	p.outWrapped(para, indent)
}

func (p *printer) trailingComment(line uint32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).trailingComment called on nil"))
	}
	if p.next >= int32(int32(len(p.comments))) {
		return
	}
	c := p.comments[p.next]
	_ = c
	if c.Slash.Line() != line {
		return
	}
	body := []byte(c.Text)
	_ = body
	if int32(len(body)) < 2 || body[0] != '/' || (body[1] != '/' && body[1] != '*') {
		return
	}
	if body[1] == '*' && !endsOnOneLine([]byte(body)) {
		return
	}

	p.out([]byte{' '})
	p.out([]byte(body))
	p.next++
}

func endsOnOneLine(body []byte) (yes bool) {
	n := int32(int32(len(body)))
	_ = n
	return n >= 4 && body[n-1] == '/' && body[n-2] == '*'
}

func (p *printer) atBlankLine() (yes bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).atBlankLine called on nil"))
	}
	b := p.buf.Bytes()
	_ = b
	n := int32(int32(len(b))) - 1
	_ = n

	for n >= 0 && (b[n] == ' ' || b[n] == '\t') {
		n--
	}
	return n >= 1 && b[n] == '\n' && b[n-1] == '\n'
}

func endsSentence(body []byte) (yes bool) {
	if int32(len(body)) == 0 {
		return true
	}
	c := body[int32(len(body))-1]
	_ = c
	return c == '.' || c == ':' || c == '!' || c == '?'
}

func commentBody(text []byte) (body []byte, ok bool) {
	if int32(len(text)) < 2 || text[0] != '/' || text[1] != '/' {
		return nil, false
	}

	if int32(len(text)) > 2 && text[2] != ' ' && text[2] != '\t' {
		return nil, false
	}
	body = moxierun.Reslice(text, int32(2), int32(len(text)))
	if int32(len(body)) > 0 && body[0] == ' ' {
		body = moxierun.Reslice(body, int32(1), int32(len(body)))
	}
	return []byte(body), true
}

func (p *printer) outWrapped(body []byte, indent int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).outWrapped called on nil"))
	}
	prefix := moxierun.Lit("// ")
	_ = prefix
	p.indentTo(indent)
	p.out(prefix)
	lineLen := int32(int32(len(prefix)))
	_ = lineLen
	room := maxWidth - indent*tabWidth
	_ = room
	firstOnLine := true
	_ = firstOnLine
	start := int32(0)
	_ = start
	for i := int32(0); i <= int32(int32(len(body))); i++ {
		if i < int32(int32(len(body))) && body[i] != ' ' {
			continue
		}
		if i == start {
			start = i + 1
			continue
		}
		word := moxierun.Reslice(body, int32(start), int32(i))
		_ = word
		if !firstOnLine && lineLen+1+int32(int32(len(word))) > room {
			p.newline()
			p.indentTo(indent)
			p.out(prefix)
			lineLen = int32(int32(len(prefix)))
			firstOnLine = true
		}
		if !firstOnLine {
			p.out([]byte{' '})
			lineLen++
		}
		p.out(word)
		lineLen += int32(int32(len(word)))
		firstOnLine = false
		start = i + 1
	}
	p.newline()
}

func printFile(f *syntax.File, hint int32, arena *runtime.Arena) (out []byte) {
	p := newPrinter(f, hint, arena)
	_ = p
	if f.PkgName != nil {
		p.before(f.PkgName.Pos())
	}
	p.out(moxierun.Lit("package "))
	p.name(f.PkgName)
	p.newline()
	p.decls(f.DeclList)
	p.before(f.EOF)
	for p.next < int32(int32(len(p.comments))) {
		p.emitCommentRun(0, p.comments[p.next].Slash)
	}
	return []byte(normalise(p.buf.Bytes()))
}

func normalise(out []byte) (dst []byte) {
	dst = make([]byte, int32(int32(len(out))))
	n := int32(0)
	_ = n
	blank := false
	_ = blank
	for i := int32(0); i < int32(int32(len(out))); i++ {
		if out[i] != '\n' {
			dst[n] = out[i]
			n++
			blank = false
			continue
		}

		j := n - 1
		_ = j
		for j >= 0 && dst[j] != '\n' {
			j--
		}
		line := moxierun.Reslice(dst, int32(j+1), int32(n))
		_ = line
		if isSpaceOnly(line) {
			if blank {
				continue
			}

			k := i + 1
			_ = k
			for k < int32(int32(len(out))) && (out[k] == '\t' || out[k] == ' ') {
				k++
			}
			if k < int32(int32(len(out))) && (out[k] == '}' || out[k] == ')') {
				continue
			}
			blank = true
			dst[n] = out[i]
			n++
			continue
		}
		blank = false
		last := line[int32(len(line))-1]
		_ = last
		if (last == '{' || last == '(') && i+1 < int32(int32(len(out))) && out[i+1] == '\n' {
			continue
		}
		dst[n] = out[i]
		n++
	}
	return []byte(moxierun.Reslice(dst, int32(0), int32(n)))
}

func isSpaceOnly(line []byte) (yes bool) {
	for i := int32(0); i < int32(int32(len(line))); i++ {
		if line[i] != '\t' && line[i] != ' ' && line[i] != '\r' {
			return false
		}
	}
	return true
}

func groupOf(d syntax.Decl) (g *syntax.Group) {
	switch d.KindOf() {
	case syntax.DeclImport:
		v, _ := syntax.AsImportDecl(d)
		return v.Group
	case syntax.DeclConst:
		v, _ := syntax.AsConstDecl(d)
		return v.Group
	case syntax.DeclVar:
		v, _ := syntax.AsVarDecl(d)
		return v.Group
	case syntax.DeclType:
		v, _ := syntax.AsTypeDecl(d)
		return v.Group
	}
	return nil
}

func keyword(d syntax.Decl) (kw []byte) {
	switch d.KindOf() {
	case syntax.DeclImport:
		return moxierun.Lit("import")
	case syntax.DeclConst:
		v, _ := syntax.AsConstDecl(d)
		if v.Enum {
			return moxierun.Lit("enum")
		}
		return moxierun.Lit("const")
	case syntax.DeclVar:
		return moxierun.Lit("var")
	case syntax.DeclType:
		return moxierun.Lit("type")
	}
	return moxierun.Lit("")
}

func (p *printer) decls(list []syntax.Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).decls called on nil"))
	}
	i := int32(0)
	_ = i
	for i < int32(int32(len(list))) {
		p.newline()
		d := list[i]
		_ = d
		g := groupOf(d)
		_ = g
		if g == nil {
			p.decl(d)
			i++
			continue
		}
		j := i + 1
		_ = j
		for j < int32(int32(len(list))) && groupOf(list[j]) == g {
			j++
		}
		p.declGroup(moxierun.Reslice(list, int32(i), int32(j)))
		i = j
	}
}

func (p *printer) declGroup(list []syntax.Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).declGroup called on nil"))
	}
	p.before(list[0].Pos())
	p.out(keyword(list[0]))
	p.out(moxierun.Lit(" ("))
	p.newline()
	p.indent++
	for i := int32(0); i < int32(int32(len(list))); i++ {
		p.before(list[i].Pos())

		if i > 0 && list[0].KindOf() == syntax.DeclImport && func() uint32 {
			__moxie_recv := list[i].Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}() > func() uint32 {
			__moxie_recv := list[i-1].Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}()+1 {
			p.newline()
		}
		p.indentTo(p.indent)
		p.spec(list[i])
		p.trailingComment(func() uint32 {
			__moxie_recv := list[i].Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
		p.newline()
	}
	p.indent--
	p.indentTo(p.indent)
	p.out([]byte{')'})
	p.newline()
}

func (p *printer) decl(d syntax.Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).decl called on nil"))
	}
	p.before(d.Pos())
	switch d.KindOf() {
	case syntax.DeclImport:
		p.out(moxierun.Lit("import "))
		p.spec(d)
		p.newline()
	case syntax.DeclConst, syntax.DeclVar:

		p.spec(d)
		p.trailingComment(func() uint32 {
			__moxie_recv := d.Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
		p.newline()
	case syntax.DeclType:
		p.out(moxierun.Lit("type "))
		p.spec(d)
		p.trailingComment(func() uint32 {
			__moxie_recv := d.Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
		p.newline()
	case syntax.DeclFunc:
		v, _ := syntax.AsFuncDecl(d)
		p.funcDecl(v)
	default:
		moxierun.Fatal(moxierun.Lit("moxiefmt: unsupported declaration kind"))
	}
}

func (p *printer) spec(d syntax.Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).spec called on nil"))
	}
	switch d.KindOf() {
	case syntax.DeclImport:
		v, _ := syntax.AsImportDecl(d)
		if v.LocalPkgName != nil {
			p.name(v.LocalPkgName)
			p.out([]byte{' '})
		}
		if v.Path != nil {
			p.out([]byte(v.Path.Value))
		}
	case syntax.DeclConst:
		v, _ := syntax.AsConstDecl(d)
		p.names(v.NameList)
		if !v.Type.IsNil() {
			p.out([]byte{' '})
			p.expr(v.Type)
		}
		if !v.Values.IsNil() {
			p.out(moxierun.Lit(" = "))
			p.expr(v.Values)
		}
	case syntax.DeclVar:
		v, _ := syntax.AsVarDecl(d)
		p.names(v.NameList)
		if !v.Type.IsNil() {
			p.out([]byte{' '})
			p.expr(v.Type)
		}
		if !v.Values.IsNil() {
			p.out(moxierun.Lit(" = "))
			p.expr(v.Values)
		}
	case syntax.DeclType:
		v, _ := syntax.AsTypeDecl(d)
		p.name(v.Name)
		if v.TParamList != nil {
			p.out([]byte{'['})
			p.fields(v.TParamList)
			p.out([]byte{']'})
		}
		if v.Alias {
			p.out(moxierun.Lit(" = "))
		} else {
			p.out([]byte{' '})
		}
		p.expr(v.Type)
	default:
		moxierun.Fatal(moxierun.Lit("moxiefmt: unsupported declaration spec"))
	}
}

func (p *printer) funcDecl(d *syntax.FuncDecl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).funcDecl called on nil"))
	}
	p.out(moxierun.Lit("func "))
	if d.Recv != nil {
		p.out([]byte{'('})
		p.field(d.Recv)
		p.out(moxierun.Lit(") "))
	}
	p.name(d.Name)
	if d.TParamList != nil {
		p.out([]byte{'['})
		p.fields(d.TParamList)
		p.out([]byte{']'})
	}
	if d.Type != nil {
		p.funcTypeTail(d.Type)
	}
	if d.Body != nil {
		p.out([]byte{' '})
		p.block(d.Body, false)
	}
	p.newline()
}

func (p *printer) names(list []*syntax.Name) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).names called on nil"))
	}
	for i := int32(0); i < int32(int32(len(list))); i++ {
		if i > 0 {
			p.out(moxierun.Lit(", "))
		}
		p.name(list[i])
	}
}

func (p *printer) name(n *syntax.Name) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).name called on nil"))
	}
	if n == nil {
		return
	}
	p.out([]byte(n.Value))
}

func (p *printer) expr(e syntax.Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).expr called on nil"))
	}
	if e.IsNil() {
		return
	}
	switch e.KindOf() {
	case syntax.ExprName:
		v, _ := syntax.AsName(e)
		p.out([]byte(v.Value))
	case syntax.ExprBasicLit:
		v, _ := syntax.AsBasicLit(e)
		p.out([]byte(v.Value))
	case syntax.ExprParen:
		v, _ := syntax.AsParenExpr(e)
		p.out([]byte{'('})
		p.expr(v.X)
		p.out([]byte{')'})
	case syntax.ExprSelector:
		v, _ := syntax.AsSelectorExpr(e)
		p.expr(v.X)
		p.out([]byte{'.'})
		p.name(v.Sel)
	case syntax.ExprIndex:
		v, _ := syntax.AsIndexExpr(e)
		p.expr(v.X)
		p.out([]byte{'['})
		p.expr(v.Index)
		p.out([]byte{']'})
	case syntax.ExprSlice:
		v, _ := syntax.AsSliceExpr(e)
		p.expr(v.X)
		p.out([]byte{'['})
		p.expr(v.Index[0])
		p.out([]byte{':'})
		p.expr(v.Index[1])
		if !v.Index[2].IsNil() {
			p.out([]byte{':'})
			p.expr(v.Index[2])
		}
		p.out([]byte{']'})
	case syntax.ExprCall:
		v, _ := syntax.AsCallExpr(e)
		if v.Alloc && int32(int32(len(v.ArgList))) >= 2 {

			if int32(int32(len(v.ArgList))) == 2 && v.ArgList[0].KindOf() == syntax.ExprChanType {
				if lit, ok := syntax.AsBasicLit(v.ArgList[1]); ok && moxierun.BytesEqual([]byte(lit.Value), moxierun.Lit("1")) {

					p.expr(v.ArgList[0])
					p.out(moxierun.Lit("{}"))
					return
				}
			}
			p.expr(v.ArgList[0])
			p.out(moxierun.Lit("{:"))
			p.expr(v.ArgList[1])
			if int32(int32(len(v.ArgList))) > 2 {
				p.out([]byte{':'})
				p.expr(v.ArgList[2])
			}
			p.out([]byte{'}'})
			return
		}
		p.expr(v.Fun)
		p.out([]byte{'('})
		for i := int32(0); i < int32(int32(len(v.ArgList))); i++ {
			if i > 0 {
				p.out(moxierun.Lit(", "))
			}
			p.expr(v.ArgList[i])
		}
		if v.HasDots {
			p.out(moxierun.Lit("..."))
		}
		p.out([]byte{')'})
	case syntax.ExprOperation:
		v, _ := syntax.AsOperation(e)
		if v.Y.IsNil() {
			p.out([]byte(v.Op.String()))
			p.expr(v.X)
			return
		}
		p.expr(v.X)
		p.out([]byte{' '})
		p.out([]byte(v.Op.String()))
		p.out([]byte{' '})
		p.expr(v.Y)
	case syntax.ExprCompositeLit:
		v, _ := syntax.AsCompositeLit(e)
		p.expr(v.Type)
		p.out([]byte{'{'})
		for i := int32(0); i < int32(int32(len(v.ElemList))); i++ {
			if i > 0 {
				p.out(moxierun.Lit(", "))
			}
			p.expr(v.ElemList[i])
		}
		p.out([]byte{'}'})
	case syntax.ExprKeyValue:
		v, _ := syntax.AsKeyValueExpr(e)
		p.expr(v.Key)
		p.out(moxierun.Lit(": "))
		p.expr(v.Value)
	case syntax.ExprArrayType:
		v, _ := syntax.AsArrayType(e)
		p.out([]byte{'['})
		if v.Len.IsNil() {
			p.out(moxierun.Lit("..."))
		} else {
			p.expr(v.Len)
		}
		p.out([]byte{']'})
		p.expr(v.Elem)
	case syntax.ExprSliceType:
		v, _ := syntax.AsSliceType(e)
		p.out(moxierun.Lit("[]"))
		p.expr(v.Elem)
	case syntax.ExprDots:
		v, _ := syntax.AsDotsType(e)
		p.out(moxierun.Lit("..."))
		p.expr(v.Elem)
	case syntax.ExprMapType:
		v, _ := syntax.AsMapType(e)
		p.out(moxierun.Lit("map["))
		p.expr(v.Key)
		p.out([]byte{']'})
		p.expr(v.Value)
	case syntax.ExprChanType:
		v, _ := syntax.AsChanType(e)
		if v.Dir == syntax.RecvOnly {
			p.out(moxierun.Lit("<-chan "))
		} else if v.Dir == syntax.SendOnly {
			p.out(moxierun.Lit("chan<- "))
		} else {
			p.out(moxierun.Lit("chan "))
		}
		p.expr(v.Elem)
	case syntax.ExprStructType:
		v, _ := syntax.AsStructType(e)
		p.out(moxierun.Lit("struct{"))
		p.fieldList(v.FieldList, v.TagList, false)
		p.out([]byte{'}'})
	case syntax.ExprInterfaceType:
		v, _ := syntax.AsInterfaceType(e)
		p.out(moxierun.Lit("interface{"))
		p.fieldList(v.MethodList, nil, true)
		p.out([]byte{'}'})
	case syntax.ExprFuncType:
		v, _ := syntax.AsFuncType(e)
		p.out(moxierun.Lit("func"))
		p.funcTypeTail(v)
	case syntax.ExprFuncLit:
		v, _ := syntax.AsFuncLit(e)
		p.out(moxierun.Lit("func"))
		p.funcTypeTail(v.Type)
		p.out([]byte{' '})
		p.block(v.Body, false)
	case syntax.ExprList:
		v, _ := syntax.AsListExpr(e)
		for i := int32(0); i < int32(int32(len(v.ElemList))); i++ {
			if i > 0 {
				p.out(moxierun.Lit(", "))
			}
			p.expr(v.ElemList[i])
		}
	case syntax.ExprTypeSwitchGuard:
		v, _ := syntax.AsTypeSwitchGuard(e)
		if v.Lhs != nil {
			p.name(v.Lhs)
			p.out(moxierun.Lit(" := "))
		}
		p.expr(v.X)
		p.out(moxierun.Lit(".(type)"))
	case syntax.ExprAssert:
		v, _ := syntax.AsAssertExpr(e)
		p.expr(v.X)
		p.out(moxierun.Lit(".("))
		p.expr(v.Type)
		p.out([]byte{')'})
	default:
		moxierun.Fatal(moxierun.Lit("moxiefmt: unsupported expression kind"))
	}
}

func (p *printer) funcTypeTail(t *syntax.FuncType) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).funcTypeTail called on nil"))
	}
	p.out([]byte{'('})
	p.fields(t.ParamList)
	p.out([]byte{')'})
	if int32(int32(len(t.ResultList))) > 0 {
		p.out(moxierun.Lit(" ("))
		p.fields(t.ResultList)
		p.out([]byte{')'})
	}
}

func (p *printer) fields(list []*syntax.Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).fields called on nil"))
	}
	for i := int32(0); i < int32(int32(len(list))); i++ {
		if i > 0 {
			p.out(moxierun.Lit(", "))
		}
		p.field(list[i])
	}
}

func (p *printer) field(f *syntax.Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).field called on nil"))
	}
	if f == nil {
		return
	}
	if f.Name != nil {
		p.name(f.Name)
		p.out([]byte{' '})
	}
	p.expr(f.Type)
}

func (p *printer) ifaceField(f *syntax.Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).ifaceField called on nil"))
	}
	if f == nil {
		return
	}
	if f.Name == nil {
		p.expr(f.Type)
		return
	}
	p.name(f.Name)
	if f.Type.KindOf() == syntax.ExprFuncType {
		ft, _ := syntax.AsFuncType(f.Type)
		_ = ft
		p.funcTypeTail(ft)
		return
	}
	p.out([]byte{' '})
	p.expr(f.Type)
}

func (p *printer) fieldList(list []*syntax.Field, tags []*syntax.BasicLit, iface bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*printer).fieldList called on nil"))
	}
	if int32(int32(len(list))) == 0 {
		return
	}
	p.newline()
	p.indent++
	for i := int32(0); i < int32(int32(len(list))); i++ {
		p.indentTo(p.indent)
		if iface {
			p.ifaceField(list[i])
		} else {
			p.field(list[i])
		}
		if tags != nil && i < int32(int32(len(tags))) && tags[i] != nil {
			p.out([]byte{' '})
			p.out([]byte(tags[i].Value))
		}
		p.newline()
	}
	p.indent--
	p.indentTo(p.indent)
}

//mxtogo:generated stringer
func (v printer) String() string {
	return string(moxierun.Render(v))
}
