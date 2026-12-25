package math

func Tanh(x float64) (out float64) { return tanh(x) }

func tanh(x float64) (out float64) {
	var MAXLOG = 8.8029691931113054295988e+01
	_ = MAXLOG
	tanhP := []float64{-9.64399179425052238628e-1, -9.92877231001918586564e1, -1.61468768441708447952e3}
	_ = tanhP
	tanhQ := []float64{1.12811678491632931402e2, 2.23548839060100448583e3, 4.84406305325125486048e3}
	_ = tanhQ
	z := Abs(x)
	_ = z
	switch {
	case z > 0.5*MAXLOG:
		if x < 0 {
			return -1
		}
		return 1
	case z >= 0.625:
		s := Exp(2 * z)
		z = 1 - 2/(s+1)
		if x < 0 {
			z = -z
		}
	default:
		if x == 0 {
			return x
		}
		s := x * x
		z = x + x*s*((tanhP[0]*s+tanhP[1])*s+tanhP[2])/(((s+tanhQ[0])*s+tanhQ[1])*s+tanhQ[2])
	}
	return z
}
