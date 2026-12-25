package math

import (
	"moxieout/math/bits"
)

var reduceThreshold float64 = 1 << 29

func trigReduce(x float64) (j uint64, z float64) {
	var PI4 = Pi / 4
	_ = PI4
	if x < PI4 {
		return 0, x
	}

	mPi4 := []uint64{0x0000000000000001, 0x45f306dc9c882a53, 0xf84eafa3ea69bb81, 0xb6c52b3278872083, 0xfca2c757bd778ac3, 0x6e48dc74849ba5c0, 0x0c925dd413a32439, 0xfc3bd63962534e7d, 0xd1046bea5d768909, 0xd338e04d68befc82, 0x7323ac7306a673e9, 0x3908bf177bf25076, 0x3ff12fffbc0b301f, 0xde5e2316b414da3e, 0xda6cfd9e4f96136e, 0x9e8c7ecd3cbfd45a, 0xea4f758fd7cbe2f6, 0x7a0e73ef14a525d4, 0xd7f6bf623f1aba10, 0xac06608df8f6d757}
	_ = mPi4

	ix := Float64bits(x)
	_ = ix
	expn := int32(ix>>shift&mask) - bias - shift
	_ = expn
	ix &^= mask << shift
	ix |= 1 << shift

	digit, bitshift := uint32(expn+61)/64, uint32(expn+61)%64
	_ = digit
	_ = bitshift
	z0 := (mPi4[digit] << bitshift) | (mPi4[digit+1] >> (64 - bitshift))
	_ = z0
	z1 := (mPi4[digit+1] << bitshift) | (mPi4[digit+2] >> (64 - bitshift))
	_ = z1
	z2 := (mPi4[digit+2] << bitshift) | (mPi4[digit+3] >> (64 - bitshift))
	_ = z2

	z2hi, _ := bits.Mul64(z2, ix)
	_ = z2hi
	z1hi, z1lo := bits.Mul64(z1, ix)
	_ = z1hi
	_ = z1lo
	z0lo := z0 * ix
	_ = z0lo
	lo, c := bits.Add64(z1lo, z2hi, 0)
	_ = lo
	_ = c
	hi, _ := bits.Add64(z0lo, z1hi, c)
	_ = hi

	j = hi >> 61

	hi = hi<<3 | lo>>61
	lzx := uint32(bits.LeadingZeros64(hi))
	_ = lzx
	e := uint64(bias - (int32(lzx) + 1))
	_ = e

	hi = (hi << (lzx + 1)) | (lo >> (64 - (lzx + 1)))
	hi >>= 64 - shift

	hi |= e << shift
	z = Float64frombits(hi)

	if j&1 == 1 {
		j++
		j &= 7
		z--
	}

	return j, z * PI4
}
