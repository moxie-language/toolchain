package types

import "moxieout/moxierun"

func isStructType(t Type) (ok bool) {
	if t == nil {
		return false
	}
	if AsTCStruct(t) != nil {
		return true
	}
	if tt := AsNamed(t); tt != nil {
		if tt.Under == nil {
			return true
		}
		return isStructType(tt.Under)
	}
	return false
}

func IsRuneKind(t Type) (ok bool) {
	if t == nil {
		return false
	}
	if n := AsNamed(t); n != nil {
		return n.Obj != nil && moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("rune"))
	}
	if b := AsBasic(t); b != nil {
		return b.Kind == UntypedRune
	}
	return false
}

func IsStringKind(t Type) (ok bool) {
	if t == nil {
		return false
	}
	if b := AsBasic(SafeUnderlying(t)); b != nil {
		return b.Info&IsString != 0
	}
	return false
}
