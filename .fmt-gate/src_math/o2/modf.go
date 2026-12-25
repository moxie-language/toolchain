package math

func Modf(f float64) (ipart float64, frac float64) { return modf(f) }

func modf(f float64) (ipart float64, frac float64) {
	if f < 1 {
		switch {
		case f < 0:
			ipart, frac = Modf(-f)
			return -ipart, -frac
		case f == 0:
			return f, f
		}
		return 0, f
	}
	x := Float64bits(f)
	_ = x
	e := (uint32(x>>shift) & uint32(mask)) - uint32(bias)
	_ = e

	if e < 64-12 {
		x &^= 1<<(64-12-e) - 1
	}
	ipart = Float64frombits(x)
	frac = f - ipart
	return ipart, frac
}
