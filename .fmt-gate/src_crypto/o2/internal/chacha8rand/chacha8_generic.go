package chacha8rand

import (
	"moxieout/internal/goarch"
)

func setup(seed []uint64, b []uint32, counter uint32) {

	b[0] = 0x61707865
	b[1] = 0x61707865
	b[2] = 0x61707865
	b[3] = 0x61707865
	b[4] = 0x3320646e
	b[5] = 0x3320646e
	b[6] = 0x3320646e
	b[7] = 0x3320646e
	b[8] = 0x79622d32
	b[9] = 0x79622d32
	b[10] = 0x79622d32
	b[11] = 0x79622d32
	b[12] = 0x6b206574
	b[13] = 0x6b206574
	b[14] = 0x6b206574
	b[15] = 0x6b206574

	var x uint32
	_ = x
	for j := int32(0); j < 8; j++ {
		if j&1 == 0 {
			x = uint32(seed[j>>1])
		} else {
			x = uint32(seed[j>>1] >> 32)
		}
		var k int32 = 16 + j*4
		_ = k
		b[k] = x
		b[k+1] = x
		b[k+2] = x
		b[k+3] = x
	}

	b[48] = counter + 0
	b[49] = counter + 1
	b[50] = counter + 2
	b[51] = counter + 3

	for k := int32(52); k < 64; k++ {
		b[k] = 0
	}
}

func _() {

	x := block
	_ = x
	x = block_generic
	_ = x
}

func block_generic(seed []uint64, buf []uint64, counter uint32) {

	b := make([]uint32, 64)
	_ = b
	setup(seed, b, counter)
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, b10, b11, b12, b13, b14, b15 uint32
	_ = b0
	_ = b1
	_ = b2
	_ = b3
	_ = b4
	_ = b5
	_ = b6
	_ = b7
	_ = b8
	_ = b9
	_ = b10
	_ = b11
	_ = b12
	_ = b13
	_ = b14
	_ = b15
	for i := int32(0); i < 4; i++ {

		b0 = b[0*4+i]
		b1 = b[1*4+i]
		b2 = b[2*4+i]
		b3 = b[3*4+i]
		b4 = b[4*4+i]
		b5 = b[5*4+i]
		b6 = b[6*4+i]
		b7 = b[7*4+i]
		b8 = b[8*4+i]
		b9 = b[9*4+i]
		b10 = b[10*4+i]
		b11 = b[11*4+i]
		b12 = b[12*4+i]
		b13 = b[13*4+i]
		b14 = b[14*4+i]
		b15 = b[15*4+i]

		for round := int32(0); round < 4; round++ {
			b0, b4, b8, b12 = qr(b0, b4, b8, b12)
			b1, b5, b9, b13 = qr(b1, b5, b9, b13)
			b2, b6, b10, b14 = qr(b2, b6, b10, b14)
			b3, b7, b11, b15 = qr(b3, b7, b11, b15)
			b0, b5, b10, b15 = qr(b0, b5, b10, b15)
			b1, b6, b11, b12 = qr(b1, b6, b11, b12)
			b2, b7, b8, b13 = qr(b2, b7, b8, b13)
			b3, b4, b9, b14 = qr(b3, b4, b9, b14)
		}

		b[0*4+i] = b0
		b[1*4+i] = b1
		b[2*4+i] = b2
		b[3*4+i] = b3
		b[4*4+i] += b4
		b[5*4+i] += b5
		b[6*4+i] += b6
		b[7*4+i] += b7
		b[8*4+i] += b8
		b[9*4+i] += b9
		b[10*4+i] += b10
		b[11*4+i] += b11
		b[12*4+i] = b12
		b[13*4+i] = b13
		b[14*4+i] = b14
		b[15*4+i] = b15
	}

	for i := int32(0); i < 32; i++ {
		if goarch.BigEndian {
			buf[i] = uint64(b[i*2])<<32 | uint64(b[i*2+1])
		} else {
			buf[i] = uint64(b[i*2]) | uint64(b[i*2+1])<<32
		}
	}
	if goarch.BigEndian {

		for __moxie_i, x := range buf {
			_ = __moxie_i
			_ = x
			var i int32 = int32(__moxie_i)
			_ = i
			buf[i] = x>>32 | x<<32
		}
	}
}

func qr(a uint32, b uint32, c uint32, d uint32) (_a uint32, _b uint32, _c uint32, _d uint32) {
	a += b
	d ^= a
	d = d<<16 | d>>16
	c += d
	b ^= c
	b = b<<12 | b>>20
	a += b
	d ^= a
	d = d<<8 | d>>24
	c += d
	b ^= c
	b = b<<7 | b>>25
	return a, b, c, d
}
