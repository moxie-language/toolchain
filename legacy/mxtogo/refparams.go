package mxtogo

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"moxie/loader"

	"go/parser"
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
				if fd.Body == nil && emitterBody(fd.Name.Name) {
					// The emitter writes this declaration's body, so it is an
					// ordinary Moxie function with the ordinary ABI.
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

// emitterBody reports a bodyless declaration the emitter writes a body for.
func emitterBody(name string) bool {
	switch name {
	case "runtimeSetenv", "runtimeUnsetenv", "runtime_entersyscall", "runtime_exitsyscall":
		return true
	}
	return false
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

// hasTypeParam reports whether t names a type parameter anywhere. A call site in
// a non-generic function cannot spell such a type, so the address is taken
// without a written conversion.
func hasTypeParam(t types.Type) bool {
	switch x := t.(type) {
	case nil:
		return false
	case *types.TypeParam:
		return true
	case *types.Pointer:
		return hasTypeParam(x.Elem())
	case *types.Slice:
		return hasTypeParam(x.Elem())
	case *types.Array:
		return hasTypeParam(x.Elem())
	case *types.Map:
		return hasTypeParam(x.Key()) || hasTypeParam(x.Elem())
	case *types.Chan:
		return hasTypeParam(x.Elem())
	case *types.Named:
		if args := x.TypeArgs(); args != nil {
			for i := 0; i < args.Len(); i++ {
				if hasTypeParam(args.At(i)) {
					return true
				}
			}
		}
		return hasTypeParam(x.Underlying())
	}
	return false
}

func refParamType(t types.Type) bool {
	if t == nil {
		return false
	}
	// A type parameter constrained to a slice is a slice: the caller passes
	// *S, which Go permits, and the runtime helpers dereference it. Go has no
	// conversion from *S to *[]E, which is why the pointer keeps its type.
	if tp, ok := t.(*types.TypeParam); ok {
		if iface, ok := tp.Constraint().Underlying().(*types.Interface); ok {
			iface.Complete()
			for i := 0; i < iface.NumEmbeddeds(); i++ {
				if _, ok := iface.EmbeddedType(i).Underlying().(*types.Slice); ok {
					return true
				}
				u, ok := iface.EmbeddedType(i).(*types.Union)
				if !ok {
					continue
				}
				for j := 0; j < u.Len(); j++ {
					if _, ok := u.Term(j).Type().Underlying().(*types.Slice); ok {
						return true
					}
				}
			}
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Slice:
		return true
	case *types.Basic:
		// string is []byte here, so a text parameter is a slice parameter and
		// the rule applies to it like any other.
		return u.Kind() == types.String
	case *types.Map:
		return true
	}
	return false
}

// refParamAt reports whether parameter i of sig is a reference parameter. A
// variadic parameter is not (the call materialises the slice).
//
// A generic function decides per parameter: its `[]E` parameter is a reference
// parameter, because `*[]E` is an ordinary Go pointer type and the instantiated
// call site passes the address like any other call. The exception is a parameter
// the program hands a type parameter to - the address would be `*S`, which Go
// cannot convert to `*[]E` - and valueOnlyParams carries that answer so the
// declaration and every call site agree (genabic.go). A parameter whose own type
// IS a type parameter never qualifies: refParamType sees a constraint under it,
// not a slice.
func refParamAt(fn *types.Func, sig *types.Signature, i int) bool {
	if sig == nil || i < 0 || i >= sig.Params().Len() {
		return false
	}
	if sig.Variadic() && i == sig.Params().Len()-1 {
		return false
	}
	if valueOnlyParam(fn, i) {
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
	e      *emitter
	info   *types.Info
	pkg    *types.Package
	skip   map[*ast.FuncType]bool
	params map[*types.Var]bool
	// names is the current function's reference-parameter names, and fnMaps the
	// same set per function. An earlier pass can synthesise an ident by cloning
	// an expression, and the clone has no type object; the name is what is left
	// to recognise it by.
	names  map[string]bool
	fnMaps map[*ast.FuncType]map[string]bool
	// pointed are the idents the argument pass left in pointer form: it
	// unwrapped (*x) back to the ident x, which IS the pointer the callee wants.
	// Wrapping it again would read a slice.
	pointed map[*ast.Ident]bool
	initSeq int
	// fnTemps collects the temporaries for literal arguments, which are pure and
	// are declared once at the top of the function: a lowering that prints a
	// statement twice then has the declaration in scope in both copies.
	fnTemps []ast.Stmt
	// inFunc marks a function body being rewritten: a literal temporary is only
	// hoisted there, because a package-level initialiser has no function top.
	inFunc bool
	// goString marks the variables the emitter keeps as Go strings: a variable
	// whose declaration spells the type is []byte, but a define takes the type
	// of its right-hand side, and a String() or Error() result is a Go string.
	goString map[*types.Var]bool
	mapped   map[*ast.FuncType]bool
	pending  []ast.Stmt
	seq      int
}

func (e *emitter) refParams(file *ast.File) {
	p := &refPass{
		e:        e,
		info:     e.info,
		skip:     map[*ast.FuncType]bool{},
		params:   map[*types.Var]bool{},
		fnMaps:   map[*ast.FuncType]map[string]bool{},
		pointed:  map[*ast.Ident]bool{},
		goString: map[*types.Var]bool{},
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
	}
	p.signatures(file)
	p.goStringVars(file)
	for _, decl := range file.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
			p.names = p.fnMaps[fd.Type]
			p.fnTemps = nil
			p.inFunc = true
			fd.Body.List = p.stmts(fd.Body.List)
			p.inFunc = false
			if len(p.fnTemps) > 0 {
				fd.Body.List = append(p.fnTemps, fd.Body.List...)
			}
			p.sweep(fd.Body)
			p.names = nil
		}
	}
	// A package-level initialiser is a call site too. Go orders package
	// initialisation by dependency, so a temporary declared before the value it
	// feeds is evaluated first; it becomes another package variable because
	// there is no statement list to put it in.
	var pkgTemps []ast.Decl
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i := range vs.Values {
				p.names = nil
				for _, st := range p.exprs(&vs.Values[i]) {
					if ds, ok := st.(*ast.DeclStmt); ok {
						if g, ok := ds.Decl.(*ast.GenDecl); ok {
							pkgTemps = append(pkgTemps, g)
						}
					}
				}
			}
		}
	}
	if len(pkgTemps) > 0 {
		insert := 0
		for i, d := range file.Decls {
			if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
				insert = i + 1
			}
		}
		decls := make([]ast.Decl, 0, len(file.Decls)+len(pkgTemps))
		decls = append(decls, file.Decls[:insert]...)
		decls = append(decls, pkgTemps...)
		decls = append(decls, file.Decls[insert:]...)
		file.Decls = decls
	}
}

// signatures maps a slice or map parameter type to a pointer to it. The walk
// names the parameter vars as it goes, because once the type expression is
// wrapped the type checker can no longer say what it was.
func (p *refPass) signatures(file *ast.File) {
	ast.Inspect(file, func(n ast.Node) bool {
		switch d := n.(type) {
		case *ast.FuncDecl:
			var fn *types.Func
			if f, ok := p.info.Defs[d.Name].(*types.Func); ok {
				fn = f
			}
			if !p.skip[d.Type] {
				p.mapParams(d.Type, true, fn)
			}
		case *ast.FuncLit:
			p.mapParams(d.Type, true, nil)
		case *ast.FuncType:
			// A declaration's own signature is mapped with its function, which
			// carries the whole-program answer. Mapping it again here would
			// apply the shape rule alone and undo a value-only parameter.
			if !p.mapped[d] && !p.skip[d] {
				p.mapParams(d, false, nil)
			}
		}
		return true
	})
}

func (p *refPass) mapParams(ft *ast.FuncType, name bool, fn *types.Func) {
	if p.mapped == nil {
		p.mapped = map[*ast.FuncType]bool{}
	}
	p.mapped[ft] = true
	fl := ft.Params
	if fl == nil {
		return
	}
	names := map[string]bool{}
	pos := 0
	for _, f := range fl.List {
		n := len(f.Names)
		if n == 0 {
			n = 1
		}
		if _, variadic := f.Type.(*ast.Ellipsis); variadic {
			pos += n
			continue
		}
		if valueOnlyParam(fn, pos) || !p.paramRef(f) {
			pos += n
			continue
		}
		pos += n
		if name {
			for _, id := range f.Names {
				if v, ok := p.info.Defs[id].(*types.Var); ok && id.Name != "_" {
					p.params[v] = true
					names[id.Name] = true
				}
			}
		}
		f.Type = &ast.StarExpr{X: f.Type}
	}
	if name {
		p.fnMaps[ft] = names
	}
}

// goStringVars records the variables whose emitted Go type is `string`: a
// declaration that spells its type out is []byte, but a define takes the type of
// its right-hand side, and a String() or Error() result is a Go string. Two
// passes so a chain of defines propagates.
func (p *refPass) goStringVars(file *ast.File) {
	for pass := 0; pass < 2; pass++ {
		ast.Inspect(file, func(n ast.Node) bool {
			var lhs []*ast.Ident
			var rhs []ast.Expr
			switch v := n.(type) {
			case *ast.AssignStmt:
				if v.Tok != token.DEFINE || len(v.Lhs) != len(v.Rhs) {
					return true
				}
				for _, l := range v.Lhs {
					id, ok := l.(*ast.Ident)
					if !ok {
						return true
					}
					lhs = append(lhs, id)
				}
				rhs = v.Rhs
			default:
				return true
			}
			for i := range lhs {
				if tv, ok := p.info.Defs[lhs[i]].(*types.Var); ok && p.goStringExpr(rhs[i]) {
					p.goString[tv] = true
				}
			}
			return true
		})
	}
}

// goStringExpr reports whether an expression's emitted Go type is `string`.
func (p *refPass) goStringExpr(x ast.Expr) bool {
	switch v := x.(type) {
	case *ast.Ident:
		if tv, ok := p.info.ObjectOf(v).(*types.Var); ok {
			return p.goString[tv]
		}
	case *ast.CallExpr:
		// The checker's answer decides when it has one. The shape below is a
		// guess, and it guessed wrong for `b := []byte{:0:8}`, whose emitted
		// right-hand side is a make(): a call, so the variable was recorded as a
		// Go string, and a call site passing it took the temporary path - the
		// callee grew the temporary and the caller's slice stayed empty.
		if t := p.info.TypeOf(v); t != nil {
			return isGoString(t)
		}
		// A text value whose type is not recorded. Only two shapes are a Go
		// string: a String() or Error() result, and a string() conversion. Every
		// other call yields the byte form, and the old default - "any call that is
		// not moxierun's" - read a slice allocation and a make() as Go strings,
		// which marked the variable and sent its address through a temporary.
		if sel, ok := v.Fun.(*ast.SelectorExpr); ok {
			if sel.Sel.Name == "String" || sel.Sel.Name == "Error" {
				return true
			}
			return false
		}
		if id, ok := v.Fun.(*ast.Ident); ok {
			return id.Name == "string"
		}
		return false
	}
	return false
}

// paramRef reports whether a parameter declaration is a reference. The type
// expression can have no type info at all: the text pass has already rewritten
// `string` to `[]byte` in a signature, and the replacement node is new.
func (p *refPass) paramRef(f *ast.Field) bool {
	if t := p.info.TypeOf(f.Type); t != nil {
		return refParamType(t)
	}
	if isByteSliceTypeExpr(f.Type) {
		return true
	}
	if id, ok := f.Type.(*ast.Ident); ok && id.Name == "string" {
		return true
	}
	return false
}

// sweep wraps every remaining use of a reference parameter in the body. The
// walk above rewrites what it reaches, but some lowerings rebuild a statement
// from pieces and the wrapped ident is not the one that ends up in the tree, so
// a total second pass is what makes "a parameter is a pointer" true everywhere.
// It is idempotent: an ident already under a star is skipped.
func (p *refPass) sweep(body *ast.BlockStmt) {
	astutil.Apply(body, nil, func(c *astutil.Cursor) bool {
		id, ok := c.Node().(*ast.Ident)
		if !ok {
			return true
		}
		if st, ok := c.Parent().(*ast.StarExpr); ok && st.X == id {
			return true
		}
		if sel, ok := c.Parent().(*ast.SelectorExpr); ok && sel.Sel == id {
			return true
		}
		if isNameSlot(c.Parent()) {
			return true
		}
		if p.pointed[id] {
			return true
		}
		if _, ok := p.refVar(id); ok {
			c.Replace(&ast.ParenExpr{X: &ast.StarExpr{X: id}})
		}
		return true
	})
}

// renameInit gives the variables an if statement's init declares fresh names and
// rewrites their uses in the condition and body. Hoisting the init into the
// enclosing block moves those names into a wider scope, where a sibling
// `if x := f(); ...` would otherwise be a redeclaration of x.
func (p *refPass) renameInit(s ast.Stmt, as *ast.AssignStmt) {
	if as == nil || as.Tok != token.DEFINE {
		return
	}
	renames := map[string]string{}
	for _, lhs := range as.Lhs {
		id, ok := lhs.(*ast.Ident)
		if !ok || id.Name == "_" {
			continue
		}
		p.initSeq++
		renames[id.Name] = id.Name + "__if" + itoa(p.initSeq)
		id.Name = renames[id.Name]
	}
	if len(renames) == 0 {
		return
	}
	rename := func(n ast.Node) {
		astutil.Apply(n, nil, func(c *astutil.Cursor) bool {
			id, ok := c.Node().(*ast.Ident)
			if !ok {
				return true
			}
			// A field name is not the variable: conv.name is not conv.name__if3,
			// and a composite literal key is a field too.
			switch par := c.Parent().(type) {
			case *ast.SelectorExpr:
				if par.Sel == id {
					return true
				}
			case *ast.KeyValueExpr:
				if par.Key == id {
					return true
				}
			case *ast.Field:
				return true
			}
			if nn, ok := renames[id.Name]; ok {
				id.Name = nn
			}
			return true
		})
	}
	switch v := s.(type) {
	case *ast.IfStmt:
		rename(v.Cond)
		rename(v.Body)
		if v.Else != nil {
			rename(v.Else)
		}
	case *ast.SwitchStmt:
		if v.Tag != nil {
			rename(v.Tag)
		}
		rename(v.Body)
	case *ast.TypeSwitchStmt:
		rename(v.Assign)
		rename(v.Body)
	}
}

// andTerms splits a condition at the top-level && operators, so each term can
// carry its own temporaries without evaluating a later term that the earlier
// ones would have skipped.
func andTerms(c ast.Expr) []ast.Expr {
	if be, ok := c.(*ast.BinaryExpr); ok && be.Op == token.LAND {
		return append(andTerms(be.X), andTerms(be.Y)...)
	}
	return []ast.Expr{c}
}

// guard returns `if !cond { break }`.
func guard(cond ast.Expr) ast.Stmt {
	return &ast.IfStmt{
		Cond: &ast.UnaryExpr{Op: token.NOT, X: &ast.ParenExpr{X: cond}},
		Body: &ast.BlockStmt{List: []ast.Stmt{&ast.BranchStmt{Tok: token.BREAK}}},
	}
}

// clauseTemps collects the temporaries the expressions of a switch's or
// select's clauses need. They are declared before the statement because a case
// expression is evaluated at the clause, not in its body.
func (p *refPass) clauseTemps(body *ast.BlockStmt) []ast.Stmt {
	var pre []ast.Stmt
	for _, c := range body.List {
		switch cl := c.(type) {
		case *ast.CaseClause:
			pre = append(pre, p.expressions(cl.List)...)
		case *ast.CommClause:
			if cl.Comm != nil {
				pre = append(pre, p.statement(cl.Comm)...)
			}
		}
	}
	return pre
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
	// A case or comm expression is evaluated at the clause, so a temporary it
	// needs has to be visible there: it is declared before the statement.
	case *ast.SwitchStmt:
		// The init is hoisted before anything is materialised from the clauses:
		// hoisting renames its variable, and a temporary built for a clause reads
		// that variable - made first, it reads a name the rename has moved.
		var pre []ast.Stmt
		if s.Init != nil {
			if as, ok := s.Init.(*ast.AssignStmt); ok {
				p.renameInit(st, as)
			}
			pre = append(pre, p.statement(s.Init)...)
			// statement returns the temporaries a value needs, not the assignment.
			pre = append(pre, s.Init)
			s.Init = nil
		}
		pre = append(pre, p.clauseTemps(s.Body)...)
		// The tag is an expression of the statement, not of a clause: its call
		// arguments need the same rewriting, and re-entering the whole statement
		// for it processed the tag twice.
		if s.Tag != nil {
			pre = append(pre, p.exprs(&s.Tag)...)
		}
		s.Body.List = p.stmts(s.Body.List)
		return append(pre, st)
	case *ast.TypeSwitchStmt:
		var pre []ast.Stmt
		if s.Init != nil {
			if as, ok := s.Init.(*ast.AssignStmt); ok {
				p.renameInit(st, as)
			}
			pre = append(pre, p.statement(s.Init)...)
			pre = append(pre, s.Init)
			s.Init = nil
		}
		pre = append(pre, p.clauseTemps(s.Body)...)
		if s.Assign != nil {
			pre = append(pre, p.statement(s.Assign)...)
		}
		s.Body.List = p.stmts(s.Body.List)
		return append(pre, st)
	case *ast.SelectStmt:
		pre := p.clauseTemps(s.Body)
		s.Body.List = p.stmts(s.Body.List)
		return append(pre, st)
	case *ast.LabeledStmt:
		s.Stmt = p.one(p.stmt(s.Stmt))
	case *ast.CaseClause:
		s.Body = p.stmts(s.Body)
		return []ast.Stmt{s}
	case *ast.CommClause:
		s.Body = p.stmts(s.Body)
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
			// The init's names are local to the if; make them unique before any
			// temporary copies them, so hoisting it into the enclosing block
			// cannot collide with a sibling `if x := ...`.
			if ifs, ok := st.(*ast.IfStmt); ok {
				if as, ok := ifs.Init.(*ast.AssignStmt); ok {
					p.renameInit(st, as)
				}
			}
			pre = append(pre, p.statement(s.Init)...)
		}
		terms := andTerms(s.Cond)
		temps := make([][]ast.Stmt, len(terms))
		for i := range terms {
			temps[i] = p.exprs(&terms[i])
		}
		if len(terms) == 1 {
			if len(temps[0]) > 0 && s.Init != nil {
				// The temporary reads what the init declares, so the init runs
				// first, in the enclosing block.
				pre = append(pre, s.Init)
				s.Init = nil
			}
			s.Cond = terms[0]
			return append(pre, temps[0]...)
		}
		// A later term runs only when the earlier ones held, so its temporaries
		// belong in the body of the if that guards it. The else clause is shared
		// at every level, because it runs when any term fails.
		// Each level's else is the original one: `a && b` fails at either term,
		// and the else runs in both cases.
		els := s.Else
		var cur ast.Stmt = &ast.IfStmt{Cond: terms[len(terms)-1], Body: s.Body, Else: els}
		for i := len(terms) - 2; i >= 1; i-- {
			inner := &ast.BlockStmt{List: append(append([]ast.Stmt{}, temps[i+1]...), cur)}
			cur = &ast.IfStmt{Cond: terms[i], Body: inner, Else: els}
		}
		s.Cond = terms[0]
		s.Body = &ast.BlockStmt{List: append(append([]ast.Stmt{}, temps[1]...), cur)}
		s.Else = els
		if len(temps[0]) > 0 && s.Init != nil {
			pre = append(pre, s.Init)
			s.Init = nil
		}
		return append(pre, temps[0]...)
	case *ast.ForStmt:
		var pre []ast.Stmt
		if s.Init != nil {
			pre = append(pre, p.statement(s.Init)...)
		}
		if s.Cond != nil {
			terms := andTerms(s.Cond)
			temps := make([][]ast.Stmt, len(terms))
			need := false
			for i := range terms {
				temps[i] = p.exprs(&terms[i])
				if len(temps[i]) > 0 {
					need = true
				}
			}
			if need {
				// The condition is re-evaluated every iteration, so a temporary
				// it needs cannot be hoisted: each term gets its own guard
				// inside the body. The post statement stays where it is, which
				// keeps continue correct.
				list := make([]ast.Stmt, 0, len(s.Body.List)+len(terms)*2)
				for i := range terms {
					list = append(list, temps[i]...)
					list = append(list, guard(terms[i]))
				}
				s.Body.List = append(list, s.Body.List...)
				s.Cond = nil
			}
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
			outerNames := p.names
			p.pending = nil
			p.names = p.fnMaps[lit.Type]
			lit.Body.List = p.stmts(lit.Body.List)
			p.names = outerNames
			p.pending = outer
			return false
		}
		return true
	}, func(c *astutil.Cursor) bool {
		switch n := c.Node().(type) {
		case *ast.Ident:
			// A selector's field name and a declaration's name are not values.
			if sel, ok := c.Parent().(*ast.SelectorExpr); ok && sel.Sel == n {
				return true
			}
			if isNameSlot(c.Parent()) {
				return true
			}
			// An ident already under a star is dereferenced: the lowerings
			// write through a slice parameter themselves, and this pass wraps a
			// use as (*x). A second wrap would read *(*x).
			if st, ok := c.Parent().(*ast.StarExpr); ok && st.X == n {
				return true
			}
			if p.pointed[n] {
				return true
			}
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
							// The emitted ident IS the pointer, so the sweep
							// must not wrap it again.
							p.pointed[id] = true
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

// textOperand returns the operand of a text conversion whose emitted type is
// []byte, or nil when the expression is not such a conversion. A Go string (a
// String() result) is not unwrapped: its address would be *string.
func (p *refPass) textOperand(a ast.Expr) ast.Expr {
	ce, ok := a.(*ast.CallExpr)
	if !ok || len(ce.Args) != 1 {
		return nil
	}
	if !isByteSliceTypeExpr(ce.Fun) {
		return nil
	}
	at := p.info.TypeOf(ce.Args[0])
	if at == nil {
		// The operand can already be this pass's own wrap, (*x), which carries
		// no type information: the ident under it does.
		if v, ok := p.info.ObjectOf(innerIdent(ce.Args[0])).(*types.Var); ok {
			at = v.Type()
		}
	}
	if at == nil || !isTextType(at) {
		return nil
	}
	if he := typeToExpr(at, p.e.file.Name.Name, false); he == nil || !isByteSliceTypeExpr(he) {
		return nil
	}
	return ce.Args[0]
}

// goTextArg reports whether the argument's emitted Go type is `string` while the
// parameter's is []byte. Only the conversion can bridge the two, and it needs a
// variable to live in.
func (p *refPass) goTextArg(a ast.Expr, t types.Type, text string) bool {
	// Only a value the emitter keeps as a Go string needs the temporary: a
	// Moxie text variable is []byte in the emitted code and can be addressed.
	goStr := false
	if id, ok := a.(*ast.Ident); ok {
		v, ok := p.info.ObjectOf(id).(*types.Var)
		if !ok {
			// A lowering cloned the ident: nothing says its emitted type, and a
			// temporary is correct for both spellings.
			goStr = true
		} else {
			goStr = p.goString[v] || p.e.goStringVar[v] || p.e.stringVars[v]
		}
	}
	if !goStr {
		return false
	}
	if t == nil {
		// A synthesised call: the shim's table carries the type text.
		if ex, err := parser.ParseExpr(text); err == nil && text != "" {
			return isByteSliceTypeExpr(ex)
		}
		return false
	}
	he := typeToExpr(t, p.e.file.Name.Name, false)
	return he != nil && isByteSliceTypeExpr(he)
}

// argType is the best available type for an argument a synthesised runtime call
// passes by reference: the checker's answer, text for a Lit call, or the type of
// the ident the lowering wrapped (a reslice of a parameter has no type info of
// its own).
func (p *refPass) argType(a ast.Expr) types.Type {
	if t := p.info.TypeOf(a); t != nil {
		return t
	}
	if isLitCall(a) {
		return types.NewSlice(types.Typ[types.Byte])
	}
	if id := innerIdent(a); id != nil {
		if v, ok := p.info.ObjectOf(id).(*types.Var); ok {
			return v.Type()
		}
	}
	return nil
}

// isNameSlot reports whether a node's parent holds a NAME rather than a value:
// a declared identifier in a parameter or result list, a label, or a type name.
// Wrapping one would put an expression where the AST requires an ident.
func isNameSlot(parent ast.Node) bool {
	switch parent.(type) {
	case *ast.Field, *ast.LabeledStmt, *ast.BranchStmt, *ast.ValueSpec,
		*ast.TypeSpec, *ast.ImportSpec, *ast.FuncDecl, *ast.FuncLit:
		return true
	}
	return false
}

// innerIdent strips the parens and stars an expression may carry down to the
// ident at its centre, or returns nil.
func innerIdent(x ast.Expr) *ast.Ident {
	for {
		switch v := x.(type) {
		case *ast.Ident:
			return v
		case *ast.ParenExpr:
			x = v.X
		case *ast.StarExpr:
			x = v.X
		default:
			return nil
		}
	}
}

// refVar reports whether x names a parameter that arrived as a pointer.
func (p *refPass) refVar(x ast.Expr) (*ast.Ident, bool) {
	id, ok := x.(*ast.Ident)
	if !ok {
		return nil, false
	}
	v, _ := p.info.ObjectOf(id).(*types.Var)
	if v == nil {
		return id, p.names[id.Name]
	}
	if !p.params[v] {
		return nil, false
	}
	return id, true
}

// lookupFunc resolves a function by name in a package scope, or nil.
func (p *refPass) lookupFunc(pkg *types.Package, name string) *types.Func {
	if pkg == nil {
		return nil
	}
	fn, _ := pkg.Scope().Lookup(name).(*types.Func)
	return fn
}

// declaredMethod returns the signature a method was declared with, before any
// instantiation. The object the type checker hands back at a call site through a
// field or a promoted method is already instantiated, so its type parameters read
// as their arguments; the declaration is what the emitted function was written
// with, and the ABI has to be decided there or the two sides disagree.
func declaredMethod(fn *types.Func) *types.Signature {
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || fn.Pkg() == nil {
		return sig
	}
	t := sig.Recv().Type()
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	n, ok := t.(*types.Named)
	if !ok || n.Obj() == nil || n.Obj().Pkg() == nil {
		return sig
	}
	tn, ok := n.Obj().Pkg().Scope().Lookup(n.Obj().Name()).(*types.TypeName)
	if !ok {
		return sig
	}
	decl, ok := tn.Type().(*types.Named)
	if !ok {
		return sig
	}
	ms := types.NewMethodSet(types.NewPointer(decl))
	for i := 0; i < ms.Len(); i++ {
		if m, ok := ms.At(i).Obj().(*types.Func); ok && m.Name() == fn.Name() {
			if ds, ok := m.Type().(*types.Signature); ok {
				return ds
			}
		}
	}
	return sig
}

// calleeSig returns the signature whose parameter positions decide which
// arguments are passed by address.
//
// A Moxie generic function keeps value parameters: a type parameter can be a
// slice and Go cannot convert *S to *[]E, so one ABI at the declaration and
// another at the instantiated call site would not compile.
//
// A native function is Go code with a concrete instantiation at every call
// site, and its slice parameters follow the same convention as Moxie's - the
// host shims take pointers - so it is the INSTANTIATED signature that decides.
// The exception is a native GENERIC: its parameter type is a type parameter and
// cannot be declared *T, so it keeps the value ABI (moxierun.Resize,
// moxierun.Clone).
func (p *refPass) calleeSig(fn *types.Func, fun ast.Expr) (*types.Signature, []string, bool) {
	if p.e.natives[fn] {
		// A bodyless declaration in a Moxie package is a host function the
		// emitter provides in Go, so its parameters keep Go's value ABI.
		return nil, nil, false
	}
	if p.emitted(fn) {
		return sigOf(fn.Type()), nil, true
	}
	if os := sigOf(fn.Type()); os != nil && os.TypeParams().Len() > 0 {
		return nil, nil, false
	}
	if s := sigOf(p.info.TypeOf(fun)); s != nil {
		return s, nil, true
	}
	return sigOf(fn.Type()), nil, true
}

// declSigOf returns the callee's declared signature, used only to decide which
// arguments are references: the emitted declaration says whether it has a
// pointer, and the instantiated signature is what the conversion is spelled with.
// calleeFn resolves the function a call names, which is what the whole-program
// parameter-ABI answer is keyed by.
func (p *refPass) calleeFn(n *ast.CallExpr) *types.Func {
	switch f := callFun(n.Fun).(type) {
	case *ast.Ident:
		if fn, ok := p.info.ObjectOf(f).(*types.Func); ok {
			return fn
		}
		return p.lookupFunc(p.pkg, f.Name)
	case *ast.SelectorExpr:
		if fn, ok := p.info.ObjectOf(f.Sel).(*types.Func); ok {
			return fn
		}
	}
	return nil
}

func (p *refPass) declSigOf(n *ast.CallExpr) *types.Signature {
	switch f := callFun(n.Fun).(type) {
	case *ast.Ident:
		if fn, ok := p.info.ObjectOf(f).(*types.Func); ok {
			return declaredMethod(fn)
		}
		if fn := p.lookupFunc(p.pkg, f.Name); fn != nil {
			return declaredMethod(fn)
		}
	case *ast.SelectorExpr:
		if fn, ok := p.info.ObjectOf(f.Sel).(*types.Func); ok {
			return declaredMethod(fn)
		}
	}
	return nil
}

// args gives every argument at a reference position the pointer the callee
// expects.
func (p *refPass) args(n *ast.CallExpr) {
	sig, table, ok := p.refCallee(n)
	if !ok || (sig == nil && table == nil) {
		return
	}
	decl := p.declSigOf(n)
	cfn := p.calleeFn(n)
	at := func(i int) bool {
		if decl != nil {
			return refParamAt(cfn, decl, i)
		}
		if sig != nil {
			return refParamAt(cfn, sig, i)
		}
		return i < len(table) && table[i] != ""
	}
	pt := func(i int) types.Type {
		if sig == nil {
			return nil
		}
		return sig.Params().At(i).Type()
	}
	text := func(i int) string {
		if sig != nil || i >= len(table) {
			return ""
		}
		return table[i]
	}
	for i := range n.Args {
		// The byte comparisons take their operands by value: they are
		// expressions, and an address would materialise a temporary for a
		// subslice before the guard that makes it safe has run.
		if sel, ok := callFun(n.Fun).(*ast.SelectorExpr); ok {
			switch sel.Sel.Name {
			case "BytesEqual", "BytesNotEqual", "BytesLess":
				continue
			}
		}
		if !at(i) {
			// The parameter is not a reference, so the emitted declaration kept
			// its value ABI. When the instantiation is text that value is a Go
			// string, whatever the declaration spells and whatever the argument's
			// recorded type is: string(x) is a no-op when x already is one, and a
			// byte view of a text value needs exactly that conversion.
			if sig != nil && i < sig.Params().Len() {
				if b, ok := sig.Params().At(i).Type().Underlying().(*types.Basic); ok && b.Kind() == types.String {
					n.Args[i] = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Args[i]}}
				}
			}
			continue
		}
		n.Args[i] = p.refArg(n.Args[i], pt(i), text(i))
	}
}

// literalArg reports an argument whose value is a literal. Its temporary has no
// side effect and no dependency on the surrounding statements, so it is declared
// once at the top of the function: a lowering that prints a statement twice
// (the sequential select prints each arm in a probe and again in the blocking
// fallback) then finds the declaration in scope in both copies.
func literalArg(a ast.Expr) bool {
	switch v := a.(type) {
	case *ast.BasicLit:
		return v.Kind == token.STRING
	case *ast.ParenExpr:
		return literalArg(v.X)
	case *ast.CallExpr:
		if isSelectorFunc(v.Fun, "moxierun", "Lit") {
			return true
		}
		if len(v.Args) == 1 {
			if _, ok := v.Fun.(*ast.ArrayType); ok {
				return literalArg(v.Args[0])
			}
			if id, ok := v.Fun.(*ast.Ident); ok && id.Name == "string" {
				return literalArg(v.Args[0])
			}
		}
	}
	return false
}

func (p *refPass) refArg(a ast.Expr, t types.Type, text string) ast.Expr {
	// An argument this pass already converted is in the callee's ABI: a
	// temporary's address, or the byte view of one. Converting it again declared
	// a temporary whose initialiser was that address.
	if u, ok := a.(*ast.UnaryExpr); ok && u.Op == token.AND {
		if id, ok := u.X.(*ast.Ident); ok && strings.HasPrefix(id.Name, "__moxie_ref") {
			return a
		}
	}
	if c, ok := a.(*ast.CallExpr); ok && len(c.Args) == 1 {
		// Only a conversion, not a call whose argument happens to be a
		// temporary's address: the result of an ordinary call still needs one.
		_, isConv := c.Fun.(*ast.ArrayType)
		// (*T)(&x) is the pointer conversion this pass emits, so it is already
		// the callee's ABI: taking another temporary would declare one whose
		// initialiser is that address, after the statement that reads it.
		if !isConv {
			if pe, ok := c.Fun.(*ast.ParenExpr); ok {
				if _, ok := pe.X.(*ast.StarExpr); ok {
					isConv = true
				}
			}
		}
		if u, ok := c.Args[0].(*ast.UnaryExpr); ok && isConv && u.Op == token.AND {
			if id, ok := u.X.(*ast.Ident); ok && strings.HasPrefix(id.Name, "__moxie_ref") {
				return a
			}
		}
	}
	// A map Go cannot key is emitted as *moxierun.Map[K, V], which is already the
	// pointer the parameter declaration is: taking its address would be one
	// indirection too many.
	if t != nil {
		if _, custom := customMap(t); custom {
			// A variable already holds the runtime map; anything else (a nil, a
			// literal, a conversion) is spelled in the source type and needs the
			// runtime one.
			if _, isID := a.(*ast.Ident); isID {
				return a
			}
			return &ast.CallExpr{Fun: rewriteTypeExpr(p.e.typeExprIn(t, false)), Args: []ast.Expr{a}}
		}
	}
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
	fromStar := ptr != nil
	synth := false
	if ptr == nil {
		// The text pass wraps a text argument in a conversion to []byte, which
		// is a no-op in the emitted Go. The address belongs to its operand.
		if op := p.textOperand(a); op != nil {
			// asBytes wrapped the value in []byte(...); the address belongs to
			// the operand.
			a = op
		}
		if id, isID := a.(*ast.Ident); isID {
			if _, ref := p.refVar(id); ref {
				// The parameter already IS the caller's header: its emitted
				// ident is the pointer the callee wants. A named slice type is
				// the same header under another spelling, so the pointer is
				// converted when the callee names the underlying type.
				p.pointed[id] = true
				// A cloned ident has no type object, so a byte-slice parameter
				// is always respelled: converting *[]byte to *[]byte is a
				// no-op, and skipping it when the type is unknown leaves the
				// pointer in a named type the callee cannot take.
				vt := p.info.TypeOf(id)
				if !hasTypeParam(t) && (text != "" || (t != nil && (isByteSlice(t) || (vt != nil && !types.Identical(vt, t))))) {
					ct := t
					if text != "" {
						ct = types.NewSlice(types.Typ[types.Byte])
					}
					return &ast.CallExpr{
						Fun:  &ast.StarExpr{X: rewriteTypeExpr(p.e.typeExprIn(ct, false))},
						Args: []ast.Expr{id},
					}
				}
				return id
			}
		}
		if t == nil {
			// A synthesised call has no signature, only the shim's table.
			if addressable(a, p.info) && !p.goTextArg(a, nil, text) {
				// The shim's parameter is the plain byte slice; a named slice
				// is the same header, but Go needs the pointer's type written.
				if at := p.info.TypeOf(a); at != nil && (isByteSlice(at) || isTextType(at)) {
					return &ast.CallExpr{
						Fun:  &ast.StarExpr{X: &ast.ArrayType{Elt: ast.NewIdent("byte")}},
						Args: []ast.Expr{&ast.UnaryExpr{Op: token.AND, X: a}},
					}
				}
				return &ast.UnaryExpr{Op: token.AND, X: a}
			}
			if t = p.argType(a); t == nil && text == "" {
				return a
			}
			synth = true
		}
		if id, isID := a.(*ast.Ident); isID {
			if _, ref := p.refVar(id); ref {
				// The parameter already IS the caller's header: its emitted
				// ident is the pointer the callee wants. A named slice type is
				// the same header under another spelling, so the pointer is
				// converted when the callee names the underlying type.
				p.pointed[id] = true
				// A cloned ident has no type object, so a byte-slice parameter
				// is always respelled: converting *[]byte to *[]byte is a
				// no-op, and skipping it when the type is unknown leaves the
				// pointer in a named type the callee cannot take.
				vt := p.info.TypeOf(id)
				if t != nil && (isByteSlice(t) || (vt != nil && !types.Identical(vt, t))) {
					return &ast.CallExpr{
						Fun:  &ast.StarExpr{X: rewriteTypeExpr(p.e.typeExprIn(t, false))},
						Args: []ast.Expr{id},
					}
				}
				return id
			}
		}
		// A Go string (a String() result or a fmt boundary) cannot be addressed
		// as []byte: it goes through the temporary below.
		if addressable(a, p.info) && !p.goTextArg(a, t, text) {
			ptr = &ast.UnaryExpr{Op: token.AND, X: a}
			val = p.info.TypeOf(a)
		} else {
			// A literal, a call result, a map index or an untyped nil has no
			// address. The value goes into a temporary of the parameter's own
			// type - the callee still gets a header it can grow, it just is not
			// a variable of the caller's that anyone sees.
			// A synthesised call has no source signature, so its temporary is
			// declared by inference: naming the parameter type would put a
			// foreign package qualifier in a declaration the file may not
			// import, and the value's own type is the same header.
			at := p.info.TypeOf(a)
			untyped := false
			if at != nil {
				if b, ok := at.Underlying().(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
					untyped = true
				}
			}
			if synth && text != "" && at != nil && !untyped {
				// A Go string is emitted as a Go string, which cannot be
				// addressed as []byte: the temporary takes the byte copy.
				val := a
				goStr := at != nil && isGoString(at)
				if goStr {
					val = p.e.asBytes(a)
				}
				name := fmt.Sprintf("__moxie_ref%d", p.seq)
				p.seq++
				decl := &ast.DeclStmt{Decl: &ast.GenDecl{
					Tok: token.VAR,
					Specs: []ast.Spec{&ast.ValueSpec{
						Names:  []*ast.Ident{ast.NewIdent(name)},
						Values: []ast.Expr{val},
					}},
				}}
				if p.inFunc && literalArg(a) {
					p.fnTemps = append(p.fnTemps, decl)
				} else {
					p.pending = append(p.pending, decl)
				}
				ref := &ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(name)}
				if !goStr && text != "" {
					return &ast.CallExpr{
						Fun:  &ast.StarExpr{X: &ast.ArrayType{Elt: ast.NewIdent("byte")}},
						Args: []ast.Expr{ref},
					}
				}
				return ref
			}
			// A Moxie callee names its parameter's type, which the file can
			// always spell: the declaration is typed, and the value is
			// converted to it.
			tt := t
			if hasTypeParam(tt) && at != nil {
				// The callee's type parameter is not in scope here: the
				// temporary takes the argument's instantiated type.
				tt = at
			}
			te := rewriteTypeExpr(p.e.typeExprIn(tt, false))
			if te == nil && text != "" {
				// The table knows the parameter's type exactly; an untyped nil
				// argument needs it.
				if ex, err := parser.ParseExpr(text); err == nil {
					te = rewriteTypeExpr(ex)
				}
			}
			if te == nil {
				return a
			}
			init := a
			if he := typeToExpr(t, p.e.file.Name.Name, false); he != nil && isByteSliceTypeExpr(he) && at != nil && isGoString(at) {
				// The temporary is []byte and the value is a Go string (a
				// String() result): the conversion is the copy.
				init = p.e.asBytes(a)
			} else if at != nil && !types.Identical(at, tt) {
				// A named slice or map and its underlying are one type here;
				// Go needs the conversion written out.
				init = &ast.CallExpr{Fun: rewriteTypeExpr(p.e.typeExprIn(tt, false)), Args: []ast.Expr{a}}
			}
			// A value that already has the parameter's type needs no
			// conversion, so the declaration can infer it: naming the type
			// would put a package qualifier in a declaration the file may not
			// import (asn1.ObjectIdentifier arriving through a pkix field).
			if at != nil && !untyped && types.Identical(at, t) {
				te = nil
			}
			name := fmt.Sprintf("__moxie_ref%d", p.seq)
			p.seq++
			decl := &ast.DeclStmt{Decl: &ast.GenDecl{
				Tok: token.VAR,
				Specs: []ast.Spec{&ast.ValueSpec{
					Names:  []*ast.Ident{ast.NewIdent(name)},
					Type:   te,
					Values: []ast.Expr{init},
				}},
			}}
			if p.inFunc && literalArg(init) {
				p.fnTemps = append(p.fnTemps, decl)
			} else {
				p.pending = append(p.pending, decl)
			}
			return &ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(name)}
		}
	}
	// A text value's emitted Go type is not always its source type: a local
	// initialised from string(x) keeps x's named type, so the pointer is
	// converted to the parameter's own spelling.
	if !fromStar && t != nil && val != nil && !hasTypeParam(t) && (!types.Identical(val, t) || (isTextType(t) && isTextType(val))) {
		// The emitted parameter is a pointer to the parameter's own type. A
		// named type over a slice and the slice itself are one type in Moxie,
		// so the pointer is converted rather than refused. A text value is
		// spelled []byte: a named slice (net.IP) carries the same header, but
		// the shim and the emitted parameter take *[]byte, so the conversion
		// names that.
		ct := t
		if synth && isByteSlice(val) {
			// A synthesised call has no source signature: its parameter is the
			// plain byte slice, whatever named type the argument carries.
			ct = types.NewSlice(types.Typ[types.Byte])
		}
		return &ast.CallExpr{
			Fun:  &ast.StarExpr{X: rewriteTypeExpr(p.e.typeExprIn(ct, false))},
			Args: []ast.Expr{ptr},
		}
	}
	if fromStar {
		if id, ok := ptr.(*ast.Ident); ok {
			p.pointed[id] = true
			// The caller's variable is already the pointer the callee wants,
			// but the callee may spell the type differently: a named slice and
			// its underlying are one type in Moxie, and Go needs the pointer
			// converted.
			vt := p.info.TypeOf(id)
			if !hasTypeParam(t) && (text != "" || (t != nil && (isByteSlice(t) || (vt != nil && !types.Identical(vt, t))))) {
				ct := t
				if text != "" {
					ct = types.NewSlice(types.Typ[types.Byte])
				}
				return &ast.CallExpr{
					Fun:  &ast.StarExpr{X: rewriteTypeExpr(p.e.typeExprIn(ct, false))},
					Args: []ast.Expr{ptr},
				}
			}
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
func (p *refPass) refCallee(n *ast.CallExpr) (*types.Signature, []string, bool) {
	fun := callFun(n.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		switch obj := p.info.ObjectOf(f).(type) {
		case *types.Func:
			return p.calleeSig(obj, fun)
		case *types.TypeName, *types.Builtin:
			return nil, nil, false
		}
		// A lowering can build the callee ident by name, and the clone carries
		// no object. The name still resolves in the package scope.
		if fn := p.lookupFunc(p.pkg, f.Name); fn != nil {
			return p.calleeSig(fn, f)
		}
	case *ast.SelectorExpr:
		switch obj := p.info.ObjectOf(f.Sel).(type) {
		case *types.Func:
			return p.calleeSig(obj, fun)
		case *types.Builtin, *types.TypeName:
			// unsafe.SliceData, unsafe.Slice and a conversion are not Moxie
			// functions and take the value.
			return nil, nil, false
		}
		// A synthesised call into the runtime has no object: the ABI comes from
		// the shim's own declaration.
		if id, ok := f.X.(*ast.Ident); ok && id.Name == "moxierun" {
			if marks, ok := shimABIOf(f.Sel.Name); ok {
				return nil, marks, true
			}
		}
		if id, ok := f.X.(*ast.Ident); ok && p.pkg != nil {
			for _, imp := range p.pkg.Imports() {
				if imp.Name() != id.Name {
					continue
				}
				if fn := p.lookupFunc(imp, f.Sel.Name); fn != nil {
					return p.calleeSig(fn, f)
				}
			}
		}
	}
	// A function value: its signature is in its type, and the value is Moxie
	// code, because a native function cannot satisfy a reference-parameter
	// type.
	return sigOf(p.info.TypeOf(fun)), nil, true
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

// addressable reports whether Go permits &x.
func addressable(x ast.Expr, info *types.Info) bool {
	switch e := x.(type) {
	case *ast.Ident:
		_, ok := info.ObjectOf(e).(*types.Var)
		return ok
	case *ast.ParenExpr:
		return addressable(e.X, info)
	case *ast.CompositeLit:
		// Go allows &T{...}: the literal has no variable of the caller's, but it
		// does have an address.
		return true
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
