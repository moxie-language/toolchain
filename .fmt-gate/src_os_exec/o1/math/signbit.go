package math

func Signbit(x float64) (out bool) { return Float64bits(x)&(1<<63) != 0 }
