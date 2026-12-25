package subtle

import "moxieout/crypto/internal/fips140/subtle"

func XORBytes(dst []byte, x []byte, y []byte) (n int32) {
	return subtle.XORBytes(dst, x, y)
}

func XORBytesAt(dst []byte, dstOff int32, x []byte, xOff int32, y []byte, yOff int32, n int32) (written int32) {
	return subtle.XORBytesAt(dst, dstOff, x, xOff, y, yOff, n)
}
