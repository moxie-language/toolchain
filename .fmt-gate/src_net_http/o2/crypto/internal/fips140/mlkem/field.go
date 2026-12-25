package mlkem

import (
	"moxieout/crypto/internal/fips140/sha3"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/errors"
	"moxieout/moxierun"
)

type fieldElement uint16

func fieldCheckReduced(a uint16) (ret0 fieldElement, ret1 error) {
	if a >= uint16(q) {
		return 0, errors.New(moxierun.Lit("unreduced field element"))
	}
	return fieldElement(a), nil
}

func fieldReduceOnce(a uint16) (ret0 fieldElement) {
	x := uint16(a) - q
	_ = x

	x += (x >> 15) * q
	return fieldElement(x)
}

func fieldAdd(a fieldElement, b fieldElement) (ret0 fieldElement) {
	x := uint16(a + b)
	_ = x
	return fieldReduceOnce(x)
}

func fieldSub(a fieldElement, b fieldElement) (ret0 fieldElement) {
	x := uint16(a) - uint16(b) + q
	_ = x
	return fieldReduceOnce(x)
}

var barrettMultiplier int32 = 5039

var barrettShift int32 = 24

func fieldReduce(a uint32) (ret0 fieldElement) {
	quotient := uint32((uint64(a) * uint64(barrettMultiplier)) >> uint64(barrettShift))
	_ = quotient
	return fieldReduceOnce(uint16(a - quotient*uint32(q)))
}

func fieldMul(a fieldElement, b fieldElement) (ret0 fieldElement) {
	x := uint32(a) * uint32(b)
	_ = x
	return fieldReduce(x)
}

func fieldMulSub(a fieldElement, b fieldElement, c fieldElement) (ret0 fieldElement) {
	x := uint32(a) * (uint32(b) - uint32(c) + uint32(q))
	_ = x
	return fieldReduce(x)
}

func fieldAddMul(a fieldElement, b fieldElement, c fieldElement, d fieldElement) (ret0 fieldElement) {
	x := uint32(a) * uint32(b)
	_ = x
	x += uint32(c) * uint32(d)
	return fieldReduce(x)
}

func compress(x fieldElement, d uint8) (ret0 uint16) {

	dividend := uint32(x) << d
	_ = dividend
	quotient := uint32(uint64(dividend) * uint64(barrettMultiplier) >> uint64(barrettShift))
	_ = quotient
	remainder := dividend - quotient*uint32(q)
	_ = remainder

	quotient += (uint32(q)/2 - remainder) >> 31 & 1
	quotient += (uint32(q) + uint32(q)/2 - remainder) >> 31 & 1

	var mask uint32 = (1 << d) - 1
	_ = mask
	return uint16(quotient & mask)
}

func decompress(y uint16, d uint8) (ret0 fieldElement) {

	dividend := uint32(y) * uint32(q)
	_ = dividend
	quotient := dividend >> d
	_ = quotient

	quotient += dividend >> (d - 1) & 1

	return fieldElement(quotient)
}

type ringElement []fieldElement

func newRing() (r ringElement) { return ringElement(make([]fieldElement, n)) }

func newNTT() (e nttElement) { return nttElement(make([]fieldElement, n)) }

func newRingList(count int32) (out []ringElement) {
	out = make([]ringElement, count)
	for __moxie_i := range out {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		out[i] = newRing()
	}
	return out
}

func newNTTList(count int32) (out []nttElement) {
	out = make([]nttElement, count)
	for __moxie_i := range out {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		out[i] = newNTT()
	}
	return out
}

func copyNTTList(dst []nttElement, src []nttElement) {
	for __moxie_i := range dst {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		for __moxie_i := range dst[i] {
			_ = __moxie_i
			var j int32 = int32(__moxie_i)
			_ = j
			dst[i][j] = src[i][j]
		}
	}
}

func polyAdd(dst []fieldElement, a []fieldElement, b []fieldElement) {
	for __moxie_i := range dst {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		dst[i] = fieldAdd(a[i], b[i])
	}
}

func polySub(dst []fieldElement, a []fieldElement, b []fieldElement) {
	for __moxie_i := range dst {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		dst[i] = fieldSub(a[i], b[i])
	}
}

func polyByteEncode(b []byte, f []fieldElement) (ret0 []byte) {
	var off int32 = int32(len(b))
	_ = off
	b = growFor(b, encodingSize12)
	for i := int32(0); i < n; i += 2 {
		x := uint32(f[i]) | uint32(f[i+1])<<12
		_ = x
		b[off] = uint8(x)
		b[off+1] = uint8(x >> 8)
		b[off+2] = uint8(x >> 16)
		off += 3
	}
	return []byte(b)
}

func polyByteDecode(dst []fieldElement, b []byte, off int32) (derr error) {
	f := dst
	_ = f
	if int32(len(b))-off < encodingSize12 {
		return errors.New(moxierun.Lit("mlkem: invalid encoding length"))
	}
	for i := int32(0); i < n; i += 2 {
		d := uint32(b[off]) | uint32(b[off+1])<<8 | uint32(b[off+2])<<16
		_ = d
		var mask12 int32 = 0b1111_1111_1111
		_ = mask12
		var err error
		_ = err
		if f[i], err = fieldCheckReduced(uint16(d & uint32(mask12))); err != nil {
			return errors.New(moxierun.Lit("mlkem: invalid polynomial encoding"))
		}
		if f[i+1], err = fieldCheckReduced(uint16(d >> 12)); err != nil {
			return errors.New(moxierun.Lit("mlkem: invalid polynomial encoding"))
		}
		off += 3
	}
	return nil
}

func growFor(in []byte, nb int32) (out []byte) {
	var total int32 = int32(len(in)) + nb
	_ = total
	if int32(cap(in)) >= total {

		out = moxierun.Resize(in, total)
		return []byte(out)
	}
	out = make([]byte, total)
	copy(out, in)
	return []byte(out)
}

func ringCompressAndEncode1(s []byte, f ringElement) (ret0 []byte) {
	var off int32 = int32(len(s))
	_ = off
	s = growFor(s, encodingSize1)
	for i := int32(0); i < encodingSize1; i++ {
		s[off+i] = 0
	}
	for __moxie_i := range f {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		s[off+i/8] |= uint8(compress(f[i], 1) << (i % 8))
	}
	return []byte(s)
}

func ringDecodeAndDecompress1(dst ringElement, b []byte) {
	f := dst
	_ = f
	for __moxie_i := range f {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		b_i := b[i/8] >> (i % 8) & 1
		_ = b_i
		var halfQ = (q + 1) / 2
		_ = halfQ
		f[i] = fieldElement(uint16(b_i)) * fieldElement(halfQ)
	}
}

func ringCompressAndEncode4(s []byte, f ringElement) (ret0 []byte) {
	var off int32 = int32(len(s))
	_ = off
	s = growFor(s, encodingSize4)
	for i := int32(0); i < n; i += 2 {
		s[off+i/2] = uint8(compress(f[i], 4) | compress(f[i+1], 4)<<4)
	}
	return []byte(s)
}

func ringDecodeAndDecompress4(dst ringElement, b []byte) {
	f := dst
	_ = f
	for i := int32(0); i < n; i += 2 {
		f[i] = fieldElement(decompress(uint16(b[i/2]&0b1111), 4))
		f[i+1] = fieldElement(decompress(uint16(b[i/2]>>4), 4))
	}
}

func ringCompressAndEncode10(s []byte, f ringElement) (ret0 []byte) {
	var off int32 = int32(len(s))
	_ = off
	s = growFor(s, encodingSize10)
	for i := int32(0); i < n; i += 4 {
		var x uint64
		_ = x
		x |= uint64(compress(f[i], 10))
		x |= uint64(compress(f[i+1], 10)) << 10
		x |= uint64(compress(f[i+2], 10)) << 20
		x |= uint64(compress(f[i+3], 10)) << 30
		s[off] = uint8(x)
		s[off+1] = uint8(x >> 8)
		s[off+2] = uint8(x >> 16)
		s[off+3] = uint8(x >> 24)
		s[off+4] = uint8(x >> 32)
		off += 5
	}
	return []byte(s)
}

func ringDecodeAndDecompress10(dst ringElement, bb []byte) {
	f := dst
	_ = f

	pos := int32(0)
	_ = pos
	for i := int32(0); i < n; i += 4 {
		x := uint64(bb[pos+0]) | uint64(bb[pos+1])<<8 | uint64(bb[pos+2])<<16 | uint64(bb[pos+3])<<24 | uint64(bb[pos+4])<<32
		_ = x
		pos += 5
		f[i] = fieldElement(decompress(uint16(x>>0&0b11_1111_1111), 10))
		f[i+1] = fieldElement(decompress(uint16(x>>10&0b11_1111_1111), 10))
		f[i+2] = fieldElement(decompress(uint16(x>>20&0b11_1111_1111), 10))
		f[i+3] = fieldElement(decompress(uint16(x>>30&0b11_1111_1111), 10))
	}
}

func ringCompressAndEncode(s []byte, f ringElement, d uint8) (ret0 []byte) {
	var b byte
	_ = b
	var bIdx uint8
	_ = bIdx
	for i := int32(0); i < n; i++ {
		c := compress(f[i], d)
		_ = c
		var cIdx uint8
		_ = cIdx
		for cIdx < d {
			b |= byte(c>>cIdx) << bIdx
			bits := min(8-bIdx, d-cIdx)
			_ = bits
			bIdx += bits
			cIdx += bits
			if bIdx == 8 {
				s = moxierun.Push(s, b)
				b = 0
				bIdx = 0
			}
		}
	}
	if bIdx != 0 {
		moxierun.Fatal(moxierun.Lit("mlkem: internal error: bitsFilled != 0"))
	}
	return []byte(s)
}

func ringDecodeAndDecompress(dst ringElement, b []byte, d uint8) {
	f := dst
	_ = f
	var bIdx uint8
	_ = bIdx

	pos := int32(0)
	_ = pos
	var bits uint8
	_ = bits
	for i := int32(0); i < n; i++ {
		var c uint16
		_ = c
		var cIdx uint8
		_ = cIdx
		for cIdx < d {
			c |= uint16(b[pos]>>bIdx) << cIdx
			c &= (1 << d) - 1
			bits = min(8-bIdx, d-cIdx)
			bIdx += bits
			cIdx += bits
			if bIdx == 8 {
				pos++
				bIdx = 0
			}
		}
		f[i] = fieldElement(decompress(c, d))
	}
	if int32(int32(len(b)))-pos != 0 {
		moxierun.Fatal(moxierun.Lit("mlkem: internal error: leftover bytes"))
	}
}

func ringCompressAndEncode5(s []byte, f ringElement) (ret0 []byte) {
	return []byte(ringCompressAndEncode(s, f, 5))
}

func ringDecodeAndDecompress5(dst ringElement, bb []byte) {
	ringDecodeAndDecompress(dst, bb, 5)
}

func ringCompressAndEncode11(s []byte, f ringElement) (ret0 []byte) {
	return []byte(ringCompressAndEncode(s, f, 11))
}

func ringDecodeAndDecompress11(dst ringElement, bb []byte) {
	ringDecodeAndDecompress(dst, bb, 11)
}

func samplePolyCBD(dst ringElement, s []byte, b byte) {
	prf := sha3.NewShake256()
	_ = prf
	prf.Write(s)
	prf.Write([]byte{b})
	B := make([]byte, 64*2)
	_ = B
	prf.Read(B)

	f := dst
	_ = f
	for i := int32(0); i < n; i += 2 {
		bv := B[i/2]
		_ = bv
		b_7, b_6, b_5, b_4 := bv>>7, bv>>6&1, bv>>5&1, bv>>4&1
		_ = b_7
		_ = b_6
		_ = b_5
		_ = b_4
		b_3, b_2, b_1, b_0 := bv>>3&1, bv>>2&1, bv>>1&1, bv&1
		_ = b_3
		_ = b_2
		_ = b_1
		_ = b_0
		f[i] = fieldSub(fieldElement(b_0+b_1), fieldElement(b_2+b_3))
		f[i+1] = fieldSub(fieldElement(b_4+b_5), fieldElement(b_6+b_7))
	}
}

type nttElement []fieldElement

func _gammas() (ret0 []fieldElement) {
	return []fieldElement{17, 3312, 2761, 568, 583, 2746, 2649, 680, 1637, 1692, 723, 2606, 2288, 1041, 1100, 2229, 1409, 1920, 2662, 667, 3281, 48, 233, 3096, 756, 2573, 2156, 1173, 3015, 314, 3050, 279, 1703, 1626, 1651, 1678, 2789, 540, 1789, 1540, 1847, 1482, 952, 2377, 1461, 1868, 2687, 642, 939, 2390, 2308, 1021, 2437, 892, 2388, 941, 733, 2596, 2337, 992, 268, 3061, 641, 2688, 1584, 1745, 2298, 1031, 2037, 1292, 3220, 109, 375, 2954, 2549, 780, 2090, 1239, 1645, 1684, 1063, 2266, 319, 3010, 2773, 556, 757, 2572, 2099, 1230, 561, 2768, 2466, 863, 2594, 735, 2804, 525, 1092, 2237, 403, 2926, 1026, 2303, 1143, 2186, 2150, 1179, 2775, 554, 886, 2443, 1722, 1607, 1212, 2117, 1874, 1455, 1029, 2300, 2110, 1219, 2935, 394, 885, 2444, 2154, 1175}
}

func nttMul(h nttElement, f nttElement, g nttElement) {
	gammas := _gammas()
	_ = gammas

	for i := int32(0); i < 256; i += 2 {
		a0, a1 := f[i], f[i+1]
		_ = a0
		_ = a1
		b0, b1 := g[i], g[i+1]
		_ = b0
		_ = b1
		h[i] = fieldAddMul(a0, b0, fieldMul(a1, b1), gammas[i/2])
		h[i+1] = fieldAddMul(a0, b1, a1, b0)
	}
}

func _zetas() (ret0 []fieldElement) {
	return []fieldElement{1, 1729, 2580, 3289, 2642, 630, 1897, 848, 1062, 1919, 193, 797, 2786, 3260, 569, 1746, 296, 2447, 1339, 1476, 3046, 56, 2240, 1333, 1426, 2094, 535, 2882, 2393, 2879, 1974, 821, 289, 331, 3253, 1756, 1197, 2304, 2277, 2055, 650, 1977, 2513, 632, 2865, 33, 1320, 1915, 2319, 1435, 807, 452, 1438, 2868, 1534, 2402, 2647, 2617, 1481, 648, 2474, 3110, 1227, 910, 17, 2761, 583, 2649, 1637, 723, 2288, 1100, 1409, 2662, 3281, 233, 756, 2156, 3015, 3050, 1703, 1651, 2789, 1789, 1847, 952, 1461, 2687, 939, 2308, 2437, 2388, 733, 2337, 268, 641, 1584, 2298, 2037, 3220, 375, 2549, 2090, 1645, 1063, 319, 2773, 757, 2099, 561, 2466, 2594, 2804, 1092, 403, 1026, 1143, 2150, 2775, 886, 1722, 1212, 1874, 1029, 2110, 2935, 885, 2154}
}

func ntt(dst nttElement, f ringElement) {
	for __moxie_i := range dst {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		dst[i] = f[i]
	}
	zetas := _zetas()
	_ = zetas
	var idx int32 = 1
	_ = idx
	for nb := int32(128); nb >= 2; nb /= 2 {
		for start := int32(0); start < 256; start += 2 * nb {
			zeta := zetas[idx]
			_ = zeta
			idx++
			for j := int32(0); j < nb; j++ {
				t := fieldMul(zeta, dst[start+nb+j])
				_ = t
				dst[start+nb+j] = fieldSub(dst[start+j], t)
				dst[start+j] = fieldAdd(dst[start+j], t)
			}
		}
	}
}

func inverseNTT(dst ringElement, f nttElement) {
	zetas := _zetas()
	_ = zetas
	var idx int32 = 127
	_ = idx
	for nb := int32(2); nb <= 128; nb *= 2 {
		for start := int32(0); start < 256; start += 2 * nb {
			zeta := zetas[idx]
			_ = zeta
			idx--
			for j := int32(0); j < nb; j++ {
				t := f[start+j]
				_ = t
				f[start+j] = fieldAdd(t, f[start+nb+j])
				f[start+nb+j] = fieldMulSub(zeta, f[start+nb+j], t)
			}
		}
	}
	for __moxie_i := range f {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		dst[i] = fieldMul(dst[i], 3303)
	}
}

func sampleNTT(dst nttElement, rho []byte, ii byte, jj byte) {
	B := sha3.NewShake128()
	_ = B
	B.Write(rho)
	B.Write([]byte{ii, jj})

	a := dst
	_ = a
	var j int32
	_ = j
	buf := make([]byte, 24)
	_ = buf
	var off int32 = int32(len(buf))
	_ = off
	for {
		if off >= int32(len(buf)) {
			B.Read(buf)
			off = 0
		}
		d1 := byteorder.LEUint16At(moxierun.Reslice(buf, int32(0), int32(len(buf))), off) & 0b1111_1111_1111
		_ = d1
		d2 := byteorder.LEUint16At(moxierun.Reslice(buf, int32(0), int32(len(buf))), off+1) >> 4
		_ = d2
		off += 3
		if d1 < q {
			a[j] = fieldElement(d1)
			j++
		}
		if j >= int32(len(a)) {
			break
		}
		if d2 < q {
			a[j] = fieldElement(d2)
			j++
		}
		if j >= int32(len(a)) {
			break
		}
	}
}
