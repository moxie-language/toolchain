package subtle

import "unsafe"

func xorBytes(dst *byte, a *byte, b *byte, n int32) {
	ds := unsafe.Slice(dst, n)
	_ = ds
	as := unsafe.Slice(a, n)
	_ = as
	bs := unsafe.Slice(b, n)
	_ = bs
	for i := int32(0); i < n; i++ {
		ds[i] = as[i] ^ bs[i]
	}
}
