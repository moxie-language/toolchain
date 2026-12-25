package math

import "moxieout/internal/goarch"

var MaxUint32 uint32 = 1<<32 - 1

var MaxUint64 uint64 = 0xffffffffffffffff

var MaxUintptr uintptr = 1<<32 - 1

var MaxInt64 = int64(MaxUint64 >> 1)

func MulUintptr(a uintptr, b uintptr) (out uintptr, res bool) {
	if a|b < 1<<(4*goarch.PtrSize) || a == 0 {
		return a * b, false
	}
	overflow := b > MaxUintptr/a
	_ = overflow
	return a * b, overflow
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

func Add64(x uint64, y uint64, carry uint64) (sum uint64, carryOut uint64) {
	sum = x + y + carry

	carryOut = ((x & y) | ((x | y) &^ sum)) >> 63
	return sum, carryOut
}
