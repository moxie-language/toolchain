package mxtogo

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"moxie/loader"

	"golang.org/x/tools/go/ast/astutil"
)

// A slice or map parameter is a reference to the caller's header.
//
// Moxie's push, pop and resize replace a slice's header, and Moxie has no
// aliasing, so a parameter is a copy - which means a push inside a callee is
// lost. The language rule is that the caller's header is what the callee gets:
// the parameter is emitted as a pointer to it, every use in the body
// dereferences that pointer, and every call to an emitted function passes the
// address of the argument. The rule lives in the type, not in a body, so two
// functions satisfying one function type agree on the ABI
// (docs/plan-slice-params.md).
//
// Text is excluded. string and []byte are one type, and the Go side declares
// io.Writer.Write(p []byte), io.Reader.Read(p []byte) and os.File's methods
// with a value parameter. A Moxie-declared io.Writer whose method took
// *[]byte would no longer accept an *os.File, so a text parameter stays a value
// copy and both spellings stay values, which keeps one function type from
// having two ABIs.
//
// A variadic parameter has no caller variable to write back to - the call
// materialises the slice - so it stays a value too. So does a parameter of a
// declaration the host provides, because the emitted Go body for it is Go
// code with Go's own convention.

// nativeFuncSet names every function whose body the host provides: a
// declaration with no Moxie body, or an //export / //go:wasmimport one. Those
// are Go code, so their parameters keep Go's value convention.
func nativeFuncSet(pkgs []*loader.Package) map[*types.Func]bool {
	out := map[*types.Func]bool{}
	for _, pkg := range pkgs {
		info := pkg.TypeInfo()
		if info == nil {
			continue
		}
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				fn, ok := info.Defs[fd.Name].(*types.Func)
				if !ok {
					continue
				}
				if fd.Body == nil || exportedDecl(fd.Doc) {
					out[fn] = true
				}
			}
		}
	}
	return out
}

func exportedDecl(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if strings.HasPrefix(c.Text, "//export ") || strings.HasPrefix(c.Text, "//go:wasmimport") {
			return true
		}
	}
	return false
}

func refParamType(t types.Type) bool {
	if t == nil {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Slice:
		return !isTextType(t)
	case *types.Map:
		return true
	}
	return false
}

// refParamAt reports whether parameter i of sig is a reference parameter. A
// variadic parameter is not (the call materialises the slice), and neither is
// any parameter of a generic function (Go cannot convert *S to *[]E, so one ABI
// at a declaration and another at an instantiated call site would not compile).
func refParamAt(sig *types.Signature, i int) bool {
	if sig == nil || i < 0 || i >= sig.Params().Len() {
		return false
	}
	if sig.Variadic() && i == sig.Params().Len()-1 {
		return false
	}
	if sig.TypeParams().Len() > 0 {
		return false
	}
	return refParamType(sig.Params().At(i).Type())
}

// refPass rewrites one file: the parameter types first, so the ABI is in every
// signature and function type, then every use and call site through the new
// pointers. It runs after all the type-directed passes, because it synthesises
// nodes the type checker never saw, and a later pass reading their type would
// find nothing.
type refPass struct {
	e       *emitter
	info    *types.Info
	pkg     *types.Package
	skip    map[*ast.FuncType]bool
	params  map[*types.Var]bool
	pending []ast.Stmt
	seq     int
}

func (e *emitter) refParams(file *ast.File) {
	p := &refPass{
		e:      e,
		info:   e.info,
		skip:   map[*ast.FuncType]bool{},
		params: map[*types.Var]bool{},
	}
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		fn, ok := e.info.Defs[fd.Name].(*types.Func)
		if !ok {
			continue
		}
		if p.pkg == nil {
			p.pkg = fn.Pkg()
		}
		// A declaration the host provides is Go code and keeps Go's value
		// parameters.
		if e.natives[fn] {
			p.skip[fd.Type] = true
		}
		// A generic function keeps value parameters. Its own type parameter can
		// be a slice (`S ~[]E`), and Go cannot convert *S to *[]E: one ABI at
		// the declaration and a different one at the instantiated call site
		// would not compile, so the whole function stays on the value
		// convention.
		if ft := fd.Type; ft.TypeParams != nil && len(ft.TypeParams.List) > 0 {
			p.skip[ft] = true
		}
	}
	p.signatures(file)
	for _, decl := range file.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
			fd.Body.List = p.stmts(fd.Body.List)
		}
	}
}

// signatures maps a slice or map parameter type to a pointer to it. The walk
// names the parameter vars as it goes, because once the type expression is
// wrapped the type checker can no longer say what it was.
func (p *refPass) signatures(file *ast.File) {
	ast.Inspect(file, func(n ast.Node) bool {
		switch d := n.(type) {
		case *ast.FuncDecl:
			if !p.skip[d.Type] {
				p.mapParams(d.Type.Params, true)
			}
		case *ast.FuncLit:
			p.mapParams(d.Type.Params, true)
		case *ast.FuncType:
			if !p.skip[d] {
				p.mapParams(d.Params, false)
			}
		}
		return true
	})
}

func (p *refPass) mapParams(fl *ast.FieldList, name bool) {
	if fl == nil {
		return
	}
	for _, f := range fl.List {
		if _, variadic := f.Type.(*ast.Ellipsis); variadic {
			continue
		}
		if !refParamType(p.info.TypeOf(f.Type)) {
			continue
		}
		if name {
			for _, id := range f.Names {
				if v, ok := p.info.Defs[id].(*types.Var); ok && id.Name != "_" {
					p.params[v] = true
				}
			}
		}
		f.Type = &ast.StarExpr{X: f.Type}
	}
}

// stmts rewrites a statement list. A call that needs a temporary for an
// argument contributes statements of its own, which go before the statement
// that holds the call.
func (p *refPass) stmts(list []ast.Stmt) []ast.Stmt {
	out := make([]ast.Stmt, 0, len(list))
	for _, st := range list {
		out = append(out, p.stmt(st)...)
	}
	return out
}

func (p *refPass) stmt(st ast.Stmt) []ast.Stmt {
	switch s := st.(type) {
	case *ast.BlockStmt:
		s.List = p.stmts(s.List)
	case *ast.IfStmt:
		s.Body.List = p.stmts(s.Body.List)
		if s.Else != nil {
			s.Else = p.one(p.stmt(s.Else))
		}
	case *ast.ForStmt:
		s.Body.List = p.stmts(s.Body.List)
	case *ast.RangeStmt:
		s.Body.List = p.stmts(s.Body.List)
	case *ast.SwitchStmt:
		s.Body.List = p.stmts(s.Body.List)
	case *ast.TypeSwitchStmt:
		s.Body.List = p.stmts(s.Body.List)
	case *ast.SelectStmt:
		s.Body.List = p.stmts(s.Body.List)
	case *ast.LabeledStmt:
		s.Stmt = p.one(p.stmt(s.Stmt))
	case *ast.CaseClause:
		pre := p.expressions(s.List)
		s.Body = append(pre, p.stmts(s.Body)...)
		return []ast.Stmt{s}
	case *ast.CommClause:
		var pre []ast.Stmt
		if s.Comm != nil {
			pre = p.statement(s.Comm)
		}
		s.Body = append(pre, p.stmts(s.Body)...)
		return []ast.Stmt{s}
	}
	pre := p.statement(st)
	if len(pre) == 0 {
		return []ast.Stmt{st}
	}
	return append(pre, st)
}

func (p *refPass) one(list []ast.Stmt) ast.Stmt {
	if len(list) == 1 {
		return list[0]
	}
	return &ast.BlockStmt{List: list}
}

// statement rewrites the expressions a statement owns and returns the
// temporaries they need.
func (p *refPass) statement(st ast.Stmt) []ast.Stmt {
	switch s := st.(type) {
	case *ast.AssignStmt:
		// (*a), x := ... is not a declaration in Go. The new names are
		// declared first and the := becomes =, before the identifiers are
		// wrapped.
		pre := p.splitDefine(s)
		for i := range s.Lhs {
			pre = append(pre, p.exprs(&s.Lhs[i])...)
		}
		for i := range s.Rhs {
			pre = append(pre, p.exprs(&s.Rhs[i])...)
		}
		return pre
	case *ast.ExprStmt:
		return p.exprs(&s.X)
	case *ast.ReturnStmt:
		var pre []ast.Stmt
		for i := range s.Results {
			pre = append(pre, p.exprs(&s.Results[i])...)
		}
		return pre
	case *ast.DeferStmt:
		var call ast.Expr = s.Call
		pre := p.exprs(&call)
		s.Call = call.(*ast.CallExpr)
		return pre
	case *ast.GoStmt:
		var call ast.Expr = s.Call
		pre := p.exprs(&call)
		s.Call = call.(*ast.CallExpr)
		return pre
	case *ast.SendStmt:
		pre := p.exprs(&s.Chan)
		return append(pre, p.exprs(&s.Value)...)
	case *ast.IncDecStmt:
		return p.exprs(&s.X)
	case *ast.DeclStmt:
		var pre []ast.Stmt
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok {
			return nil
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i := range vs.Values {
				pre = append(pre, p.exprs(&vs.Values[i])...)
			}
		}
		return pre
	case *ast.IfStmt:
		var pre []ast.Stmt
		if s.Init != nil {
			pre = append(pre, p.statement(s.Init)...)
		}
		return append(pre, p.exprs(&s.Cond)...)
	case *ast.ForStmt:
		var pre []ast.Stmt
		if s.Init != nil {
			pre = append(pre, p.statement(s.Init)...)
		}
		if s.Cond != nil {
			pre = append(pre, p.exprs(&s.Cond)...)
		}
		if s.Post != nil {
			// A temporary in the post statement has to be rebuilt every iteration,
			// so the post expression moves to the end of the body when it needs
			// one.
			if got := p.statement(s.Post); len(got) > 0 {
				s.Body.List = append(got, s.Body.List...)
				s.Body.List = append(s.Body.List, s.Post)
				s.Post = nil
			}
		}
		return pre
	case *ast.RangeStmt:
		return p.exprs(&s.X)
	case *ast.SwitchStmt:
		if s.Tag != nil {
			return p.exprs(&s.Tag)
		}
	case *ast.TypeSwitchStmt:
		if s.Assign != nil {
			return p.statement(s.Assign)
		}
	}
	return nil
}

// exprs rewrites one expression in place, collecting the temporaries the calls
// inside it need.
func (p *refPass) exprs(x *ast.Expr) []ast.Stmt {
	p.pending = nil
	*x = p.expr(*x)
	return p.pending
}

func (p *refPass) expressions(list []ast.Expr) []ast.Stmt {
	var pre []ast.Stmt
	for i := range list {
		pre = append(pre, p.exprs(&list[i])...)
	}
	return pre
}

func (p *refPass) expr(x ast.Expr) ast.Expr {
	if x == nil {
		return nil
	}
	res := astutil.Apply(x, func(c *astutil.Cursor) bool {
		if lit, ok := c.Node().(*ast.FuncLit); ok {
			// A literal's body is a statement list, not an expression: rewrite
			// it as one and keep the Apply out of it. p.pending is the pending
			// set of the enclosing expression, and the body has its own
			// statements, so it is saved across the descent - without this the
			// inner statement's temporaries were emitted twice, once inside the
			// literal and once before the statement holding it.
			outer := p.pending
			p.pending = nil
			lit.Body.List = p.stmts(lit.Body.List)
			p.pending = outer
			return false
		}
		return true
	}, func(c *astutil.Cursor) bool {
		switch n := c.Node().(type) {
		case *ast.Ident:
			if _, ok := p.refVar(n); ok {
				c.Replace(&ast.ParenExpr{X: &ast.StarExpr{X: n}})
			}
		case *ast.UnaryExpr:
			// &a on a reference parameter is the pointer itself: the emitted a
			// already is one.
			if n.Op != token.AND {
				return true
			}
			if pe, ok := n.X.(*ast.ParenExpr); ok {
				if st, ok := pe.X.(*ast.StarExpr); ok {
					if id, ok := st.X.(*ast.Ident); ok {
						if _, ref := p.refVar(id); ref {
							c.Replace(id)
						}
					}
				}
			}
		case *ast.CallExpr:
			p.args(n)
		}
		return true
	}).(ast.Expr)
	return res
}

// refVar reports whether x names a parameter that arrived as a pointer.
func (p *refPass) refVar(x ast.Expr) (*ast.Ident, bool) {
	id, ok := x.(*ast.Ident)
	if !ok {
		return nil, false
	}
	v, ok := p.info.ObjectOf(id).(*types.Var)
	if !ok || !p.params[v] {
		return nil, false
	}
	return id, true
}

// args gives every argument at a reference position the pointer the callee
// expects.
func (p *refPass) args(n *ast.CallExpr) {
	sig, ok := p.refCallee(n)
	if !ok || sig == nil {
		return
	}
	params := sig.Params()
	for i := range n.Args {
		if !refParamAt(sig, i) {
			continue
		}
		n.Args[i] = p.refArg(n.Args[i], params.At(i).Type())
	}
}

func (p *refPass) refArg(a ast.Expr, t types.Type) ast.Expr {
	var ptr ast.Expr
	var val types.Type
	// (*x) is the value a reference parameter stands for, so the pointer the
	// callee wants is x itself. This covers both the wrapping this pass did and
	// a source-level *p where p is already a pointer to a slice.
	if pe, ok := a.(*ast.ParenExpr); ok {
		if st, ok := pe.X.(*ast.StarExpr); ok {
			ptr = st.X
			if id, ok := st.X.(*ast.Ident); ok {
				if v, ok := p.info.ObjectOf(id).(*types.Var); ok {
					val = v.Type()
				}
			}
		}
	}
	if ptr == nil {
		if addressable(a, p.info) {
			ptr = &ast.UnaryExpr{Op: token.AND, X: a}
			val = p.info.TypeOf(a)
		} else {
			// A literal, a call result, a map index or an untyped nil has no
			// address. The value goes into a temporary of the parameter's own
			// type - the callee still gets a header it can grow, it just is not
			// a variable of the caller's that anyone sees.
			te := rewriteTypeExpr(typeToExpr(t, p.e.file.Name.Name, false))
			init := a
			if at := p.info.TypeOf(a); at != nil && !types.Identical(at, t) {
				// A named slice or map and its underlying are one type here;
				// Go needs the conversion written out.
				init = &ast.CallExpr{Fun: rewriteTypeExpr(typeToExpr(t, p.e.file.Name.Name, false)), Args: []ast.Expr{a}}
			}
			name := fmt.Sprintf("__moxie_ref%d", p.seq)
			p.seq++
			p.pending = append(p.pending, &ast.DeclStmt{Decl: &ast.GenDecl{
				Tok: token.VAR,
				Specs: []ast.Spec{&ast.ValueSpec{
					Names:  []*ast.Ident{ast.NewIdent(name)},
					Type:   te,
					Values: []ast.Expr{init},
				}},
			}})
			return &ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(name)}
		}
	}
	if t != nil && val != nil && !types.Identical(val, t) {
		// The emitted parameter is a pointer to the parameter's own type. A
		// named type over a slice and the slice itself are one type in Moxie,
		// so the pointer is converted rather than refused.
		return &ast.CallExpr{
			Fun:  &ast.StarExpr{X: rewriteTypeExpr(typeToExpr(t, p.e.file.Name.Name, false))},
			Args: []ast.Expr{ptr},
		}
	}
	return ptr
}

// splitDefine turns a := that reassigns a reference parameter into the
// declaration of the genuinely new names plus an assignment.
func (p *refPass) splitDefine(s *ast.AssignStmt) []ast.Stmt {
	if s.Tok != token.DEFINE {
		return nil
	}
	reassigns := false
	for _, l := range s.Lhs {
		if _, ref := p.refVar(l); ref {
			reassigns = true
		}
	}
	if !reassigns {
		return nil
	}
	var specs []ast.Spec
	for _, l := range s.Lhs {
		id, ok := l.(*ast.Ident)
		if !ok || id.Name == "_" {
			continue
		}
		v, ok := p.info.Defs[id].(*types.Var)
		if !ok {
			continue
		}
		specs = append(specs, &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent(id.Name)},
			Type:  typeToExpr(v.Type(), p.e.file.Name.Name, false),
		})
	}
	s.Tok = token.ASSIGN
	if len(specs) == 0 {
		return nil
	}
	return []ast.Stmt{&ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: specs}}}
}

// refCallee returns the signature of the function a call goes to and whether
// that function is emitted Moxie code. A native shim keeps Go's value
// convention, so its arguments are already values.
func (p *refPass) refCallee(n *ast.CallExpr) (*types.Signature, bool) {
	fun := callFun(n.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		switch obj := p.info.ObjectOf(f).(type) {
		case *types.Func:
			if !p.emitted(obj) || genericFunc(obj) {
				return nil, false
			}
			return sigOf(obj.Type()), true
		case *types.TypeName, *types.Builtin:
			return nil, false
		}
	case *ast.SelectorExpr:
		switch obj := p.info.ObjectOf(f.Sel).(type) {
		case *types.Func:
			if !p.emitted(obj) || genericFunc(obj) {
				return nil, false
			}
			return sigOf(obj.Type()), true
		case *types.Builtin, *types.TypeName:
			// unsafe.SliceData, unsafe.Slice and a conversion are not Moxie
			// functions and take the value.
			return nil, false
		}
	}
	// A function value: its signature is in its type, and the value is Moxie
	// code, because a native function cannot satisfy a reference-parameter
	// type.
	return sigOf(p.info.TypeOf(fun)), true
}

// moxieFunc reports whether a function is emitted from Moxie source. A native
// package and a host-provided declaration in an emitted package are not.
// emitted reports whether a call reaches Moxie code: either this file's own
// package, whose type-checker path is not one of the emitted keys, or an
// emitted package.
func (p *refPass) emitted(fn *types.Func) bool {
	if fn == nil || fn.Pkg() == nil {
		return false
	}
	if fn.Pkg() == p.pkg {
		return true
	}
	return p.e.moxieFunc(fn)
}

func (e *emitter) moxieFunc(fn *types.Func) bool {
	if fn == nil || e.natives[fn] || fn.Pkg() == nil {
		return false
	}
	return e.emitted[fn.Pkg().Path()]
}

// genericFunc reports whether a function declares its own type parameters,
// which is what keeps its parameters on the value convention.
func genericFunc(fn *types.Func) bool {
	sig, ok := fn.Type().(*types.Signature)
	return ok && sig.TypeParams().Len() > 0
}

// addressable reports whether Go permits &x.
func addressable(x ast.Expr, info *types.Info) bool {
	switch e := x.(type) {
	case *ast.Ident:
		_, ok := info.ObjectOf(e).(*types.Var)
		return ok
	case *ast.ParenExpr:
		return addressable(e.X, info)
	case *ast.StarExpr:
		return true
	case *ast.SelectorExpr:
		sel, ok := info.Selections[e]
		if !ok || sel.Kind() != types.FieldVal {
			return false
		}
		return addressable(e.X, info) || pointerish(info.TypeOf(e.X))
	case *ast.IndexExpr:
		switch info.TypeOf(e.X).(type) {
		case nil:
			return false
		}
		t := info.TypeOf(e.X)
		if t == nil {
			return false
		}
		switch t.Underlying().(type) {
		case *types.Slice, *types.Array, *types.Pointer:
			return true
		}
		return false
	}
	return false
}

func pointerish(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Pointer)
	return ok
}
