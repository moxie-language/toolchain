package loader

import (
	"go/ast"
	"go/token"
	"strings"
)

// firstArrayType reports the first fixed-extent array type in a user package.
//
// `[N]T` is not a type in Moxie. A slice indexes the same way, compares with ==
// element by element and grows when the extent was wrong, so a fixed extent is
// a second type with a second set of layout, copy and comparison rules for no
// gain. The substitution is mechanical: `name [n]type` becomes
// `name []type = []type{:len:cap}`.
//
// Stdlib packages are exempt, as they are for every language rule, and they
// still hold array types; that substitution is its own sweep. The exemption is
// the same one restrict.go applies (isUserPackage), restated here because the
// loader has an import path rather than an SSA package.
func firstArrayType(files []*ast.File) (pos token.Pos, ok bool) {
	for _, f := range files {
		found := false
		ast.Inspect(f, func(n ast.Node) bool {
			if found {
				return false
			}
			at, isArray := n.(*ast.ArrayType)
			if !isArray || at.Len == nil {
				return true
			}
			pos = at.Pos()
			found = true
			return false
		})
		if found {
			return pos, true
		}
	}
	return token.NoPos, false
}

// userImportPath mirrors restrict.go's isUserPackage for a package known only
// by its import path: main packages are user code, stdlib paths (no dot) and
// the vendored golang.org/x tree are not.
func userImportPath(path string) bool {
	if path == "main" || path == "command-line-arguments" {
		return true
	}
	path = strings.TrimPrefix(path, "vendor/")
	if strings.HasPrefix(path, "golang.org/x/") {
		return false
	}
	return strings.Contains(path, ".")
}
