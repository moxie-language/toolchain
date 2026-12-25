package zstd

import (
	"moxieout/encoding/binary"
	"moxieout/internal/byteorder"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

var xxhPrime64c1 uint64 = 0x9e3779b185ebca87

var xxhPrime64c2 uint64 = 0xc2b2ae3d27d4eb4f

var xxhPrime64c3 uint64 = 0x165667b19e3779f9

var xxhPrime64c4 uint64 = 0x85ebca77c2b2ae63

var xxhPrime64c5 uint64 = 0x27d4eb2f165667c5

type xxhash64 struct {
	len uint64
	v   []uint64
	buf []byte
	cnt int32
}

func newXxhash64() (xh xxhash64) {
	xh.v = make([]uint64, 4)
	xh.buf = make([]byte, 32)
	return xh
}

func (xh *xxhash64) reset() {
	if xh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*xxhash64).reset called on nil"))
	}
	xh.len = 0

	xh.v[0] = xxhPrime64c1
	xh.v[0] += xxhPrime64c2
	xh.v[1] = xxhPrime64c2
	xh.v[2] = 0

	xh.v[3] = xxhPrime64c1
	xh.v[3] = -xh.v[3]
	clear(xh.buf)
	xh.cnt = 0
}

func (xh *xxhash64) update(b []byte) {
	if xh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*xxhash64).update called on nil"))
	}
	xh.len += uint64(int32(len(b)))

	pos := int32(0)
	_ = pos
	if xh.cnt+int32(len(b)) < int32(len(xh.buf)) {
		for i := int32(0); i < int32(int32(len(b))); i++ {
			xh.buf[xh.cnt+i] = b[i]
		}
		xh.cnt += int32(len(b))
		return
	}
	if xh.cnt > 0 {
		n := int32(int32(len(xh.buf))) - xh.cnt
		_ = n
		if n > int32(int32(len(b))) {
			n = int32(int32(len(b)))
		}
		for i := int32(0); i < n; i++ {
			xh.buf[xh.cnt+i] = b[i]
		}
		pos = n
		xh.v[0] = xh.round(xh.v[0], byteorder.LEUint64At(xh.buf, 0))
		xh.v[1] = xh.round(xh.v[1], byteorder.LEUint64At(xh.buf, 8))
		xh.v[2] = xh.round(xh.v[2], byteorder.LEUint64At(xh.buf, 16))
		xh.v[3] = xh.round(xh.v[3], byteorder.LEUint64At(xh.buf, 24))
		xh.cnt = 0
	}
	for int32(len(b))-pos >= 32 {
		xh.v[0] = xh.round(xh.v[0], byteorder.LEUint64At(b, pos+0))
		xh.v[1] = xh.round(xh.v[1], byteorder.LEUint64At(b, pos+8))
		xh.v[2] = xh.round(xh.v[2], byteorder.LEUint64At(b, pos+16))
		xh.v[3] = xh.round(xh.v[3], byteorder.LEUint64At(b, pos+24))
		pos += 32
	}
	if int32(len(b))-pos > 0 {
		n := int32(int32(len(b))) - pos
		_ = n
		for i := int32(0); i < n; i++ {
			xh.buf[i] = b[pos+i]
		}
		xh.cnt = n
	}
}

func (xh *xxhash64) digest() (out uint64) {
	if xh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*xxhash64).digest called on nil"))
	}
	var h64 uint64
	_ = h64
	if xh.len < 32 {
		h64 = xh.v[2] + xxhPrime64c5
	} else {
		h64 = bits.RotateLeft64(xh.v[0], 1) + bits.RotateLeft64(xh.v[1], 7) + bits.RotateLeft64(xh.v[2], 12) + bits.RotateLeft64(xh.v[3], 18)
		h64 = xh.mergeRound(h64, xh.v[0])
		h64 = xh.mergeRound(h64, xh.v[1])
		h64 = xh.mergeRound(h64, xh.v[2])
		h64 = xh.mergeRound(h64, xh.v[3])
	}
	h64 += xh.len
	nb := xh.len
	_ = nb
	nb &= 31
	buf := xh.buf
	_ = buf
	for nb >= 8 {
		k1 := xh.round(0, func() uint64 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint64(buf)
		}())
		_ = k1
		buf = moxierun.Reslice(buf, int32(8), int32(len(buf)))
		h64 ^= k1
		h64 = bits.RotateLeft64(h64, 27)*xxhPrime64c1 + xxhPrime64c4
		nb -= 8
	}
	if nb >= 4 {
		h64 ^= uint64(func() uint32 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(buf)
		}()) * xxhPrime64c1
		buf = moxierun.Reslice(buf, int32(4), int32(len(buf)))
		h64 = bits.RotateLeft64(h64, 23)*xxhPrime64c2 + xxhPrime64c3
		nb -= 4
	}
	for nb > 0 {
		h64 ^= uint64(buf[0]) * xxhPrime64c5
		buf = moxierun.Reslice(buf, int32(1), int32(len(buf)))
		h64 = bits.RotateLeft64(h64, 11) * xxhPrime64c1
		nb--
	}
	h64 ^= h64 >> 33
	h64 *= xxhPrime64c2
	h64 ^= h64 >> 29
	h64 *= xxhPrime64c3
	h64 ^= h64 >> 32
	return h64
}

func (xh *xxhash64) round(v uint64, n uint64) (out uint64) {
	if xh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*xxhash64).round called on nil"))
	}
	v += n * xxhPrime64c2
	v = bits.RotateLeft64(v, 31)
	v *= xxhPrime64c1
	return v
}

func (xh *xxhash64) mergeRound(v uint64, n uint64) (out uint64) {
	if xh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*xxhash64).mergeRound called on nil"))
	}
	n = xh.round(0, n)
	v ^= n
	v = v*xxhPrime64c1 + xxhPrime64c4
	return v
}

//mxtogo:generated stringer
func (v xxhash64) String() string {
	return string(moxierun.Render(v))
}
