package math

func Jn(n int32, x float64) (out float64) {
	var (
		TwoM29 = 1.0 / (1 << 29)
		Two302 = 0x1p302
	)
	_ = TwoM29
	_ = Two302

	switch {
	case IsNaN(x):
		return x
	case IsInf(x, 0):
		return 0
	}

	if n == 0 {
		return J0(x)
	}
	if x == 0 {
		return 0
	}
	if n < 0 {
		n, x = -n, -x
	}
	if n == 1 {
		return J1(x)
	}
	sign := false
	_ = sign
	if x < 0 {
		x = -x
		if n&1 == 1 {
			sign = true
		}
	}
	var b float64
	_ = b
	if float64(n) <= x {

		if x >= Two302 {

			var tmpc float64
			_ = tmpc
			switch s, c := Sincos(x); n & 3 {
			case 0:
				tmpc = c + s
			case 1:
				tmpc = -c + s
			case 2:
				tmpc = -c - s
			case 3:
				tmpc = c - s
			}
			b = (1 / SqrtPi) * tmpc / Sqrt(x)
		} else {
			b = J1(x)
			for i, a := int32(1), J0(x); i < n; i++ {
				a, b = b, b*(float64(i+i)/x)-a
			}
		}
	} else {
		if x < TwoM29 {

			if n > 33 {

				b = 0
			} else {
				tmph := x * 0.5
				_ = tmph
				b = tmph
				a := 1.0
				_ = a
				for i := int32(2); i <= n; i++ {
					a *= float64(i)
					b *= tmph
				}
				b /= a
			}
		} else {

			w := float64(n+n) / x
			_ = w
			h := 2 / x
			_ = h
			q0 := w
			_ = q0
			z := w + h
			_ = z
			q1 := w*z - 1
			_ = q1
			var k int32 = 1
			_ = k
			for q1 < 1e9 {
				k++
				z += h
				q0, q1 = q1, z*q1-q0
			}
			m := n + n
			_ = m
			t := 0.0
			_ = t
			for i := 2 * (n + k); i >= m; i -= 2 {
				t = 1 / (float64(i)/x - t)
			}
			a := t
			_ = a
			b = 1

			tmp := float64(n)
			_ = tmp
			v := 2 / x
			_ = v
			tmp = tmp * Log(Abs(v*tmp))
			if tmp < 7.09782712893383973096e+02 {
				for i := n - 1; i > 0; i-- {
					di := float64(i + i)
					_ = di
					a, b = b, b*di/x-a
				}
			} else {
				for i := n - 1; i > 0; i-- {
					di := float64(i + i)
					_ = di
					a, b = b, b*di/x-a

					if b > 1e100 {
						a /= b
						t /= b
						b = 1
					}
				}
			}
			b = t * J0(x) / b
		}
	}
	if sign {
		return -b
	}
	return b
}

func Yn(n int32, x float64) (out float64) {
	var Two302 = 0x1p302
	_ = Two302

	switch {
	case x < 0 || IsNaN(x):
		return NaN()
	case IsInf(x, 1):
		return 0
	}
	if n == 0 {
		return Y0(x)
	}
	if x == 0 {
		if n < 0 && n&1 == 1 {
			return Inf(1)
		}
		return Inf(-1)
	}
	sign := false
	_ = sign
	if n < 0 {
		n = -n
		if n&1 == 1 {
			sign = true
		}
	}
	if n == 1 {
		if sign {
			return -Y1(x)
		}
		return Y1(x)
	}
	var b float64
	_ = b
	if x >= Two302 {

		var temp float64
		_ = temp
		switch s, c := Sincos(x); n & 3 {
		case 0:
			temp = s - c
		case 1:
			temp = -s - c
		case 2:
			temp = -s + c
		case 3:
			temp = s + c
		}
		b = (1 / SqrtPi) * temp / Sqrt(x)
	} else {
		a := Y0(x)
		_ = a
		b = Y1(x)

		for i := int32(1); i < n && !IsInf(b, -1); i++ {
			a, b = b, (float64(i+i)/x)*b-a
		}
	}
	if sign {
		return -b
	}
	return b
}
