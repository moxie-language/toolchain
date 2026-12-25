package sys

import "moxieout/moxierun"

var deBruijn32tab = []byte(moxierun.Concat(moxierun.Concat(moxierun.Lit(""), moxierun.Lit("\x00\x01\x1c\x02\x1d\x0e\x18\x03\x1e\x16\x14\x0f\x19\x11\x04\x08")), moxierun.Lit("\x1f\x1b\x0d\x17\x15\x13\x10\x07\x1a\x0c\x12\x06\x0b\x05\x0a\x09")))

var deBruijn32 uint32 = 0x077CB531

var deBruijn64tab = []byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit(""), moxierun.Lit("\x00\x01\x38\x02\x39\x31\x1c\x03\x3d\x3a\x2a\x32\x26\x1d\x11\x04")), moxierun.Lit("\x3e\x2f\x3b\x24\x2d\x2b\x33\x16\x35\x27\x21\x1e\x18\x12\x0c\x05")), moxierun.Lit("\x3f\x37\x30\x1b\x3c\x29\x25\x10\x2e\x23\x2c\x15\x34\x20\x17\x0b")), moxierun.Lit("\x36\x1a\x28\x0f\x22\x14\x1f\x0a\x19\x0e\x13\x09\x0d\x08\x07\x06")))

var deBruijn64 uint64 = 0x03f79d71b4ca8b09

var ntz8tab = []byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit(""), moxierun.Lit("\x08\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x04\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x05\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x04\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x06\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x04\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x05\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x04\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x07\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x04\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x05\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x04\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x06\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x04\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x05\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")), moxierun.Lit("\x04\x00\x01\x00\x02\x00\x01\x00\x03\x00\x01\x00\x02\x00\x01\x00")))

func TrailingZeros32(x uint32) (out int32) {
	if x == 0 {
		return 32
	}

	return int32(deBruijn32tab[(x&-x)*deBruijn32>>(32-5)])
}

func TrailingZeros64(x uint64) (out int32) {
	if x == 0 {
		return 64
	}

	return int32(deBruijn64tab[(x&-x)*deBruijn64>>(64-6)])
}

func TrailingZeros8(x uint8) (out int32) { return int32(ntz8tab[x]) }

var len8tab = []byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit(""), moxierun.Lit("\x00\x01\x02\x02\x03\x03\x03\x03\x04\x04\x04\x04\x04\x04\x04\x04")), moxierun.Lit("\x05\x05\x05\x05\x05\x05\x05\x05\x05\x05\x05\x05\x05\x05\x05\x05")), moxierun.Lit("\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06")), moxierun.Lit("\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06\x06")), moxierun.Lit("\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07")), moxierun.Lit("\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07")), moxierun.Lit("\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07")), moxierun.Lit("\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07\x07")), moxierun.Lit("\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08")), moxierun.Lit("\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08")), moxierun.Lit("\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08")), moxierun.Lit("\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08")), moxierun.Lit("\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08")), moxierun.Lit("\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08")), moxierun.Lit("\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08")), moxierun.Lit("\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08\x08")))

func Len64(x uint64) (n int32) {
	if x >= 1<<32 {
		x >>= 32
		n = 32
	}
	if x >= 1<<16 {
		x >>= 16
		n += 16
	}
	if x >= 1<<8 {
		x >>= 8
		n += 8
	}
	return n + int32(len8tab[x])
}

var m0 uint64 = 0x5555555555555555

var m1 uint64 = 0x3333333333333333

var m2 uint64 = 0x0f0f0f0f0f0f0f0f

func OnesCount64(x uint64) (out int32) {

	var m uint64 = 1<<64 - 1
	_ = m
	x = x>>1&(m0&m) + x&(m0&m)
	x = x>>2&(m1&m) + x&(m1&m)
	x = (x>>4 + x) & (m2 & m)
	x += x >> 8
	x += x >> 16
	x += x >> 32
	return int32(x) & (1<<7 - 1)
}

func LeadingZeros64(x uint64) (out int32) { return 64 - Len64(x) }

func LeadingZeros8(x uint8) (out int32) { return 8 - Len8(x) }

func Len8(x uint8) (out int32) { return int32(len8tab[x]) }

func Bswap64(x uint64) (out uint64) {
	c8 := uint64(0x00ff00ff00ff00ff)
	_ = c8
	a := x >> 8 & c8
	_ = a
	b := (x & c8) << 8
	_ = b
	x = a | b
	c16 := uint64(0x0000ffff0000ffff)
	_ = c16
	a = x >> 16 & c16
	b = (x & c16) << 16
	x = a | b
	c32 := uint64(0x00000000ffffffff)
	_ = c32
	a = x >> 32 & c32
	b = (x & c32) << 32
	x = a | b
	return x
}

func Bswap32(x uint32) (out uint32) {
	c8 := uint32(0x00ff00ff)
	_ = c8
	a := x >> 8 & c8
	_ = a
	b := (x & c8) << 8
	_ = b
	x = a | b
	c16 := uint32(0x0000ffff)
	_ = c16
	a = x >> 16 & c16
	b = (x & c16) << 16
	x = a | b
	return x
}

func Prefetch(addr uintptr) {
}

func PrefetchStreamed(addr uintptr) {
}

func GetCallerPC() (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname GetCallerPC is not implemented"))
	panic("moxie: unreachable")
}

func GetCallerSP() (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname GetCallerSP is not implemented"))
	panic("moxie: unreachable")
}

func GetClosurePtr() (out uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname GetClosurePtr is not implemented"))
	panic("moxie: unreachable")
}
