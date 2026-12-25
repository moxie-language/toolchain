package math

func Log(x float64) (out float64) { return log(x) }

func log(x float64) (out float64) {
	var (
		Ln2Hi = 6.93147180369123816490e-01
		Ln2Lo = 1.90821492927058770002e-10
		L1    = 6.666666666666735130e-01
		L2    = 3.999999999940941908e-01
		L3    = 2.857142874366239149e-01
		L4    = 2.222219843214978396e-01
		L5    = 1.818357216161805012e-01
		L6    = 1.531383769920937332e-01
		L7    = 1.479819860511658591e-01
	)
	_ = Ln2Hi
	_ = Ln2Lo
	_ = L1
	_ = L2
	_ = L3
	_ = L4
	_ = L5
	_ = L6
	_ = L7

	switch {
	case IsNaN(x) || IsInf(x, 1):
		return x
	case x < 0:
		return NaN()
	case x == 0:
		return Inf(-1)
	}

	f1x, ki := Frexp(x)
	_ = f1x
	_ = ki
	if f1x < Sqrt2/2 {
		f1x *= 2
		ki--
	}
	f := f1x - 1
	_ = f
	k := float64(ki)
	_ = k

	s := f / (2 + f)
	_ = s
	s2 := s * s
	_ = s2
	s4 := s2 * s2
	_ = s4
	t1 := s2 * (L1 + s4*(L3+s4*(L5+s4*L7)))
	_ = t1
	t2 := s4 * (L2 + s4*(L4+s4*L6))
	_ = t2
	R := t1 + t2
	_ = R
	hfsq := 0.5 * f * f
	_ = hfsq
	return k*Ln2Hi - ((hfsq - (s*(hfsq+R) + k*Ln2Lo)) - f)
}
