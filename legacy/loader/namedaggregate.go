package loader

import (
	"go/ast"
	"go/token"
	"go/types"
)

// banNamedSliceMap is true once every declaration in the tree and its mirror has
// been converted to a struct wrapper or inlined.
const banNamedSliceMap = false

// firstNamedAggregate reports the first declared type whose underlying type is a
// channel, slice or map.
//
// The API of those three IS their spelling: a channel carries its buffer
// (`chan T{:N}` says how many messages may be outstanding), a slice its element
// type, a map its key and value. A name hides exactly that, so a declaration
// cannot state it for the uses, and the named value reads like a struct - which
// is what it should be when a wrapper is wanted. Wrap in a struct instead.
//
// The builtin package is exempt: it is where string itself is `type string
// []byte`.
func firstNamedAggregate(files []*ast.File, info *types.Info) (token.Pos, string) {
	if info == nil {
		return token.NoPos, ""
	}
	for _, f := range files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, s := range gd.Specs {
				ts, ok := s.(*ast.TypeSpec)
				if !ok {
					continue
				}
				obj, ok := info.Defs[ts.Name].(*types.TypeName)
				if !ok || obj == nil {
					continue
				}
				if obj.IsAlias() {
					continue
				}
				switch obj.Type().Underlying().(type) {
				case *types.Chan:
					return ts.Name.Pos(), ts.Name.Name
				case *types.Slice, *types.Map:
					// Slices and maps are banned by the same rule, but the tree
					// still carries 50 declarations of them and 6 in the
					// moxielang.dev mirror. The rule turns on with the last of
					// those converted: a checker that fails every build is not a
					// rule, it is an outage.
					if banNamedSliceMap {
						return ts.Name.Pos(), ts.Name.Name
					}
				}
			}
		}
	}
	return token.NoPos, ""
}
