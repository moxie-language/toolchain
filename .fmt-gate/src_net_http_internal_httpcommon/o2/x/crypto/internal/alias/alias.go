package alias

import "unsafe"

func AnyOverlap(x []byte, y []byte) (out bool) {
	return AnyOverlapLen(x, int32(len(x)), y, int32(len(y)))
}

func AnyOverlapLen(x []byte, xLen int32, y []byte, yLen int32) (out bool) {
	return xLen > 0 && yLen > 0 && uintptr(unsafe.Pointer(&x[0])) <= uintptr(unsafe.Pointer(&y[yLen-1])) && uintptr(unsafe.Pointer(&y[0])) <= uintptr(unsafe.Pointer(&x[xLen-1]))
}

func InexactOverlap(x []byte, y []byte) (out bool) {
	return InexactOverlapLen(x, int32(len(x)), y, int32(len(y)))
}

func InexactOverlapLen(x []byte, xLen int32, y []byte, yLen int32) (out bool) {
	if xLen == 0 || yLen == 0 || &x[0] == &y[0] {
		return false
	}
	return AnyOverlapLen(x, xLen, y, yLen)
}
