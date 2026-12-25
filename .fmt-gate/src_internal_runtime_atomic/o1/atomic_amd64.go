package atomic

import (
	"moxieout/moxierun"
	"unsafe"
)

func Load(ptr *uint32) (out uint32) { return *ptr }

func Loadp(ptr unsafe.Pointer) (out unsafe.Pointer) {
	return *(*unsafe.Pointer)(ptr)
}

func Load64(ptr *uint64) (out uint64) { return *ptr }

func LoadAcq(ptr *uint32) (out uint32) { return *ptr }

func LoadAcq64(ptr *uint64) (out uint64) { return *ptr }

func LoadAcquintptr(ptr *uintptr) (out uintptr) { return *ptr }

func Xadd(ptr *uint32, delta int32) (out uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xadd is not implemented"))
	panic("moxie: unreachable")
}

func Xadd64(ptr *uint64, delta int64) (out uint64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xadd64 is not implemented"))
	panic("moxie: unreachable")
}

func Xadduintptr(ptr *uintptr, delta uintptr) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xadduintptr is not implemented"))
	panic("moxie: unreachable")
}

func Xchg8(ptr *uint8, new uint8) (out uint8) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xchg8 is not implemented"))
	panic("moxie: unreachable")
}

func Xchg(ptr *uint32, new uint32) (out uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xchg is not implemented"))
	panic("moxie: unreachable")
}

func Xchg64(ptr *uint64, new uint64) (out uint64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xchg64 is not implemented"))
	panic("moxie: unreachable")
}

func Xchguintptr(ptr *uintptr, new uintptr) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xchguintptr is not implemented"))
	panic("moxie: unreachable")
}

func Load8(ptr *uint8) (out uint8) { return *ptr }

func And8(ptr *uint8, val uint8) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname And8 is not implemented"))
}

func Or8(ptr *uint8, val uint8) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Or8 is not implemented"))
}

func And(ptr *uint32, val uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname And is not implemented"))
}

func Or(ptr *uint32, val uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Or is not implemented"))
}

func And32(ptr *uint32, val uint32) (out uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname And32 is not implemented"))
	panic("moxie: unreachable")
}

func Or32(ptr *uint32, val uint32) (out uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Or32 is not implemented"))
	panic("moxie: unreachable")
}

func And64(ptr *uint64, val uint64) (out uint64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname And64 is not implemented"))
	panic("moxie: unreachable")
}

func Or64(ptr *uint64, val uint64) (out uint64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Or64 is not implemented"))
	panic("moxie: unreachable")
}

func Anduintptr(ptr *uintptr, val uintptr) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Anduintptr is not implemented"))
	panic("moxie: unreachable")
}

func Oruintptr(ptr *uintptr, val uintptr) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Oruintptr is not implemented"))
	panic("moxie: unreachable")
}

func Cas64(ptr *uint64, old uint64, new uint64) (out bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Cas64 is not implemented"))
	panic("moxie: unreachable")
}

func CasRel(ptr *uint32, old uint32, new uint32) (out bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname CasRel is not implemented"))
	panic("moxie: unreachable")
}

func Store(ptr *uint32, val uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Store is not implemented"))
}

func Store8(ptr *uint8, val uint8) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Store8 is not implemented"))
}

func Store64(ptr *uint64, val uint64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Store64 is not implemented"))
}

func StoreRel(ptr *uint32, val uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname StoreRel is not implemented"))
}

func StoreRel64(ptr *uint64, val uint64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname StoreRel64 is not implemented"))
}

func StoreReluintptr(ptr *uintptr, val uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname StoreReluintptr is not implemented"))
}

func StorepNoWB(ptr unsafe.Pointer, val unsafe.Pointer) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname StorepNoWB is not implemented"))
}
