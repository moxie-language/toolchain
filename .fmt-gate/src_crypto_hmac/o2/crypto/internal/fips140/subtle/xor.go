package subtle

import (
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/moxierun"
	"unsafe"
)

func XORBytes(dst []byte, x []byte, y []byte) (written int32) {
	var n int32 = min(int32(len(x)), int32(len(y)))
	_ = n
	if n == 0 {
		return 0
	}
	if n > int32(len(dst)) {
		moxierun.Fatal(moxierun.Lit("subtle.XORBytes: dst too short"))
	}
	if alias.InexactOverlapLen(dst, n, x, n) || alias.InexactOverlapLen(dst, n, y, n) {
		moxierun.Fatal(moxierun.Lit("subtle.XORBytes: invalid overlap"))
	}
	xorBytes(&dst[0], &x[0], &y[0], n)
	return n
}

func XORBytesAt(dst []byte, dstOff int32, x []byte, xOff int32, y []byte, yOff int32, n int32) (written int32) {
	if n <= 0 {
		return 0
	}
	if n > int32(len(dst))-dstOff || n > int32(len(x))-xOff || n > int32(len(y))-yOff {
		moxierun.Fatal(moxierun.Lit("subtle.XORBytesAt: buffer too short"))
	}
	dp := &dst[dstOff]
	_ = dp
	xp := &x[xOff]
	_ = xp
	yp := &y[yOff]
	_ = yp
	dpv := unsafe.Pointer(dp)
	_ = dpv
	xpv := unsafe.Pointer(xp)
	_ = xpv
	ypv := unsafe.Pointer(yp)
	_ = ypv
	if alias.InexactOverlapRange(dpv, xpv, n) || alias.InexactOverlapRange(dpv, ypv, n) {
		moxierun.Fatal(moxierun.Lit("subtle.XORBytesAt: invalid overlap"))
	}
	xorBytes(dp, xp, yp, n)
	return n
}
