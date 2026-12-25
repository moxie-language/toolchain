package big

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/strconv"
)

func ratTok(ch rune) (rok bool) {
	return bytes.ContainsRune(moxierun.Lit("+-/0123456789.eE"), ch)
}

func (z *Rat) Scan(s fmt.ScanState, ch rune) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Scan called on nil"))
	}
	tok, err := s.Token(true, ratTok)
	_ = tok
	_ = err
	if err != nil {
		return err
	}
	if !bytes.ContainsRune(moxierun.Lit("efgEFGv"), ch) {
		return errors.New(moxierun.Lit("Rat.Scan: invalid verb"))
	}
	if _, ok := z.SetString([]byte(tok)); !ok {
		return errors.New(moxierun.Lit("Rat.Scan: invalid syntax"))
	}
	return nil
}

func (z *Rat) SetString(s []byte) (rrat *Rat, rok bool) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).SetString called on nil"))
	}
	if int32(len(s)) == 0 {
		return nil, false
	}

	if sep := bytes.Index(s, moxierun.Lit("/")); sep >= 0 {
		if _, ok := z.a.SetString(moxierun.Reslice(s, int32(0), int32(sep)), 0); !ok {
			return nil, false
		}
		br := bytes.NewReader(moxierun.Reslice(s, int32(sep+1), int32(len(s))))
		_ = br
		var scanErr error
		_ = scanErr
		if z.b.abs, _, _, scanErr = natScan(z.b.abs, br, 0, false); scanErr != nil {
			return nil, false
		}

		if _, scanErr = br.ReadByte(); scanErr != io.EOF {
			return nil, false
		}
		if int32(len(z.b.abs)) == 0 {
			return nil, false
		}
		return z.norm(), true
	}

	r := bytes.NewReader(s)
	_ = r

	neg, err := scanSign(r)
	_ = neg
	_ = err
	if err != nil {
		return nil, false
	}

	var base int32
	_ = base
	var fcount int32
	_ = fcount
	z.a.abs, base, fcount, err = natScan(z.a.abs, r, 0, true)
	if err != nil {
		return nil, false
	}

	var exp int64
	_ = exp
	var ebase int32
	_ = ebase
	exp, ebase, err = scanExponent(r, true, true)
	if err != nil {
		return nil, false
	}

	if _, err = r.ReadByte(); err != io.EOF {
		return nil, false
	}

	if int32(len(z.a.abs)) == 0 {
		return z.norm(), true
	}

	var exp2, exp5 int64
	_ = exp2
	_ = exp5
	if fcount < 0 {

		d := int64(fcount)
		_ = d
		switch base {
		case 10:
			exp5 = d
			exp2 = d
		case 2:
			exp2 = d
		case 8:
			exp2 = d * 3
		case 16:
			exp2 = d * 4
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

	stk := getStack()
	_ = stk
	defer stk.free()

	if exp5 != 0 {
		n := exp5
		_ = n
		if n < 0 {
			n = -n
			if n < 0 {

				return nil, false
			}
		}
		if n > 1e6 {
			return nil, false
		}
		pow5 := natExpNN(z.b.abs, stk, _natFive(), natSetWord([]Word(nil), Word(n)), nil, false)
		_ = pow5
		if exp5 > 0 {
			z.a.abs = natMul(z.a.abs, stk, z.a.abs, pow5)
			z.b.abs = natSetWord(z.b.abs, 1)
		} else {
			z.b.abs = pow5
		}
	} else {
		z.b.abs = natSetWord(z.b.abs, 1)
	}

	if exp2 < -1e7 || exp2 > 1e7 {
		return nil, false
	}
	if exp2 > 0 {
		z.a.abs = natLsh(z.a.abs, z.a.abs, uint32(exp2))
	} else if exp2 < 0 {
		z.b.abs = natLsh(z.b.abs, z.b.abs, uint32(-exp2))
	}
	z.a.neg = neg && int32(len(z.a.abs)) > 0
	return z.norm(), true
}

func scanExponent(r io.ByteScanner, base2ok bool, sepOk bool) (rexp int64, base int32, err error) {

	var ch byte
	_ = ch
	ch, err = r.ReadByte()
	if err != nil {
		if err == io.EOF {
			err = nil
		}
		return 0, 10, err
	}

	switch ch {
	case 'e', 'E':
		base = 10
	case 'p', 'P':
		if base2ok {
			base = 2
			break
		}
		r.UnreadByte()
		return 0, 10, nil
	default:
		r.UnreadByte()
		return 0, 10, nil
	}

	var digs []byte
	_ = digs
	ch, err = r.ReadByte()
	if err == nil && (ch == '+' || ch == '-') {
		if ch == '-' {
			digs = moxierun.Push(digs, '-')
		}
		ch, err = r.ReadByte()
	}

	prev := '.'
	_ = prev
	invalSep := false
	_ = invalSep

	hasDigits := false
	_ = hasDigits
	for err == nil {
		if '0' <= ch && ch <= '9' {
			digs = moxierun.Push(digs, ch)
			prev = '0'
			hasDigits = true
		} else if ch == '_' && sepOk {
			if prev != '0' {
				invalSep = true
			}
			prev = '_'
		} else {
			r.UnreadByte()
			break
		}
		ch, err = r.ReadByte()
	}
	if err == io.EOF {
		err = nil
	}
	if err == nil && !hasDigits {
		err = errNoDigits
	}
	if err == nil {
		rexp, err = strconv.ParseInt([]byte(digs), 10, 64)
	}

	if err == nil && (invalSep || prev == '_') {
		err = errInvalSep
	}
	return rexp, base, err
}

func (x Rat) String() (rs2 string) { return string(x.marshal(nil)) }

func (x *Rat) marshal(buf []byte) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).marshal called on nil"))
	}
	buf = x.a.Append(buf, 10)
	buf = moxierun.Push(buf, '/')
	if int32(len(x.b.abs)) != 0 {
		buf = x.b.Append(buf, 10)
	} else {
		buf = moxierun.Push(buf, '1')
	}
	return []byte(buf)
}

func (x *Rat) RatString() (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).RatString called on nil"))
	}
	if x.IsInt() {
		return []byte(x.a.String())
	}
	return []byte(x.String())
}

func (x *Rat) FloatString(prec int32) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).FloatString called on nil"))
	}
	var buf []byte
	_ = buf
	if x.IsInt() {
		buf = x.a.Append(buf, 10)
		if prec > 0 {
			buf = moxierun.Push(buf, '.')
			for i := prec; i > 0; i-- {
				buf = moxierun.Push(buf, '0')
			}
		}
		return []byte([]byte(buf))
	}

	stk := getStack()
	_ = stk
	defer stk.free()
	q, r := natDiv([]Word(nil), stk, []Word(nil), x.a.abs, x.b.abs)
	_ = q
	_ = r
	p := _natOne()
	_ = p
	if prec > 0 {
		p = natExpNN([]Word(nil), stk, _natTen(), natSetUint64([]Word(nil), uint64(prec)), nil, false)
	}
	r = natMul(r, stk, r, p)
	r, r2 := natDiv(r, stk, []Word(nil), r, x.b.abs)
	_ = r
	_ = r2

	r2 = natAdd(r2, r2, r2)
	if natCmp(x.b.abs, r2) <= 0 {
		r = natAdd(r, r, _natOne())
		if natCmp(r, p) >= 0 {
			q = natAdd([]Word(nil), q, _natOne())
			r = natSub([]Word(nil), r, p)
		}
	}
	if x.a.neg {
		buf = moxierun.Push(buf, '-')
	}
	buf = moxierun.Push(buf, natUtoa(q, 10)...)
	if prec > 0 {
		buf = moxierun.Push(buf, '.')
		rs := natUtoa(r, 10)
		_ = rs
		for i := prec - int32(len(rs)); i > 0; i-- {
			buf = moxierun.Push(buf, '0')
		}
		buf = moxierun.Push(buf, rs...)
	}
	return []byte([]byte(buf))
}

func (x *Rat) FloatPrec() (n int32, exact bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).FloatPrec called on nil"))
	}
	stk := getStack()
	_ = stk
	defer stk.free()

	d := x.Denom().abs
	_ = d

	var q []Word
	_ = q
	p2 := natTrailingZeroBits(d)
	_ = p2
	q = natRsh(q, d, p2)

	var fp int32 = 13
	_ = fp
	var tab [][]Word
	_ = tab
	f := []Word{1220703125}
	_ = f
	var t, r []Word
	_ = t
	_ = r
	for {
		if _, r = natDiv(t, stk, r, q, f); int32(len(r)) != 0 {
			break
		}
		tab = moxierun.Push(tab, f)
		f = natSqr([]Word(nil), stk, f)
	}

	var p5 uint32
	_ = p5
	for i := int32(int32(len(tab)) - 1); i >= 0; i-- {
		if t, r = natDiv(t, stk, r, q, tab[i]); int32(len(r)) == 0 {
			p5 += uint32(fp) * (uint32(1) << uint32(i))
			q = natSet(q, t)
		}
	}

	for {
		if t, r = natDiv(t, stk, r, q, _natFive()); int32(len(r)) != 0 {
			break
		}
		p5++
		q = natSet(q, t)
	}
	return int32(max(p2, p5)), natCmp(q, _natOne()) == 0
}
