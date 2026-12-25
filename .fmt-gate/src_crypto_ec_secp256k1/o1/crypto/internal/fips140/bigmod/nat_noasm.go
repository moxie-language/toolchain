package bigmod

import "unsafe"

func addMulVVW1024(z *uint32, x *uint32, y uint32) (c uint32) {
	return addMulVVW(unsafe.Slice(z, 1024/_W), 0, unsafe.Slice(x, 1024/_W), y)
}

func addMulVVW1536(z *uint32, x *uint32, y uint32) (c uint32) {
	return addMulVVW(unsafe.Slice(z, 1536/_W), 0, unsafe.Slice(x, 1536/_W), y)
}

func addMulVVW2048(z *uint32, x *uint32, y uint32) (c uint32) {
	return addMulVVW(unsafe.Slice(z, 2048/_W), 0, unsafe.Slice(x, 2048/_W), y)
}
