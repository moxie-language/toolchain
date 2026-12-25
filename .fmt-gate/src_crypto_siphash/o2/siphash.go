package siphash

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type Key struct {
	k0 uint64
	k1 uint64
}

func DefaultKey() (k Key) {
	k = Key{0x736f6d6570736575, 0x646f72616e646f6d}
	return
}

func Sum64(key Key, p []byte) (sum uint64) {
	v0 := key.k0 ^ 0x736f6d6570736575
	_ = v0
	v1 := key.k1 ^ 0x646f72616e646f6d
	_ = v1
	v2 := key.k0 ^ 0x6c7967656e657261
	_ = v2
	v3 := key.k1 ^ 0x7465646279746573
	_ = v3
	var length int32 = int32(len(p))
	_ = length
	var blocks int32 = length / 8
	_ = blocks
	for i := int32(0); i < blocks; i++ {
		m := leUint64(moxierun.Reslice(p, int32(i*8), int32(len(p))))
		_ = m
		v3 ^= m
		v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
		v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
		v0 ^= m
	}

	last := uint64(length) << 56
	_ = last
	tail := moxierun.Reslice(p, int32(blocks*8), int32(len(p)))
	_ = tail
	for i := int32(int32(len(tail)) - 1); i >= 0; i-- {
		last |= uint64(tail[i]) << (uint32(i) * 8)
	}
	v3 ^= last
	v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
	v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
	v0 ^= last
	v2 ^= 0xff
	for i := int32(0); i < 4; i++ {
		v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
	}
	sum = v0 ^ v1 ^ v2 ^ v3
	return
}

func Sum128(key Key, p []byte) (lo uint64, hi uint64) {
	v0 := key.k0 ^ 0x736f6d6570736575
	_ = v0
	v1 := key.k1 ^ 0x646f72616e646f6d
	_ = v1
	v2 := key.k0 ^ 0x6c7967656e657261
	_ = v2
	v3 := key.k1 ^ 0x7465646279746573
	_ = v3

	v1 ^= 0xee
	var length int32 = int32(len(p))
	_ = length
	var blocks int32 = length / 8
	_ = blocks
	for i := int32(0); i < blocks; i++ {
		m := leUint64(moxierun.Reslice(p, int32(i*8), int32(len(p))))
		_ = m
		v3 ^= m
		v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
		v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
		v0 ^= m
	}

	last := uint64(length) << 56
	_ = last
	tail := moxierun.Reslice(p, int32(blocks*8), int32(len(p)))
	_ = tail
	for i := int32(int32(len(tail)) - 1); i >= 0; i-- {
		last |= uint64(tail[i]) << (uint32(i) * 8)
	}
	v3 ^= last
	v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
	v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
	v0 ^= last

	v2 ^= 0xee
	for i := int32(0); i < 4; i++ {
		v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
	}
	lo = v0 ^ v1 ^ v2 ^ v3

	v1 ^= 0xdd
	for i := int32(0); i < 4; i++ {
		v0, v1, v2, v3 = sipRound(v0, v1, v2, v3)
	}
	hi = v0 ^ v1 ^ v2 ^ v3
	return lo, hi
}

func sipRound(v0 uint64, v1 uint64, v2 uint64, v3 uint64) (r0 uint64, r1 uint64, r2 uint64, r3 uint64) {
	v0 += v1
	v1 = bits.RotateLeft64(v1, 13)
	v1 ^= v0
	v0 = bits.RotateLeft64(v0, 32)
	v2 += v3
	v3 = bits.RotateLeft64(v3, 16)
	v3 ^= v2
	v0 += v3
	v3 = bits.RotateLeft64(v3, 21)
	v3 ^= v0
	v2 += v1
	v1 = bits.RotateLeft64(v1, 17)
	v1 ^= v2
	v2 = bits.RotateLeft64(v2, 32)
	r0, r1, r2, r3 = v0, v1, v2, v3
	return r0, r1, r2, r3
}

func leUint64(b []byte) (val uint64) {
	val = uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 | uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
	return
}

//mxtogo:generated stringer
func (v Key) String() string {
	return string(moxierun.Render(v))
}
