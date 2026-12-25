package math

func Hypot(p float64, q float64) (out float64) { return hypot(p, q) }

func hypot(p float64, q float64) (out float64) {
	p, q = Abs(p), Abs(q)

	switch {
	case IsInf(p, 1) || IsInf(q, 1):
		return Inf(1)
	case IsNaN(p) || IsNaN(q):
		return NaN()
	}
	if p < q {
		p, q = q, p
	}
	if p == 0 {
		return 0
	}
	q = q / p
	return p * Sqrt(1+q*q)
}
