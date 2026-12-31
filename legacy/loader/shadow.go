package loader

import (
	"go/ast"
	"go/token"
	"go/types"
)

// firstShadowing reports the first local declaration that reuses a name visible
// from an enclosing scope. Moxie forbids shadowing: the outer binding would be
// overwritten and the body would resolve the name to the wrong object, which
// surfaces much later as an unrelated type error.
//
// The same rule is implemented in legacy/compiler/restrict.go and in stage4's
// SSA builder; this is the transpiler's front end, which had none. The walk is
// the reference implementation's, kept in step with it.
//
// A function literal is its own shadow root: Moxie closures do not capture the
// enclosing scope, so a name inside a closure shadows nothing outside it and
// must not be reported. Names declared in the closure's own body still shadow
// the closure's parameters, so the walk stops AT the literal's function scope,
// after comparing against it.
func firstShadowing(files []*ast.File, info *types.Info) (token.Pos, string) {
	// The package scope is the parent of a file scope; the caller may not have
	// the *types.Package yet, and the walk needs to know which scope not to
	// examine (its names are found through parent.Lookup from inside).
	var pkgScope *types.Scope
	for _, f := range files {
		if sc := info.Scopes[f]; sc != nil && sc.Parent() != nil {
			pkgScope = sc.Parent()
			break
		}
	}
	if info == nil || info.Scopes == nil {
		return token.NoPos, ""
	}
	// go/types keys a function literal's scope by the literal's *ast.FuncType, so
	// collect those nodes from the syntax first.
	litTypes := make(map[ast.Node]bool)
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			if fl, ok := n.(*ast.FuncLit); ok && fl.Type != nil {
				litTypes[fl.Type] = true
			}
			return true
		})
	}
	litRoot := make(map[*types.Scope]bool)
	for node, sc := range info.Scopes {
		if sc == nil {
			continue
		}
		if litTypes[node] {
			litRoot[sc] = true
		}
	}
	for _, scope := range info.Scopes {
		if scope == nil || scope == pkgScope || litRoot[scope] {
			continue
		}
		for _, name := range scope.Names() {
			if name == "_" {
				continue
			}
			obj := scope.Lookup(name)
			if obj == nil {
				continue
			}
			// Walk parent scopes up to (and including) Universe, stopping at the
			// nearest function literal.
			for parent := scope.Parent(); parent != nil; parent = parent.Parent() {
				// Only a declaration that is already in scope can be shadowed: a
				// name declared LATER in an enclosing block is not visible yet, so
				// `for i := range n { }` above a body-level `i := ...` is not a
				// shadow, it is the first declaration.
				if shadowed := parent.Lookup(name); shadowed != nil && shadowed.Pos() < obj.Pos() {
					return obj.Pos(), name
				}
				if litRoot[parent] {
					break
				}
			}
		}
	}
	return token.NoPos, ""
}
