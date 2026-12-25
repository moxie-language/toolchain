package mxexact

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"unsafe"
)

type Int struct {
	W   []uint64
	Neg bool
}

type Rat struct {
	Num Int
	Den Int
}

func magTrim(w []uint64) (r []uint64) {
	var n int32 = int32(len(w))
	_ = n
	for n > 0 && w[n-1] == 0 {
		n--
	}
	if n == int32(len(w)) {
		return w
	}
	return moxierun.Resize(w, n)
}

func magCmp(x []uint64, y []uint64) (c int32) {
	if int32(len(x)) != int32(len(y)) {
		if int32(len(x)) < int32(len(y)) {
			return -1
		}
		return 1
	}
	for i := int32(int32(len(x)) - 1); i >= 0; i-- {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func magCmpLen(x []uint64, n int32, y []uint64) (c int32) {
	if n != int32(len(y)) {
		if n < int32(len(y)) {
			return -1
		}
		return 1
	}
	for i := n - 1; i >= 0; i-- {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func magBitLen(x []uint64) (n int32) {
	if int32(len(x)) == 0 {
		return 0
	}
	return (int32(len(x))-1)*64 + 64 - mxutil.LeadingZeros64(x[int32(len(x))-1])
}

func magBit(x []uint64, i int32) (b uint64) {
	if i < 0 {
		return 0
	}
	w := i >> 6
	_ = w
	if w >= int32(len(x)) {
		return 0
	}
	return (x[w] >> (uint32(i) & 63)) & 1
}

func magLowBitsNZ(x []uint64, n int32) (nz bool) {
	for i := int32(0); i < n; i++ {
		if magBit(x, i) != 0 {
			return true
		}
	}
	return false
}

func magAdd(x []uint64, y []uint64) (r []uint64) {
	var n int32 = int32(len(x))
	_ = n
	if int32(len(y)) > n {
		n = int32(len(y))
	}
	r = make([]uint64, n+1)
	var carry uint64
	_ = carry
	for i := int32(0); i < n; i++ {
		var xi, yi uint64
		_ = xi
		_ = yi
		if i < int32(len(x)) {
			xi = x[i]
		}
		if i < int32(len(y)) {
			yi = y[i]
		}
		s, c := mxutil.Add64(xi, yi, 0)
		_ = s
		_ = c
		var c2 uint64
		_ = c2
		r[i], c2 = mxutil.Add64(s, carry, 0)
		carry = c + c2
	}
	r[n] = carry
	return magTrim(r)
}

func magSub(x []uint64, y []uint64) (r []uint64) {
	r = make([]uint64, int32(len(x)))
	var borrow uint64
	_ = borrow
	for i := int32(0); i < int32(len(x)); i++ {
		var yi uint64
		_ = yi
		if i < int32(len(y)) {
			yi = y[i]
		}
		d, b := mxutil.Sub64(x[i], yi, borrow)
		_ = d
		_ = b
		r[i] = d
		borrow = b
	}
	return magTrim(r)
}

func magMul(x []uint64, y []uint64) (r []uint64) {
	if int32(len(x)) == 0 || int32(len(y)) == 0 {
		return nil
	}
	r = make([]uint64, int32(len(x))+int32(len(y)))
	for i := int32(0); i < int32(len(x)); i++ {
		xi := x[i]
		_ = xi
		if xi == 0 {
			continue
		}
		var carry uint64
		_ = carry
		for j := int32(0); j < int32(len(y)); j++ {
			hi, lo := mxutil.Mul64(xi, y[j])
			_ = hi
			_ = lo
			lo, c := mxutil.Add64(lo, r[i+j], 0)
			_ = lo
			_ = c
			hi += c
			lo, c = mxutil.Add64(lo, carry, 0)
			hi += c
			r[i+j] = lo
			carry = hi
		}
		r[i+int32(len(y))] = carry
	}
	return magTrim(r)
}

func magShl(x []uint64, n uint32) (r []uint64) {
	if int32(len(x)) == 0 {
		return nil
	}
	words := int32(n >> 6)
	_ = words
	sh := uint32(n & 63)
	_ = sh
	r = make([]uint64, int32(len(x))+words+1)
	for i := int32(0); i < int32(len(x)); i++ {
		v := x[i]
		_ = v
		if sh == 0 {
			r[i+words] = v
			continue
		}
		r[i+words] = r[i+words] | (v << sh)
		r[i+words+1] = v >> (64 - sh)
	}
	return magTrim(r)
}

func magShr(x []uint64, n uint32) (r []uint64) {
	words := int32(n >> 6)
	_ = words
	sh := uint32(n & 63)
	_ = sh
	if words >= int32(len(x)) {
		return nil
	}
	var m int32 = int32(len(x)) - words
	_ = m
	r = make([]uint64, m)
	for i := int32(0); i < m; i++ {
		src := words + i
		_ = src
		v := x[src] >> sh
		_ = v
		if sh != 0 && src+1 < int32(len(x)) {
			v = v | (x[src+1] << (64 - sh))
		}
		r[i] = v
	}
	return magTrim(r)
}

func magShr1InPlace(x []uint64) (r []uint64) {
	var carry uint64
	_ = carry
	for i := int32(int32(len(x)) - 1); i >= 0; i-- {
		c := x[i] << 63
		_ = c
		x[i] = (x[i] >> 1) | carry
		carry = c
	}
	return magTrim(x)
}

func magEven(x []uint64) (ok bool) { return int32(len(x)) == 0 || x[0]&1 == 0 }

func magSubInPlace(x []uint64, y []uint64) (r []uint64) {
	var borrow uint64
	_ = borrow
	for i := int32(0); i < int32(len(x)); i++ {
		var yi uint64
		_ = yi
		if i < int32(len(y)) {
			yi = y[i]
		}
		var b uint64
		_ = b
		x[i], b = mxutil.Sub64(x[i], yi, borrow)
		borrow = b
	}
	return magTrim(x)
}

func magDivWord(x []uint64, d uint64) (q []uint64, rem uint64) {
	q = make([]uint64, int32(len(x)))
	var r uint64
	_ = r
	for i := int32(int32(len(x)) - 1); i >= 0; i-- {
		q[i], r = mxutil.Div64(r, x[i], d)
	}
	return moxierun.Clone(magTrim(q)), r
}

func magDivMod(x []uint64, y []uint64) (q []uint64, r []uint64) {
	nb := magBitLen(x)
	_ = nb
	ny := magBitLen(y)
	_ = ny
	if nb == 0 || ny == 0 {
		return nil, nil
	}
	if nb < ny {
		return nil, moxierun.Clone(x)
	}
	q = make([]uint64, (nb+63)/64)

	rb := make([]uint64, int32(len(y))+2)
	_ = rb
	rlen := int32(0)
	_ = rlen
	for i := nb - 1; i >= 0; i-- {
		var carry uint64
		_ = carry
		for k := int32(0); k < rlen; k++ {
			c := rb[k] >> 63
			_ = c
			rb[k] = (rb[k] << 1) | carry
			carry = c
		}
		if carry != 0 {
			rb[rlen] = 1
			rlen++
		}
		if magBit(x, i) != 0 {
			if rlen == 0 {
				rb[0] = 1
				rlen = 1
			} else {
				rb[0] = rb[0] | 1
			}
		}
		if magCmpLen(rb, rlen, y) >= 0 {
			var borrow uint64
			_ = borrow
			for k := int32(0); k < int32(len(y)); k++ {
				var b uint64
				_ = b
				rb[k], b = mxutil.Sub64(rb[k], y[k], borrow)
				borrow = b
			}
			if int32(len(y)) < rlen {
				rb[int32(len(y))] = rb[int32(len(y))] - borrow
			}
			for rlen > 0 && rb[rlen-1] == 0 {
				rlen--
			}
			q[i>>6] = q[i>>6] | (uint64(1) << (uint32(i) & 63))
		}
	}
	r = moxierun.Resize(rb, rlen)
	return moxierun.Clone(magTrim(q)), moxierun.Clone(r)
}

func magGCD(a []uint64, b []uint64) (g []uint64) {
	if int32(len(a)) == 0 {
		return b
	}
	if int32(len(b)) == 0 {
		return a
	}
	x := magClone(a)
	_ = x
	y := magClone(b)
	_ = y
	var sh uint32
	_ = sh
	for magEven(x) && magEven(y) {
		x = magShr1InPlace(x)
		y = magShr1InPlace(y)
		sh++
	}
	for int32(len(x)) != 0 {
		for magEven(x) {
			x = magShr1InPlace(x)
		}
		for magEven(y) {
			y = magShr1InPlace(y)
		}
		if magCmp(x, y) >= 0 {
			x = magSubInPlace(x, y)
		} else {
			y = magSubInPlace(y, x)
		}
	}
	return magShl(y, sh)
}

func magClone(x []uint64) (r []uint64) {
	r = make([]uint64, int32(len(x)))
	for i := int32(0); i < int32(len(x)); i++ {
		r[i] = x[i]
	}
	return r
}

func magIsOne(x []uint64) (ok bool) { return int32(len(x)) == 1 && x[0] == 1 }

func magDecimal(x []uint64) (s []byte) {
	if int32(len(x)) == 0 {
		return moxierun.Lit("0")
	}

	nch := (magBitLen(x)+62)/63 + 1
	_ = nch
	chunks := make([]uint64, nch)
	_ = chunks
	n := int32(0)
	_ = n
	cur := x
	_ = cur
	for int32(len(cur)) > 0 {
		q, rem := magDivWord(cur, 10000000000000000000)
		_ = q
		_ = rem
		chunks[n] = rem
		n++
		cur = q
	}
	buf := make([]byte, n*20)
	_ = buf
	i := int32(0)
	_ = i
	for k := n - 1; k >= 0; k-- {
		v := chunks[k]
		_ = v
		if k == n-1 {
			dv := uint64(1000000000000000000)
			_ = dv
			for dv > 0 && v < dv {
				dv = dv / 10
			}
			if dv == 0 {
				buf[i] = '0'
				i++
			}
			for dv > 0 {
				buf[i] = byte('0' + v/dv)
				v = v % dv
				dv = dv / 10
				i++
			}
			continue
		}
		dv2 := uint64(1000000000000000000)
		_ = dv2
		for j := int32(0); j < 19; j++ {
			buf[i] = byte('0' + v/dv2)
			i++
			v = v % dv2
			dv2 = dv2 / 10
		}
	}
	return []byte(moxierun.Reslice(buf, int32(0), int32(i)))
}

func magParse(s []byte, base uint32) (x []uint64, ok bool) {
	if base < 2 || base > 16 {
		return nil, false
	}

	nl := int32(int32(len(s))/19) + 2
	_ = nl
	x = make([]uint64, nl)
	n := int32(0)
	_ = n
	m := uint64(base)
	_ = m
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c == '_' {
			continue
		}
		var d uint64
		_ = d
		switch {
		case c >= '0' && c <= '9':
			d = uint64(c - '0')
		case c >= 'a' && c <= 'f':
			d = uint64(c-'a') + 10
		case c >= 'A' && c <= 'F':
			d = uint64(c-'A') + 10
		default:
			return nil, false
		}
		if d >= m {
			return nil, false
		}
		var carry uint64 = d
		_ = carry
		for k := int32(0); k < n; k++ {
			hi, lo := mxutil.Mul64(x[k], m)
			_ = hi
			_ = lo
			var c2 uint64
			_ = c2
			x[k], c2 = mxutil.Add64(lo, carry, 0)
			carry = hi + c2
		}
		if carry != 0 {
			x[n] = carry
			n++
		}
	}
	return moxierun.Clone(magTrim(x)), true
}

func FromU64(v uint64) (x Int) {
	if v == 0 {
		return
	}
	x.W = []uint64{v}
	return
}

func FromI64(v int64) (x Int) {
	if v == 0 {
		return
	}
	if v < 0 {
		x.Neg = true
		x.W = []uint64{uint64(-(v + 1)) + 1}
		return
	}
	x.W = []uint64{uint64(v)}
	return
}

func ParseInt(s []byte, base uint32) (x Int, ok bool) {
	i := int32(0)
	_ = i
	if int32(len(s)) > 0 && (s[0] == '-' || s[0] == '+') {
		x.Neg = s[0] == '-'
		i = 1
	}
	var m []uint64
	_ = m
	m, ok = magParse([]byte(s[i:]), base)
	if !ok {
		return moxierun.Clone(Int{}), false
	}
	x.W = m
	if int32(len(x.W)) == 0 {
		x.Neg = false
	}
	return x, ok
}

func (x *Int) IsZero() (ok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).IsZero called on nil"))
	}
	return int32(len(x.W)) == 0
}

func (x *Int) Sign() (s int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Sign called on nil"))
	}
	if int32(len(x.W)) == 0 {
		return 0
	}
	if x.Neg {
		return -1
	}
	return 1
}

func (x *Int) BitLen() (n int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).BitLen called on nil"))
	}
	return magBitLen(x.W)
}

func (x *Int) Cmp(y *Int) (c int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Cmp called on nil"))
	}
	if x.Neg != y.Neg {
		if x.Neg {
			return -1
		}
		return 1
	}
	c = magCmp(x.W, y.W)
	if x.Neg {
		return -c
	}
	return c
}

func (x *Int) Add(y *Int) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Add called on nil"))
	}
	if x.Neg == y.Neg {
		r.W = magAdd(x.W, y.W)
		r.Neg = x.Neg && int32(len(r.W)) != 0
		return
	}
	c := magCmp(x.W, y.W)
	_ = c
	if c == 0 {
		return
	}
	if c > 0 {
		r.W = magSub(x.W, y.W)
		r.Neg = x.Neg
	} else {
		r.W = magSub(y.W, x.W)
		r.Neg = y.Neg
	}
	return
}

func (x *Int) Negated() (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Negated called on nil"))
	}
	if int32(len(x.W)) == 0 {
		return
	}
	r.W = x.W
	r.Neg = !x.Neg
	return
}

func (x *Int) Sub(y *Int) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Sub called on nil"))
	}
	ny := Int{W: y.W, Neg: !y.Neg}
	_ = ny
	return x.Add(&ny)
}

func (x *Int) Mul(y *Int) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Mul called on nil"))
	}
	r.W = magMul(x.W, y.W)
	if int32(len(r.W)) == 0 {
		return
	}
	r.Neg = x.Neg != y.Neg
	return
}

func (x *Int) Quo(y *Int) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Quo called on nil"))
	}
	if int32(len(y.W)) == 0 {
		return
	}
	q, _ := magDivMod(x.W, y.W)
	_ = q
	r.W = q
	if int32(len(r.W)) != 0 {
		r.Neg = x.Neg != y.Neg
	}
	return
}

func (x *Int) Rem(y *Int) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Rem called on nil"))
	}
	if int32(len(y.W)) == 0 {
		return
	}
	_, m := magDivMod(x.W, y.W)
	_ = m
	r.W = m
	if int32(len(r.W)) != 0 {
		r.Neg = x.Neg
	}
	return
}

func twos(x *Int, w int32) (z []uint64) {
	z = make([]uint64, w)
	for i := int32(0); i < int32(len(x.W)) && i < w; i++ {
		z[i] = x.W[i]
	}
	if !x.Neg {
		return
	}
	var carry uint64 = 1
	_ = carry
	for i := int32(0); i < w; i++ {
		v, c := mxutil.Add64(^z[i], carry, 0)
		_ = v
		_ = c
		z[i] = v
		carry = c
	}
	return
}

func fromTwos(z []uint64) (r Int) {
	w := int32(int32(len(z)))
	_ = w
	if z[w-1]>>63 != 0 {

		m := make([]uint64, w)
		_ = m
		var carry uint64 = 1
		_ = carry
		for i := int32(0); i < w; i++ {
			v, c := mxutil.Add64(^z[i], carry, 0)
			_ = v
			_ = c
			m[i] = v
			carry = c
		}
		r.W = magTrim(m)
		r.Neg = int32(len(r.W)) != 0
		return
	}
	return Int{W: magTrim(z)}
}

func bitOp(x *Int, y *Int, op int32) (r Int) {
	var w int32 = int32(len(x.W))
	_ = w
	if int32(len(y.W)) > w {
		w = int32(len(y.W))
	}
	w++
	a := twos(x, w)
	_ = a
	b := twos(y, w)
	_ = b
	z := make([]uint64, w)
	_ = z
	for i := int32(0); i < w; i++ {
		switch op {
		case 1:
			z[i] = a[i] & b[i]
		case 2:
			z[i] = a[i] | b[i]
		case 3:
			z[i] = a[i] ^ b[i]
		default:
			z[i] = a[i] & ^b[i]
		}
	}
	return fromTwos(z)
}

func (x *Int) And(y *Int) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).And called on nil"))
	}
	return bitOp(x, y, 1)
}

func (x *Int) Or(y *Int) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Or called on nil"))
	}
	return bitOp(x, y, 2)
}

func (x *Int) Xor(y *Int) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Xor called on nil"))
	}
	return bitOp(x, y, 3)
}

func (x *Int) AndNot(y *Int) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).AndNot called on nil"))
	}
	return bitOp(x, y, 4)
}

func (x *Int) Lsh(n uint32) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Lsh called on nil"))
	}
	r.W = magShl(x.W, n)
	r.Neg = x.Neg && int32(len(r.W)) != 0
	return
}

func (x *Int) Rsh(n uint32) (r Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Rsh called on nil"))
	}
	r.W = magShr(x.W, n)
	if int32(len(x.W)) == 0 || !x.Neg {
		return
	}

	if magLowBitsNZ(x.W, int32(n)) {
		r.W = magAdd(r.W, []uint64{1})
	}
	r.Neg = true
	return
}

func (x *Int) IsI64() (ok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).IsI64 called on nil"))
	}
	if int32(len(x.W)) > 1 {
		return false
	}
	if int32(len(x.W)) == 0 {
		return true
	}
	if x.Neg {
		return x.W[0] <= 1<<63
	}
	return x.W[0] < 1<<63
}

func (x *Int) I64() (v int64) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).I64 called on nil"))
	}
	if int32(len(x.W)) == 0 {
		return 0
	}
	v = int64(x.W[0])
	if x.Neg {
		v = -v
	}
	return
}

func (x *Int) IsU64() (ok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).IsU64 called on nil"))
	}
	return !x.Neg && int32(len(x.W)) <= 1
}

func (x *Int) U64() (v uint64) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).U64 called on nil"))
	}
	if int32(len(x.W)) == 0 {
		return 0
	}
	return x.W[0]
}

func (x Int) String() (s string) {
	m := []byte(magDecimal(x.W))
	_ = m
	if x.Neg && int32(len(x.W)) != 0 {
		return string(moxierun.Concat(moxierun.Lit("-"), []byte(m)))
	}
	return string(m)
}

func (x *Int) Float64() (f float64) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Int).Float64 called on nil"))
	}
	if int32(len(x.W)) == 0 {
		return 0
	}
	b := posRatBits(x.W, []uint64{1})
	_ = b
	if x.Neg {
		b = b | (uint64(1) << 63)
	}
	return fromBits(b)
}

var infBits = uint64(0x7FF0000000000000)

func fromBits(b uint64) (f float64) { return *(*float64)(unsafe.Pointer(&b)) }

func toBits(f float64) (b uint64) { return *(*uint64)(unsafe.Pointer(&f)) }

func RatFromF64(f float64) (r Rat, ok bool) {
	b := toBits(f)
	_ = b
	neg := b>>63 != 0
	_ = neg
	exp := int32(b>>52) & 0x7FF
	_ = exp
	frac := b & (uint64(1)<<52 - 1)
	_ = frac
	if exp == 0x7FF {
		return moxierun.Clone(Rat{}), false
	}
	if exp == 0 {
		if frac == 0 {
			return moxierun.Clone(ratZero()), true
		}

		r.Num = FromU64(frac)
		r.Den = FromU64(1)
		r.Den.W = magShl(r.Den.W, 1074)
		r.Num.Neg = neg
		return moxierun.Clone(ratNorm(r.Num, r.Den)), true
	}
	mant := frac | (uint64(1) << 52)
	_ = mant
	e := exp - 1023 - 52
	_ = e
	r.Num = FromU64(mant)
	r.Num.Neg = neg
	r.Den = FromU64(1)
	if e >= 0 {
		r.Num.W = magShl(r.Num.W, uint32(e))
	} else {
		r.Den.W = magShl(r.Den.W, uint32(-e))
	}
	return moxierun.Clone(ratNorm(r.Num, r.Den)), true
}

func ratZero() (r Rat) {
	r.Den = FromU64(1)
	return
}

func RatFromI64(v int64) (r Rat) {
	r.Num = FromI64(v)
	r.Den = FromU64(1)
	return
}

func RatFromU64(v uint64) (r Rat) {
	r.Num = FromU64(v)
	r.Den = FromU64(1)
	return
}

func FromInt(x *Int) (r Rat) {
	r.Num = *x
	r.Den = FromU64(1)
	return
}

func FromFrac(num *Int, den *Int) (r Rat) {
	if int32(len(den.W)) == 0 {
		return ratZero()
	}
	r.Num = *num
	r.Den = *den
	return ratNorm(r.Num, r.Den)
}

func ratNorm(num Int, den Int) (r Rat) {
	if int32(len(num.W)) == 0 {
		return ratZero()
	}
	if den.Neg {
		den.Neg = false
		num.Neg = !num.Neg
	}
	g := magGCD(num.W, den.W)
	_ = g
	if !magIsOne(g) {
		nq, _ := magDivMod(num.W, g)
		_ = nq
		dq, _ := magDivMod(den.W, g)
		_ = dq
		num.W = nq
		den.W = dq
	}
	r.Num = num
	r.Den = den
	return
}

func (r *Rat) Add(y *Rat) (s Rat) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).Add called on nil"))
	}
	a := r.Num.Mul(&y.Den)
	_ = a
	b := y.Num.Mul(&r.Den)
	_ = b
	n := a.Add(&b)
	_ = n
	d := r.Den.Mul(&y.Den)
	_ = d
	return ratNorm(n, d)
}

func (r *Rat) Sub(y *Rat) (s Rat) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).Sub called on nil"))
	}
	a := r.Num.Mul(&y.Den)
	_ = a
	b := y.Num.Mul(&r.Den)
	_ = b
	n := a.Sub(&b)
	_ = n
	d := r.Den.Mul(&y.Den)
	_ = d
	return ratNorm(n, d)
}

func (r *Rat) Mul(y *Rat) (s Rat) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).Mul called on nil"))
	}
	n := r.Num.Mul(&y.Num)
	_ = n
	d := r.Den.Mul(&y.Den)
	_ = d
	return ratNorm(n, d)
}

func (r *Rat) Quo(y *Rat) (s Rat) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).Quo called on nil"))
	}
	if int32(len(y.Num.W)) == 0 {
		return ratZero()
	}
	n := r.Num.Mul(&y.Den)
	_ = n
	d := r.Den.Mul(&y.Num)
	_ = d
	return ratNorm(n, d)
}

func (r *Rat) Negated() (s Rat) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).Negated called on nil"))
	}
	s.Num = r.Num.Negated()
	s.Den = r.Den
	return
}

func (r *Rat) Cmp(y *Rat) (c int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).Cmp called on nil"))
	}
	a := r.Num.Mul(&y.Den)
	_ = a
	b := y.Num.Mul(&r.Den)
	_ = b
	return a.Cmp(&b)
}

func (r *Rat) Sign() (s int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).Sign called on nil"))
	}
	return r.Num.Sign()
}

func (r *Rat) Float64() (f float64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).Float64 called on nil"))
	}
	b := posRatBits(r.Num.W, r.Den.W)
	_ = b
	if r.Num.Neg {
		b = b | (uint64(1) << 63)
	}
	return fromBits(b)
}

func (r *Rat) TruncI64() (v int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).TruncI64 called on nil"))
	}
	q, _ := magDivMod(r.Num.W, r.Den.W)
	_ = q
	x := Int{W: q, Neg: r.Num.Neg}
	_ = x
	return x.I64()
}

func (r *Rat) RatString() (s []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxexact.(*Rat).RatString called on nil"))
	}
	if magIsOne(r.Den.W) {
		return []byte(r.Num.String())
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(r.Num.String()), moxierun.Lit("/"), []byte(r.Den.String())}))
}

func (r Rat) String() (s string) { return string(r.RatString()) }

func ParseRat(s []byte) (r Rat, ok bool) {
	si := int32(0)
	_ = si
	neg := false
	_ = neg
	if int32(len(s)) > 0 && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		si = 1
	}
	body := []byte(s[si:])
	_ = body
	slash := int32(-1)
	_ = slash
	for k := int32(0); k < int32(len(body)); k++ {
		if body[k] == '/' {
			slash = k
			break
		}
	}
	if slash >= 0 {
		rnum, okn := ParseInt([]byte(body[0:slash]), 10)
		_ = rnum
		_ = okn
		rden, okd := ParseInt([]byte(body[slash+1:]), 10)
		_ = rden
		_ = okd
		if !okn || !okd || int32(len(rden.W)) == 0 {
			return moxierun.Clone(Rat{}), false
		}
		if neg {
			rnum = rnum.Negated()
		}
		return moxierun.Clone(ratNorm(rnum, rden)), true
	}

	digits := make([]byte, int32(len(body))+1)
	_ = digits
	nd := int32(0)
	_ = nd
	frac := int32(0)
	_ = frac
	seenDot := false
	_ = seenDot
	di := int32(0)
	_ = di
	for di < int32(len(body)) {
		c := body[di]
		_ = c
		if c == '_' {
			di++
			continue
		}
		if c == '.' {
			if seenDot {
				return moxierun.Clone(Rat{}), false
			}
			seenDot = true
			di++
			continue
		}
		if c < '0' || c > '9' {
			break
		}
		digits[nd] = c
		nd++
		if seenDot {
			frac++
		}
		di++
	}
	if nd == 0 {
		return moxierun.Clone(Rat{}), false
	}
	var exp int64
	_ = exp
	if di < int32(len(body)) && (body[di] == 'e' || body[di] == 'E') {
		di++
		eneg := false
		_ = eneg
		if di < int32(len(body)) && (body[di] == '-' || body[di] == '+') {
			eneg = body[di] == '-'
			di++
		}
		if di >= int32(len(body)) {
			return moxierun.Clone(Rat{}), false
		}
		var ev int64
		_ = ev
		for ; di < int32(len(body)); di++ {
			c := body[di]
			_ = c
			if c < '0' || c > '9' {
				return moxierun.Clone(Rat{}), false
			}
			ev = ev*10 + int64(c-'0')
			if ev > 100000 {
				return moxierun.Clone(Rat{}), false
			}
		}
		if eneg {
			ev = -ev
		}
		exp = ev
	} else if di < int32(len(body)) {
		return moxierun.Clone(Rat{}), false
	}
	m, okm := magParse(moxierun.Reslice(digits, int32(0), int32(nd)), 10)
	_ = m
	_ = okm
	if !okm {
		return moxierun.Clone(Rat{}), false
	}
	num := Int{W: m, Neg: neg}
	_ = num
	scale := int64(frac) - exp
	_ = scale
	if scale > 100000 || scale < -100000 {
		return moxierun.Clone(Rat{}), false
	}
	if scale > 0 {
		return moxierun.Clone(ratNorm(num, pow10(uint32(scale)))), true
	}
	if scale < 0 {
		num.W = magMul(num.W, pow10(uint32(-scale)).W)
	}
	return moxierun.Clone(ratNorm(num, FromU64(1))), true
}

func pow10(n uint32) (x Int) {
	x = FromU64(1)
	cur := FromU64(10)
	_ = cur
	for ; n > 0; n-- {
		x = x.Mul(&cur)
	}
	return
}

func posRatBits(n []uint64, d []uint64) (fbits uint64) {
	nb := magBitLen(n)
	_ = nb
	db := magBitLen(d)
	_ = db
	if nb == 0 {
		return 0
	}
	e2 := nb - db
	_ = e2
	if e2 > 1025 {
		return infBits
	}
	if e2 >= -1021 {
		s := 54 - e2
		_ = s
		var q, rmd []uint64
		_ = q
		_ = rmd
		if s >= 0 {
			q, rmd = magDivMod(magShl(n, uint32(s)), d)
		} else {
			q, rmd = magDivMod(n, magShl(d, uint32(-s)))
		}
		var qv uint64
		_ = qv
		if int32(len(q)) != 0 {
			qv = q[0]
		}
		k := int32(0)
		_ = k
		if magBitLen(q) > 53 {
			k = magBitLen(q) - 53
		}
		guard := (qv >> uint32(k-1)) & 1
		_ = guard
		sticky := (qv&(uint64(1)<<uint32(k-1)-1)) != 0 || int32(len(rmd)) != 0
		_ = sticky
		sig := qv >> uint32(k)
		_ = sig
		if guard != 0 && (sticky || sig&1 != 0) {
			sig++
		}
		if sig == uint64(1)<<53 {
			sig = uint64(1) << 52
			k++
		}
		E := 52 + k - s
		_ = E
		if E > 1023 {
			return infBits
		}
		return uint64(E+1023)<<52 | (sig & (uint64(1)<<52 - 1))
	}
	m, mrem := magDivMod(magShl(n, 1074), d)
	_ = m
	_ = mrem
	var mv uint64
	_ = mv
	if int32(len(m)) != 0 {
		mv = m[0]
	}
	roundUp := false
	_ = roundUp
	if int32(len(mrem)) != 0 {
		c := magCmp(magShl(mrem, 1), d)
		_ = c
		if c > 0 {
			roundUp = true
		} else if c == 0 && mv&1 != 0 {
			roundUp = true
		}
	}
	if roundUp {
		mv++
	}
	if mv >= uint64(1)<<52 {
		return uint64(1)<<52 | (mv - (uint64(1) << 52))
	}
	return mv
}
