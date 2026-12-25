package big

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/math/rand"
	"moxieout/moxierun"
)

type Int struct {
	neg bool
	abs []Word
}

func _intOne() (rint *Int) { return &Int{false, _natOne()} }

func (x *Int) Sign() (rn int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Sign called on nil"))
	}

	if int32(len(x.abs)) == 0 {
		return 0
	}
	if x.neg {
		return -1
	}
	return 1
}

func (z *Int) SetInt64(x int64) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).SetInt64 called on nil"))
	}
	neg := false
	_ = neg
	if x < 0 {
		neg = true
		x = -x
	}
	z.abs = natSetUint64(z.abs, uint64(x))
	z.neg = neg
	return z
}

func (z *Int) SetUint64(x uint64) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).SetUint64 called on nil"))
	}
	z.abs = natSetUint64(z.abs, x)
	z.neg = false
	return z
}

func NewInt(x int64) (rint *Int) {

	u := uint64(x)
	_ = u
	if x < 0 {
		u = -u
	}
	var abs []Word
	_ = abs
	if x == 0 {
	} else if _W == 32 && u>>32 != 0 {
		abs = []Word{Word(u), Word(u >> 32)}
	} else {
		abs = []Word{Word(u)}
	}
	return &Int{neg: x < 0, abs: abs}
}

func (z *Int) Set(x *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Set called on nil"))
	}
	if z != x {
		z.abs = natSet(z.abs, x.abs)
		z.neg = x.neg
	}
	return z
}

func (x *Int) Bits() (rword []Word) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Bits called on nil"))
	}

	return x.abs
}

func (z *Int) SetBits(abs []Word) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).SetBits called on nil"))
	}
	z.abs = natNorm([]Word(abs))
	z.neg = false
	return z
}

func (z *Int) Abs(x *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Abs called on nil"))
	}
	z.Set(x)
	z.neg = false
	return z
}

func (z *Int) Neg(x *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Neg called on nil"))
	}
	z.Set(x)
	z.neg = int32(len(z.abs)) > 0 && !z.neg
	return z
}

func (z *Int) Add(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Add called on nil"))
	}
	neg := x.neg
	_ = neg
	if x.neg == y.neg {

		z.abs = natAdd(z.abs, x.abs, y.abs)
	} else {

		if natCmp(x.abs, y.abs) >= 0 {
			z.abs = natSub(z.abs, x.abs, y.abs)
		} else {
			neg = !neg
			z.abs = natSub(z.abs, y.abs, x.abs)
		}
	}
	z.neg = int32(len(z.abs)) > 0 && neg
	return z
}

func (z *Int) Sub(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Sub called on nil"))
	}
	neg := x.neg
	_ = neg
	if x.neg != y.neg {

		z.abs = natAdd(z.abs, x.abs, y.abs)
	} else {

		if natCmp(x.abs, y.abs) >= 0 {
			z.abs = natSub(z.abs, x.abs, y.abs)
		} else {
			neg = !neg
			z.abs = natSub(z.abs, y.abs, x.abs)
		}
	}
	z.neg = int32(len(z.abs)) > 0 && neg
	return z
}

func (z *Int) Mul(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Mul called on nil"))
	}
	z.mul(nil, x, y)
	return z
}

func (z *Int) mul(stk *stack, x *Int, y *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).mul called on nil"))
	}

	if x == y {
		z.abs = natSqr(z.abs, stk, x.abs)
		z.neg = false
		return
	}
	z.abs = natMul(z.abs, stk, x.abs, y.abs)
	z.neg = int32(len(z.abs)) > 0 && x.neg != y.neg
}

func (z *Int) MulRange(a int64, b int64) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).MulRange called on nil"))
	}
	switch {
	case a > b:
		return z.SetInt64(1)
	case a <= 0 && b >= 0:
		return z.SetInt64(0)
	}

	neg := false
	_ = neg
	if a < 0 {
		neg = (b-a)&1 == 0
		a, b = -b, -a
	}
	z.abs = natMulRange(z.abs, nil, uint64(a), uint64(b))
	z.neg = neg
	return z
}

func (z *Int) Binomial(n int64, k int64) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Binomial called on nil"))
	}
	if k > n {
		return z.SetInt64(0)
	}

	if k > n-k {
		k = n - k
	}

	var N, K, i, t Int
	_ = N
	_ = K
	_ = i
	_ = t
	N.SetInt64(n)
	K.SetInt64(k)
	z.Set(_intOne())
	for i.Cmp(&K) < 0 {
		z.Mul(z, t.Sub(&N, &i))
		i.Add(&i, _intOne())
		z.Quo(z, &i)
	}
	return z
}

func (z *Int) Quo(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Quo called on nil"))
	}
	z.abs, _ = natDiv(z.abs, nil, nil, x.abs, y.abs)
	z.neg = int32(len(z.abs)) > 0 && x.neg != y.neg
	return z
}

func (z *Int) Rem(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Rem called on nil"))
	}
	_, z.abs = natDiv([]Word(nil), nil, z.abs, x.abs, y.abs)
	z.neg = int32(len(z.abs)) > 0 && x.neg
	return z
}

func (z *Int) QuoRem(x *Int, y *Int) (q *Int, r *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).QuoRem called on nil"))
	}

	r = &Int{}
	z.abs, r.abs = natDiv(z.abs, nil, r.abs, x.abs, y.abs)
	z.neg, r.neg = int32(len(z.abs)) > 0 && x.neg != y.neg, int32(len(r.abs)) > 0 && x.neg
	return z, r
}

func (z *Int) Div(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Div called on nil"))
	}
	y_neg := y.neg
	_ = y_neg
	_, r := z.QuoRem(x, y)
	_ = r
	if r.neg {
		if y_neg {
			z.Add(z, _intOne())
		} else {
			z.Sub(z, _intOne())
		}
	}
	return z
}

func (z *Int) Mod(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Mod called on nil"))
	}
	y0 := y
	_ = y0
	if z == y || alias(z.abs, y.abs) {
		y0 = func() *Int {
			__moxie_recv := (&Int{})
			_ = __moxie_recv
			return __moxie_recv.Set(y)
		}()
	}
	var q Int
	_ = q
	_, r := q.QuoRem(x, y)
	_ = r
	z.abs, z.neg = r.abs, r.neg
	if z.neg {
		if y0.neg {
			z.Sub(z, y0)
		} else {
			z.Add(z, y0)
		}
	}
	return z
}

func (z *Int) DivMod(x *Int, y *Int) (q *Int, m *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).DivMod called on nil"))
	}
	y0 := y
	_ = y0
	if z == y || alias(z.abs, y.abs) {
		y0 = func() *Int {
			__moxie_recv := (&Int{})
			_ = __moxie_recv
			return __moxie_recv.Set(y)
		}()
	}
	_, m = z.QuoRem(x, y)
	if m.neg {
		if y0.neg {
			z.Add(z, _intOne())
			m.Sub(m, y0)
		} else {
			z.Sub(z, _intOne())
			m.Add(m, y0)
		}
	}
	return z, m
}

func (x *Int) Cmp(y *Int) (r int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Cmp called on nil"))
	}

	switch {
	case x == y:

	case x.neg == y.neg:
		r = natCmp(x.abs, y.abs)
		if x.neg {
			r = -r
		}
	case x.neg:
		r = -1
	default:
		r = 1
	}
	return
}

func (x *Int) CmpAbs(y *Int) (rn int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).CmpAbs called on nil"))
	}
	return natCmp(x.abs, y.abs)
}

func low32(x []Word) (rn uint32) {
	if int32(len(x)) == 0 {
		return 0
	}
	return uint32(x[0])
}

func low64(x []Word) (rn uint64) {
	if int32(len(x)) == 0 {
		return 0
	}
	v := uint64(x[0])
	_ = v
	if _W == 32 && int32(len(x)) > 1 {
		return uint64(x[1])<<32 | v
	}
	return v
}

func (x *Int) Int64() (rn int64) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Int64 called on nil"))
	}
	v := int64(low64(x.abs))
	_ = v
	if x.neg {
		v = -v
	}
	return v
}

func (x *Int) Uint64() (rn uint64) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Uint64 called on nil"))
	}
	return low64(x.abs)
}

func (x *Int) IsInt64() (rok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).IsInt64 called on nil"))
	}
	if int32(len(x.abs)) <= 64/_W {
		w := int64(low64(x.abs))
		_ = w
		return w >= 0 || x.neg && w == -w
	}
	return false
}

func (x *Int) IsUint64() (rok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).IsUint64 called on nil"))
	}
	return !x.neg && int32(len(x.abs)) <= 64/_W
}

func (x *Int) Float64() (rfloat64 float64, raccuracy Accuracy) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Float64 called on nil"))
	}
	n := natBitLen(x.abs)
	_ = n
	if n == 0 {
		return 0.0, Exact
	}

	if n <= 53 || n < 64 && n-int32(natTrailingZeroBits(x.abs)) <= 53 {
		f := float64(low64(x.abs))
		_ = f
		if x.neg {
			f = -f
		}
		return f, Exact
	}
	return func() (float64, Accuracy) {
		__moxie_recv := func() *Float {
			__moxie_recv := (&Float{})
			return __moxie_recv.SetInt(x)
		}()
		_ = __moxie_recv
		return __moxie_recv.Float64()
	}()
}

func (z *Int) SetString(s []byte, base int32) (rint *Int, rok bool) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).SetString called on nil"))
	}
	return z.setFromScanner(bytes.NewReader(s), base)
}

func (z *Int) setFromScanner(r io.ByteScanner, base int32) (rint *Int, rok bool) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).setFromScanner called on nil"))
	}
	if _, _, err := z.scan(r, base); err != nil {
		return nil, false
	}

	if _, err := r.ReadByte(); err != io.EOF {
		return nil, false
	}
	return z, true
}

func (z *Int) SetBytes(buf []byte) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).SetBytes called on nil"))
	}
	z.abs = natSetBytes(z.abs, buf)
	z.neg = false
	return z
}

func (x *Int) Bytes() (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Bytes called on nil"))
	}

	buf := make([]byte, int32(len(x.abs))*_S)
	_ = buf
	return []byte(moxierun.Reslice(buf, int32(natBytes(x.abs, buf)), int32(len(buf))))
}

func (x *Int) FillBytes(buf []byte) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).FillBytes called on nil"))
	}

	clear(buf)
	natBytes(x.abs, buf)
	return []byte(buf)
}

func (x *Int) FillBytesAt(buf []byte, off int32, n int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).FillBytesAt called on nil"))
	}
	for i := int32(0); i < n; i++ {
		buf[off+i] = 0
	}
	w := n
	_ = w
	for _, d := range x.abs {
		_ = d
		for j := int32(0); j < _S; j++ {
			w--
			if w >= 0 {
				buf[off+w] = byte(d)
			} else if byte(d) != 0 {
				moxierun.Fatal(moxierun.Lit("math/big: buffer too small to fit value"))
			}
			d >>= 8
		}
	}
}

func (x *Int) BitLen() (rn int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).BitLen called on nil"))
	}

	return natBitLen(x.abs)
}

func (x *Int) TrailingZeroBits() (rn uint32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).TrailingZeroBits called on nil"))
	}
	return natTrailingZeroBits(x.abs)
}

func (z *Int) Exp(x *Int, y *Int, m *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Exp called on nil"))
	}
	return z.exp(x, y, m, false)
}

func (z *Int) expSlow(x *Int, y *Int, m *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).expSlow called on nil"))
	}
	return z.exp(x, y, m, true)
}

func (z *Int) exp(x *Int, y *Int, m *Int, slow bool) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).exp called on nil"))
	}

	xWords := x.abs
	_ = xWords
	if y.neg {
		if m == nil || int32(len(m.abs)) == 0 {
			return z.SetInt64(1)
		}

		inverse := func() *Int {
			__moxie_recv := (&Int{})
			_ = __moxie_recv
			return __moxie_recv.ModInverse(x, m)
		}()
		_ = inverse
		if inverse == nil {
			return nil
		}
		xWords = inverse.abs
	}
	yWords := y.abs
	_ = yWords
	var mWords []Word
	_ = mWords
	if m != nil {
		if z == m || alias(z.abs, m.abs) {
			m = func() *Int {
				__moxie_recv := (&Int{})
				_ = __moxie_recv
				return __moxie_recv.Set(m)
			}()
		}
		mWords = m.abs
	}
	z.abs = natExpNN(z.abs, nil, xWords, yWords, mWords, slow)
	z.neg = int32(len(z.abs)) > 0 && x.neg && int32(len(yWords)) > 0 && yWords[0]&1 == 1
	if z.neg && int32(len(mWords)) > 0 {

		z.abs = natSub(z.abs, mWords, z.abs)
		z.neg = false
	}
	return z
}

func (z *Int) GCD(x *Int, y *Int, a *Int, b *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).GCD called on nil"))
	}
	if int32(len(a.abs)) == 0 || int32(len(b.abs)) == 0 {
		var (
			lenA int32 = int32(int32(len(a.abs)))
			lenB int32 = int32(int32(len(b.abs)))
			negA       = a.neg
			negB       = b.neg
		)
		_ = lenA
		_ = lenB
		_ = negA
		_ = negB
		if lenA == 0 {
			z.Set(b)
		} else {
			z.Set(a)
		}
		z.neg = false
		if x != nil {
			if lenA == 0 {
				x.SetUint64(0)
			} else {
				x.SetUint64(1)
				x.neg = negA
			}
		}
		if y != nil {
			if lenB == 0 {
				y.SetUint64(0)
			} else {
				y.SetUint64(1)
				y.neg = negB
			}
		}
		return z
	}
	return z.lehmerGCD(x, y, a, b)
}

func lehmerSimulate(A *Int, B *Int) (u0 Word, u1 Word, v0 Word, v1 Word, even bool) {

	var a1, a2, u2, v2 Word
	_ = a1
	_ = a2
	_ = u2
	_ = v2
	var m int32 = int32(len(B.abs))
	_ = m
	var n int32 = int32(len(A.abs))
	_ = n

	h := nlz(A.abs[n-1])
	_ = h
	a1 = A.abs[n-1]<<h | A.abs[n-2]>>(uint32(_W)-h)

	switch {
	case n == m:
		a2 = B.abs[n-1]<<h | B.abs[n-2]>>(uint32(_W)-h)
	case n == m+1:
		a2 = B.abs[n-2] >> (uint32(_W) - h)
	default:
		a2 = 0
	}

	even = false

	u0, u1, u2 = 0, 1, 0
	v0, v1, v2 = 0, 0, 1

	for a2 >= v2 && a1-a2 >= v1+v2 {
		q, r := a1/a2, a1%a2
		_ = q
		_ = r
		a1, a2 = a2, r
		u0, u1, u2 = u1, u2, u1+q*u2
		v0, v1, v2 = v1, v2, v1+q*v2
		even = !even
	}
	return u0, u1, v0, v1, even
}

func lehmerUpdate(A *Int, B *Int, q *Int, r *Int, u0 Word, u1 Word, v0 Word, v1 Word, even bool) {
	mulW(q, B, even, v0)
	mulW(r, A, even, u1)
	mulW(A, A, !even, u0)
	mulW(B, B, !even, v1)
	A.Add(A, q)
	B.Add(B, r)
}

func mulW(z *Int, x *Int, neg bool, w Word) {
	z.abs = natMulAddWW(z.abs, x.abs, w, 0)
	z.neg = x.neg != neg
}

func euclidUpdate(A *Int, B *Int, Ua *Int, Ub *Int, q *Int, r *Int, extended bool) (nA *Int, nB *Int, nr *Int, nUa *Int, nUb *Int) {
	_, r = q.QuoRem(A, B)
	if extended {

		q.Mul(q, Ub)
		Ua, Ub = Ub, Ua
		Ub.Sub(Ub, q)
	}
	return B, r, A, Ua, Ub
}

func wordGcd(a Word, b Word) (v Word) {
	for b != 0 {
		q := a / b
		_ = q
		a, b = b, a-q*b
	}
	return a
}

func wordCosequences(a Word, b Word) (ua Word, ub Word, va Word, vb Word, even bool, gcd Word) {
	ua, ub = 1, 0
	va, vb = 0, 1
	even = true
	for b != 0 {
		q := a / b
		_ = q
		a, b = b, a-q*b
		ua, ub = ub, ua+q*ub
		va, vb = vb, va+q*vb
		even = !even
	}
	return ua, ub, va, vb, even, a
}

func lehmerGcdStep(A *Int, B *Int, Ua *Int, Ub *Int, q *Int, r *Int, extended bool) (nA *Int, nB *Int, nUa *Int, nUb *Int) {

	u0, u1, v0, v1, even := lehmerSimulate(A, B)
	_ = u0
	_ = u1
	_ = v0
	_ = v1
	_ = even

	if v0 != 0 {

		lehmerUpdate(A, B, q, r, u0, u1, v0, v1, even)
		if extended {

			lehmerUpdate(Ua, Ub, q, r, u0, u1, v0, v1, even)
		}
		return A, B, Ua, Ub
	}

	nA, nB, _, nUa, nUb = euclidUpdate(A, B, Ua, Ub, q, r, extended)
	return nA, nB, nUa, nUb
}

func (z *Int) lehmerGCD(x *Int, y *Int, a *Int, b *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).lehmerGCD called on nil"))
	}
	var A, B, Ua, Ub *Int
	_ = A
	_ = B
	_ = Ua
	_ = Ub
	A = func() *Int {
		__moxie_recv := (&Int{})
		_ = __moxie_recv
		return __moxie_recv.Abs(a)
	}()
	B = func() *Int {
		__moxie_recv := (&Int{})
		_ = __moxie_recv
		return __moxie_recv.Abs(b)
	}()
	extended := x != nil || y != nil
	_ = extended
	if extended {

		Ua = func() *Int {
			__moxie_recv := (&Int{})
			_ = __moxie_recv
			return __moxie_recv.SetInt64(1)
		}()
		Ub = &Int{}
	}

	q := &Int{}
	_ = q
	r := &Int{}
	_ = r

	if natCmp(A.abs, B.abs) < 0 {
		A, B = B, A
		Ub, Ua = Ua, Ub
	}

	for int32(len(B.abs)) > 1 {
		A, B, Ua, Ub = lehmerGcdStep(A, B, Ua, Ub, q, r, extended)
	}
	if int32(len(B.abs)) > 0 {

		if int32(len(A.abs)) > 1 {

			A, B, r, Ua, Ub = euclidUpdate(A, B, Ua, Ub, q, r, extended)
		}
		if int32(len(B.abs)) > 0 {

			aWord, bWord := A.abs[0], B.abs[0]
			_ = aWord
			_ = bWord
			if extended {
				ua, ub, va, vb, even, gcd := wordCosequences(aWord, bWord)
				_ = ua
				_ = ub
				_ = va
				_ = vb
				_ = even
				_ = gcd
				_ = ub
				_ = vb
				mulW(Ua, Ua, !even, ua)
				mulW(Ub, Ub, even, va)
				Ua.Add(Ua, Ub)
				aWord = gcd
			} else {
				aWord = wordGcd(aWord, bWord)
			}
			A.abs[0] = aWord
		}
	}
	negA := a.neg
	_ = negA
	if y != nil {

		if y == b {
			B.Set(b)
		} else {
			B = b
		}

		y.Mul(a, Ua)
		if negA {
			y.neg = !y.neg
		}
		y.Sub(A, y)
		y.Div(y, B)
	}
	if x != nil {
		x.Set(Ua)
		if negA {
			x.neg = !x.neg
		}
	}
	z.Set(A)
	return z
}

func (z *Int) Rand(rnd *rand.Rand, n *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Rand called on nil"))
	}

	if n.neg || int32(len(n.abs)) == 0 {
		z.neg = false
		z.abs = nil
		return z
	}
	z.neg = false
	z.abs = natRandom(z.abs, rnd, n.abs, natBitLen(n.abs))
	return z
}

func (z *Int) ModInverse(g *Int, n *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).ModInverse called on nil"))
	}

	if n.neg {
		var n2 Int
		_ = n2
		n = n2.Neg(n)
	}
	if g.neg {
		var g2 Int
		_ = g2
		g = g2.Mod(g, n)
	}
	var d, x Int
	_ = d
	_ = x
	d.GCD(&x, nil, g, n)

	if d.Cmp(_intOne()) != 0 {
		return nil
	}

	if x.neg {
		z.Add(&x, n)
	} else {
		z.Set(&x)
	}
	return z
}

func natModInverse(z []Word, g []Word, n []Word) (rnat []Word) {

	return func() *Int {
		__moxie_recv := (&Int{abs: z})
		_ = __moxie_recv
		return __moxie_recv.ModInverse(&Int{abs: g}, &Int{abs: n})
	}().abs
}

func Jacobi(x *Int, y *Int) (rn int32) {
	if int32(len(y.abs)) == 0 || y.abs[0]&1 == 0 {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("big: invalid 2nd argument to Int.Jacobi: need odd integer but got %s"), y.String()))
	}

	var a, b, c Int
	_ = a
	_ = b
	_ = c
	a.Set(x)
	b.Set(y)
	var j int32 = 1
	_ = j
	if b.neg {
		if a.neg {
			j = -1
		}
		b.neg = false
	}
	for {
		if b.Cmp(_intOne()) == 0 {
			return j
		}
		if int32(len(a.abs)) == 0 {
			return 0
		}
		a.Mod(&a, &b)
		if int32(len(a.abs)) == 0 {
			return 0
		}

		s := natTrailingZeroBits(a.abs)
		_ = s
		if s&1 != 0 {
			bmod8 := b.abs[0] & 7
			_ = bmod8
			if bmod8 == 3 || bmod8 == 5 {
				j = -j
			}
		}
		c.Rsh(&a, s)

		if b.abs[0]&3 == 3 && c.abs[0]&3 == 3 {
			j = -j
		}
		a.Set(&b)
		b.Set(&c)
	}
	panic("moxie: unreachable")
}

func (z *Int) modSqrt3Mod4Prime(x *Int, p *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).modSqrt3Mod4Prime called on nil"))
	}
	e := func() *Int {
		__moxie_recv := (&Int{})
		_ = __moxie_recv
		return __moxie_recv.Add(p, _intOne())
	}()
	_ = e
	e.Rsh(e, 2)
	z.Exp(x, e, p)
	return z
}

func (z *Int) modSqrt5Mod8Prime(x *Int, p *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).modSqrt5Mod8Prime called on nil"))
	}

	e := func() *Int {
		__moxie_recv := (&Int{})
		_ = __moxie_recv
		return __moxie_recv.Rsh(p, 3)
	}()
	_ = e
	tx := func() *Int {
		__moxie_recv := (&Int{})
		_ = __moxie_recv
		return __moxie_recv.Lsh(x, 1)
	}()
	_ = tx
	alpha := func() *Int {
		__moxie_recv := (&Int{})
		_ = __moxie_recv
		return __moxie_recv.Exp(tx, e, p)
	}()
	_ = alpha
	beta := func() *Int {
		__moxie_recv := (&Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(alpha, alpha)
	}()
	_ = beta
	beta.Mod(beta, p)
	beta.Mul(beta, tx)
	beta.Mod(beta, p)
	beta.Sub(beta, _intOne())
	beta.Mul(beta, x)
	beta.Mod(beta, p)
	beta.Mul(beta, alpha)
	z.Mod(beta, p)
	return z
}

func orderPowerOfTwo(t *Int, b *Int, p *Int) (m uint32) {
	t.Set(b)
	for t.Cmp(_intOne()) != 0 {
		func() *Int {
			__moxie_recv := t.Mul(t, t)
			_ = __moxie_recv
			return __moxie_recv.Mod(t, p)
		}()
		m++
	}
	return m
}

func (z *Int) modSqrtTonelliShanks(x *Int, p *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).modSqrtTonelliShanks called on nil"))
	}

	var s Int
	_ = s
	s.Sub(p, _intOne())
	e := natTrailingZeroBits(s.abs)
	_ = e
	s.Rsh(&s, e)

	var n Int
	_ = n
	n.SetInt64(2)
	for Jacobi(&n, p) != -1 {
		n.Add(&n, _intOne())
	}

	var y, b, g, t Int
	_ = y
	_ = b
	_ = g
	_ = t
	y.Add(&s, _intOne())
	y.Rsh(&y, 1)
	y.Exp(x, &y, p)
	b.Exp(x, &s, p)
	g.Exp(&n, &s, p)
	r := e
	_ = r
	var m uint32
	_ = m
	for {

		m = orderPowerOfTwo(&t, &b, p)
		if m == 0 {
			return z.Set(&y)
		}
		func() *Int {
			__moxie_recv := func() *Int {
				__moxie_recv := t.SetInt64(0)
				return __moxie_recv.SetBit(&t, int32(r-m-1), 1)
			}()
			_ = __moxie_recv
			return __moxie_recv.Exp(&g, &t, p)
		}()
		func() *Int {
			__moxie_recv := g.Mul(&t, &t)
			_ = __moxie_recv
			return __moxie_recv.Mod(&g, p)
		}()
		func() *Int {
			__moxie_recv := y.Mul(&y, &t)
			_ = __moxie_recv
			return __moxie_recv.Mod(&y, p)
		}()
		func() *Int {
			__moxie_recv := b.Mul(&b, &g)
			_ = __moxie_recv
			return __moxie_recv.Mod(&b, p)
		}()
		r = m
	}
	panic("moxie: unreachable")
}

func (z *Int) ModSqrt(x *Int, p *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).ModSqrt called on nil"))
	}
	switch Jacobi(x, p) {
	case -1:
		return nil
	case 0:
		return z.SetInt64(0)
	case 1:
		break
	}
	if x.neg || x.Cmp(p) >= 0 {

		x = func() *Int {
			__moxie_recv := (&Int{})
			_ = __moxie_recv
			return __moxie_recv.Mod(x, p)
		}()
	}
	switch {
	case p.abs[0]%4 == 3:

		return z.modSqrt3Mod4Prime(x, p)
	case p.abs[0]%8 == 5:

		return z.modSqrt5Mod8Prime(x, p)
	default:

		return z.modSqrtTonelliShanks(x, p)
	}
	panic("moxie: unreachable")
}

func (z *Int) Lsh(x *Int, n uint32) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Lsh called on nil"))
	}
	z.abs = natLsh(z.abs, x.abs, n)
	z.neg = x.neg
	return z
}

func (z *Int) Rsh(x *Int, n uint32) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Rsh called on nil"))
	}
	if x.neg {

		t := natSub(z.abs, x.abs, _natOne())
		_ = t
		t = natRsh(t, t, n)
		z.abs = natAdd(t, t, _natOne())
		z.neg = true
		return z
	}
	z.abs = natRsh(z.abs, x.abs, n)
	z.neg = false
	return z
}

func (x *Int) Bit(i int32) (rn uint32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Bit called on nil"))
	}
	if i == 0 {

		if int32(len(x.abs)) > 0 {
			return uint32(x.abs[0] & 1)
		}
		return 0
	}
	if i < 0 {
		moxierun.Fatal(moxierun.Lit("negative bit index"))
	}
	if x.neg {
		t := natSub([]Word(nil), x.abs, _natOne())
		_ = t
		return natBit(t, uint32(i)) ^ 1
	}
	return natBit(x.abs, uint32(i))
}

func (z *Int) SetBit(x *Int, i int32, b uint32) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).SetBit called on nil"))
	}
	if i < 0 {
		moxierun.Fatal(moxierun.Lit("negative bit index"))
	}
	if x.neg {
		t := natSub(z.abs, x.abs, _natOne())
		_ = t
		t = natSetBit(t, t, uint32(i), b^1)
		z.abs = natAdd(t, t, _natOne())
		z.neg = int32(len(z.abs)) > 0
		return z
	}
	z.abs = natSetBit(z.abs, x.abs, uint32(i), b)
	z.neg = false
	return z
}

func (z *Int) And(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).And called on nil"))
	}
	if x.neg == y.neg {
		if x.neg {

			x1 := natSub([]Word(nil), x.abs, _natOne())
			_ = x1
			ym1 := natSub([]Word(nil), y.abs, _natOne())
			_ = ym1
			z.abs = natAdd(z.abs, natOr(z.abs, x1, ym1), _natOne())
			z.neg = true
			return z
		}

		z.abs = natAnd(z.abs, x.abs, y.abs)
		z.neg = false
		return z
	}

	if x.neg {
		x, y = y, x
	}

	y1 := natSub([]Word(nil), y.abs, _natOne())
	_ = y1
	z.abs = natAndNot(z.abs, x.abs, y1)
	z.neg = false
	return z
}

func (z *Int) AndNot(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).AndNot called on nil"))
	}
	if x.neg == y.neg {
		if x.neg {

			x1 := natSub([]Word(nil), x.abs, _natOne())
			_ = x1
			ym1 := natSub([]Word(nil), y.abs, _natOne())
			_ = ym1
			z.abs = natAndNot(z.abs, ym1, x1)
			z.neg = false
			return z
		}

		z.abs = natAndNot(z.abs, x.abs, y.abs)
		z.neg = false
		return z
	}
	if x.neg {

		x1 := natSub([]Word(nil), x.abs, _natOne())
		_ = x1
		z.abs = natAdd(z.abs, natOr(z.abs, x1, y.abs), _natOne())
		z.neg = true
		return z
	}

	y1 := natSub([]Word(nil), y.abs, _natOne())
	_ = y1
	z.abs = natAnd(z.abs, x.abs, y1)
	z.neg = false
	return z
}

func (z *Int) Or(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Or called on nil"))
	}
	if x.neg == y.neg {
		if x.neg {

			x1 := natSub([]Word(nil), x.abs, _natOne())
			_ = x1
			ym1 := natSub([]Word(nil), y.abs, _natOne())
			_ = ym1
			z.abs = natAdd(z.abs, natAnd(z.abs, x1, ym1), _natOne())
			z.neg = true
			return z
		}

		z.abs = natOr(z.abs, x.abs, y.abs)
		z.neg = false
		return z
	}

	if x.neg {
		x, y = y, x
	}

	y1 := natSub([]Word(nil), y.abs, _natOne())
	_ = y1
	z.abs = natAdd(z.abs, natAndNot(z.abs, y1, x.abs), _natOne())
	z.neg = true
	return z
}

func (z *Int) Xor(x *Int, y *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Xor called on nil"))
	}
	if x.neg == y.neg {
		if x.neg {

			x1 := natSub([]Word(nil), x.abs, _natOne())
			_ = x1
			ym1 := natSub([]Word(nil), y.abs, _natOne())
			_ = ym1
			z.abs = natXor(z.abs, x1, ym1)
			z.neg = false
			return z
		}

		z.abs = natXor(z.abs, x.abs, y.abs)
		z.neg = false
		return z
	}

	if x.neg {
		x, y = y, x
	}

	y1 := natSub([]Word(nil), y.abs, _natOne())
	_ = y1
	z.abs = natAdd(z.abs, natXor(z.abs, x.abs, y1), _natOne())
	z.neg = true
	return z
}

func (z *Int) Not(x *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Not called on nil"))
	}
	if x.neg {

		z.abs = natSub(z.abs, x.abs, _natOne())
		z.neg = false
		return z
	}

	z.abs = natAdd(z.abs, x.abs, _natOne())
	z.neg = true
	return z
}

func (z *Int) Sqrt(x *Int) (rint *Int) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Sqrt called on nil"))
	}
	if x.neg {
		moxierun.Fatal(moxierun.Lit("square root of negative number"))
	}
	z.neg = false
	z.abs = natSqrt(z.abs, nil, x.abs)
	return z
}
