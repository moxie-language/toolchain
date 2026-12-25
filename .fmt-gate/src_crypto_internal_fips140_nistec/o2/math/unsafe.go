package math

import "unsafe"

func Float32bits(f float32) (out uint32) {
	return *(*uint32)(unsafe.Pointer(&f))
}

func Float32frombits(b uint32) (out float32) {
	return *(*float32)(unsafe.Pointer(&b))
}

func Float64bits(f float64) (out uint64) {
	return *(*uint64)(unsafe.Pointer(&f))
}

func Float64frombits(b uint64) (out float64) {
	return *(*float64)(unsafe.Pointer(&b))
}
