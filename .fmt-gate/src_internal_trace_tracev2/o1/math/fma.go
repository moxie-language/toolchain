package math

import "moxieout/math/bits"

func zero(x uint64) (out uint64) {
	if x == 0 {
		return 1
	}
	return 0

}

func nonzero(x uint64) (out uint64) {
	if x != 0 {
		return 1
	}
	return 0

}

func shl(u1 uint64, u2 uint64, n uint32) (r1 uint64, r2 uint64) {
	r1 = u1<<n | u2>>(64-n) | u2<<(n-64)
	r2 = u2 << n
	return r1, r2
}

func shr(u1 uint64, u2 uint64, n uint32) (r1 uint64, r2 uint64) {
	r2 = u2>>n | u1<<(64-n) | u1>>(n-64)
	r1 = u1 >> n
	return r1, r2
}

func shrcompress(u1 uint64, u2 uint64, n uint32) (r1 uint64, r2 uint64) {

	switch {
	case n == 0:
		return u1, u2
	case n == 64:
		return 0, u1 | nonzero(u2)
	case n >= 128:
		return 0, nonzero(u1 | u2)
	case n < 64:
		r1, r2 = shr(u1, u2, n)
		r2 |= nonzero(u2 & (1<<n - 1))
	case n < 128:
		r1, r2 = shr(u1, u2, n)
		r2 |= nonzero(u1&(1<<(n-64)-1) | u2)
	}
	return r1, r2
}

func lz(u1 uint64, u2 uint64) (l int32) {
	l = int32(bits.LeadingZeros64(u1))
	if l == 64 {
		l += int32(bits.LeadingZeros64(u2))
	}
	return l
}

func split(b uint64) (sign uint32, expn int32, mantissa uint64) {
	sign = uint32(b >> 63)
	expn = int32(b>>52) & int32(mask)
	mantissa = b & fracMask
	if expn == 0 {

		shiftx := uint32(bits.LeadingZeros64(mantissa) - 11)
		_ = shiftx
		mantissa <<= shiftx
		expn = 1 - int32(shiftx)
	} else {

		mantissa |= 1 << 52
	}
	return sign, expn, mantissa
}

func FMA(x float64, y float64, z float64) (out float64) {
	bx, by, bz := Float64bits(x), Float64bits(y), Float64bits(z)
	_ = bx
	_ = by
	_ = bz

	if x == 0.0 || y == 0.0 || bx&uvinf == uvinf || by&uvinf == uvinf {
		return x*y + z
	}

	if z == 0.0 {
		return x * y
	}

	if bz&uvinf == uvinf {
		return z
	}

	xs, xe, xm := split(bx)
	_ = xs
	_ = xe
	_ = xm
	ys, ye, ym := split(by)
	_ = ys
	_ = ye
	_ = ym
	zs, ze, zm := split(bz)
	_ = zs
	_ = ze
	_ = zm

	pe := xe + ye - bias + 1
	_ = pe

	pm1, pm2 := bits.Mul64(xm<<10, ym<<11)
	_ = pm1
	_ = pm2
	zm1, zm2 := zm<<10, uint64(0)
	_ = zm1
	_ = zm2
	ps := xs ^ ys
	_ = ps

	is62zero := uint32((^pm1 >> 62) & 1)
	_ = is62zero
	pm1, pm2 = shl(pm1, pm2, is62zero)
	pe -= int32(is62zero)

	if pe < ze || pe == ze && pm1 < zm1 {
		ps, pe, pm1, pm2, zs, ze, zm1, zm2 = zs, ze, zm1, zm2, ps, pe, pm1, pm2
	}

	if ps != zs && pe == ze && pm1 == zm1 && pm2 == zm2 {
		return 0
	}

	zm1, zm2 = shrcompress(zm1, zm2, uint32(pe-ze))

	var m, c uint64
	_ = m
	_ = c
	if ps == zs {

		pm2, c = bits.Add64(pm2, zm2, 0)
		pm1, _ = bits.Add64(pm1, zm1, c)
		pe -= int32(^pm1 >> 63)
		pm1, m = shrcompress(pm1, pm2, uint32(64+pm1>>63))
	} else {

		pm2, c = bits.Sub64(pm2, zm2, 0)
		pm1, _ = bits.Sub64(pm1, zm1, c)
		nz := lz(pm1, pm2)
		_ = nz
		pe -= nz
		m, pm2 = shl(pm1, pm2, uint32(nz-1))
		m |= nonzero(pm2)
	}

	if pe > 1022+bias || pe == 1022+bias && (m+1<<9)>>63 == 1 {

		return Float64frombits(uint64(ps)<<63 | uvinf)
	}
	if pe < 0 {
		n := uint32(-pe)
		_ = n
		m = m>>n | nonzero(m&(1<<n-1))
		pe = 0
	}
	m = ((m + 1<<9) >> 10) & ^zero((m&(1<<10-1))^1<<9)
	pe &= -int32(nonzero(m))
	return Float64frombits(uint64(ps)<<63 + uint64(pe)<<52 + m)
}
