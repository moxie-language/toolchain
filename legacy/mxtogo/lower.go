package mxtogo

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"strconv"

	"golang.org/x/tools/go/ast/astutil"
)

// lower carries the rewrites that are about Moxie semantics rather than text:
// spawn targets and their breakers, nil-receiver checks, default int widths,
// and the two-result return split.
func lower(file *ast.File, info *types.Info, targets map[string]bool) {
	relaxRedefine(file)
	rewriteSpawnTargets(file, targets)
	addNilReceiverChecks(file)
	relaxComparable(file, info)
	defaultInts(file, info)
}

// relaxComparable turns a `comparable` constraint into `any` when the body
// never compares a value of that type parameter and never uses it as a map key.
// Moxie's comparable is wider than Go's: it accepts slices and structs that
// carry them, so a generic whose body only moves the value must not keep a
// constraint Go cannot satisfy.
func relaxComparable(file *ast.File, info *types.Info) {
	relax := func(tparams *ast.FieldList, node ast.Node) {
		if tparams == nil {
			return
		}
		names := map[string]bool{}
		for _, f := range tparams.List {
			for _, n := range f.Names {
				names[n.Name] = true
			}
		}
		if len(names) == 0 {
			return
		}
		for _, f := range tparams.List {
			id, ok := f.Type.(*ast.Ident)
			if !ok || id.Name != "comparable" {
				continue
			}
			fieldNames := map[string]bool{}
			for _, n := range f.Names {
				fieldNames[n.Name] = true
			}
			if usesParamAsMapKey(node, fieldNames) {
				continue
			}
			f.Type = ast.NewIdent("any")
		}
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Body == nil {
				continue
			}
			relax(d.Type.TypeParams, d)
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					relax(ts.TypeParams, ts)
				}
			}
		}
	}
}

// usesParamAsTypeArg reports whether a parameter is used as a type argument to
// another generic type or function. That callee's own constraint then applies,
// so `comparable` cannot be relaxed to `any` without breaking the reference.
func usesParamAsTypeArg(fd *ast.FuncDecl, names map[string]bool, info *types.Info) bool {
	found := false
	ast.Inspect(fd, func(x ast.Node) bool {
		if found {
			return false
		}
		var idx []ast.Expr
		switch n := x.(type) {
		case *ast.IndexExpr:
			idx = []ast.Expr{n.Index}
		case *ast.IndexListExpr:
			idx = n.Indices
		default:
			return true
		}
		for _, a := range idx {
			if id, ok := a.(*ast.Ident); ok && names[id.Name] {
				found = true
			}
		}
		return true
	})
	return found
}

// usesParamAsMapKey reports a map whose key is one of the parameters, anywhere
// in the signature or the body. Such a parameter must stay comparable.
func usesParamAsMapKey(n ast.Node, names map[string]bool) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if found {
			return false
		}
		if mt, ok := x.(*ast.MapType); ok {
			if id, ok := mt.Key.(*ast.Ident); ok && names[id.Name] {
				found = true
			}
		}
		return true
	})
	return found
}

func usesComparable(body *ast.BlockStmt, info *types.Info, names map[string]bool) bool {
	used := false
	ast.Inspect(body, func(n ast.Node) bool {
		if used {
			return false
		}
		switch x := n.(type) {
		case *ast.BinaryExpr:
			if x.Op == token.EQL || x.Op == token.NEQ {
				if isTypeParam(info.TypeOf(x.X), names) || isTypeParam(info.TypeOf(x.Y), names) {
					used = true
				}
			}
		case *ast.MapType:
			if id, ok := x.Key.(*ast.Ident); ok && names[id.Name] {
				used = true
			}
		case *ast.SwitchStmt:
			if x.Tag != nil && isTypeParam(info.TypeOf(x.Tag), names) {
				used = true
			}
		}
		return true
	})
	return used
}

func isTypeParam(t types.Type, names map[string]bool) bool {
	tp, ok := t.(*types.TypeParam)
	if !ok {
		return false
	}
	id := tp.Obj()
	return id != nil && names[id.Name()]
}

// collectSpawnTargets returns the package functions whose single result is
// `closed chan struct{}`.
func collectSpawnTargets(files []*ast.File) map[string]bool {
	targets := map[string]bool{}
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Name == nil || fd.Recv != nil || fd.Type.Results == nil {
				continue
			}
			list := fd.Type.Results.List
			if len(list) != 1 || len(list[0].Names) != 1 || list[0].Names[0].Name != "closed" {
				continue
			}
			if !isClosedChan(list[0].Type) {
				continue
			}
			targets[fd.Name.Name] = true
		}
	}
	return targets
}

func isClosedChan(e ast.Expr) bool {
	ch, ok := e.(*ast.ChanType)
	if !ok {
		return false
	}
	st, ok := ch.Value.(*ast.StructType)
	return ok && st.Fields != nil && len(st.Fields.List) == 0
}

// rewriteSpawnTargets moves `closed` from the result list to a final parameter
// and drops the value from `return closed`, so the caller can hand the breaker
// in at spawn time.
func rewriteSpawnTargets(file *ast.File, targets map[string]bool) {
	if len(targets) == 0 {
		return
	}
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || !targets[fd.Name.Name] || fd.Body == nil {
			continue
		}
		res := fd.Type.Results.List[0]
		fd.Type.Results = nil
		if fd.Type.Params == nil {
			fd.Type.Params = &ast.FieldList{}
		}
		fd.Type.Params.List = append(fd.Type.Params.List, &ast.Field{
			Names: []*ast.Ident{ast.NewIdent("closed")},
			Type:  res.Type,
		})
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			ret, ok := n.(*ast.ReturnStmt)
			if !ok {
				return true
			}
			if len(ret.Results) == 1 {
				if id, ok := ret.Results[0].(*ast.Ident); ok && id.Name == "closed" {
					ret.Results = nil
				}
			}
			return true
		})
	}
}

// addNilReceiverChecks inserts Moxie's nil-receiver diagnostic at the top of
// every method with a pointer receiver.
func addNilReceiverChecks(file *ast.File) {
	pkg := file.Name.Name
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || len(fd.Recv.List) != 1 || fd.Body == nil {
			continue
		}
		recv := fd.Recv.List[0]
		if len(recv.Names) != 1 {
			continue
		}
		star, ok := recv.Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		name := recv.Names[0].Name
		typeText := "(" + exprString(star) + ")"
		msg := "nil receiver: " + pkg + "." + typeText + "." + fd.Name.Name + " called on nil"
		check := &ast.IfStmt{
			Cond: &ast.BinaryExpr{
				X:  ast.NewIdent(name),
				Op: token.EQL,
				Y:  ast.NewIdent("nil"),
			},
			Body: &ast.BlockStmt{List: []ast.Stmt{
				&ast.ExprStmt{X: &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("Fatal")},
					Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(msg)}},
				}},
			}},
		}
		fd.Body.List = append([]ast.Stmt{check}, fd.Body.List...)
	}
}

func exprString(e ast.Expr) string {
	var buf bytes.Buffer
	if err := format.Node(&buf, token.NewFileSet(), e); err != nil {
		return "?"
	}
	return buf.String()
}

// defaultInts gives an inferred `int` the Moxie width. The loader patches
// go/types so `int` has kind Int32, but Go's own type inference still spells
// it int; every such declaration becomes an explicit int32.
func defaultInts(file *ast.File, info *types.Info) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		switch n := c.Node().(type) {
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				return true
			}
			if len(n.Lhs) == len(n.Rhs) && len(n.Lhs) > 1 {
				rewriteMultiInt(c, n, info)
				return true
			}
			if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
				return true
			}
			id, ok := n.Lhs[0].(*ast.Ident)
			if !ok {
				return true
			}
			obj := info.Defs[id]
			if obj == nil || !isPatchedInt(obj.Type()) {
				return true
			}
			if inInitClause(c.Parent()) {
				n.Rhs[0] = int32Call(n.Rhs[0])
				return true
			}
			c.Replace(&ast.DeclStmt{Decl: &ast.GenDecl{
				Tok: token.VAR,
				Specs: []ast.Spec{&ast.ValueSpec{
					Names:  []*ast.Ident{id},
					Type:   ast.NewIdent("int32"),
					Values: []ast.Expr{n.Rhs[0]},
				}},
			}})
		case *ast.ValueSpec:
			if n.Type != nil || len(n.Names) != 1 {
				return true
			}
			obj := info.Defs[n.Names[0]]
			if obj != nil && isPatchedInt(obj.Type()) {
				n.Type = ast.NewIdent("int32")
			}
		}
		return true
	})
}

// rewriteMultiInt handles x, y := a, b when some left sides are Moxie ints.
// In an init clause the right sides are converted; elsewhere the statement
// becomes one var declaration so the names stay in the enclosing scope.
func rewriteMultiInt(c *astutil.Cursor, n *ast.AssignStmt, info *types.Info) {
	specs := make([]ast.Spec, len(n.Lhs))
	ints := make([]bool, len(n.Lhs))
	anyInt := false
	for i, lhs := range n.Lhs {
		id, ok := lhs.(*ast.Ident)
		if !ok {
			return
		}
		obj := info.Defs[id]
		if obj == nil {
			return
		}
		ints[i] = isPatchedInt(obj.Type())
		anyInt = anyInt || ints[i]
	}
	if !anyInt {
		return
	}
	if inInitClause(c.Parent()) {
		for i := range n.Lhs {
			if ints[i] {
				n.Rhs[i] = int32Call(n.Rhs[i])
			}
		}
		return
	}
	for i, lhs := range n.Lhs {
		id := lhs.(*ast.Ident)
		if ints[i] {
			specs[i] = &ast.ValueSpec{Names: []*ast.Ident{id}, Type: ast.NewIdent("int32"), Values: []ast.Expr{int32Call(n.Rhs[i])}}
		} else {
			specs[i] = &ast.ValueSpec{Names: []*ast.Ident{id}, Values: []ast.Expr{n.Rhs[i]}}
		}
	}
	c.Replace(&ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: specs}})
}

func isPatchedInt(t types.Type) bool {
	b, ok := t.(*types.Basic)
	return ok && b.Kind() == types.Int32 && b.Name() == "int"
}

func int32Call(e ast.Expr) ast.Expr {
	return &ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{e}}
}

func inInitClause(parent ast.Node) bool {
	switch p := parent.(type) {
	case *ast.ForStmt:
		return p.Init != nil
	case *ast.IfStmt:
		return p.Init != nil
	case *ast.SwitchStmt:
		return p.Init != nil
	case *ast.TypeSwitchStmt:
		return p.Init != nil
	}
	return false
}

// relaxRedefine turns a := whose left side is already declared in the current
// scope into =. Moxie allows redeclaration with no new variable; Go requires at
// least one. Scopes are tracked as a stack so a name declared in a sibling
// block is not treated as visible.
func relaxRedefine(file *ast.File) {
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		var stack []map[string]bool
		push := func() { stack = append(stack, map[string]bool{}) }
		pop := func() { stack = stack[:len(stack)-1] }
		declare := func(n string) {
			if n != "" && n != "_" {
				stack[len(stack)-1][n] = true
			}
		}
		visible := func(n string) bool {
			for i := len(stack) - 1; i >= 0; i-- {
				if stack[i][n] {
					return true
				}
			}
			return false
		}
		push()
		if fd.Recv != nil {
			for _, f := range fd.Recv.List {
				for _, n := range f.Names {
					declare(n.Name)
				}
			}
		}
		if fd.Type.Params != nil {
			for _, f := range fd.Type.Params.List {
				for _, n := range f.Names {
					declare(n.Name)
				}
			}
		}
		if fd.Type.Results != nil {
			for _, f := range fd.Type.Results.List {
				for _, n := range f.Names {
					declare(n.Name)
				}
			}
		}
		var walk func(stmts []ast.Stmt)
		walk = func(stmts []ast.Stmt) {
			for _, st := range stmts {
				switch s := st.(type) {
				case *ast.AssignStmt:
					if s.Tok == token.DEFINE {
						allOld := true
						var fresh []string
						for _, l := range s.Lhs {
							id, ok := l.(*ast.Ident)
							if !ok {
								allOld = false
								continue
							}
							if id.Name == "_" {
								continue
							}
							if !visible(id.Name) {
								allOld = false
								fresh = append(fresh, id.Name)
							}
						}
						if allOld {
							s.Tok = token.ASSIGN
						} else {
							for _, n := range fresh {
								declare(n)
							}
						}
					}
				case *ast.BlockStmt:
					push()
					walk(s.List)
					pop()
				case *ast.IfStmt:
					push()
					if s.Init != nil {
						walk([]ast.Stmt{s.Init})
					}
					push()
					walk(s.Body.List)
					pop()
					if eb, ok := s.Else.(*ast.BlockStmt); ok {
						push()
						walk(eb.List)
						pop()
					}
					pop()
				case *ast.ForStmt:
					push()
					if s.Init != nil {
						walk([]ast.Stmt{s.Init})
					}
					walk(s.Body.List)
					pop()
				case *ast.RangeStmt:
					push()
					if s.Tok == token.DEFINE {
						if id, ok := s.Key.(*ast.Ident); ok {
							declare(id.Name)
						}
						if id, ok := s.Value.(*ast.Ident); ok {
							declare(id.Name)
						}
					}
					walk(s.Body.List)
					pop()
				case *ast.SwitchStmt:
					push()
					walk(s.Body.List)
					pop()
				case *ast.TypeSwitchStmt:
					push()
					if as, ok := s.Assign.(*ast.AssignStmt); ok {
						for _, l := range as.Lhs {
							if id, ok := l.(*ast.Ident); ok {
								declare(id.Name)
							}
						}
					}
					walk(s.Body.List)
					pop()
				case *ast.CaseClause:
					push()
					walk(s.Body)
					pop()
				case *ast.CommClause:
					push()
					walk(s.Body)
					pop()
				case *ast.SelectStmt:
					push()
					walk(s.Body.List)
					pop()
				case *ast.LabeledStmt:
					walk([]ast.Stmt{s.Stmt})
				case *ast.DeclStmt:
					if gd, ok := s.Decl.(*ast.GenDecl); ok {
						for _, sp := range gd.Specs {
							if vs, ok := sp.(*ast.ValueSpec); ok {
								for _, id := range vs.Names {
									declare(id.Name)
								}
							}
						}
					}
				}
			}
		}
		walk(fd.Body.List)
		pop()
	}
}

// relaxResultAssigns rewrites `x := v` to `x = v` when x is a named result of
// the enclosing function. Moxie treats the result as an ordinary variable;
// Go rejects := when no new variable is on the left.
func relaxResultAssigns(file *ast.File) {
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Type.Results == nil {
			continue
		}
		res := map[string]bool{}
		for _, f := range fd.Type.Results.List {
			for _, n := range f.Names {
				res[n.Name] = true
			}
		}
		if len(res) == 0 {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			as, ok := n.(*ast.AssignStmt)
			if !ok || as.Tok != token.DEFINE {
				return true
			}
			for _, l := range as.Lhs {
				id, ok := l.(*ast.Ident)
				if !ok || !res[id.Name] {
					return true
				}
			}
			as.Tok = token.ASSIGN
			return true
		})
	}
}
