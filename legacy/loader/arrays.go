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

// userImportPath mirrors restrict.go's isUserPackageByPath for a package known
// only by its import path. It is a second copy of that predicate, and the copy
// drifted: it still stripped a vendor/ prefix and exempted golang.org/x after
// the tree moved to src/x/ (R128), and it lacked the src/ exemption (R117), so
// legacy rejected stdlib packages for declaring array types while stage4
// accepted them. Keep the two in step; the rules below are the ones stage4
// applies.
func userImportPath(path string) bool {
	if path == "main" || path == "command-line-arguments" {
		return true
	}
	// This tree's own packages are the standard library and the toolchain, not
	// user code. The module path contains dots, so the dot test alone made every
	// stdlib package user code when it was reached by module path rather than by
	// a relative one.
	if strings.HasPrefix(path, "moxielang.dev/src/") || strings.HasPrefix(path, "moxielang.dev/pkg/") {
		return false
	}
	if strings.HasPrefix(path, "src/") || strings.HasPrefix(path, "pkg/") {
		return false
	}
	return strings.Contains(path, ".")
}
