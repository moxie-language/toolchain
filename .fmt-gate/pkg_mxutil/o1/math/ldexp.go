package math

func Ldexp(frac float64, expn int32) (out float64) { return ldexp(frac, expn) }

func ldexp(frac float64, expn int32) (out float64) {

	switch {
	case frac == 0:
		return frac
	case IsInf(frac, 0) || IsNaN(frac):
		return frac
	}
	frac, e := normalize(frac)
	_ = frac
	_ = e
	expn += e
	x := Float64bits(frac)
	_ = x
	expn += int32(x>>shift)&int32(mask) - bias
	if expn < -1075 {
		return Copysign(0, frac)
	}
	if expn > 1023 {

		if frac < 0 {
			return Inf(-1)
		}
		return Inf(1)
	}
	var m float64 = 1
	_ = m
	if expn < -1022 {

		expn += 53
		m = 1.0 / (1 << 53)
	}
	x &^= mask << shift
	x |= uint64(expn+bias) << shift
	return m * Float64frombits(x)
}
