package aes

import "moxieout/crypto/internal/fips140deps/byteorder"

func encryptBlockGeneric(c *blockExpanded, dst []byte, src []byte) {
	checkGenericIsExpected()
	te0 := _te0()
	_ = te0
	te1 := _te1()
	_ = te1
	te2 := _te2()
	_ = te2
	te3 := _te3()
	_ = te3
	sbox0 := _sbox0()
	_ = sbox0
	xk := c.enc
	_ = xk
	_ = src[15]
	s0 := byteorder.BEUint32At(src, 0)
	_ = s0
	s1 := byteorder.BEUint32At(src, 4)
	_ = s1
	s2 := byteorder.BEUint32At(src, 8)
	_ = s2
	s3 := byteorder.BEUint32At(src, 12)
	_ = s3

	s0 ^= xk[0]
	s1 ^= xk[1]
	s2 ^= xk[2]
	s3 ^= xk[3]
	var k int32 = 4
	_ = k
	var t0, t1, t2, t3 uint32
	_ = t0
	_ = t1
	_ = t2
	_ = t3
	for r := int32(0); r < c.rounds-1; r++ {
		t0 = xk[k+0] ^ te0[uint8(s0>>24)] ^ te1[uint8(s1>>16)] ^ te2[uint8(s2>>8)] ^ te3[uint8(s3)]
		t1 = xk[k+1] ^ te0[uint8(s1>>24)] ^ te1[uint8(s2>>16)] ^ te2[uint8(s3>>8)] ^ te3[uint8(s0)]
		t2 = xk[k+2] ^ te0[uint8(s2>>24)] ^ te1[uint8(s3>>16)] ^ te2[uint8(s0>>8)] ^ te3[uint8(s1)]
		t3 = xk[k+3] ^ te0[uint8(s3>>24)] ^ te1[uint8(s0>>16)] ^ te2[uint8(s1>>8)] ^ te3[uint8(s2)]
		k += 4
		s0, s1, s2, s3 = t0, t1, t2, t3
	}

	s0 = uint32(sbox0[t0>>24])<<24 | uint32(sbox0[t1>>16&0xff])<<16 | uint32(sbox0[t2>>8&0xff])<<8 | uint32(sbox0[t3&0xff])
	s1 = uint32(sbox0[t1>>24])<<24 | uint32(sbox0[t2>>16&0xff])<<16 | uint32(sbox0[t3>>8&0xff])<<8 | uint32(sbox0[t0&0xff])
	s2 = uint32(sbox0[t2>>24])<<24 | uint32(sbox0[t3>>16&0xff])<<16 | uint32(sbox0[t0>>8&0xff])<<8 | uint32(sbox0[t1&0xff])
	s3 = uint32(sbox0[t3>>24])<<24 | uint32(sbox0[t0>>16&0xff])<<16 | uint32(sbox0[t1>>8&0xff])<<8 | uint32(sbox0[t2&0xff])
	s0 ^= xk[k+0]
	s1 ^= xk[k+1]
	s2 ^= xk[k+2]
	s3 ^= xk[k+3]
	_ = dst[15]
	byteorder.BEPutUint32At(dst, 0, s0)
	byteorder.BEPutUint32At(dst, 4, s1)
	byteorder.BEPutUint32At(dst, 8, s2)
	byteorder.BEPutUint32At(dst, 12, s3)
}

func decryptBlockGeneric(c *blockExpanded, dst []byte, src []byte) {
	checkGenericIsExpected()
	td0 := _td0()
	_ = td0
	td1 := _td1()
	_ = td1
	td2 := _td2()
	_ = td2
	td3 := _td3()
	_ = td3
	sbox1 := _sbox1()
	_ = sbox1
	xk := c.dec
	_ = xk
	_ = src[15]
	s0 := byteorder.BEUint32At(src, 0)
	_ = s0
	s1 := byteorder.BEUint32At(src, 4)
	_ = s1
	s2 := byteorder.BEUint32At(src, 8)
	_ = s2
	s3 := byteorder.BEUint32At(src, 12)
	_ = s3

	s0 ^= xk[0]
	s1 ^= xk[1]
	s2 ^= xk[2]
	s3 ^= xk[3]
	var k int32 = 4
	_ = k
	var t0, t1, t2, t3 uint32
	_ = t0
	_ = t1
	_ = t2
	_ = t3
	for r := int32(0); r < c.rounds-1; r++ {
		t0 = xk[k+0] ^ td0[uint8(s0>>24)] ^ td1[uint8(s3>>16)] ^ td2[uint8(s2>>8)] ^ td3[uint8(s1)]
		t1 = xk[k+1] ^ td0[uint8(s1>>24)] ^ td1[uint8(s0>>16)] ^ td2[uint8(s3>>8)] ^ td3[uint8(s2)]
		t2 = xk[k+2] ^ td0[uint8(s2>>24)] ^ td1[uint8(s1>>16)] ^ td2[uint8(s0>>8)] ^ td3[uint8(s3)]
		t3 = xk[k+3] ^ td0[uint8(s3>>24)] ^ td1[uint8(s2>>16)] ^ td2[uint8(s1>>8)] ^ td3[uint8(s0)]
		k += 4
		s0, s1, s2, s3 = t0, t1, t2, t3
	}

	s0 = uint32(sbox1[t0>>24])<<24 | uint32(sbox1[t3>>16&0xff])<<16 | uint32(sbox1[t2>>8&0xff])<<8 | uint32(sbox1[t1&0xff])
	s1 = uint32(sbox1[t1>>24])<<24 | uint32(sbox1[t0>>16&0xff])<<16 | uint32(sbox1[t3>>8&0xff])<<8 | uint32(sbox1[t2&0xff])
	s2 = uint32(sbox1[t2>>24])<<24 | uint32(sbox1[t1>>16&0xff])<<16 | uint32(sbox1[t0>>8&0xff])<<8 | uint32(sbox1[t3&0xff])
	s3 = uint32(sbox1[t3>>24])<<24 | uint32(sbox1[t2>>16&0xff])<<16 | uint32(sbox1[t1>>8&0xff])<<8 | uint32(sbox1[t0&0xff])
	s0 ^= xk[k+0]
	s1 ^= xk[k+1]
	s2 ^= xk[k+2]
	s3 ^= xk[k+3]
	_ = dst[15]
	byteorder.BEPutUint32At(dst, 0, s0)
	byteorder.BEPutUint32At(dst, 4, s1)
	byteorder.BEPutUint32At(dst, 8, s2)
	byteorder.BEPutUint32At(dst, 12, s3)
}

func subw(w uint32) (ret0 uint32) {
	sbox0 := _sbox0()
	_ = sbox0
	return uint32(sbox0[w>>24])<<24 | uint32(sbox0[w>>16&0xff])<<16 | uint32(sbox0[w>>8&0xff])<<8 | uint32(sbox0[w&0xff])
}

func rotw(w uint32) (ret0 uint32) { return w<<8 | w>>24 }

func expandKeyGeneric(c *blockExpanded, key []byte) {
	checkGenericIsExpected()
	powx := _powx()
	_ = powx
	sbox0 := _sbox0()
	_ = sbox0
	td0 := _td0()
	_ = td0
	td1 := _td1()
	_ = td1
	td2 := _td2()
	_ = td2
	td3 := _td3()
	_ = td3
	var i int32
	_ = i
	var nk int32 = int32(len(key)) / 4
	_ = nk
	for i = 0; i < nk; i++ {
		c.enc[i] = byteorder.BEUint32At(key, 4*i)
	}
	for ; i < c.roundKeysSize(); i++ {
		t := c.enc[i-1]
		_ = t
		if i%nk == 0 {
			t = subw(rotw(t)) ^ (uint32(powx[i/nk-1]) << 24)
		} else if nk > 6 && i%nk == 4 {
			t = subw(t)
		}
		c.enc[i] = c.enc[i-nk] ^ t
	}
	n := c.roundKeysSize()
	_ = n
	for k := int32(0); k < n; k += 4 {
		ei := n - k - 4
		_ = ei
		for j := int32(0); j < 4; j++ {
			x := c.enc[ei+j]
			_ = x
			if k > 0 && k+4 < n {
				x = td0[sbox0[x>>24]] ^ td1[sbox0[x>>16&0xff]] ^ td2[sbox0[x>>8&0xff]] ^ td3[sbox0[x&0xff]]
			}
			c.dec[k+j] = x
		}
	}
}
