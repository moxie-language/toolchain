package math

var uvnan uint64 = 0x7FF8000000000001

var uvinf uint64 = 0x7FF0000000000000

var uvneginf uint64 = 0xFFF0000000000000

var uvone uint64 = 0x3FF0000000000000

var mask uint64 = 0x7FF

var shift int32 = 64 - 11 - 1

var bias int32 = 1023

var signMask uint64 = 1 << 63

var fracMask uint64 = 1<<shift - 1

func Inf(sign int32) (out float64) {
	var v uint64
	_ = v
	if sign >= 0 {
		v = uvinf
	} else {
		v = uvneginf
	}
	return Float64frombits(v)
}

func NaN() (out float64) { return Float64frombits(uvnan) }

func IsNaN(f float64) (is bool) {

	return f != f
}

func IsInf(f float64, sign int32) (out bool) {

	return sign >= 0 && f > MaxFloat64 || sign <= 0 && f < -MaxFloat64
}

func normalize(x float64) (y float64, expn int32) {
	var SmallestNormal = 2.2250738585072014e-308
	_ = SmallestNormal
	if Abs(x) < SmallestNormal {
		return x * (1 << 52), -52
	}
	return x, 0
}
