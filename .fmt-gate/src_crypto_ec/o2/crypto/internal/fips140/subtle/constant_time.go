package subtle

import (
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/math/bits"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

func ConstantTimeCompare(x []byte, y []byte) (eq int32) {
	if int32(len(x)) != int32(len(y)) {
		return 0
	}
	var v byte
	_ = v
	for i := int32(0); i < int32(len(x)); i++ {
		v |= x[i] ^ y[i]
	}
	return ConstantTimeByteEq(v, 0)
}

func ConstantTimeLessOrEqBytes(x []byte, y []byte) (lessOrEq int32) {
	if int32(len(x)) != int32(len(y)) {
		return 0
	}

	var b uint64
	_ = b
	for int32(len(x)) > 8 {
		x0 := byteorder.BEUint64At(x, int32(len(x))-8)
		_ = x0
		y0 := byteorder.BEUint64At(y, int32(len(y))-8)
		_ = y0
		_, b = bits.Sub64(y0, x0, b)
		x = moxierun.Resize(x, int32(len(x))-8)
		y = moxierun.Resize(y, int32(len(y))-8)
	}
	if int32(len(x)) > 0 {
		xb := make([]byte, 8)
		_ = xb
		yb := make([]byte, 8)
		_ = yb
		mxutil.CopyAt(xb, 8-int32(len(x)), x)
		mxutil.CopyAt(yb, 8-int32(len(y)), y)
		x0 := byteorder.BEUint64(xb)
		_ = x0
		y0 := byteorder.BEUint64(yb)
		_ = y0
		_, b = bits.Sub64(y0, x0, b)
	}
	return int32(b ^ 1)
}

func ConstantTimeSelect(v int32, x int32, y int32) (selected int32) {
	return ^(v-1)&x | (v-1)&y
}

func ConstantTimeByteEq(x uint8, y uint8) (eq int32) {
	return int32((uint32(x^y) - 1) >> 31)
}

func ConstantTimeEq(x int32, y int32) (eq int32) {
	return int32((uint64(uint32(x^y)) - 1) >> 63)
}

func ConstantTimeCopy(v int32, x []byte, y []byte) {
	if int32(len(x)) != int32(len(y)) {
		moxierun.Fatal(moxierun.Lit("subtle: slices have different lengths"))
	}
	xmask := byte(v - 1)
	_ = xmask
	ymask := byte(^(v - 1))
	_ = ymask
	for i := int32(0); i < int32(len(x)); i++ {
		x[i] = x[i]&xmask | y[i]&ymask
	}
}

func ConstantTimeLessOrEq(x int32, y int32) (lessOrEq int32) {
	x32 := int32(x)
	_ = x32
	y32 := int32(y)
	_ = y32
	return int32(((x32 - y32 - 1) >> 31) & 1)
}
