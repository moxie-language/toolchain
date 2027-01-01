package mxtogo

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A reference parameter is the caller's header, so a callee can rebind it
// (docs/plan-slice-params.md). Handing one a package variable is therefore a
// write to that variable outside init(), which the language forbids. The direct
// write is refused when the file is emitted, but the callee's write is another
// file away, so this check runs over the loaded program: it computes, for every
// function, which parameters it writes, transitively through the calls it
// makes, and then reports the call sites that hand a package variable to a
// write.
//
// It is deliberately a header analysis. An element store through a slice
// parameter (`s[i] = v`) does not rebind the caller's variable, and the
// language already allows it; only assignment, the slice mutators and a
// pointer to the variable count.

type refWriteFn struct {
	sig    *types.Signature
	direct map[int]bool
	edges  []refWriteEdge
	body   *ast.BlockStmt
}

type refWriteEdge struct {
	callee *types.Func
	from   int
	to     int
}

func (f *refWriteFn) writes(i int) bool { return f.direct[i] }

// checkRefGlobalWrites reports every call that hands a package variable to a
// parameter a callee writes.
func checkRefGlobalWrites(fset *token.FileSet, progs []*Program, emitted map[string]bool) []string {
	fns := map[*types.Func]*refWriteFn{}
	infos := map[*types.Func]*types.Info{}
	for _, prog := range progs {
		for _, pkg := range prog.Packages() {
			if !emitted[pkg.ImportPath] {
				continue
			}
			info := pkg.TypeInfo()
			if info == nil {
				continue
			}
			for _, file := range pkg.Files {
				for _, decl := range file.Decls {
					fd, ok := decl.(*ast.FuncDecl)
					if !ok || fd.Body == nil {
						continue
					}
					fn, ok := info.Defs[fd.Name].(*types.Func)
					if !ok {
						continue
					}
					if _, seen := fns[fn]; seen {
						continue
					}
					fns[fn] = analyseRefWrites(info, fn, fd.Body)
					infos[fn] = info
				}
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, f := range fns {
			for _, e := range f.edges {
				g := fns[e.callee]
				if g == nil || !g.writes(e.to) || f.writes(e.from) {
					continue
				}
				f.direct[e.from] = true
				changed = true
			}
		}
	}
	var bad []string
	for fn, f := range fns {
		info := infos[fn]
		ast.Inspect(f.body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			cfn := calleeFunc(info, call)
			if cfn == nil {
				return true
			}
			cf := fns[cfn]
			if cf == nil {
				return true
			}
			for i, a := range call.Args {
				if !refParamAt(cfn, cf.sig, i) || !cf.writes(i) {
					continue
				}
				// A subslice is a copy: whatever the callee writes lands in the
				// copy, never in the variable the expression was taken from.
				if _, isSlice := a.(*ast.SliceExpr); isSlice {
					continue
				}
				id := rootIdent(a)
				if id == nil {
					continue
				}
				obj, _ := info.ObjectOf(id).(*types.Var)
				if obj == nil || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
					continue
				}
				bad = append(bad, fmt.Sprintf("%s: package variable %s is written through a reference parameter of %s, outside init", fset.Position(id.Pos()), obj.Name(), cfn.Name()))
			}
			return true
		})
	}
	return bad
}

func analyseRefWrites(info *types.Info, fn *types.Func, body *ast.BlockStmt) *refWriteFn {
	f := &refWriteFn{sig: sigOf(fn.Type()), direct: map[int]bool{}, body: body}
	params := map[*types.Var]int{}
	for i := 0; i < f.sig.Params().Len(); i++ {
		if v := f.sig.Params().At(i); v != nil {
			params[v] = i
		}
	}
	if len(params) == 0 {
		return f
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range v.Lhs {
				if i, ok := paramOf(info, lhs, params); ok {
					f.direct[i] = true
				}
			}
		case *ast.IncDecStmt:
			if i, ok := paramOf(info, v.X, params); ok {
				f.direct[i] = true
			}
		case *ast.CallExpr:
			if id, ok := v.Fun.(*ast.Ident); ok && sliceMutators[id.Name] && len(v.Args) > 0 {
				if i, ok := paramOf(info, v.Args[0], params); ok {
					f.direct[i] = true
				}
			}
			// A method called on a named slice or map receiver is a reference
			// receiver, so a call through the parameter may rebind it.
			if sel, ok := v.Fun.(*ast.SelectorExpr); ok {
				if i, ok := paramOf(info, sel.X, params); ok {
					f.direct[i] = true
				}
			}
			cfn := calleeFunc(info, v)
			if cfn == nil {
				return true
			}
			csig := sigOf(cfn.Type())
			for i, a := range v.Args {
				if !refParamAt(cfn, csig, i) {
					continue
				}
				if p, ok := paramOf(info, a, params); ok {
					f.edges = append(f.edges, refWriteEdge{callee: cfn, from: p, to: i})
				}
			}
		}
		return true
	})
	return f
}

// paramOf reports which parameter an expression names: the ident itself, or the
// variable its address is taken from.
func paramOf(info *types.Info, e ast.Expr, params map[*types.Var]int) (int, bool) {
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = u.X
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return 0, false
	}
	v, _ := info.ObjectOf(id).(*types.Var)
	if v == nil {
		return 0, false
	}
	i, ok := params[v]
	return i, ok
}

// calleeFunc resolves the function a call reaches, or nil for a builtin, a
// conversion or a function value.
func calleeFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	switch f := call.Fun.(type) {
	case *ast.Ident:
		fn, _ := info.ObjectOf(f).(*types.Func)
		return fn
	case *ast.SelectorExpr:
		fn, _ := info.ObjectOf(f.Sel).(*types.Func)
		return fn
	}
	return nil
}
