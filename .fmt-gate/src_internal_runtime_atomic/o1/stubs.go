package atomic

import (
	"moxieout/moxierun"
	"unsafe"
)

func Cas(ptr *uint32, old uint32, new uint32) (out bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Cas is not implemented"))
	panic("moxie: unreachable")
}

func Casp1(ptr *unsafe.Pointer, old unsafe.Pointer, new unsafe.Pointer) (out bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Casp1 is not implemented"))
	panic("moxie: unreachable")
}

func Casint32(ptr *int32, old int32, new int32) (out bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Casint32 is not implemented"))
	panic("moxie: unreachable")
}

func Casint64(ptr *int64, old int64, new int64) (out bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Casint64 is not implemented"))
	panic("moxie: unreachable")
}

func Casuintptr(ptr *uintptr, old uintptr, new uintptr) (out bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Casuintptr is not implemented"))
	panic("moxie: unreachable")
}

func Storeint32(ptr *int32, new int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Storeint32 is not implemented"))
}

func Storeint64(ptr *int64, new int64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Storeint64 is not implemented"))
}

func Storeuintptr(ptr *uintptr, new uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Storeuintptr is not implemented"))
}

func Loaduintptr(ptr *uintptr) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Loaduintptr is not implemented"))
	panic("moxie: unreachable")
}

func Loaduint(ptr *uint32) (out uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Loaduint is not implemented"))
	panic("moxie: unreachable")
}

func Loadint32(ptr *int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Loadint32 is not implemented"))
	panic("moxie: unreachable")
}

func Loadint64(ptr *int64) (out int64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Loadint64 is not implemented"))
	panic("moxie: unreachable")
}

func Xaddint32(ptr *int32, delta int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xaddint32 is not implemented"))
	panic("moxie: unreachable")
}

func Xaddint64(ptr *int64, delta int64) (out int64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xaddint64 is not implemented"))
	panic("moxie: unreachable")
}

func Xchgint32(ptr *int32, new int32) (out int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xchgint32 is not implemented"))
	panic("moxie: unreachable")
}

func Xchgint64(ptr *int64, new int64) (out int64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Xchgint64 is not implemented"))
	panic("moxie: unreachable")
}
