package mxtogo

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ast/astutil"
)

// customMap reports a map Go cannot key directly: the key is a type parameter
// or a type Go does not consider comparable (Moxie compares slices and maps by
// content).
func customMap(t types.Type) (*types.Map, bool) {
	if t == nil {
		return nil, false
	}
	m, ok := t.Underlying().(*types.Map)
	if !ok {
		return nil, false
	}
	if tp, ok := m.Key().(*types.TypeParam); ok {
		return m, customParams[tp]
	}
	return m, !goComparable(m.Key())
}

// customParams marks the type parameters that are instantiated with a type Go
// cannot use as a map key somewhere in this program. A generic stays on the Go
// map when every instantiation is comparable, so a caller passing an ordinary
// map keeps the same type.
var customParams = map[*types.TypeParam]bool{}

func collectCustomParams(p *Program, emitted map[string]bool) {
	customParams = map[*types.TypeParam]bool{}
	typeParamIndex = map[string]*types.TypeParam{}
	for _, pkg := range p.Packages() {
		if !emitted[pkg.ImportPath] {
			continue
		}
		info := pkg.TypeInfo()
		for ident, inst := range info.Instances {
			obj := info.ObjectOf(ident)
			fn, ok := obj.(*types.Func)
			if !ok {
				continue
			}
			sig, ok := fn.Type().(*types.Signature)
			if !ok || sig.TypeParams() == nil {
				continue
			}
			for i := 0; i < sig.TypeParams().Len(); i++ {
				typeParamIndex[sig.TypeParams().At(i).Obj().Name()] = sig.TypeParams().At(i)
			}
			for i := 0; i < inst.TypeArgs.Len() && i < sig.TypeParams().Len(); i++ {
				if !goComparable(inst.TypeArgs.At(i)) {
					customParams[sig.TypeParams().At(i)] = true
				}
			}
		}
	}
}

// rewriteCustomMapTypes turns every non-Go-comparable map type into the
// runtime map type before the text rewrite runs.
func rewriteCustomMapTypes(file *ast.File, info *types.Info) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		mt, ok := c.Node().(*ast.MapType)
		if !ok {
			return true
		}
		if _, ok := customMap(info.TypeOf(mt)); !ok {
			// The type checker does not record every type expression; a map
			// whose key is a marked type parameter or a non-comparable type is
			// still recognised from the syntax and the enclosing object.
			if !syntacticCustomMap(mt) {
				return true
			}
		}
		c.Replace(&ast.StarExpr{X: &ast.IndexListExpr{
			X:       &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("Map")},
			Indices: []ast.Expr{mt.Key, mt.Value},
		}})
		return true
	})
}

// goComparable is Go's rule, not the patched go/types rule: the Moxie checker
// treats slices as comparable by content, which a Go map cannot key on.
func goComparable(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.UntypedNil
	case *types.Pointer, *types.Chan, *types.Interface:
		return true
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			ft := u.Field(i).Type()
			// A text field becomes []byte in the Go build, so a struct that
			// contains one cannot be a Go map key even while it still reads as
			// a string here.
			if b, ok := ft.Underlying().(*types.Basic); ok && b.Kind() == types.String {
				return false
			}
			if !goComparable(ft) {
				return false
			}
		}
		return true
	case *types.Array:
		return goComparable(u.Elem())
	}
	return false
}

func syntacticCustomMap(mt *ast.MapType) bool {
	switch k := mt.Key.(type) {
	case *ast.Ident:
		if tp, ok := typeParamByName(k.Name); ok {
			return customParams[tp]
		}
	case *ast.ArrayType, *ast.MapType, *ast.FuncType:
		return true
	}
	return false
}

var typeParamIndex map[string]*types.TypeParam

func typeParamByName(name string) (*types.TypeParam, bool) {
	tp, ok := typeParamIndex[name]
	return tp, ok
}

func (e *emitter) customMapOf(x ast.Expr) (*types.Map, bool) {
	return customMap(e.info.TypeOf(x))
}

// customMapIndex lowers m[k] to m.Get(k), or to GetOK where the result is
// consumed as a comma-ok pair.
func (e *emitter) customMapIndex(c *astutil.Cursor, n *ast.IndexExpr) bool {
	if _, ok := e.customMapOf(n.X); !ok {
		return false
	}
	switch p := c.Parent().(type) {
	case *ast.AssignStmt:
		for _, l := range p.Lhs {
			if l == n {
				return false
			}
		}
	case *ast.IncDecStmt:
		if p.X == n {
			return false
		}
	}
	if as, ok := c.Parent().(*ast.AssignStmt); ok && len(as.Lhs) == 2 && len(as.Rhs) == 1 && as.Rhs[0] == n {
		c.Replace(&ast.CallExpr{Fun: &ast.SelectorExpr{X: n.X, Sel: ast.NewIdent("GetOK")}, Args: []ast.Expr{n.Index}})
		return true
	}
	c.Replace(&ast.CallExpr{Fun: &ast.SelectorExpr{X: n.X, Sel: ast.NewIdent("Get")}, Args: []ast.Expr{n.Index}})
	return true
}

// customMapAssign lowers m[k] = v and compound forms to Set.
func (e *emitter) customMapAssign(c *astutil.Cursor, n *ast.AssignStmt) bool {
	if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return false
	}
	idx, ok := n.Lhs[0].(*ast.IndexExpr)
	if !ok {
		return false
	}
	if _, ok := e.customMapOf(idx.X); !ok {
		return false
	}
	val := n.Rhs[0]
	if n.Tok != token.ASSIGN {
		op, ok := compoundOp(n.Tok)
		if !ok {
			return false
		}
		val = &ast.BinaryExpr{
			X:  &ast.CallExpr{Fun: &ast.SelectorExpr{X: idx.X, Sel: ast.NewIdent("Get")}, Args: []ast.Expr{idx.Index}},
			Op: op,
			Y:  n.Rhs[0],
		}
	}
	c.Replace(&ast.ExprStmt{X: &ast.CallExpr{
		Fun:  &ast.SelectorExpr{X: idx.X, Sel: ast.NewIdent("Set")},
		Args: []ast.Expr{idx.Index, val},
	}})
	return true
}

func compoundOp(tok token.Token) (token.Token, bool) {
	switch tok {
	case token.ADD_ASSIGN:
		return token.ADD, true
	case token.SUB_ASSIGN:
		return token.SUB, true
	case token.MUL_ASSIGN:
		return token.MUL, true
	case token.QUO_ASSIGN:
		return token.QUO, true
	case token.REM_ASSIGN:
		return token.REM, true
	case token.AND_ASSIGN:
		return token.AND, true
	case token.OR_ASSIGN:
		return token.OR, true
	case token.XOR_ASSIGN:
		return token.XOR, true
	case token.SHL_ASSIGN:
		return token.SHL, true
	case token.SHR_ASSIGN:
		return token.SHR, true
	}
	return 0, false
}

// customMapIncDec lowers m[k]++ and m[k]--.
func (e *emitter) customMapIncDec(c *astutil.Cursor, n *ast.IncDecStmt) {
	idx, ok := n.X.(*ast.IndexExpr)
	if !ok {
		return
	}
	if _, ok := e.customMapOf(idx.X); !ok {
		return
	}
	op := token.ADD
	if n.Tok == token.DEC {
		op = token.SUB
	}
	c.Replace(&ast.ExprStmt{X: &ast.CallExpr{
		Fun: &ast.SelectorExpr{X: idx.X, Sel: ast.NewIdent("Set")},
		Args: []ast.Expr{idx.Index, &ast.BinaryExpr{
			X:  &ast.CallExpr{Fun: &ast.SelectorExpr{X: idx.X, Sel: ast.NewIdent("Get")}, Args: []ast.Expr{idx.Index}},
			Op: op,
			Y:  &ast.BasicLit{Kind: token.INT, Value: "1"},
		}},
	}})
}

// customMapLit lowers map[K]V{...} to moxierun.MapLit[K, V](pairs...).
func (e *emitter) customMapLit(c *astutil.Cursor, cl *ast.CompositeLit) {
	idx, ok := cl.Type.(*ast.IndexListExpr)
	if star, isStar := cl.Type.(*ast.StarExpr); isStar {
		idx, ok = star.X.(*ast.IndexListExpr)
	}
	if !ok {
		mt, isMap := cl.Type.(*ast.MapType)
		if !isMap || !syntacticCustomMap(mt) {
			return
		}
		idx = &ast.IndexListExpr{Indices: []ast.Expr{mt.Key, mt.Value}}
	}
	pairs := make([]ast.Expr, 0, len(cl.Elts))
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		// Go infers a literal's type from the map's key/value type; a struct
		// field does not, so an elided type is filled in.
		if k, ok := kv.Key.(*ast.CompositeLit); ok && k.Type == nil && len(idx.Indices) > 0 {
			k.Type = idx.Indices[0]
		}
		if v, ok := kv.Value.(*ast.CompositeLit); ok && v.Type == nil && len(idx.Indices) > 1 {
			v.Type = idx.Indices[1]
		}
		pairs = append(pairs, &ast.CompositeLit{
			Type: &ast.IndexListExpr{
				X:       &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("Pair")},
				Indices: idx.Indices,
			},
			Elts: []ast.Expr{
				&ast.KeyValueExpr{Key: ast.NewIdent("K"), Value: kv.Key},
				&ast.KeyValueExpr{Key: ast.NewIdent("V"), Value: kv.Value},
			},
		})
	}
	c.Replace(&ast.CallExpr{
		Fun:  &ast.IndexListExpr{X: &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("MapLit")}, Indices: idx.Indices},
		Args: pairs,
	})
}

// customMapRange walks a custom map's entries in Moxie's key order.
func (e *emitter) customMapRange(c *astutil.Cursor, n *ast.RangeStmt) bool {
	if _, ok := e.customMapOf(n.X); !ok {
		return false
	}
	entry := ast.NewIdent("__moxie_entry")
	var body []ast.Stmt
	if id, ok := n.Key.(*ast.Ident); ok && id.Name != "_" {
		// A custom map's key is a Go string, so a later assignment to the
		// range variable needs the conversion back to string.
		if m, ok := e.customMapOf(n.X); ok {
			if b, ok := m.Key().Underlying().(*types.Basic); ok && b.Kind() == types.String {
				if v, ok := e.info.ObjectOf(id).(*types.Var); ok {
					e.goStringVar[v] = true
				}
			}
		}
		body = append(body, bindMapVar(id, n.Tok, "K", entry))
	}
	if id, ok := n.Value.(*ast.Ident); ok && id.Name != "_" {
		body = append(body, bindMapVar(id, n.Tok, "V", entry))
	}
	body = append(body, n.Body.List...)
	c.Replace(&ast.RangeStmt{
		Key:   ast.NewIdent("_"),
		Value: entry,
		Tok:   token.DEFINE,
		X:     &ast.CallExpr{Fun: &ast.SelectorExpr{X: n.X, Sel: ast.NewIdent("Entries")}},
		Body:  &ast.BlockStmt{List: body},
	})
	return true
}

func bindMapVar(id *ast.Ident, tok token.Token, field string, entry *ast.Ident) ast.Stmt {
	rhs := &ast.SelectorExpr{X: entry, Sel: ast.NewIdent(field)}
	if tok == token.DEFINE {
		return &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent(id.Name)}, Tok: token.DEFINE, Rhs: []ast.Expr{rhs}}
	}
	return &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent(id.Name)}, Tok: token.ASSIGN, Rhs: []ast.Expr{rhs}}
}
