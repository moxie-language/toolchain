package abi

import (
	"moxieout/moxierun"
	"unsafe"
)

func NoEscape(p unsafe.Pointer) (out unsafe.Pointer) { return p }

func Escape(x unsafe.Pointer) (out unsafe.Pointer) {
	moxierun.Fatal(moxierun.Lit("internal/abi.Escape: unreachable (implemented in the compiler)"))
	panic("moxie: unreachable")
}
