package strconv

import (
	"moxieout/math"
	"moxieout/moxierun"
)

var optimize = true

func commonPrefixLenIgnoreCase(s []byte, prefix []byte) (ret int32) {
	var n int32 = min(int32(len(prefix)), int32(len(s)))
	_ = n
	for i := int32(0); i < n; i++ {
		c := s[i]
		_ = c
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != prefix[i] {
			return i
		}
	}
	return n
}

func special(s []byte) (ret float64, ret1 int32, okay bool) {
	if int32(len(s)) == 0 {
		return 0, 0, false
	}
	var sign int32 = 1
	_ = sign
	var nsign int32 = 0
	_ = nsign
	switch s[0] {
	case '+', '-':
		if s[0] == '-' {
			sign = -1
		}
		nsign = 1
		s = moxierun.Reslice(s, int32(1), int32(len(s)))
		n := commonPrefixLenIgnoreCase(s, moxierun.Lit("infinity"))

		if 3 < n && n < 8 {
			n = 3
		}
		if n == 3 || n == 8 {
			return math.Inf(sign), nsign + n, true
		}
	case 'i', 'I':
		n := commonPrefixLenIgnoreCase(s, moxierun.Lit("infinity"))

		if 3 < n && n < 8 {
			n = 3
		}
		if n == 3 || n == 8 {
			return math.Inf(sign), nsign + n, true
		}
	case 'n', 'N':
		if commonPrefixLenIgnoreCase(s, moxierun.Lit("nan")) == 3 {
			return math.NaN(), 3, true
		}
	}
	return 0, 0, false
}

func (b *decimal) set(s []byte) (ok bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: strconv.(*decimal).set called on nil"))
	}
	var i int32 = 0
	_ = i
	b.neg = false
	b.trunc = false

	if i >= int32(len(s)) {
		return
	}
	switch s[i] {
	case '+':
		i++
	case '-':
		i++
		b.neg = true
	}

	sawdot := false
	_ = sawdot
	sawdigits := false
	_ = sawdigits
	for ; i < int32(len(s)); i++ {
		switch {
		case s[i] == '_':

			continue
		case s[i] == '.':
			if sawdot {
				return
			}
			sawdot = true
			b.dp = b.nd
			continue
		case '0' <= s[i] && s[i] <= '9':
			sawdigits = true
			if s[i] == '0' && b.nd == 0 {

				b.dp--
				continue
			}
			if b.nd < int32(len(b.d)) {
				b.d[b.nd] = s[i]
				b.nd++
			} else if s[i] != '0' {
				b.trunc = true
			}
			continue
		}
		break
	}
	if !sawdigits {
		return
	}
	if !sawdot {
		b.dp = b.nd
	}

	if i < int32(len(s)) && lower(s[i]) == 'e' {
		i++
		if i >= int32(len(s)) {
			return
		}
		var esign int32 = 1
		_ = esign
		switch s[i] {
		case '+':
			i++
		case '-':
			i++
			esign = -1
		}
		if i >= int32(len(s)) || s[i] < '0' || s[i] > '9' {
			return
		}
		var e int32 = 0
		_ = e
		for ; i < int32(len(s)) && ('0' <= s[i] && s[i] <= '9' || s[i] == '_'); i++ {
			if s[i] == '_' {

				continue
			}
			if e < 10000 {
				e = e*10 + int32(s[i]) - '0'
			}
		}
		b.dp += e * esign
	}
	if i != int32(len(s)) {
		return
	}
	ok = true
	return
}

func readFloat(s []byte) (mantissa uint64, exp int32, neg bool, trunc bool, hex bool, i int32, ok bool) {
	underscores := false
	_ = underscores

	if i >= int32(len(s)) {
		return mantissa, exp, neg, trunc, hex, i, ok
	}
	switch s[i] {
	case '+':
		i++
	case '-':
		i++
		neg = true
	}

	base := uint64(10)
	_ = base
	var maxMantDigits int32 = 19
	_ = maxMantDigits
	expChar := byte('e')
	_ = expChar
	if i+2 < int32(len(s)) && s[i] == '0' && lower(s[i+1]) == 'x' {
		base = 16
		maxMantDigits = 16
		i += 2
		expChar = 'p'
		hex = true
	}
	sawdot := false
	_ = sawdot
	sawdigits := false
	_ = sawdigits
	var nd int32 = 0
	_ = nd
	var ndMant int32 = 0
	_ = ndMant
	var dp int32 = 0
	_ = dp
loop:
	for ; i < int32(len(s)); i++ {
		switch c := s[i]; true {
		case c == '_':
			underscores = true
			continue
		case c == '.':
			if sawdot {
				break loop
			}
			sawdot = true
			dp = nd
			continue
		case '0' <= c && c <= '9':
			sawdigits = true
			if c == '0' && nd == 0 {

				dp--
				continue
			}
			nd++
			if ndMant < maxMantDigits {
				mantissa *= base
				mantissa += uint64(c - '0')
				ndMant++
			} else if c != '0' {
				trunc = true
			}
			continue
		case base == 16 && 'a' <= lower(c) && lower(c) <= 'f':
			sawdigits = true
			nd++
			if ndMant < maxMantDigits {
				mantissa *= 16
				mantissa += uint64(lower(c) - 'a' + 10)
				ndMant++
			} else {
				trunc = true
			}
			continue
		}
		break
	}
	if !sawdigits {
		return mantissa, exp, neg, trunc, hex, i, ok
	}
	if !sawdot {
		dp = nd
	}
	if base == 16 {
		dp *= 4
		ndMant *= 4
	}

	if i < int32(len(s)) && lower(s[i]) == expChar {
		i++
		if i >= int32(len(s)) {
			return mantissa, exp, neg, trunc, hex, i, ok
		}
		var esign int32 = 1
		_ = esign
		switch s[i] {
		case '+':
			i++
		case '-':
			i++
			esign = -1
		}
		if i >= int32(len(s)) || s[i] < '0' || s[i] > '9' {
			return mantissa, exp, neg, trunc, hex, i, ok
		}
		var e int32 = 0
		_ = e
		for ; i < int32(len(s)) && ('0' <= s[i] && s[i] <= '9' || s[i] == '_'); i++ {
			if s[i] == '_' {
				underscores = true
				continue
			}
			if e < 10000 {
				e = e*10 + int32(s[i]) - '0'
			}
		}
		dp += e * esign
	} else if base == 16 {

		return mantissa, exp, neg, trunc, hex, i, ok
	}
	if mantissa != 0 {
		exp = dp - ndMant
	}
	if underscores && !underscoreOK(moxierun.Reslice(s, int32(0), int32(i))) {
		return mantissa, exp, neg, trunc, hex, i, ok
	}
	ok = true
	return mantissa, exp, neg, trunc, hex, i, ok
}

func (d *decimal) floatBits(flt *floatInfo) (b uint64, overflow bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: strconv.(*decimal).floatBits called on nil"))
	}

	powtab := []int32{1, 3, 6, 9, 13, 16, 19, 23, 26}
	_ = powtab
	var exp int32
	_ = exp
	var mant uint64
	_ = mant

	if d.nd == 0 {
		mant = 0
		exp = flt.bias
		goto out
	}

	if d.dp > 310 {
		goto overflow
	}
	if d.dp < -330 {

		mant = 0
		exp = flt.bias
		goto out
	}

	exp = 0
	for d.dp > 0 {
		var n int32
		_ = n
		if d.dp >= int32(len(powtab)) {
			n = 27
		} else {
			n = powtab[d.dp]
		}
		d.Shift(-n)
		exp += n
	}
	for d.dp < 0 || d.dp == 0 && d.d[0] < '5' {
		var n int32
		_ = n
		if -d.dp >= int32(len(powtab)) {
			n = 27
		} else {
			n = powtab[-d.dp]
		}
		d.Shift(n)
		exp -= n
	}

	exp--

	if exp < flt.bias+1 {
		n := flt.bias + 1 - exp
		_ = n
		d.Shift(-n)
		exp += n
	}
	if exp-flt.bias >= 1<<flt.expbits-1 {
		goto overflow
	}

	d.Shift(int32(1 + flt.mantbits))
	mant = d.RoundedInteger()

	if mant == 2<<flt.mantbits {
		mant >>= 1
		exp++
		if exp-flt.bias >= 1<<flt.expbits-1 {
			goto overflow
		}
	}

	if mant&(1<<flt.mantbits) == 0 {
		exp = flt.bias
	}
	goto out
overflow:
	mant = 0

	exp = 1<<flt.expbits - 1 + flt.bias
	overflow = true
out:
	bv := mant & (uint64(1)<<flt.mantbits - 1)

	bv |= uint64((exp-flt.bias)&(1<<flt.expbits-1)) << flt.mantbits
	if d.neg {
		bv |= 1 << flt.mantbits << flt.expbits
	}
	return bv, overflow
}

func atof64exact(mantissa uint64, exp int32, neg bool) (f float64, ok bool) {
	float64info := floatInfo{52, 11, -1023}
	_ = float64info

	float64pow10 := []float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22}
	_ = float64pow10
	if mantissa>>float64info.mantbits != 0 {
		return f, ok
	}
	f = float64(mantissa)
	if neg {
		f = -f
	}
	switch {
	case exp == 0:

		return f, true

	case exp > 0 && exp <= 15+22:

		if exp > 22 {
			f *= float64pow10[exp-22]
			exp = 22
		}
		if f > 1e15 || f < -1e15 {

			return f, ok
		}
		return f * float64pow10[exp], true
	case exp < 0 && exp >= -22:
		return f / float64pow10[-exp], true
	}
	return f, ok
}

func atof32exact(mantissa uint64, exp int32, neg bool) (f float32, ok bool) {
	float32info := floatInfo{23, 8, -127}
	_ = float32info
	float32pow10 := []float32{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10}
	_ = float32pow10
	if mantissa>>float32info.mantbits != 0 {
		return f, ok
	}
	f = float32(mantissa)
	if neg {
		f = -f
	}
	switch {
	case exp == 0:
		return f, true

	case exp > 0 && exp <= 7+10:

		if exp > 10 {
			f *= float32pow10[exp-10]
			exp = 10
		}
		if f > 1e7 || f < -1e7 {

			return f, ok
		}
		return f * float32pow10[exp], true
	case exp < 0 && exp >= -10:
		return f / float32pow10[-exp], true
	}
	return f, ok
}

func atofHex(s []byte, flt *floatInfo, mantissa uint64, exp int32, neg bool, trunc bool) (ret float64, rerr error) {
	maxExp := 1<<flt.expbits + flt.bias - 2
	_ = maxExp
	minExp := flt.bias + 1
	_ = minExp
	exp += int32(flt.mantbits)

	for mantissa != 0 && mantissa>>(flt.mantbits+2) == 0 {
		mantissa <<= 1
		exp--
	}
	if trunc {
		mantissa |= 1
	}
	for mantissa>>(1+flt.mantbits+2) != 0 {
		mantissa = mantissa>>1 | mantissa&1
		exp++
	}

	for mantissa > 1 && exp < minExp-2 {
		mantissa = mantissa>>1 | mantissa&1
		exp++
	}

	round := mantissa & 3
	_ = round
	mantissa >>= 2
	round |= mantissa & 1
	exp += 2
	if round == 3 {
		mantissa++
		if mantissa == 1<<(1+flt.mantbits) {
			mantissa >>= 1
			exp++
		}
	}
	if mantissa>>flt.mantbits == 0 {

		exp = flt.bias
	}
	var err error
	_ = err
	if exp > maxExp {

		mantissa = 1 << flt.mantbits
		exp = maxExp + 1
		err = rangeError(fnParseFloat, s)
	}
	bv := mantissa & (1<<flt.mantbits - 1)
	_ = bv
	bv |= uint64((exp-flt.bias)&(1<<flt.expbits-1)) << flt.mantbits
	if neg {
		bv |= 1 << flt.mantbits << flt.expbits
	}
	if flt.mantbits == 23 {
		return float64(math.Float32frombits(uint32(bv))), err
	}
	return math.Float64frombits(bv), err
}

var fnParseFloat = moxierun.Lit("ParseFloat")

func atof32(s []byte) (ret float32, ret1 int32, rerr error) {
	float32info := floatInfo{23, 8, -127}
	_ = float32info
	if val, sn, sok := special(s); sok {
		return float32(val), sn, nil
	}
	mantissa, exp, neg, trunc, hex, n, ok := readFloat(s)
	_ = mantissa
	_ = exp
	_ = neg
	_ = trunc
	_ = hex
	_ = n
	_ = ok
	if !ok {
		return 0, n, syntaxError(fnParseFloat, s)
	}
	if hex {
		hf, herr := atofHex(moxierun.Reslice(s, int32(0), int32(n)), &float32info, mantissa, exp, neg, trunc)
		_ = hf
		_ = herr
		return float32(hf), n, herr
	}
	if optimize {

		if !trunc {
			if xe, xok := atof32exact(mantissa, exp, neg); xok {
				return xe, n, nil
			}
		}
		le, lok := eiselLemire32(mantissa, exp, neg)
		_ = le
		_ = lok
		if lok {
			if !trunc {
				return le, n, nil
			}

			up, uok := eiselLemire32(mantissa+1, exp, neg)
			_ = up
			_ = uok
			if uok && le == up {
				return le, n, nil
			}
		}
	}

	d := newDecimal()
	_ = d
	if !d.set(moxierun.Reslice(s, int32(0), int32(n))) {
		return 0, n, syntaxError(fnParseFloat, s)
	}
	b, ovf := d.floatBits(&float32info)
	_ = b
	_ = ovf
	if ovf {
		return math.Float32frombits(uint32(b)), n, rangeError(fnParseFloat, s)
	}
	return math.Float32frombits(uint32(b)), n, nil
}

func atof64(s []byte) (ret float64, ret1 int32, rerr error) {
	float64info := floatInfo{52, 11, -1023}
	_ = float64info
	if val, sn, sok := special(s); sok {
		return val, sn, nil
	}
	mantissa, exp, neg, trunc, hex, n, ok := readFloat(s)
	_ = mantissa
	_ = exp
	_ = neg
	_ = trunc
	_ = hex
	_ = n
	_ = ok
	if !ok {
		return 0, n, syntaxError(fnParseFloat, s)
	}
	if hex {
		hf, herr := atofHex(moxierun.Reslice(s, int32(0), int32(n)), &float64info, mantissa, exp, neg, trunc)
		_ = hf
		_ = herr
		return hf, n, herr
	}
	if optimize {

		if !trunc {
			if xe, xok := atof64exact(mantissa, exp, neg); xok {
				return xe, n, nil
			}
		}
		le, lok := eiselLemire64(mantissa, exp, neg)
		_ = le
		_ = lok
		if lok {
			if !trunc {
				return le, n, nil
			}

			up, uok := eiselLemire64(mantissa+1, exp, neg)
			_ = up
			_ = uok
			if uok && le == up {
				return le, n, nil
			}
		}
	}

	d := newDecimal()
	_ = d
	if !d.set(moxierun.Reslice(s, int32(0), int32(n))) {
		return 0, n, syntaxError(fnParseFloat, s)
	}
	b, ovf := d.floatBits(&float64info)
	_ = b
	_ = ovf
	if ovf {
		return math.Float64frombits(b), n, rangeError(fnParseFloat, s)
	}
	return math.Float64frombits(b), n, nil
}

func ParseFloat(s []byte, bitSize int32) (ret float64, rerr error) {
	f, n, err := parseFloatPrefix(s, bitSize)
	_ = f
	_ = n
	_ = err
	if n != int32(len(s)) && (err == nil || err.(*NumError).Err != ErrSyntax) {
		return 0, syntaxError(fnParseFloat, s)
	}
	return f, err
}

func parseFloatPrefix(s []byte, bitSize int32) (ret float64, ret1 int32, rerr error) {
	if bitSize == 32 {
		f, n, err := atof32(s)
		_ = f
		_ = n
		_ = err
		return float64(f), n, err
	}
	return atof64(s)
}
