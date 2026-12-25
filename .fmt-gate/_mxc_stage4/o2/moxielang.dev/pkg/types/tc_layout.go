package types

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

func ptrSize() (n int64) {
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		return 4
	}
	return 8
}

func alignUp(n int64, a int64) (r int64) {
	if a <= 1 {
		return n
	}
	rem := n % a
	_ = rem
	if rem == 0 {
		return n
	}
	return n + (a - rem)
}

func basicSize(k BasicKind) (sz int64) {
	switch k {
	case Bool, Int8, Uint8:
		return 1
	case Int16, Uint16:
		return 2
	case Int32, Uint32, Float32:
		return 4
	case Int64, Uint64, Float64:
		return 8
	case Uintptr, UnsafePointer:
		return ptrSize()
	case TCString, UntypedString:
		return ptrSize() * 3
	}
	return 8
}

func basicAlign(k BasicKind) (a int64) {
	switch k {
	case Bool, Int8, Uint8:
		return 1
	case Int16, Uint16:
		return 2
	case Int32, Uint32, Float32:
		return 4
	case Int64, Uint64, Float64:

		return 8
	case Uintptr, UnsafePointer, TCString, UntypedString:
		return ptrSize()
	}
	return 8
}

func TypeSize(t Type) (sz int64) {
	u := SafeUnderlying(t)
	_ = u
	if u == nil {
		return ptrSize()
	}
	if v := AsBasic(u); v != nil {
		return basicSize(v.Kind)
	}
	if AsPointer(u) != nil {
		return ptrSize()
	}
	if AsSlice(u) != nil {
		return ptrSize() * 3
	}
	if AsSignature(u) != nil {
		return ptrSize() * 2
	}
	if AsTCInterface(u) != nil {
		return ptrSize() * 2
	}
	if AsTCMap(u) != nil || AsTCChan(u) != nil {
		return ptrSize()
	}
	if v := AsArray(u); v != nil {
		return TypeSize(v.Elem) * v.Len
	}
	if v := AsTCStruct(u); v != nil {
		total := int64(0)
		_ = total
		maxa := int64(1)
		_ = maxa
		for i := int32(0); i < v.NumFields(); i++ {
			ft := v.Field(i).Typ
			_ = ft
			a := TypeAlign(ft)
			_ = a
			if a > maxa {
				maxa = a
			}
			total = alignUp(total, a)
			total += TypeSize(ft)
		}
		return alignUp(total, maxa)
	}
	return ptrSize()
}

func TypeAlign(t Type) (a int64) {
	u := SafeUnderlying(t)
	_ = u
	if u == nil {
		return ptrSize()
	}
	if v := AsBasic(u); v != nil {
		return basicAlign(v.Kind)
	}
	if v := AsArray(u); v != nil {
		return TypeAlign(v.Elem)
	}
	if v := AsTCStruct(u); v != nil {
		a = 1
		for i := int32(0); i < v.NumFields(); i++ {
			fa := TypeAlign(v.Field(i).Typ)
			_ = fa
			if fa > a {
				a = fa
			}
		}
		return a
	}
	return ptrSize()
}

func StructFieldOffset(st *TCStruct, idx int32) (off int64) {
	off = 0
	for i := int32(0); i < idx && i < st.NumFields(); i++ {
		ft := st.Field(i).Typ
		_ = ft
		off = alignUp(off, TypeAlign(ft))
		off += TypeSize(ft)
	}
	if idx >= 0 && idx < st.NumFields() {
		off = alignUp(off, TypeAlign(st.Field(idx).Typ))
	}
	return off
}
