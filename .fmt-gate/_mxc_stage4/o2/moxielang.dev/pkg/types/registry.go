package types

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

var ImportRegistry *pkgTab

var PkgDirectImports mxutil.StrStrs

func (u *UniverseState) DirectImportPaths(pkg *TCPackage) (paths [][]byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*UniverseState).DirectImportPaths called on nil"))
	}
	if pkg == nil || u == nil {
		return nil
	}
	if ps, ok := u.DirectImports.Get([]byte(pkg.Path)); ok {
		return ps
	}
	var out [][]byte
	_ = out
	for _, ip := range pkg.Imports {
		_ = ip
		growStrings(&out, []byte(ip.Path))
	}
	if int32(len(out)) == 0 {
		sc := pkg.Scope
		_ = sc
		if sc == nil {
			return nil
		}
		for _, n := range sc.Names() {
			_ = n
			if pn := AsPkgName(sc.Lookup([]byte(n))); pn != nil && pn.Imported != nil {
				growStrings(&out, []byte(pn.Imported.Path))
			}
		}
	}
	u.DirectImports.Set([]byte(pkg.Path), out)
	return out
}
