package math

func Frexp(f float64) (frac float64, expn int32) { return frexp(f) }

func frexp(f float64) (frac float64, expn int32) {

	switch {
	case f == 0:
		return f, 0
	case IsInf(f, 0) || IsNaN(f):
		return f, 0
	}
	f, expn = normalize(f)
	x := Float64bits(f)
	_ = x
	expn += int32((x>>shift)&mask) - bias + 1
	x &^= mask << shift
	x |= uint64(-1+bias) << shift
	frac = Float64frombits(x)
	return frac, expn
}
