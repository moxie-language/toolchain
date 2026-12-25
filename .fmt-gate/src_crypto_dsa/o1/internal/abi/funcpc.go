package abi

import (
	"moxieout/moxierun"
	"unsafe"
)

func FuncPCABI0(f unsafe.Pointer) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname FuncPCABI0 is not implemented"))
	panic("moxie: unreachable")
}

func FuncPCABIInternal(f unsafe.Pointer) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname FuncPCABIInternal is not implemented"))
	panic("moxie: unreachable")
}
