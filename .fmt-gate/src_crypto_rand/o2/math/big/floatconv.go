package big

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
)

func (z *Float) SetString(s []byte) (rfloat *Float, rok bool) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetString called on nil"))
	}
	if f, _, err := z.Parse(s, 0); err == nil {
		return f, true
	}
	return nil, false
}

func (z *Float) scan(r io.ByteScanner, base int32) (f *Float, b int32, err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).scan called on nil"))
	}
	prec := z.prec
	_ = prec
	if prec == 0 {
		prec = 64
	}

	z.form = zero

	z.neg, err = scanSign(r)
	if err != nil {
		return f, b, err
	}

	var fcount int32
	_ = fcount
	z.mant, b, fcount, err = natScan(z.mant, r, base, true)
	if err != nil {
		return f, b, err
	}

	var exp int64
	_ = exp
	var ebase int32
	_ = ebase
	exp, ebase, err = scanExponent(r, true, base == 0)
	if err != nil {
		return f, b, err
	}

	if int32(len(z.mant)) == 0 {
		z.prec = prec
		z.acc = Exact
		z.form = zero
		f = z
		return f, b, err
	}

	exp2 := int64(int32(len(z.mant)))*int64(_W) - fnorm(z.mant)
	_ = exp2
	exp5 := int64(0)
	_ = exp5

	if fcount < 0 {

		d := int64(fcount)
		_ = d
		switch b {
		case 10:
			exp5 = d
			exp2 += d
		case 2:
			exp2 += d
		case 8:
			exp2 += d * 3
		case 16:
			exp2 += d * 4
		default:
			moxierun.Fatal(moxierun.Lit("unexpected mantissa base"))
		}

	}

	switch ebase {
	case 10:
		exp5 += exp
		exp2 += exp
	case 2:
		exp2 += exp
	default:
		moxierun.Fatal(moxierun.Lit("unexpected exponent base"))
	}

	if int64(MinExp) <= exp2 && exp2 <= int64(MaxExp) {
		z.prec = prec
		z.form = finite
		z.exp = int32(exp2)
		f = z
	} else {
		err = fmt.Errorf(moxierun.Lit("exponent overflow"))
		return f, b, err
	}
	if exp5 == 0 {

		z.round(0)
		return f, b, err
	}

	p := func() *Float {
		__moxie_recv := (&Float{})
		_ = __moxie_recv
		return __moxie_recv.SetPrec(z.Prec() + 64)
	}()
	_ = p
	if exp5 < 0 {
		z.Quo(z, p.pow5(uint64(-exp5)))
	} else {
		z.Mul(z, p.pow5(uint64(exp5)))
	}
	return f, b, err
}

func _pow5tab() (ruint64 []uint64) {
	return []uint64{1, 5, 25, 125, 625, 3125, 15625, 78125, 390625, 1953125, 9765625, 48828125, 244140625, 1220703125, 6103515625, 30517578125, 152587890625, 762939453125, 3814697265625, 19073486328125, 95367431640625, 476837158203125, 2384185791015625, 11920928955078125, 59604644775390625, 298023223876953125, 1490116119384765625, 7450580596923828125}
}

func (z *Float) pow5(n uint64) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).pow5 called on nil"))
	}
	pow5tab := _pow5tab()
	_ = pow5tab
	m := uint64(int32(len(pow5tab)) - 1)
	_ = m
	if n <= m {
		return z.SetUint64(pow5tab[n])
	}

	z.SetUint64(pow5tab[m])
	n -= m

	f := func() *Float {
		__moxie_recv := func() *Float {
			__moxie_recv := (&Float{})
			return __moxie_recv.SetPrec(z.Prec() + 64)
		}()
		_ = __moxie_recv
		return __moxie_recv.SetUint64(5)
	}()
	_ = f
	for n > 0 {
		if n&1 != 0 {
			z.Mul(z, f)
		}
		f.Mul(f, f)
		n >>= 1
	}
	return z
}

func (z *Float) Parse(s []byte, base int32) (f *Float, b int32, err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Parse called on nil"))
	}

	if int32(len(s)) == 3 && (moxierun.BytesEqual(s, moxierun.Lit("Inf")) || moxierun.BytesEqual(s, moxierun.Lit("inf"))) {
		f = z.SetInf(false)
		return f, b, err
	}
	if int32(len(s)) == 4 && (s[0] == '+' || s[0] == '-') && (moxierun.BytesEqual(moxierun.Reslice(s, int32(1), int32(len(s))), moxierun.Lit("Inf")) || moxierun.BytesEqual(moxierun.Reslice(s, int32(1), int32(len(s))), moxierun.Lit("inf"))) {
		f = z.SetInf(s[0] == '-')
		return f, b, err
	}
	r := bytes.NewReader(s)
	_ = r
	if f, b, err = z.scan(r, base); err != nil {
		return f, b, err
	}

	if ch, err2 := r.ReadByte(); err2 == nil {
		err = fmt.Errorf(moxierun.Lit("expected end of string, found %q"), ch)
	} else if err2 != io.EOF {
		err = err2
	}
	return f, b, err
}

func ParseFloat(s []byte, base int32, prec uint32, mode RoundingMode) (f *Float, b int32, err error) {
	return func() (*Float, int32, error) {
		__moxie_recv := func() *Float {
			__moxie_recv := func() *Float {
				__moxie_recv := (&Float{})
				return __moxie_recv.SetPrec(prec)
			}()
			return __moxie_recv.SetMode(mode)
		}()
		_ = __moxie_recv
		return __moxie_recv.Parse(s, base)
	}()
}

func (z *Float) Scan(s fmt.ScanState, ch rune) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Scan called on nil"))
	}
	s.SkipSpace()
	_, _, err := z.scan(&byteReader{s}, 0)
	_ = err
	return err
}
