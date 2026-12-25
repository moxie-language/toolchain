package volatile

import "moxieout/moxierun"

func LoadUint8(addr *uint8) (val uint8) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname LoadUint8 is not implemented"))
	panic("moxie: unreachable")
}

func LoadUint16(addr *uint16) (val uint16) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname LoadUint16 is not implemented"))
	panic("moxie: unreachable")
}

func LoadUint32(addr *uint32) (val uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname LoadUint32 is not implemented"))
	panic("moxie: unreachable")
}

func LoadUint64(addr *uint64) (val uint64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname LoadUint64 is not implemented"))
	panic("moxie: unreachable")
}

func StoreUint8(addr *uint8, val uint8) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname StoreUint8 is not implemented"))
}

func StoreUint16(addr *uint16, val uint16) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname StoreUint16 is not implemented"))
}

func StoreUint32(addr *uint32, val uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname StoreUint32 is not implemented"))
}

func StoreUint64(addr *uint64, val uint64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname StoreUint64 is not implemented"))
}
