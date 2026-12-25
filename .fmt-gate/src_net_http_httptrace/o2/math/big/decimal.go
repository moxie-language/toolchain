package big

import "moxieout/moxierun"

type decimal struct {
	mant []byte
	exp  int32
}

func (d *decimal) at(i int32) (rn byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*decimal).at called on nil"))
	}
	if 0 <= i && i < int32(len(d.mant)) {
		return d.mant[i]
	}
	return '0'
}

var maxShift int32 = _W - 4

func (x *decimal) init(m []Word, shift int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*decimal).init called on nil"))
	}

	if int32(len(m)) == 0 {
		x.mant = moxierun.Resize(x.mant, 0)
		x.exp = 0
		return
	}

	if shift < 0 {
		ntz := natTrailingZeroBits(m)
		_ = ntz
		sh := uint32(-shift)
		_ = sh
		if sh >= ntz {
			sh = ntz
		}
		m = natRsh([]Word(nil), m, sh)
		shift += int32(sh)
	}

	if shift > 0 {
		m = natLsh([]Word(nil), m, uint32(shift))
		shift = 0
	}

	s := natUtoa(m, 10)
	_ = s
	var n int32 = int32(len(s))
	_ = n
	x.exp = n

	for n > 0 && s[n-1] == '0' {
		n--
	}
	x.mant = moxierun.Push(moxierun.Resize(x.mant, 0), moxierun.Reslice(s, int32(0), int32(n))...)

	if shift < 0 {
		for shift < -maxShift {
			rsh(x, uint32(maxShift))
			shift += maxShift
		}
		rsh(x, uint32(-shift))
	}
}

func rsh(x *decimal, s uint32) {
	var r int32 = 0
	_ = r
	var n Word
	_ = n
	for n>>s == 0 && r < int32(len(x.mant)) {
		ch := Word(x.mant[r])
		_ = ch
		r++
		n = n*10 + ch - '0'
	}
	if n == 0 {

		x.mant = moxierun.Resize(x.mant, 0)
		return
	}
	for n>>s == 0 {
		r++
		n *= 10
	}
	x.exp += 1 - r
	var w int32 = 0
	_ = w
	mask := Word(1)<<s - 1
	_ = mask
	for r < int32(len(x.mant)) {
		ch := Word(x.mant[r])
		_ = ch
		r++
		d := n >> s
		_ = d
		n &= mask
		x.mant[w] = byte(d + '0')
		w++
		n = n*10 + ch - '0'
	}

	for n > 0 && w < int32(len(x.mant)) {
		d := n >> s
		_ = d
		n &= mask
		x.mant[w] = byte(d + '0')
		w++
		n = n * 10
	}

	x.mant = moxierun.Resize(x.mant, w)

	for n > 0 {
		d := n >> s
		_ = d
		n &= mask
		x.mant = moxierun.Push(x.mant, byte(d+'0'))
		n = n * 10
	}
	trim(x)
}

func (x decimal) String() (rs string) {
	if int32(len(x.mant)) == 0 {
		return string(moxierun.Lit("0"))
	}
	var buf []byte
	_ = buf
	switch {
	case x.exp <= 0:

		buf = make([]byte, 0, 2+(-x.exp)+int32(len(x.mant)))
		buf = moxierun.Push(buf, moxierun.Lit("0.")...)
		buf = appendZeros(buf, -x.exp)
		buf = moxierun.Push(buf, x.mant...)
	case x.exp < int32(len(x.mant)):

		buf = make([]byte, 0, 1+int32(len(x.mant)))
		buf = moxierun.Push(buf, moxierun.Reslice(x.mant, int32(0), int32(x.exp))...)
		buf = moxierun.Push(buf, '.')
		buf = moxierun.Push(buf, moxierun.Reslice(x.mant, int32(x.exp), int32(len(x.mant)))...)
	default:

		buf = make([]byte, 0, x.exp)
		buf = moxierun.Push(buf, x.mant...)
		buf = appendZeros(buf, x.exp-int32(len(x.mant)))
	}
	return string(buf)
}

func appendZeros(buf []byte, n int32) (rb []byte) {
	for ; n > 0; n-- {
		buf = moxierun.Push(buf, '0')
	}
	return []byte(buf)
}

func shouldRoundUp(x *decimal, n int32) (rok bool) {
	if x.mant[n] == '5' && n+1 == int32(len(x.mant)) {

		return n > 0 && (x.mant[n-1]-'0')&1 != 0
	}

	return x.mant[n] >= '5'
}

func (x *decimal) round(n int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*decimal).round called on nil"))
	}
	if n < 0 || n >= int32(len(x.mant)) {
		return
	}
	if shouldRoundUp(x, n) {
		x.roundUp(n)
	} else {
		x.roundDown(n)
	}
}

func (x *decimal) roundUp(n int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*decimal).roundUp called on nil"))
	}
	if n < 0 || n >= int32(len(x.mant)) {
		return
	}

	for n > 0 && x.mant[n-1] >= '9' {
		n--
	}
	if n == 0 {

		x.mant[0] = '1'
		x.mant = moxierun.Resize(x.mant, 1)
		x.exp++
		return
	}

	x.mant[n-1]++
	x.mant = moxierun.Resize(x.mant, n)

}

func (x *decimal) roundDown(n int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*decimal).roundDown called on nil"))
	}
	if n < 0 || n >= int32(len(x.mant)) {
		return
	}
	x.mant = moxierun.Resize(x.mant, n)
	trim(x)
}

func trim(x *decimal) {
	var i int32 = int32(len(x.mant))
	_ = i
	for i > 0 && x.mant[i-1] == '0' {
		i--
	}
	x.mant = moxierun.Resize(x.mant, i)
	if i == 0 {
		x.exp = 0
	}
}
