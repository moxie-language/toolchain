package big

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/strconv"
)

func (x *Float) Text(format byte, prec int32) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Text called on nil"))
	}
	var limit int32 = 10
	_ = limit
	if prec > 0 {
		limit += prec
	}
	return []byte([]byte(x.Append(make([]byte, 0, limit), format, prec)))
}

func (x Float) String() (rs string) { return string(x.Text('g', 10)) }

func (x *Float) Append(buf []byte, format byte, prec int32) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Append called on nil"))
	}

	if x.neg {
		buf = moxierun.Push(buf, '-')
	}

	if x.form == inf {
		if !x.neg {
			buf = moxierun.Push(buf, '+')
		}
		return []byte(moxierun.Push(buf, moxierun.Lit("Inf")...))
	}

	switch format {
	case 'b':
		return []byte(x.fmtB(buf))
	case 'p':
		return []byte(x.fmtP(buf))
	case 'x':
		return []byte(x.fmtX(buf, prec))
	}

	var d decimal
	_ = d
	if x.form == finite {

		d.init(x.mant, int32(x.exp)-natBitLen(x.mant))
	}

	shortest := false
	_ = shortest
	if prec < 0 {
		shortest = true
		roundShortest(&d, x)

		switch format {
		case 'e', 'E':
			prec = int32(len(d.mant)) - 1
		case 'f':
			prec = max(int32(len(d.mant))-d.exp, 0)
		case 'g', 'G':
			prec = int32(len(d.mant))
		}
	} else {

		switch format {
		case 'e', 'E':

			d.round(1 + prec)
		case 'f':

			d.round(d.exp + prec)
		case 'g', 'G':
			if prec == 0 {
				prec = 1
			}
			d.round(prec)
		}
	}

	switch format {
	case 'e', 'E':
		return []byte(fmtE(buf, format, prec, d))
	case 'f':
		return []byte(fmtF(buf, prec, d))
	case 'g', 'G':

		eprec := prec
		if eprec > int32(len(d.mant)) && int32(len(d.mant)) >= d.exp {
			eprec = int32(len(d.mant))
		}

		if shortest {
			eprec = 6
		}
		exp := d.exp - 1
		if exp < -4 || exp >= eprec {
			if prec > int32(len(d.mant)) {
				prec = int32(len(d.mant))
			}
			return []byte(fmtE(buf, format+'e'-'g', prec-1, d))
		}
		if prec > d.exp {
			prec = int32(len(d.mant))
		}
		return []byte(fmtF(buf, max(prec-d.exp, 0), d))
	}

	if x.neg {
		buf = moxierun.Reslice(buf, int32(0), int32(int32(len(buf))-1))
	}
	return []byte(moxierun.Push(buf, '%', format))
}

func roundShortest(d *decimal, x *Float) {

	if int32(len(d.mant)) == 0 {
		return
	}

	mant := natSet([]Word(nil), x.mant)
	_ = mant
	exp := int32(x.exp) - natBitLen(mant)
	_ = exp
	s := natBitLen(mant) - int32(x.prec+1)
	_ = s
	switch {
	case s < 0:
		mant = natLsh(mant, mant, uint32(-s))
	case s > 0:
		mant = natRsh(mant, mant, uint32(+s))
	}
	exp += s

	var lower decimal
	_ = lower
	var tmp []Word
	_ = tmp
	lower.init(natSub(tmp, mant, _natOne()), exp)

	var upper decimal
	_ = upper
	upper.init(natAdd(tmp, mant, _natOne()), exp)

	inclusive := mant[0]&2 == 0
	_ = inclusive

	for __moxie_i, m := range d.mant {
		_ = __moxie_i
		_ = m
		var i int32 = int32(__moxie_i)
		_ = i
		l := lower.at(i)
		_ = l
		u := upper.at(i)
		_ = u

		okdown := l != m || inclusive && i+1 == int32(len(lower.mant))
		_ = okdown

		okup := m != u && (inclusive || m+1 < u || i+1 < int32(len(upper.mant)))
		_ = okup

		switch {
		case okdown && okup:
			d.round(i + 1)
			return
		case okdown:
			d.roundDown(i + 1)
			return
		case okup:
			d.roundUp(i + 1)
			return
		}
	}
}

func fmtE(buf []byte, format byte, prec int32, d decimal) (rb []byte) {

	ch := byte('0')
	_ = ch
	if int32(len(d.mant)) > 0 {
		ch = d.mant[0]
	}
	buf = moxierun.Push(buf, ch)

	if prec > 0 {
		buf = moxierun.Push(buf, '.')
		var i int32 = 1
		_ = i
		var m int32 = min(int32(len(d.mant)), prec+1)
		_ = m
		if i < m {
			buf = moxierun.Push(buf, moxierun.Reslice(d.mant, int32(i), int32(m))...)
			i = m
		}
		for ; i <= prec; i++ {
			buf = moxierun.Push(buf, '0')
		}
	}

	buf = moxierun.Push(buf, format)
	var exp int64
	_ = exp
	if int32(len(d.mant)) > 0 {
		exp = int64(d.exp) - 1
	}
	if exp < 0 {
		ch = '-'
		exp = -exp
	} else {
		ch = '+'
	}
	buf = moxierun.Push(buf, ch)

	if exp < 10 {
		buf = moxierun.Push(buf, '0')
	}
	return []byte(strconv.AppendInt(buf, exp, 10))
}

func fmtF(buf []byte, prec int32, d decimal) (rb []byte) {

	if d.exp > 0 {
		var m int32 = min(int32(len(d.mant)), d.exp)
		_ = m
		buf = moxierun.Push(buf, moxierun.Reslice(d.mant, int32(0), int32(m))...)
		for ; m < d.exp; m++ {
			buf = moxierun.Push(buf, '0')
		}
	} else {
		buf = moxierun.Push(buf, '0')
	}

	if prec > 0 {
		buf = moxierun.Push(buf, '.')
		for i := int32(0); i < prec; i++ {
			buf = moxierun.Push(buf, d.at(d.exp+i))
		}
	}
	return []byte(buf)
}

func (x *Float) fmtB(buf []byte) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).fmtB called on nil"))
	}
	if x.form == zero {
		return []byte(moxierun.Push(buf, '0'))
	}
	if debugFloat && x.form != finite {
		moxierun.Fatal(moxierun.Lit("non-finite float"))
	}

	m := x.mant
	_ = m
	switch w := uint32(int32(len(x.mant))) * uint32(_W); {
	case w < x.prec:
		m = natLsh([]Word(nil), m, uint32(x.prec-w))
	case w > x.prec:
		m = natRsh([]Word(nil), m, uint32(w-x.prec))
	}
	buf = moxierun.Push(buf, natUtoa(m, 10)...)
	buf = moxierun.Push(buf, 'p')
	e := int64(x.exp) - int64(x.prec)
	_ = e
	if e >= 0 {
		buf = moxierun.Push(buf, '+')
	}
	return []byte(strconv.AppendInt(buf, e, 10))
}

func (x *Float) fmtX(buf []byte, prec int32) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).fmtX called on nil"))
	}
	if x.form == zero {
		buf = moxierun.Push(buf, moxierun.Lit("0x0")...)
		if prec > 0 {
			buf = moxierun.Push(buf, '.')
			for i := int32(0); i < prec; i++ {
				buf = moxierun.Push(buf, '0')
			}
		}
		buf = moxierun.Push(buf, moxierun.Lit("p+00")...)
		return []byte(buf)
	}
	if debugFloat && x.form != finite {
		moxierun.Fatal(moxierun.Lit("non-finite float"))
	}

	var n uint32
	_ = n
	if prec < 0 {
		n = 1 + (x.MinPrec()-1+3)/4*4
	} else {
		n = 1 + 4*uint32(prec)
	}

	x = func() *Float {
		__moxie_recv := func() *Float {
			__moxie_recv := func() *Float {
				__moxie_recv := (&Float{})
				return __moxie_recv.SetPrec(n)
			}()
			return __moxie_recv.SetMode(x.mode)
		}()
		_ = __moxie_recv
		return __moxie_recv.Set(x)
	}()

	m := x.mant
	_ = m
	switch w := uint32(int32(len(x.mant))) * uint32(_W); {
	case w < n:
		m = natLsh([]Word(nil), m, n-w)
	case w > n:
		m = natRsh([]Word(nil), m, w-n)
	}
	exp64 := int64(x.exp) - 1
	_ = exp64
	hm := natUtoa(m, 16)
	_ = hm
	if debugFloat && hm[0] != '1' {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("incorrect mantissa: "), []byte(hm)))
	}
	buf = moxierun.Push(buf, moxierun.Lit("0x1")...)
	if int32(len(hm)) > 1 {
		buf = moxierun.Push(buf, '.')
		buf = moxierun.Push(buf, moxierun.Reslice(hm, int32(1), int32(len(hm)))...)
	}
	buf = moxierun.Push(buf, 'p')
	if exp64 >= 0 {
		buf = moxierun.Push(buf, '+')
	} else {
		exp64 = -exp64
		buf = moxierun.Push(buf, '-')
	}

	if exp64 < 10 {
		buf = moxierun.Push(buf, '0')
	}
	return []byte(strconv.AppendInt(buf, exp64, 10))
}

func (x *Float) fmtP(buf []byte) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).fmtP called on nil"))
	}
	if x.form == zero {
		return []byte(moxierun.Push(buf, '0'))
	}
	if debugFloat && x.form != finite {
		moxierun.Fatal(moxierun.Lit("non-finite float"))
	}

	m := x.mant
	_ = m
	var i int32 = 0
	_ = i
	for i < int32(len(m)) && m[i] == 0 {
		i++
	}
	m = moxierun.Reslice(m, int32(i), int32(len(m)))
	buf = moxierun.Push(buf, moxierun.Lit("0x.")...)
	buf = moxierun.Push(buf, bytes.TrimRight(natUtoa(m, 16), moxierun.Lit("0"))...)
	buf = moxierun.Push(buf, 'p')
	if x.exp >= 0 {
		buf = moxierun.Push(buf, '+')
	}
	return []byte(strconv.AppendInt(buf, int64(x.exp), 10))
}

func (x *Float) Format(s fmt.State, format rune) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Format called on nil"))
	}
	prec, hasPrec := s.Precision()
	_ = prec
	_ = hasPrec
	if !hasPrec {
		prec = 6
	}
	switch format {
	case 'e', 'E', 'f', 'b', 'p', 'x':

	case 'F':

		format = 'f'
	case 'v':

		format = 'g'
		if !hasPrec {
			prec = -1
		}
	case 'g', 'G':
		if !hasPrec {
			prec = -1
		}
	default:
		fmt.Fprintf(s, moxierun.Lit("%%!%c(*big.Float=%s)"), format, x.String())
		return
	}
	var buf []byte
	_ = buf
	buf = x.Append(buf, byte(format), prec)
	if int32(len(buf)) == 0 {
		buf = moxierun.Lit("?")
	}

	var sign []byte
	_ = sign
	switch {
	case buf[0] == '-':
		sign = moxierun.Lit("-")
		buf = moxierun.Reslice(buf, int32(1), int32(len(buf)))
	case buf[0] == '+':

		sign = moxierun.Lit("+")
		if s.Flag(' ') {
			sign = moxierun.Lit(" ")
		}
		buf = moxierun.Reslice(buf, int32(1), int32(len(buf)))
	case s.Flag('+'):
		sign = moxierun.Lit("+")
	case s.Flag(' '):
		sign = moxierun.Lit(" ")
	}
	var padding int32
	_ = padding
	if width, hasWidth := s.Width(); hasWidth && width > int32(len(sign))+int32(len(buf)) {
		padding = width - int32(len(sign)) - int32(len(buf))
	}
	switch {
	case s.Flag('0') && !x.IsInf():

		writeMultiple(s, sign, 1)
		writeMultiple(s, moxierun.Lit("0"), padding)
		s.Write(buf)
	case s.Flag('-'):

		writeMultiple(s, sign, 1)
		s.Write(buf)
		writeMultiple(s, moxierun.Lit(" "), padding)
	default:

		writeMultiple(s, moxierun.Lit(" "), padding)
		writeMultiple(s, sign, 1)
		s.Write(buf)
	}
}
