package math

func Abs(x float64) (out float64) {
	return Float64frombits(Float64bits(x) &^ (1 << 63))
}
