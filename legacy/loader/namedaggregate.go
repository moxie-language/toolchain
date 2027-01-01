package loader

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Every declaration in the stdlib tree is converted, so the slice and map half
// of the rule is on with the channel half.
const banNamedSliceMap = true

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
					if banNamedSliceMap {
						return ts.Name.Pos(), ts.Name.Name
					}
				}
			}
		}
	}
	return token.NoPos, ""
}
