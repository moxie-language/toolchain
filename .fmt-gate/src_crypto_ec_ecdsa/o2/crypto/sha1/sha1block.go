package sha1

import (
	"moxieout/math/bits"
)

var _K0 uint32 = 0x5A827999

var _K1 uint32 = 0x6ED9EBA1

var _K2 uint32 = 0x8F1BBCDC

var _K3 uint32 = 0xCA62C1D6

func blockGeneric(dig *digest, p []byte) {
	w := make([]uint32, 16)
	_ = w
	h0, h1, h2, h3, h4 := dig.h[0], dig.h[1], dig.h[2], dig.h[3], dig.h[4]
	_ = h0
	_ = h1
	_ = h2
	_ = h3
	_ = h4

	pos := int32(0)
	_ = pos
	for int32(len(p))-pos >= chunk {

		for k := int32(0); k < 16; k++ {
			var j int32 = k * 4
			_ = j
			w[k] = uint32(p[pos+j])<<24 | uint32(p[pos+j+1])<<16 | uint32(p[pos+j+2])<<8 | uint32(p[pos+j+3])
		}
		a, b, c, d, e := h0, h1, h2, h3, h4
		_ = a
		_ = b
		_ = c
		_ = d
		_ = e
		var i int32 = 0
		_ = i
		for ; i < 16; i++ {
			f := b&c | (^b)&d
			_ = f
			t := bits.RotateLeft32(a, 5) + f + e + w[i&0xf] + _K0
			_ = t
			a, b, c, d, e = t, a, bits.RotateLeft32(b, 30), c, d
		}
		for ; i < 20; i++ {
			tmp := w[(i-3)&0xf] ^ w[(i-8)&0xf] ^ w[(i-14)&0xf] ^ w[(i)&0xf]
			_ = tmp
			w[i&0xf] = bits.RotateLeft32(tmp, 1)
			f := b&c | (^b)&d
			_ = f
			t := bits.RotateLeft32(a, 5) + f + e + w[i&0xf] + _K0
			_ = t
			a, b, c, d, e = t, a, bits.RotateLeft32(b, 30), c, d
		}
		for ; i < 40; i++ {
			tmp := w[(i-3)&0xf] ^ w[(i-8)&0xf] ^ w[(i-14)&0xf] ^ w[(i)&0xf]
			_ = tmp
			w[i&0xf] = bits.RotateLeft32(tmp, 1)
			f := b ^ c ^ d
			_ = f
			t := bits.RotateLeft32(a, 5) + f + e + w[i&0xf] + _K1
			_ = t
			a, b, c, d, e = t, a, bits.RotateLeft32(b, 30), c, d
		}
		for ; i < 60; i++ {
			tmp := w[(i-3)&0xf] ^ w[(i-8)&0xf] ^ w[(i-14)&0xf] ^ w[(i)&0xf]
			_ = tmp
			w[i&0xf] = bits.RotateLeft32(tmp, 1)
			f := ((b | c) & d) | (b & c)
			_ = f
			t := bits.RotateLeft32(a, 5) + f + e + w[i&0xf] + _K2
			_ = t
			a, b, c, d, e = t, a, bits.RotateLeft32(b, 30), c, d
		}
		for ; i < 80; i++ {
			tmp := w[(i-3)&0xf] ^ w[(i-8)&0xf] ^ w[(i-14)&0xf] ^ w[(i)&0xf]
			_ = tmp
			w[i&0xf] = bits.RotateLeft32(tmp, 1)
			f := b ^ c ^ d
			_ = f
			t := bits.RotateLeft32(a, 5) + f + e + w[i&0xf] + _K3
			_ = t
			a, b, c, d, e = t, a, bits.RotateLeft32(b, 30), c, d
		}
		h0 += a
		h1 += b
		h2 += c
		h3 += d
		h4 += e
		pos += chunk
	}
	dig.h[0], dig.h[1], dig.h[2], dig.h[3], dig.h[4] = h0, h1, h2, h3, h4
}
