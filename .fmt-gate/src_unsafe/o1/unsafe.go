package unsafe

import "moxieout/moxierun"

type ArbitraryType int32

type IntegerType int32

type Pointer *ArbitraryType

func Sizeof(x ArbitraryType) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Sizeof is not implemented"))
	panic("moxie: unreachable")
}

func Offsetof(x ArbitraryType) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Offsetof is not implemented"))
	panic("moxie: unreachable")
}

func Alignof(x ArbitraryType) (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Alignof is not implemented"))
	panic("moxie: unreachable")
}

func TypeOf(x ArbitraryType) (out Pointer) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname TypeOf is not implemented"))
	panic("moxie: unreachable")
}

func Add(ptr Pointer, nb IntegerType) (out Pointer) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Add is not implemented"))
	panic("moxie: unreachable")
}

func Slice(ptr *ArbitraryType, nb IntegerType) (out []ArbitraryType) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Slice is not implemented"))
	panic("moxie: unreachable")
}

func SliceData(slice []ArbitraryType) (out *ArbitraryType) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname SliceData is not implemented"))
	panic("moxie: unreachable")
}

func String(ptr *byte, nb IntegerType) (out []byte) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname String is not implemented"))
	panic("moxie: unreachable")
}

func StringData(str []byte) (out *byte) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname StringData is not implemented"))
	panic("moxie: unreachable")
}
