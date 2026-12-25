package types

import (
	"moxieout/moxielang.dev/pkg/syntax"
)

func exprNames(e syntax.Expr) (ns []*syntax.Name) {
	if e.IsNil() {
		return nil
	}
	if n, ok := syntax.AsName(e); ok {
		return []*syntax.Name{n}
	}
	if l, ok := syntax.AsListExpr(e); ok {
		var names []*syntax.Name
		_ = names
		for _, el := range l.ElemList {
			_ = el
			if n2, ok2 := syntax.AsName(el); ok2 {
				growNames(&names, n2)
			}
		}
		return names
	}
	return nil
}

func rangeKeyVal(t Type) (key Type, val Type) {
	if t == nil {
		return nil, nil
	}
	u := SafeUnderlying(t)
	_ = u
	if ut := AsArray(u); ut != nil {
		return Typ[Int32].Type(), ut.Elem
	}
	if ut := AsSlice(u); ut != nil {
		return Typ[Int32].Type(), ut.Elem
	}
	if ut := AsTCMap(u); ut != nil {
		return ut.Key, ut.Elem
	}
	if ut := AsTCChan(u); ut != nil {
		return ut.Elem, nil
	}
	if ut := AsBasic(u); ut != nil {
		if ut.Info&IsString != 0 {
			return Typ[Int32].Type(), Typ[Uint8].Type()
		}
	}
	return nil, nil
}
