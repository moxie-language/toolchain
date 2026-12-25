package mxutil

import "moxieout/moxierun"

var uintSize int32 = 32

var UintSize int32 = uintSize

func LeadingZeros(x uint32) (n int32) { return UintSize - Len(x) }

func LeadingZeros8(x uint8) (n int32) { return 8 - Len8(x) }

func LeadingZeros16(x uint16) (n int32) { return 16 - Len16(x) }

func LeadingZeros32(x uint32) (n int32) { return 32 - Len32(x) }

func LeadingZeros64(x uint64) (n int32) { return 64 - Len64(x) }

var deBruijn32 uint32 = 0x077CB531

func _deBruijn32tab() (tab []byte) {
	return []byte([]byte{0, 1, 28, 2, 29, 14, 24, 3, 30, 22, 20, 15, 25, 17, 4, 8, 31, 27, 13, 23, 21, 19, 16, 7, 26, 12, 18, 6, 11, 5, 10, 9})
}

var deBruijn64 uint64 = 0x03f79d71b4ca8b09

func _deBruijn64tab() (tab []byte) {
	return []byte([]byte{0, 1, 56, 2, 57, 49, 28, 3, 61, 58, 42, 50, 38, 29, 17, 4, 62, 47, 59, 36, 45, 43, 51, 22, 53, 39, 33, 30, 24, 18, 12, 5, 63, 55, 48, 27, 60, 41, 37, 16, 46, 35, 44, 21, 52, 32, 23, 11, 54, 26, 40, 15, 34, 20, 31, 10, 25, 14, 19, 9, 13, 8, 7, 6})
}

func TrailingZeros(x uint32) (n int32) {
	if UintSize == 32 {
		return TrailingZeros32(uint32(x))
	}
	return TrailingZeros64(uint64(x))
}

func TrailingZeros8(x uint8) (n int32) {
	t := _ntz8tab()
	_ = t
	return int32(t[x])
}

func TrailingZeros16(x uint16) (n int32) {
	if x == 0 {
		return 16
	}

	db32 := _deBruijn32tab()
	_ = db32
	return int32(db32[uint32(x&-x)*deBruijn32>>(32-5)])
}

func TrailingZeros32(x uint32) (n int32) {
	if x == 0 {
		return 32
	}

	db32 := _deBruijn32tab()
	_ = db32
	return int32(db32[(x&-x)*deBruijn32>>(32-5)])
}

func TrailingZeros64(x uint64) (n int32) {
	if x == 0 {
		return 64
	}

	db64 := _deBruijn64tab()
	_ = db64
	return int32(db64[(x&-x)*deBruijn64>>(64-6)])
}

var m0 uint64 = 0x5555555555555555

var m1 uint64 = 0x3333333333333333

var m2 uint64 = 0x0f0f0f0f0f0f0f0f

var m3 uint64 = 0x00ff00ff00ff00ff

var m4 uint64 = 0x0000ffff0000ffff

func OnesCount(x uint32) (n int32) {
	if UintSize == 32 {
		return OnesCount32(uint32(x))
	}
	return OnesCount64(uint64(x))
}

func OnesCount8(x uint8) (n int32) {
	t := _pop8tab()
	_ = t
	return int32(t[x])
}

func OnesCount16(x uint16) (n int32) {
	t := _pop8tab()
	_ = t
	return int32(t[x>>8] + t[x&0xff])
}

func OnesCount32(x uint32) (n int32) {
	t := _pop8tab()
	_ = t
	return int32(t[x>>24] + t[x>>16&0xff] + t[x>>8&0xff] + t[x&0xff])
}

func OnesCount64(x uint64) (n int32) {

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

func RotateLeft(x uint32, k int32) (out uint32) {
	if UintSize == 32 {
		return uint32(RotateLeft32(uint32(x), k))
	}
	return uint32(RotateLeft64(uint64(x), k))
}

func RotateLeft8(x uint8, k int32) (out uint8) {
	var n uint32 = 8
	_ = n
	s := uint32(k) & (n - 1)
	_ = s
	return x<<s | x>>(n-s)
}

func RotateLeft16(x uint16, k int32) (out uint16) {
	var n uint32 = 16
	_ = n
	s := uint32(k) & (n - 1)
	_ = s
	return x<<s | x>>(n-s)
}

func RotateLeft32(x uint32, k int32) (out uint32) {
	var n uint32 = 32
	_ = n
	s := uint32(k) & (n - 1)
	_ = s
	return x<<s | x>>(n-s)
}

func RotateLeft64(x uint64, k int32) (out uint64) {
	var n uint32 = 64
	_ = n
	s := uint32(k) & (n - 1)
	_ = s
	return x<<s | x>>(n-s)
}

func Reverse(x uint32) (out uint32) {
	if UintSize == 32 {
		return uint32(Reverse32(uint32(x)))
	}
	return uint32(Reverse64(uint64(x)))
}

func Reverse8(x uint8) (out uint8) {
	t := _rev8tab()
	_ = t
	return t[x]
}

func Reverse16(x uint16) (out uint16) {
	t := _rev8tab()
	_ = t
	return uint16(t[x>>8]) | uint16(t[x&0xff])<<8
}

func Reverse32(x uint32) (out uint32) {
	var m uint32 = 1<<32 - 1
	_ = m
	x = x>>1&(0x55555555&m) | x&(0x55555555&m)<<1
	x = x>>2&(0x33333333&m) | x&(0x33333333&m)<<2
	x = x>>4&(0x0f0f0f0f&m) | x&(0x0f0f0f0f&m)<<4
	return ReverseBytes32(x)
}

func Reverse64(x uint64) (out uint64) {
	var m uint64 = 1<<64 - 1
	_ = m
	x = x>>1&(m0&m) | x&(m0&m)<<1
	x = x>>2&(m1&m) | x&(m1&m)<<2
	x = x>>4&(m2&m) | x&(m2&m)<<4
	return ReverseBytes64(x)
}

func ReverseBytes(x uint32) (out uint32) {
	if UintSize == 32 {
		return uint32(ReverseBytes32(uint32(x)))
	}
	return uint32(ReverseBytes64(uint64(x)))
}

func ReverseBytes16(x uint16) (out uint16) { return x>>8 | x<<8 }

func ReverseBytes32(x uint32) (out uint32) {
	var m uint32 = 1<<32 - 1
	_ = m
	x = x>>8&(0x00ff00ff&m) | x&(0x00ff00ff&m)<<8
	return x>>16 | x<<16
}

func ReverseBytes64(x uint64) (out uint64) {
	var m uint64 = 1<<64 - 1
	_ = m
	x = x>>8&(m3&m) | x&(m3&m)<<8
	x = x>>16&(m4&m) | x&(m4&m)<<16
	return x>>32 | x<<32
}

func Len(x uint32) (n int32) {
	if UintSize == 32 {
		return Len32(uint32(x))
	}
	return Len64(uint64(x))
}

func Len8(x uint8) (n int32) {
	t := _len8tab()
	_ = t
	return int32(t[x])
}

func Len16(x uint16) (n int32) {
	if x >= 1<<8 {
		x >>= 8
		n = 8
	}
	t := _len8tab()
	_ = t
	return n + int32(t[x])
}

func Len32(x uint32) (n int32) {
	if x >= 1<<16 {
		x >>= 16
		n = 16
	}
	if x >= 1<<8 {
		x >>= 8
		n += 8
	}
	t := _len8tab()
	_ = t
	return n + int32(t[x])
}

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
	t := _len8tab()
	_ = t
	return n + int32(t[x])
}

func Add(x uint32, y uint32, carry uint32) (sum uint32, carryOut uint32) {
	if UintSize == 32 {
		s32, c32 := Add32(uint32(x), uint32(y), uint32(carry))
		_ = s32
		_ = c32
		return uint32(s32), uint32(c32)
	}
	s64, c64 := Add64(uint64(x), uint64(y), uint64(carry))
	_ = s64
	_ = c64
	return uint32(s64), uint32(c64)
}

func Add32(x uint32, y uint32, carry uint32) (sum uint32, carryOut uint32) {
	sum64 := uint64(x) + uint64(y) + uint64(carry)
	_ = sum64
	sum = uint32(sum64)
	carryOut = uint32(sum64 >> 32)
	return sum, carryOut
}

func Add64(x uint64, y uint64, carry uint64) (sum uint64, carryOut uint64) {
	sum = x + y + carry

	carryOut = ((x & y) | ((x | y) &^ sum)) >> 63
	return sum, carryOut
}

func Sub(x uint32, y uint32, borrow uint32) (diff uint32, borrowOut uint32) {
	if UintSize == 32 {
		d32, b32 := Sub32(uint32(x), uint32(y), uint32(borrow))
		_ = d32
		_ = b32
		return uint32(d32), uint32(b32)
	}
	d64, b64 := Sub64(uint64(x), uint64(y), uint64(borrow))
	_ = d64
	_ = b64
	return uint32(d64), uint32(b64)
}

func Sub32(x uint32, y uint32, borrow uint32) (diff uint32, borrowOut uint32) {
	diff = x - y - borrow

	borrowOut = ((^x & y) | (^(x ^ y) & diff)) >> 31
	return diff, borrowOut
}

func Sub64(x uint64, y uint64, borrow uint64) (diff uint64, borrowOut uint64) {
	diff = x - y - borrow

	borrowOut = ((^x & y) | (^(x ^ y) & diff)) >> 63
	return diff, borrowOut
}

func Mul(x uint32, y uint32) (hi uint32, lo uint32) {
	if UintSize == 32 {
		h32, l32 := Mul32(uint32(x), uint32(y))
		_ = h32
		_ = l32
		return uint32(h32), uint32(l32)
	}
	h, l := Mul64(uint64(x), uint64(y))
	_ = h
	_ = l
	return uint32(h), uint32(l)
}

func Mul32(x uint32, y uint32) (hi uint32, lo uint32) {
	tmp := uint64(x) * uint64(y)
	_ = tmp
	hi, lo = uint32(tmp>>32), uint32(tmp)
	return hi, lo
}

func Mul64(x uint64, y uint64) (hi uint64, lo uint64) {
	var mask32 uint64 = 1<<32 - 1
	_ = mask32
	x0 := x & mask32
	_ = x0
	x1 := x >> 32
	_ = x1
	y0 := y & mask32
	_ = y0
	y1 := y >> 32
	_ = y1
	w0 := x0 * y0
	_ = w0
	t := x1*y0 + w0>>32
	_ = t
	w1 := t & mask32
	_ = w1
	w2 := t >> 32
	_ = w2
	w1 += x0 * y1
	hi = x1*y1 + w2 + w1>>32
	lo = x * y
	return hi, lo
}

func Div(hi uint32, lo uint32, y uint32) (quo uint32, rem uint32) {
	if UintSize == 32 {
		q32, r32 := Div32(uint32(hi), uint32(lo), uint32(y))
		_ = q32
		_ = r32
		return uint32(q32), uint32(r32)
	}
	q, r := Div64(uint64(hi), uint64(lo), uint64(y))
	_ = q
	_ = r
	return uint32(q), uint32(r)
}

func Div32(hi uint32, lo uint32, y uint32) (quo uint32, rem uint32) {
	if y == 0 {
		moxierun.Fatal(ensureDivideError().Error())
	}
	if y <= hi {
		moxierun.Fatal(ensureOverflowError().Error())
	}
	z := uint64(hi)<<32 | uint64(lo)
	_ = z
	quo, rem = uint32(z/uint64(y)), uint32(z%uint64(y))
	return quo, rem
}

func Div64(hi uint64, lo uint64, y uint64) (quo uint64, rem uint64) {
	if y == 0 {
		moxierun.Fatal(ensureDivideError().Error())
	}
	if y <= hi {
		moxierun.Fatal(ensureOverflowError().Error())
	}

	if hi == 0 {
		return lo / y, lo % y
	}
	s := uint32(LeadingZeros64(y))
	_ = s
	y <<= s
	var (
		two32  uint64 = 1 << 32
		mask32 uint64 = two32 - 1
	)
	_ = two32
	_ = mask32

	yn1 := y >> 32
	_ = yn1
	yn0 := y & mask32
	_ = yn0
	un32 := hi<<s | lo>>(64-s)
	_ = un32
	un10 := lo << s
	_ = un10
	un1 := un10 >> 32
	_ = un1
	un0 := un10 & mask32
	_ = un0
	q1 := un32 / yn1
	_ = q1
	rhat := un32 - q1*yn1
	_ = rhat
	for q1 >= two32 || q1*yn0 > two32*rhat+un1 {
		q1--
		rhat += yn1
		if rhat >= two32 {
			break
		}
	}
	un21 := un32*two32 + un1 - q1*y
	_ = un21
	q0 := un21 / yn1
	_ = q0
	rhat = un21 - q0*yn1
	for q0 >= two32 || q0*yn0 > two32*rhat+un0 {
		q0--
		rhat += yn1
		if rhat >= two32 {
			break
		}
	}
	return q1*two32 + q0, (un21*two32 + un0 - q0*y) >> s
}

func Rem(hi uint32, lo uint32, y uint32) (n uint32) {
	if UintSize == 32 {
		return uint32(Rem32(uint32(hi), uint32(lo), uint32(y)))
	}
	return uint32(Rem64(uint64(hi), uint64(lo), uint64(y)))
}

func Rem32(hi uint32, lo uint32, y uint32) (n uint32) {
	return uint32((uint64(hi)<<32 | uint64(lo)) % uint64(y))
}

func Rem64(hi uint64, lo uint64, y uint64) (n uint64) {

	_, rem := Div64(hi%y, lo, y)
	_ = rem
	return rem
}
