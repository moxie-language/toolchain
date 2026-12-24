package mxtogo

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ast/astutil"
)

// normaliseText turns the Moxie text type into []byte in every type position,
// and wraps the string literals that are still Go strings. The two Go-string
// islands are preserved: map keys ([]byte is not comparable) and the results of
// Error and String, which implement Go's error and fmt.Stringer.
func normaliseText(file *ast.File, e *emitter) {
	keep, keepComposite, _ := genericStringFields(file, e.info)
	keepTypes := e.keepTypes
	// A kept struct's text fields are Go strings, so a literal that fills them
	// from []byte text needs the conversion the field declaration did not get.
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		cl, ok := c.Node().(*ast.CompositeLit)
		if !ok {
			return true
		}
		id, ok := cl.Type.(*ast.Ident)
		if !ok || !keepTypes[id.Name] {
			return true
		}
		ct := e.info.TypeOf(cl)
		if ptr, ok := ct.(*types.Pointer); ok {
			ct = ptr.Elem()
		}
		if ct == nil {
			return true
		}
		st, ok := ct.Underlying().(*types.Struct)
		if !ok {
			return true
		}
		for _, elt := range cl.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			name, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			for i := 0; i < st.NumFields(); i++ {
				if st.Field(i).Name() != name.Name {
					continue
				}
				ft := st.Field(i).Type()
				// The field is a Go string; the value is Moxie text.
				if b, ok := ft.Underlying().(*types.Basic); ok && b.Kind() == types.String {
					kv.Value = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{kv.Value}}
				}
				break
			}
		}
		return true
	})
	e.keep = keep
	e.keepTypes = keepTypes
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		switch n := c.Node().(type) {
		case *ast.BasicLit:
			if keep[n] {
				return true
			}
			wrapStringLit(c, n, e)
		case *ast.FuncDecl:
			n.Type = rewriteFuncType(n.Type, isInterfaceMandated(n))
		case *ast.FuncLit:
			n.Type = rewriteFuncType(n.Type, false)
		case *ast.TypeSpec:
			// `type X string` stays a Go string: it is a comparable map key
			// and a constant type, both of which []byte cannot be. A type used
			// as a comparable generic argument also keeps its fields as Go
			// strings, or the instantiation would not be comparable.
			if keepTypes[n.Name.Name] {
				return true
			}
			n.Type = rewriteTypeExpr(n.Type)
		case *ast.ValueSpec:
			if n.Type != nil {
				n.Type = rewriteTypeExpr(n.Type)
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && (id.Name == "__slicealloc" || id.Name == "__ptralloc") && len(n.Args) > 0 {
				n.Args[0] = rewriteTypeExpr(n.Args[0])
			}
			switch n.Fun.(type) {
			case *ast.ParenExpr, *ast.StarExpr, *ast.ArrayType, *ast.MapType:
				n.Fun = rewriteTypeExpr(n.Fun)
			}
		case *ast.CompositeLit:
			if keepComposite[n] {
				return true
			}
			if id, ok := n.Type.(*ast.Ident); ok && keepTypes[id.Name] {
				return true
			}
			if n.Type != nil {
				n.Type = rewriteTypeExpr(n.Type)
			}
		}
		return true
	})
}

func rewriteFuncType(ft *ast.FuncType, keepResults bool) *ast.FuncType {
	rewriteFieldList(ft.Params)
	if !keepResults {
		rewriteFieldList(ft.Results)
	}
	return ft
}

func rewriteFieldList(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	for _, f := range fl.List {
		f.Type = rewriteTypeExpr(f.Type)
	}
}

func rewriteTypeExpr(e ast.Expr) ast.Expr {
	switch t := e.(type) {
	case *ast.Ident:
		if t.Name == "string" {
			return &ast.ArrayType{Elt: ast.NewIdent("byte")}
		}
		return t
	case *ast.ArrayType:
		t.Elt = rewriteTypeExpr(t.Elt)
		return t
	case *ast.MapType:
		// The key stays a Go string: []byte is not a comparable type.
		t.Value = rewriteTypeExpr(t.Value)
		return t
	case *ast.ChanType:
		t.Value = rewriteTypeExpr(t.Value)
		return t
	case *ast.StarExpr:
		t.X = rewriteTypeExpr(t.X)
		return t
	case *ast.ParenExpr:
		t.X = rewriteTypeExpr(t.X)
		return t
	case *ast.Ellipsis:
		t.Elt = rewriteTypeExpr(t.Elt)
		return t
	case *ast.StructType:
		for _, f := range t.Fields.List {
			f.Type = rewriteTypeExpr(f.Type)
		}
		return t
	case *ast.InterfaceType:
		for _, f := range t.Methods.List {
			ft, ok := f.Type.(*ast.FuncType)
			if !ok {
				continue
			}
			keep := len(f.Names) == 1 && (f.Names[0].Name == "Error" || f.Names[0].Name == "String")
			f.Type = rewriteFuncType(ft, keep)
		}
		return t
	case *ast.FuncType:
		return rewriteFuncType(t, false)
	case *ast.IndexExpr:
		if id, ok := t.X.(*ast.Ident); ok && (id.Name == "Sender" || id.Name == "Receiver") {
			t.X = &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent(id.Name)}
			t.Index = rewriteTypeExpr(t.Index)
		}
		return t
	case *ast.IndexListExpr:
		if id, ok := t.X.(*ast.Ident); ok && id.Name == "Edge" {
			t.X = &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("Edge")}
			for i := range t.Indices {
				t.Indices[i] = rewriteTypeExpr(t.Indices[i])
			}
		}
		return t
	}
	return e
}

// genericStringFields reports string literals that fill a basic-string field of
// an instantiated generic struct. Such a field stays a Go string (the type
// argument is string), so the literal must not become []byte.
// mapKeyStringTypes returns the named text types used as Go map keys. A named
// `type X string` used as a key must stay a Go string: []byte is not
// comparable, and the map literal and lookup sites already use strings.
func mapKeyStringTypes(files []*ast.File, info *types.Info) map[string]bool {
	keep := map[string]bool{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			mt, ok := n.(*ast.MapType)
			if !ok {
				return true
			}
			t := info.TypeOf(mt.Key)
			if t == nil {
				return true
			}
			named, ok := t.(*types.Named)
			if !ok {
				return true
			}
			if b, ok := named.Underlying().(*types.Basic); ok && b.Kind() == types.String {
				keep[named.Obj().Name()] = true
			}
			return true
		})
	}
	return keep
}

func genericStringFields(file *ast.File, info *types.Info) (map[*ast.BasicLit]bool, map[*ast.CompositeLit]bool, map[string]bool) {
	keep := map[*ast.BasicLit]bool{}
	keepComposite := map[*ast.CompositeLit]bool{}
	keepTypes := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			var inst types.Instance
			var found bool
			switch fun := call.Fun.(type) {
			case *ast.Ident:
				inst, found = info.Instances[fun]
			case *ast.SelectorExpr:
				inst, found = info.Instances[fun.Sel]
			}
			// A builtin instantiation (push, put, pop, resize) is not a Go
			// generic call: a named type passed to it does not have to keep its
			// text fields comparable.
			builtin := false
			var fid *ast.Ident
			switch f := call.Fun.(type) {
			case *ast.Ident:
				fid = f
			case *ast.SelectorExpr:
				fid = f.Sel
			}
			if fid != nil {
				if _, ok := info.Uses[fid].(*types.Builtin); ok {
					builtin = true
				}
			}
			if found && !builtin {
				for ti := 0; ti < inst.TypeArgs.Len(); ti++ {
					if named, ok := inst.TypeArgs.At(ti).(*types.Named); ok {
						ast.Inspect(call, func(m ast.Node) bool {
							cl, ok := m.(*ast.CompositeLit)
							if !ok {
								return true
							}
							if id, ok := cl.Type.(*ast.Ident); !ok || id.Name != named.Obj().Name() {
								return true
							}
							keepComposite[cl] = true
							ast.Inspect(cl, func(x ast.Node) bool {
								if c, ok := x.(*ast.CallExpr); ok && isByteConversion(c.Fun) && len(c.Args) == 1 {
									if lit, ok := c.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
										keep[lit] = true
									}
								}
								if lit, ok := x.(*ast.BasicLit); ok && lit.Kind == token.STRING {
									keep[lit] = true
								}
								return true
							})
							return true
						})
					}
					if types.TypeString(inst.TypeArgs.At(ti), nil) == "string" {
						for _, arg := range call.Args {
							if cl, ok := arg.(*ast.CompositeLit); ok {
								keepComposite[cl] = true
								ast.Inspect(cl, func(m ast.Node) bool {
									if c, ok := m.(*ast.CallExpr); ok && isByteConversion(c.Fun) && len(c.Args) == 1 {
										if lit, ok := c.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
											keep[lit] = true
										}
									}
									if lit, ok := m.(*ast.BasicLit); ok && lit.Kind == token.STRING {
										keep[lit] = true
									}
									return true
								})
							}
							val := arg
							if c, ok := val.(*ast.CallExpr); ok && isByteConversion(c.Fun) && len(c.Args) == 1 {
								val = c.Args[0]
							}
							if lit, ok := val.(*ast.BasicLit); ok && lit.Kind == token.STRING {
								keep[lit] = true
							}
						}
					}
				}
			}
		}
		cl, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		t := cl.Type
		if star, ok := t.(*ast.StarExpr); ok {
			t = star.X
		}
		idx, ok := t.(*ast.IndexExpr)
		if !ok {
			return true
		}
		argString := false
		if id, ok := idx.Index.(*ast.Ident); ok && id.Name == "string" {
			argString = true
		}
		ct := info.TypeOf(cl)
		if ptr, ok := ct.(*types.Pointer); ok {
			ct = ptr.Elem()
		}
		st, ok := ct.Underlying().(*types.Struct)
		if !ok {
			return true
		}
		for _, elt := range cl.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			name, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			val := kv.Value
			if call, ok := val.(*ast.CallExpr); ok && isByteConversion(call.Fun) && len(call.Args) == 1 {
				val = call.Args[0]
			}
			lit, ok := val.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			if argString {
				keep[lit] = true
				continue
			}
			for i := 0; i < st.NumFields(); i++ {
				if st.Field(i).Name() != name.Name {
					continue
				}
				if b, ok := st.Field(i).Type().Underlying().(*types.Basic); ok && b.Kind() == types.String {
					keep[lit] = true
				}
			}
		}
		return true
	})
	return keep, keepComposite, keepTypes
}

func wrapStringLit(c *astutil.Cursor, lit *ast.BasicLit, e *emitter) {
	if lit.Kind != token.STRING {
		return
	}
	switch p := c.Parent().(type) {
	case *ast.CallExpr:
		if isByteConversion(p.Fun) || isStringConversion(p.Fun) {
			return
		}
	case *ast.KeyValueExpr:
		if p.Key == lit {
			return
		}
	case *ast.IndexExpr:
		// A map key stays a Go string.
		if p.Index == lit {
			if t := e.info.TypeOf(p.X); t != nil {
				if _, ok := t.Underlying().(*types.Map); ok {
					return
				}
			}
		}
	case *ast.ImportSpec:
		return
	case *ast.Field:
		// A struct tag is a BasicLit string in the AST, not an expression.
		if p.Tag == lit {
			return
		}
	}
	c.Replace(&ast.CallExpr{
		Fun:  e.runSel("Lit"),
		Args: []ast.Expr{lit},
	})
}

func isByteConversion(e ast.Expr) bool {
	at, ok := e.(*ast.ArrayType)
	if !ok {
		return false
	}
	id, ok := at.Elt.(*ast.Ident)
	return ok && id.Name == "byte" && at.Len == nil
}

func isStringConversion(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "string"
}

func isInterfaceMandated(fd *ast.FuncDecl) bool {
	if fd.Recv == nil || len(fd.Recv.List) != 1 || fd.Name == nil {
		return false
	}
	if fd.Name.Name != "Error" && fd.Name.Name != "String" {
		return false
	}
	if fd.Type.Params != nil && len(fd.Type.Params.List) != 0 {
		return false
	}
	if fd.Type.Results == nil || len(fd.Type.Results.List) != 1 {
		return false
	}
	id, ok := fd.Type.Results.List[0].Type.(*ast.Ident)
	return ok && id.Name == "string"
}
