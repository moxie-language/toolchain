package types

import (
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxierun"
)

func EmbeddedFieldName(e syntax.Expr) (s []byte) {
	switch e.KindOf() {
	case syntax.ExprName:
		t, _ := syntax.AsName(e)
		return []byte(t.Value)
	case syntax.ExprSelector:
		t, _ := syntax.AsSelectorExpr(e)
		if t.Sel != nil {
			return []byte(t.Sel.Value)
		}
	case syntax.ExprIndex:
		t, _ := syntax.AsIndexExpr(e)
		return []byte(EmbeddedFieldName(t.X))
	case syntax.ExprOperation:
		t, _ := syntax.AsOperation(e)
		if t.Y.IsNil() && t.Op == token.Mul {
			return []byte(EmbeddedFieldName(t.X))
		}
	}
	return moxierun.Lit("")
}

func TypeBaseName(t Type) (s []byte) {
	if t == nil {
		return moxierun.Lit("")
	}
	if tt := AsNamed(t); tt != nil {
		if tt.Obj != nil {
			return []byte(tt.Obj.Name)
		}
		return moxierun.Lit("")
	}
	if tt := AsPointer(t); tt != nil {
		return []byte(TypeBaseName(tt.Base))
	}
	if tt := AsBasic(t); tt != nil {
		return []byte(tt.Name)
	}
	return moxierun.Lit("")
}
