package loader

import (
	"go/ast"
	"go/token"
	"go/types"
)

// firstSliceMapKey reports the first map key in the package whose type is a
// slice, so the caller can refuse it.
//
// go/types accepts a slice key because Moxie makes slices comparable by
// content: `k == k2` is true when the elements are equal. The map does not do
// that. It stores the key's HEADER, so a second slice with the same elements is
// a different key and `m[k2]` is the zero value while `k == k2` is true. Two
// answers to one question is the incoherence, and the map cannot fix it by
// copying the key: the backing is the caller's, and the map would have to own a
// copy to hash it by content.
//
// So the key is refused, with the same wording go/types uses for the key types
// it already refuses (func, map, and a struct containing either).
func firstSliceMapKey(files []*ast.File, info *types.Info) (pos token.Pos, text string) {
	for _, f := range files {
		found := false
		ast.Inspect(f, func(n ast.Node) bool {
			if found {
				return false
			}
			mt, ok := n.(*ast.MapType)
			if !ok {
				return true
			}
			tv, ok := info.Types[mt.Key]
			if !ok || tv.Type == nil {
				return true
			}
			if _, isSlice := tv.Type.Underlying().(*types.Slice); !isSlice {
				return true
			}
			pos = mt.Key.Pos()
			text = types.TypeString(tv.Type, nil)
			found = true
			return false
		})
		if found {
			return pos, text
		}
	}
	return token.NoPos, ""
}
