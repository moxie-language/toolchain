package math

func Log10(x float64) (out float64) { return log10(x) }

func log10(x float64) (out float64) { return Log(x) * (1 / Ln10) }

func Log2(x float64) (out float64) { return log2(x) }

func log2(x float64) (out float64) {
	frac, expn := Frexp(x)
	_ = frac
	_ = expn

	if frac == 0.5 {
		return float64(expn - 1)
	}
	return Log(frac)*(1/Ln2) + float64(expn)
}
