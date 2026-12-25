package math

func Floor(x float64) (out float64) { return floor(x) }

func floor(x float64) (out float64) {
	if x == 0 || IsNaN(x) || IsInf(x, 0) {
		return x
	}
	if x < 0 {
		dxn, fract := Modf(-x)
		_ = dxn
		_ = fract
		if fract != 0.0 {
			dxn = dxn + 1
		}
		return -dxn
	}
	dx, _ := Modf(x)
	_ = dx
	return dx
}

func Ceil(x float64) (out float64) { return ceil(x) }

func ceil(x float64) (out float64) { return -Floor(-x) }

func Trunc(x float64) (out float64) { return trunc(x) }

func trunc(x float64) (out float64) {
	if x == 0 || IsNaN(x) || IsInf(x, 0) {
		return x
	}
	d, _ := Modf(x)
	_ = d
	return d
}

func Round(x float64) (out float64) {

	fbits := Float64bits(x)
	_ = fbits
	e := int32(fbits>>shift) & int32(mask)
	_ = e
	if e < bias {

		fbits &= signMask
		if e == bias-1 {
			fbits |= uvone
		}
	} else if e < bias+shift {

		var half uint64 = 1 << (shift - 1)
		_ = half
		e -= bias
		fbits += half >> e
		fbits &^= fracMask >> e
	}
	return Float64frombits(fbits)
}

func RoundToEven(x float64) (out float64) {

	fbits := Float64bits(x)
	_ = fbits
	e := int32(fbits>>shift) & int32(mask)
	_ = e
	if e >= bias {

		var halfMinusULP uint64 = (1 << (shift - 1)) - 1
		_ = halfMinusULP
		e -= bias
		fbits += (halfMinusULP + (fbits>>(shift-e))&1) >> e
		fbits &^= fracMask >> e
	} else if e == bias-1 && fbits&fracMask != 0 {

		fbits = fbits&signMask | uvone
	} else {

		fbits &= signMask
	}
	return Float64frombits(fbits)
}
