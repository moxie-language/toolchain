package loader

import (
	"go/ast"
	"go/token"
	"go/types"
)

// firstNamedChan reports the first declared type whose underlying type is a
// channel. A channel carries its buffer in the type - `chan T{:N}` states how
// many messages may be outstanding - so a name hides the one thing the reader
// needs, and the declaration site cannot state the buffer for the uses. Slices
// and maps are named for their method set; a channel has no such need, and a
// name over it reads like a struct.
func firstNamedChan(files []*ast.File, info *types.Info) (token.Pos, string) {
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
				if _, isChan := obj.Type().Underlying().(*types.Chan); isChan {
					return ts.Name.Pos(), ts.Name.Name
				}
			}
		}
	}
	return token.NoPos, ""
}
