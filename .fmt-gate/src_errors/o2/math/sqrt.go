package math

func Sqrt(x float64) (out float64) { return sqrt(x) }

func sqrt(x float64) (out float64) {

	switch {
	case x == 0 || IsNaN(x) || IsInf(x, 1):
		return x
	case x < 0:
		return NaN()
	}
	ix := Float64bits(x)
	_ = ix

	expn := int32((ix >> shift) & mask)
	_ = expn
	if expn == 0 {

		for ix&(1<<shift) == 0 {
			ix <<= 1
			expn--
		}
		expn++
	}
	expn -= bias
	ix &^= mask << shift
	ix |= 1 << shift
	if expn&1 == 1 {

		ix <<= 1
	}
	expn >>= 1

	ix <<= 1
	var q, s uint64
	_ = q
	_ = s
	r := uint64(1 << (shift + 1))
	_ = r
	for r != 0 {
		t := s + r
		_ = t
		if t <= ix {
			s = t + r
			ix -= t
			q += r
		}
		ix <<= 1
		r >>= 1
	}

	if ix != 0 {

		q += q & 1
	}
	ix = q>>1 + uint64(expn-1+bias)<<shift
	return Float64frombits(ix)
}
