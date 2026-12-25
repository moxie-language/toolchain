package math

func Sinh(x float64) (out float64) { return sinh(x) }

func sinh(x float64) (out float64) {

	var (
		P0 = -0.6307673640497716991184787251e+6
		P1 = -0.8991272022039509355398013511e+5
		P2 = -0.2894211355989563807284660366e+4
		P3 = -0.2630563213397497062819489e+2
		Q0 = -0.6307673640497716991212077277e+6
		Q1 = 0.1521517378790019070696485176e+5
		Q2 = -0.173678953558233699533450911e+3
	)
	_ = P0
	_ = P1
	_ = P2
	_ = P3
	_ = Q0
	_ = Q1
	_ = Q2

	sign := false
	_ = sign
	if x < 0 {
		x = -x
		sign = true
	}
	var temp float64
	_ = temp
	switch {
	case x > 21:
		temp = Exp(x) * 0.5
	case x > 0.5:
		ex := Exp(x)
		temp = (ex - 1/ex) * 0.5
	default:
		sq := x * x
		temp = (((P3*sq+P2)*sq+P1)*sq + P0) * x
		temp = temp / (((sq+Q2)*sq+Q1)*sq + Q0)
	}
	if sign {
		temp = -temp
	}
	return temp
}

func Cosh(x float64) (out float64) { return cosh(x) }

func cosh(x float64) (out float64) {
	x = Abs(x)
	if x > 21 {
		return Exp(x) * 0.5
	}
	ex := Exp(x)
	_ = ex
	return (ex + 1/ex) * 0.5
}
