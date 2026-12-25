package mxutil

import "unsafe"

func Float64bits(f float64) (b uint64) { return *(*uint64)(unsafe.Pointer(&f)) }

func Float64frombits(b uint64) (f float64) {
	return *(*float64)(unsafe.Pointer(&b))
}

func Inf(sign int32) (f float64) {
	if sign >= 0 {
		return Float64frombits(uint64(0x7FF0000000000000))
	}
	return Float64frombits(uint64(0xFFF0000000000000))
}

func IsInf(f float64, sign int32) (inf bool) {
	b := Float64bits(f)
	_ = b
	if sign >= 0 {
		return b == uint64(0x7FF0000000000000)
	}
	if sign < 0 {
		return b == uint64(0xFFF0000000000000)
	}
	return b == uint64(0x7FF0000000000000) || b == uint64(0xFFF0000000000000)
}
