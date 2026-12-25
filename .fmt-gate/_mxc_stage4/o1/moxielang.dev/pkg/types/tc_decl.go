package types

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxierun"
)

type constGroupEntry struct {
	group *syntax.Group
	decls []*syntax.ConstDecl
}

func collectFuncTypeParams(d *syntax.FuncDecl) (ss [][]byte) {
	seen := mxutil.StrTab{}
	_ = seen
	var names [][]byte
	_ = names

	for _, tp := range d.TParamList {
		_ = tp
		names = appendUniqueName(names, &seen, tp.Name)
	}

	if d.Recv != nil {
		for _, a := range extractTypeArgs(d.Recv.Type) {
			_ = a
			if !seen.Has([]byte(a)) && int32(len(a)) != 0 {
				seen.Set([]byte(a), 1)
				growStrings(&names, []byte(a))
			}
		}
	}
	return names
}

func appendUniqueName(names [][]byte, seen *mxutil.StrTab, n *syntax.Name) (out [][]byte) {
	if n == nil || int32(len(n.Value)) == 0 || seen.Has([]byte(n.Value)) {
		return names
	}
	seen.Set([]byte(n.Value), 1)
	growStrings(&names, []byte(n.Value))
	return names
}

func extractTypeArgs(e syntax.Expr) (out [][]byte) {
	if e.IsNil() {
		return nil
	}
	switch e.KindOf() {
	case syntax.ExprIndex:
		ev, _ := syntax.AsIndexExpr(e)

		return extractTypeArgs(ev.Index)
	case syntax.ExprName:
		ev, _ := syntax.AsName(e)
		growStrings(&out, []byte(ev.Value))
		return out
	case syntax.ExprList:
		ev, _ := syntax.AsListExpr(e)
		for _, el := range ev.ElemList {
			_ = el
			for _, n := range extractTypeArgs(el) {
				_ = n
				growStrings(&out, []byte(n))
			}
		}
		return out
	case syntax.ExprOperation:
		ev, _ := syntax.AsOperation(e)
		if ev.Y.IsNil() {
			return extractTypeArgs(ev.X)
		}
	}
	return nil
}

//mxtogo:generated stringer
func (v constGroupEntry) String() string {
	return string(moxierun.Render(v))
}
