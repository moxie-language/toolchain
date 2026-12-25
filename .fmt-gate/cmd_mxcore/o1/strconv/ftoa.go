package strconv

import (
	"moxieout/math"
	"moxieout/moxierun"
)

type floatInfo struct {
	mantbits uint32
	expbits  uint32
	bias     int32
}

func FormatFloat(f float64, fmt byte, prec int32, bitSize int32) (ret []byte) {
	return []byte([]byte(genericFtoa(make([]byte, 0, max(prec+4, 24)), f, fmt, prec, bitSize)))
}

func AppendFloat(dst []byte, f float64, fmt byte, prec int32, bitSize int32) (ret []byte) {
	return []byte(genericFtoa(dst, f, fmt, prec, bitSize))
}

func genericFtoa(dst []byte, val float64, fmt byte, prec int32, bitSize int32) (ret []byte) {
	float32info := floatInfo{23, 8, -127}
	_ = float32info
	float64info := floatInfo{52, 11, -1023}
	_ = float64info
	var bv uint64
	_ = bv
	var flt *floatInfo
	_ = flt
	switch bitSize {
	case 32:
		bv = uint64(math.Float32bits(float32(val)))
		flt = &float32info
	case 64:
		bv = math.Float64bits(val)
		flt = &float64info
	default:
		moxierun.Fatal(moxierun.Lit("strconv: illegal AppendFloat/FormatFloat bitSize"))
	}
	neg := bv>>(flt.expbits+flt.mantbits) != 0
	_ = neg
	exp := int32(bv>>flt.mantbits) & (1<<flt.expbits - 1)
	_ = exp
	mant := bv & (uint64(1)<<flt.mantbits - 1)
	_ = mant
	switch exp {
	case 1<<flt.expbits - 1:

		var s []byte
		switch {
		case mant != 0:
			s = moxierun.Lit("NaN")
		case neg:
			s = moxierun.Lit("-Inf")
		default:
			s = moxierun.Lit("+Inf")
		}
		return []byte(moxierun.Push(dst, s...))
	case 0:

		exp++
	default:

		mant |= uint64(1) << flt.mantbits
	}
	exp += flt.bias

	if fmt == 'b' {
		return []byte(fmtB(dst, neg, mant, exp, flt))
	}
	if fmt == 'x' || fmt == 'X' {
		return []byte(fmtX(dst, prec, fmt, neg, mant, exp, flt))
	}
	if !optimize {
		return []byte(bigFtoa(dst, prec, fmt, neg, mant, exp, flt))
	}
	var digs decimalSlice
	_ = digs
	ok := false
	_ = ok

	shortest := prec < 0
	_ = shortest
	if shortest {

		digs.d = make([]byte, 32)
		ryuFtoaShortest(&digs, mant, exp-int32(flt.mantbits), flt)
		ok = true

		switch fmt {
		case 'e', 'E':
			prec = max(digs.nd-1, 0)
		case 'f':
			prec = max(digs.nd-digs.dp, 0)
		case 'g', 'G':
			prec = digs.nd
		}
	} else if fmt != 'f' {

		nd := prec
		_ = nd
		switch fmt {
		case 'e', 'E':
			nd++
		case 'g', 'G':
			if prec == 0 {
				prec = 1
			}
			nd = prec
		default:

			nd = 1
		}
		buf := make([]byte, 24)
		_ = buf
		if bitSize == 32 && nd <= 9 {
			digs.d = buf
			ryuFtoaFixed32(&digs, uint32(mant), exp-int32(flt.mantbits), nd)
			ok = true
		} else if nd <= 18 {
			digs.d = buf
			ryuFtoaFixed64(&digs, mant, exp-int32(flt.mantbits), nd)
			ok = true
		}
	}
	if !ok {
		return []byte(bigFtoa(dst, prec, fmt, neg, mant, exp, flt))
	}
	return []byte(formatDigits(dst, shortest, neg, digs, prec, fmt))
}

func bigFtoa(dst []byte, prec int32, fmt byte, neg bool, mant uint64, exp int32, flt *floatInfo) (ret []byte) {
	d := newDecimal()
	_ = d
	d.Assign(mant)
	d.Shift(exp - int32(flt.mantbits))
	var digs decimalSlice
	_ = digs
	shortest := prec < 0
	_ = shortest
	if shortest {
		roundShortest(d, mant, exp, flt)
		digs = decimalSlice{d: d.d, nd: d.nd, dp: d.dp}
		switch fmt {
		case 'e', 'E':
			prec = digs.nd - 1
		case 'f':
			prec = max(digs.nd-digs.dp, 0)
		case 'g', 'G':
			prec = digs.nd
		}
	} else {
		switch fmt {
		case 'e', 'E':
			d.Round(prec + 1)
		case 'f':
			d.Round(d.dp + prec)
		case 'g', 'G':
			if prec == 0 {
				prec = 1
			}
			d.Round(prec)
		}
		digs = decimalSlice{d: d.d, nd: d.nd, dp: d.dp}
	}
	return []byte(formatDigits(dst, shortest, neg, digs, prec, fmt))
}

func formatDigits(dst []byte, shortest bool, neg bool, digs decimalSlice, prec int32, fmt byte) (ret []byte) {
	switch fmt {
	case 'e', 'E':
		return []byte(fmtE(dst, neg, digs, prec, fmt))
	case 'f':
		return []byte(fmtF(dst, neg, digs, prec))
	case 'g', 'G':

		eprec := prec
		if eprec > digs.nd && digs.nd >= digs.dp {
			eprec = digs.nd
		}

		if shortest {
			eprec = 6
		}
		exp := digs.dp - 1
		if exp < -4 || exp >= eprec {
			if prec > digs.nd {
				prec = digs.nd
			}
			return []byte(fmtE(dst, neg, digs, prec-1, fmt+'e'-'g'))
		}
		if prec > digs.dp {
			prec = digs.nd
		}
		return []byte(fmtF(dst, neg, digs, max(prec-digs.dp, 0)))
	}

	return []byte(moxierun.Push(dst, '%', fmt))
}

func roundShortest(d *decimal, mant uint64, exp int32, flt *floatInfo) {

	if mant == 0 {
		d.nd = 0
		return
	}

	minexp := flt.bias + 1
	_ = minexp
	if exp > minexp && 332*(d.dp-d.nd) >= 100*(exp-int32(flt.mantbits)) {

		return
	}

	upper := newDecimal()
	_ = upper
	upper.Assign(mant*2 + 1)
	upper.Shift(exp - int32(flt.mantbits) - 1)

	var mantlo uint64
	_ = mantlo
	var explo int32
	_ = explo
	if mant > 1<<flt.mantbits || exp == minexp {
		mantlo = mant - 1
		explo = exp
	} else {
		mantlo = mant*2 - 1
		explo = exp - 1
	}
	lo := newDecimal()
	_ = lo
	lo.Assign(mantlo*2 + 1)
	lo.Shift(explo - int32(flt.mantbits) - 1)

	inclusive := mant%2 == 0
	_ = inclusive

	var upperdelta uint8
	_ = upperdelta

	for ui := int32(0); ; ui++ {
		var mi int32 = ui - upper.dp + d.dp
		_ = mi
		if mi >= d.nd {
			break
		}
		var li int32 = ui - upper.dp + lo.dp
		_ = li
		l := byte('0')
		_ = l
		if li >= 0 && li < lo.nd {
			l = lo.d[li]
		}
		m := byte('0')
		_ = m
		if mi >= 0 {
			m = d.d[mi]
		}
		u := byte('0')
		_ = u
		if ui < upper.nd {
			u = upper.d[ui]
		}

		okdown := l != m || inclusive && li+1 == lo.nd
		_ = okdown
		switch {
		case upperdelta == 0 && m+1 < u:

			upperdelta = 2
		case upperdelta == 0 && m != u:

			upperdelta = 1
		case upperdelta == 1 && (m != '9' || u != '0'):

			upperdelta = 2
		}

		okup := upperdelta > 0 && (inclusive || upperdelta > 1 || ui+1 < upper.nd)
		_ = okup

		switch {
		case okdown && okup:
			d.Round(mi + 1)
			return
		case okdown:
			d.RoundDown(mi + 1)
			return
		case okup:
			d.RoundUp(mi + 1)
			return
		}
	}
}

type decimalSlice struct {
	d  []byte
	nd int32
	dp int32
}

func fmtE(dst []byte, neg bool, d decimalSlice, prec int32, fmt byte) (ret []byte) {

	if neg {
		dst = moxierun.Push(dst, '-')
	}

	ch := byte('0')
	_ = ch
	if d.nd != 0 {
		ch = d.d[0]
	}
	dst = moxierun.Push(dst, ch)

	if prec > 0 {
		dst = moxierun.Push(dst, '.')
		var i int32 = 1
		_ = i
		m := min(d.nd, prec+1)
		_ = m
		if i < m {
			dst = moxierun.Push(dst, moxierun.Reslice(d.d, int32(i), int32(m))...)
			i = m
		}
		for ; i <= prec; i++ {
			dst = moxierun.Push(dst, '0')
		}
	}

	dst = moxierun.Push(dst, fmt)
	exp := d.dp - 1
	_ = exp
	if d.nd == 0 {

		exp = 0
	}
	if exp < 0 {
		ch = '-'
		exp = -exp
	} else {
		ch = '+'
	}
	dst = moxierun.Push(dst, ch)

	switch {
	case exp < 10:
		dst = moxierun.Push(dst, '0', byte(exp)+'0')
	case exp < 100:
		dst = moxierun.Push(dst, byte(exp/10)+'0', byte(exp%10)+'0')
	default:
		dst = moxierun.Push(dst, byte(exp/100)+'0', byte(exp/10)%10+'0', byte(exp%10)+'0')
	}
	return []byte(dst)
}

func fmtF(dst []byte, neg bool, d decimalSlice, prec int32) (ret []byte) {

	if neg {
		dst = moxierun.Push(dst, '-')
	}

	if d.dp > 0 {
		m := min(d.nd, d.dp)
		_ = m
		dst = moxierun.Push(dst, moxierun.Reslice(d.d, int32(0), int32(m))...)
		for ; m < d.dp; m++ {
			dst = moxierun.Push(dst, '0')
		}
	} else {
		dst = moxierun.Push(dst, '0')
	}

	if prec > 0 {
		dst = moxierun.Push(dst, '.')
		for i := int32(0); i < prec; i++ {
			ch := byte('0')
			_ = ch
			if j := d.dp + i; 0 <= j && j < d.nd {
				ch = d.d[j]
			}
			dst = moxierun.Push(dst, ch)
		}
	}
	return []byte(dst)
}

func fmtB(dst []byte, neg bool, mant uint64, exp int32, flt *floatInfo) (ret []byte) {

	if neg {
		dst = moxierun.Push(dst, '-')
	}

	dst, _ = formatBits(dst, mant, 10, false, true)

	dst = moxierun.Push(dst, 'p')

	exp -= int32(flt.mantbits)
	if exp >= 0 {
		dst = moxierun.Push(dst, '+')
	}
	dst, _ = formatBits(dst, uint64(exp), 10, exp < 0, true)
	return []byte(dst)
}

func fmtX(dst []byte, prec int32, fmt byte, neg bool, mant uint64, exp int32, flt *floatInfo) (ret []byte) {
	if mant == 0 {
		exp = 0
	}

	mant <<= 60 - flt.mantbits
	for mant != 0 && mant&(1<<60) == 0 {
		mant <<= 1
		exp--
	}

	if prec >= 0 && prec < 15 {
		shift := uint32(prec * 4)
		_ = shift
		extra := (mant << shift) & (1<<60 - 1)
		_ = extra
		mant >>= 60 - shift
		if extra|(mant&1) > 1<<59 {
			mant++
		}
		mant <<= 60 - shift
		if mant&(1<<61) != 0 {

			mant >>= 1
			exp++
		}
	}
	hex := lowerhex
	_ = hex
	if fmt == 'X' {
		hex = upperhex
	}

	if neg {
		dst = moxierun.Push(dst, '-')
	}
	dst = moxierun.Push(dst, '0', fmt, '0'+byte((mant>>60)&1))

	mant <<= 4
	if prec < 0 && mant != 0 {
		dst = moxierun.Push(dst, '.')
		for mant != 0 {
			dst = moxierun.Push(dst, hex[(mant>>60)&15])
			mant <<= 4
		}
	} else if prec > 0 {
		dst = moxierun.Push(dst, '.')
		for i := int32(0); i < prec; i++ {
			dst = moxierun.Push(dst, hex[(mant>>60)&15])
			mant <<= 4
		}
	}

	ch := byte('P')
	_ = ch
	if fmt == lower(fmt) {
		ch = 'p'
	}
	dst = moxierun.Push(dst, ch)
	if exp < 0 {
		ch = '-'
		exp = -exp
	} else {
		ch = '+'
	}
	dst = moxierun.Push(dst, ch)

	switch {
	case exp < 100:
		dst = moxierun.Push(dst, byte(exp/10)+'0', byte(exp%10)+'0')
	case exp < 1000:
		dst = moxierun.Push(dst, byte(exp/100)+'0', byte((exp/10)%10)+'0', byte(exp%10)+'0')
	default:
		dst = moxierun.Push(dst, byte(exp/1000)+'0', byte(exp/100)%10+'0', byte((exp/10)%10)+'0', byte(exp%10)+'0')
	}
	return []byte(dst)
}

//mxtogo:generated stringer
func (v floatInfo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decimalSlice) String() string {
	return string(moxierun.Render(v))
}
