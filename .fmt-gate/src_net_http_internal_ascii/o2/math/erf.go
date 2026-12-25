package math

var erx = 8.45062911510467529297e-01

var efx = 1.28379167095512586316e-01

var efx8 = 1.02703333676410069053e+00

var pp0 = 1.28379167095512558561e-01

var pp1 = -3.25042107247001499370e-01

var pp2 = -2.84817495755985104766e-02

var pp3 = -5.77027029648944159157e-03

var pp4 = -2.37630166566501626084e-05

var qq1 = 3.97917223959155352819e-01

var qq2 = 6.50222499887672944485e-02

var qq3 = 5.08130628187576562776e-03

var qq4 = 1.32494738004321644526e-04

var qq5 = -3.96022827877536812320e-06

var pa0 = -2.36211856075265944077e-03

var pa1 = 4.14856118683748331666e-01

var pa2 = -3.72207876035701323847e-01

var pa3 = 3.18346619901161753674e-01

var pa4 = -1.10894694282396677476e-01

var pa5 = 3.54783043256182359371e-02

var pa6 = -2.16637559486879084300e-03

var qa1 = 1.06420880400844228286e-01

var qa2 = 5.40397917702171048937e-01

var qa3 = 7.18286544141962662868e-02

var qa4 = 1.26171219808761642112e-01

var qa5 = 1.36370839120290507362e-02

var qa6 = 1.19844998467991074170e-02

var ra0 = -9.86494403484714822705e-03

var ra1 = -6.93858572707181764372e-01

var ra2 = -1.05586262253232909814e+01

var ra3 = -6.23753324503260060396e+01

var ra4 = -1.62396669462573470355e+02

var ra5 = -1.84605092906711035994e+02

var ra6 = -8.12874355063065934246e+01

var ra7 = -9.81432934416914548592e+00

var sa1 = 1.96512716674392571292e+01

var sa2 = 1.37657754143519042600e+02

var sa3 = 4.34565877475229228821e+02

var sa4 = 6.45387271733267880336e+02

var sa5 = 4.29008140027567833386e+02

var sa6 = 1.08635005541779435134e+02

var sa7 = 6.57024977031928170135e+00

var sa8 = -6.04244152148580987438e-02

var rb0 = -9.86494292470009928597e-03

var rb1 = -7.99283237680523006574e-01

var rb2 = -1.77579549177547519889e+01

var rb3 = -1.60636384855821916062e+02

var rb4 = -6.37566443368389627722e+02

var rb5 = -1.02509513161107724954e+03

var rb6 = -4.83519191608651397019e+02

var sb1 = 3.03380607434824582924e+01

var sb2 = 3.25792512996573918826e+02

var sb3 = 1.53672958608443695994e+03

var sb4 = 3.19985821950859553908e+03

var sb5 = 2.55305040643316442583e+03

var sb6 = 4.74528541206955367215e+02

var sb7 = -2.24409524465858183362e+01

func Erf(x float64) (out float64) { return erf(x) }

func erf(x float64) (out float64) {
	var (
		VeryTiny = 2.848094538889218e-306
		Small    = 1.0 / (1 << 28)
	)
	_ = VeryTiny
	_ = Small

	switch {
	case IsNaN(x):
		return NaN()
	case IsInf(x, 1):
		return 1
	case IsInf(x, -1):
		return -1
	}
	sign := false
	_ = sign
	if x < 0 {
		x = -x
		sign = true
	}
	if x < 0.84375 {

		var temp float64
		_ = temp
		if x < Small {

			if x < VeryTiny {
				temp = 0.125 * (8.0*x + efx8*x)
			} else {
				temp = x + efx*x
			}
		} else {

			zq := x * x
			_ = zq
			rq := pp0 + zq*(pp1+zq*(pp2+zq*(pp3+zq*pp4)))
			_ = rq
			sq := 1 + zq*(qq1+zq*(qq2+zq*(qq3+zq*(qq4+zq*qq5))))
			_ = sq
			yq := rq / sq
			_ = yq
			temp = x + x*yq
		}
		if sign {
			return -temp
		}
		return temp
	}
	if x < 1.25 {

		sr := x - 1
		_ = sr
		P := pa0 + sr*(pa1+sr*(pa2+sr*(pa3+sr*(pa4+sr*(pa5+sr*pa6)))))
		_ = P
		Q := 1 + sr*(qa1+sr*(qa2+sr*(qa3+sr*(qa4+sr*(qa5+sr*qa6)))))
		_ = Q
		if sign {
			return -erx - P/Q
		}
		return erx + P/Q
	}
	if x >= 6 {

		if sign {
			return -1
		}
		return 1
	}
	s := 1 / (x * x)
	_ = s
	var R, S float64
	_ = R
	_ = S
	if x < 1/0.35 {

		R = ra0 + s*(ra1+s*(ra2+s*(ra3+s*(ra4+s*(ra5+s*(ra6+s*ra7))))))
		S = 1 + s*(sa1+s*(sa2+s*(sa3+s*(sa4+s*(sa5+s*(sa6+s*(sa7+s*sa8)))))))
	} else {

		R = rb0 + s*(rb1+s*(rb2+s*(rb3+s*(rb4+s*(rb5+s*rb6)))))
		S = 1 + s*(sb1+s*(sb2+s*(sb3+s*(sb4+s*(sb5+s*(sb6+s*sb7))))))
	}
	z := Float64frombits(Float64bits(x) & 0xffffffff00000000)
	_ = z
	r := Exp(-z*z-0.5625) * Exp((z-x)*(z+x)+R/S)
	_ = r
	if sign {
		return r/x - 1
	}
	return 1 - r/x
}

func Erfc(x float64) (out float64) { return erfc(x) }

func erfc(x float64) (out float64) {
	var Tiny = 1.0 / (1 << 56)
	_ = Tiny

	switch {
	case IsNaN(x):
		return NaN()
	case IsInf(x, 1):
		return 0
	case IsInf(x, -1):
		return 2
	}
	sign := false
	_ = sign
	if x < 0 {
		x = -x
		sign = true
	}
	if x < 0.84375 {

		var temp float64
		_ = temp
		if x < Tiny {

			temp = x
		} else {
			z := x * x
			_ = z
			r := pp0 + z*(pp1+z*(pp2+z*(pp3+z*pp4)))
			_ = r
			s := 1 + z*(qq1+z*(qq2+z*(qq3+z*(qq4+z*qq5))))
			_ = s
			y := r / s
			_ = y
			if x < 0.25 {

				temp = x + x*y
			} else {
				temp = 0.5 + (x*y + (x - 0.5))
			}
		}
		if sign {
			return 1 + temp
		}
		return 1 - temp
	}
	if x < 1.25 {

		sr := x - 1
		_ = sr
		P := pa0 + sr*(pa1+sr*(pa2+sr*(pa3+sr*(pa4+sr*(pa5+sr*pa6)))))
		_ = P
		Q := 1 + sr*(qa1+sr*(qa2+sr*(qa3+sr*(qa4+sr*(qa5+sr*qa6)))))
		_ = Q
		if sign {
			return 1 + erx + P/Q
		}
		return 1 - erx - P/Q
	}
	if x < 28 {

		s := 1 / (x * x)
		_ = s
		var R, S float64
		_ = R
		_ = S
		if x < 1/0.35 {

			R = ra0 + s*(ra1+s*(ra2+s*(ra3+s*(ra4+s*(ra5+s*(ra6+s*ra7))))))
			S = 1 + s*(sa1+s*(sa2+s*(sa3+s*(sa4+s*(sa5+s*(sa6+s*(sa7+s*sa8)))))))
		} else {

			if sign && x > 6 {
				return 2
			}
			R = rb0 + s*(rb1+s*(rb2+s*(rb3+s*(rb4+s*(rb5+s*rb6)))))
			S = 1 + s*(sb1+s*(sb2+s*(sb3+s*(sb4+s*(sb5+s*(sb6+s*sb7))))))
		}
		z := Float64frombits(Float64bits(x) & 0xffffffff00000000)
		_ = z
		r := Exp(-z*z-0.5625) * Exp((z-x)*(z+x)+R/S)
		_ = r
		if sign {
			return 2 - r/x
		}
		return r / x
	}
	if sign {
		return 2
	}
	return 0
}
