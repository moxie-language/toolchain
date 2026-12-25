package trace

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"unsafe"
)

type Value struct {
	kind    ValueKind
	pointer unsafe.Pointer
	scalar  uint64
}

type ValueKind uint8

const (
	ValueBad    ValueKind = 0
	ValueUint64           = ValueKind(1)
	ValueString           = ValueKind(2)
)

func (v *Value) Kind() (k ValueKind) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Value).Kind called on nil"))
	}
	return v.kind
}

func (v *Value) Uint64() (out uint64) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Value).Uint64 called on nil"))
	}
	if v.kind != ValueUint64 {
		moxierun.Fatal(moxierun.Lit("Uint64 called on Value of a different Kind"))
	}
	return v.scalar
}

func (v Value) String() (out string) {
	if v.kind == ValueString {
		return string([]byte(unsafe.String((*byte)(v.pointer), int32(v.scalar))))
	}
	switch v.kind {
	case ValueUint64:
		return string(fmt.Sprintf(moxierun.Lit("Value{Uint64(%d)}"), v.Uint64()))
	}
	return string(moxierun.Lit("Value{Bad}"))
}

func uint64Value(x uint64) (out Value) {
	return Value{kind: ValueUint64, scalar: x}
}

func stringValue(s []byte) (out Value) {
	return Value{kind: ValueString, scalar: uint64(int32(len(s))), pointer: unsafe.Pointer(unsafe.StringData(string(s)))}
}
