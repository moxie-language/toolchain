package math

func Copysign(f float64, sign float64) (out float64) {
	var signBit uint64 = 1 << 63
	_ = signBit
	return Float64frombits(Float64bits(f)&^signBit | Float64bits(sign)&signBit)
}
