package chacha20

import (
	"moxieout/moxierun"
	"moxieout/runtime"
)

func unaligned() (ok bool) {
	return moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("386")) || moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("amd64")) || moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("arm64")) || moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("ppc64le")) || moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("s390x"))
}

func addXor(dst []byte, dstOff int32, src []byte, srcOff int32, a uint32, b uint32) {
	if unaligned() {

		v := uint32(src[srcOff+0])
		_ = v
		v |= uint32(src[srcOff+1]) << 8
		v |= uint32(src[srcOff+2]) << 16
		v |= uint32(src[srcOff+3]) << 24
		v ^= a + b
		dst[dstOff+0] = byte(v)
		dst[dstOff+1] = byte(v >> 8)
		dst[dstOff+2] = byte(v >> 16)
		dst[dstOff+3] = byte(v >> 24)
	} else {
		a += b
		dst[dstOff+0] = src[srcOff+0] ^ byte(a)
		dst[dstOff+1] = src[srcOff+1] ^ byte(a>>8)
		dst[dstOff+2] = src[srcOff+2] ^ byte(a>>16)
		dst[dstOff+3] = src[srcOff+3] ^ byte(a>>24)
	}
}
