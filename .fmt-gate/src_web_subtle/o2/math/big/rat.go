package big

import (
	"moxieout/fmt"
	"moxieout/math"
	"moxieout/moxierun"
)

type Rat struct {
	a Int
	b Int
}

func NewRat(a int64, b int64) (rrat *Rat) {
	return func() *Rat {
		__moxie_recv := (&Rat{})
		_ = __moxie_recv
		return __moxie_recv.SetFrac64(a, b)
	}()
}

func (z *Rat) SetFloat64(f float64) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).SetFloat64 called on nil"))
	}
	var expMask int32 = 1<<11 - 1
	_ = expMask
	bv := math.Float64bits(f)
	_ = bv
	mantissa := bv & (1<<52 - 1)
	_ = mantissa
	exp := int32((bv >> 52) & uint64(expMask))
	_ = exp
	switch exp {
	case expMask:
		return nil
	case 0:
		exp -= 1022
	default:
		mantissa |= 1 << 52
		exp -= 1023
	}
	shift := 52 - exp
	_ = shift

	for mantissa&1 == 0 && shift > 0 {
		mantissa >>= 1
		shift--
	}
	z.a.SetUint64(mantissa)
	z.a.neg = f < 0
	z.b.Set(_intOne())
	if shift > 0 {
		z.b.Lsh(&z.b, uint32(shift))
	} else {
		z.a.Lsh(&z.a, uint32(-shift))
	}
	return z.norm()
}

func quotToFloat32(stk *stack, a []Word, b []Word) (f float32, exact bool) {
	var (
		Fsize int32 = 32

		Msize  int32 = 23
		Msize1 int32 = Msize + 1
		Msize2 int32 = Msize1 + 1

		Esize int32 = Fsize - Msize1
		Ebias int32 = 1<<(Esize-1) - 1
		Emin  int32 = 1 - Ebias
		Emax  int32 = Ebias
	)
	_ = Fsize
	_ = Msize
	_ = Msize1
	_ = Msize2
	_ = Esize
	_ = Ebias
	_ = Emin
	_ = Emax
	_ = Emax

	alen := natBitLen(a)
	_ = alen
	if alen == 0 {
		return 0, true
	}
	blen := natBitLen(b)
	_ = blen
	if blen == 0 {
		moxierun.Fatal(moxierun.Lit("division by zero"))
	}

	exp := alen - blen
	_ = exp
	var a2, b2 []Word
	_ = a2
	_ = b2
	a2 = natSet(a2, a)
	b2 = natSet(b2, b)
	if shift := int32(Msize2 - exp); shift > 0 {
		a2 = natLsh(a2, a2, uint32(shift))
	} else if shift < 0 {
		b2 = natLsh(b2, b2, uint32(-shift))
	}

	var q []Word
	_ = q
	q, r := natDiv(q, stk, a2, a2, b2)
	_ = q
	_ = r
	mantissa := low32(q)
	_ = mantissa
	haveRem := int32(len(r)) > 0
	_ = haveRem

	if mantissa>>Msize2 == 1 {
		if mantissa&1 == 1 {
			haveRem = true
		}
		mantissa >>= 1
		exp++
	}
	if mantissa>>Msize1 != 1 {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("expected exactly %d bits of result"), Msize2))
	}

	if Emin-Msize <= exp && exp <= Emin {

		shift := uint32(Emin - (exp - 1))
		_ = shift
		lostbits := mantissa & (1<<shift - 1)
		_ = lostbits
		haveRem = haveRem || lostbits != 0
		mantissa >>= shift
		exp = 2 - Ebias
	}

	exact = !haveRem
	if mantissa&1 != 0 {
		exact = false
		if haveRem || mantissa&2 != 0 {
			if mantissa++; mantissa >= 1<<Msize2 {

				mantissa >>= 1
				exp++
			}
		}
	}
	mantissa >>= 1
	f = float32(math.Ldexp(float64(mantissa), exp-Msize1))
	if math.IsInf(float64(f), 0) {
		exact = false
	}
	return f, exact
}

func quotToFloat64(stk *stack, a []Word, b []Word) (f float64, exact bool) {
	var (
		Fsize int32 = 64

		Msize  int32 = 52
		Msize1 int32 = Msize + 1
		Msize2 int32 = Msize1 + 1

		Esize int32 = Fsize - Msize1
		Ebias int32 = 1<<(Esize-1) - 1
		Emin  int32 = 1 - Ebias
		Emax  int32 = Ebias
	)
	_ = Fsize
	_ = Msize
	_ = Msize1
	_ = Msize2
	_ = Esize
	_ = Ebias
	_ = Emin
	_ = Emax
	_ = Emax

	alen := natBitLen(a)
	_ = alen
	if alen == 0 {
		return 0, true
	}
	blen := natBitLen(b)
	_ = blen
	if blen == 0 {
		moxierun.Fatal(moxierun.Lit("division by zero"))
	}

	exp := alen - blen
	_ = exp
	var a2, b2 []Word
	_ = a2
	_ = b2
	a2 = natSet(a2, a)
	b2 = natSet(b2, b)
	if shift := int32(Msize2 - exp); shift > 0 {
		a2 = natLsh(a2, a2, uint32(shift))
	} else if shift < 0 {
		b2 = natLsh(b2, b2, uint32(-shift))
	}

	var q []Word
	_ = q
	q, r := natDiv(q, stk, a2, a2, b2)
	_ = q
	_ = r
	mantissa := low64(q)
	_ = mantissa
	haveRem := int32(len(r)) > 0
	_ = haveRem

	if mantissa>>Msize2 == 1 {
		if mantissa&1 == 1 {
			haveRem = true
		}
		mantissa >>= 1
		exp++
	}
	if mantissa>>Msize1 != 1 {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("expected exactly %d bits of result"), Msize2))
	}

	if Emin-Msize <= exp && exp <= Emin {

		shift := uint32(Emin - (exp - 1))
		_ = shift
		lostbits := mantissa & (1<<shift - 1)
		_ = lostbits
		haveRem = haveRem || lostbits != 0
		mantissa >>= shift
		exp = 2 - Ebias
	}

	exact = !haveRem
	if mantissa&1 != 0 {
		exact = false
		if haveRem || mantissa&2 != 0 {
			if mantissa++; mantissa >= 1<<Msize2 {

				mantissa >>= 1
				exp++
			}
		}
	}
	mantissa >>= 1
	f = math.Ldexp(float64(mantissa), exp-Msize1)
	if math.IsInf(f, 0) {
		exact = false
	}
	return f, exact
}

func (x *Rat) Float32() (f float32, exact bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Float32 called on nil"))
	}
	b := x.b.abs
	_ = b
	if int32(len(b)) == 0 {
		b = _natOne()
	}
	stk := getStack()
	_ = stk
	defer stk.free()
	f, exact = quotToFloat32(stk, x.a.abs, b)
	if x.a.neg {
		f = -f
	}
	return f, exact
}

func (x *Rat) Float64() (f float64, exact bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Float64 called on nil"))
	}
	b := x.b.abs
	_ = b
	if int32(len(b)) == 0 {
		b = _natOne()
	}
	stk := getStack()
	_ = stk
	defer stk.free()
	f, exact = quotToFloat64(stk, x.a.abs, b)
	if x.a.neg {
		f = -f
	}
	return f, exact
}

func (z *Rat) SetFrac(a *Int, b *Int) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).SetFrac called on nil"))
	}
	z.a.neg = a.neg != b.neg
	babs := b.abs
	_ = babs
	if int32(len(babs)) == 0 {
		moxierun.Fatal(moxierun.Lit("division by zero"))
	}
	if &z.a == b || alias(z.a.abs, babs) {
		babs = natSet([]Word(nil), babs)
	}
	z.a.abs = natSet(z.a.abs, a.abs)
	z.b.abs = natSet(z.b.abs, babs)
	return z.norm()
}

func (z *Rat) SetFrac64(a int64, b int64) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).SetFrac64 called on nil"))
	}
	if b == 0 {
		moxierun.Fatal(moxierun.Lit("division by zero"))
	}
	z.a.SetInt64(a)
	if b < 0 {
		b = -b
		z.a.neg = !z.a.neg
	}
	z.b.abs = natSetUint64(z.b.abs, uint64(b))
	return z.norm()
}

func (z *Rat) SetInt(x *Int) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).SetInt called on nil"))
	}
	z.a.Set(x)
	z.b.abs = natSetWord(z.b.abs, 1)
	return z
}

func (z *Rat) SetInt64(x int64) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).SetInt64 called on nil"))
	}
	z.a.SetInt64(x)
	z.b.abs = natSetWord(z.b.abs, 1)
	return z
}

func (z *Rat) SetUint64(x uint64) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).SetUint64 called on nil"))
	}
	z.a.SetUint64(x)
	z.b.abs = natSetWord(z.b.abs, 1)
	return z
}

func (z *Rat) Set(x *Rat) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Set called on nil"))
	}
	if z != x {
		z.a.Set(&x.a)
		z.b.Set(&x.b)
	}
	if int32(len(z.b.abs)) == 0 {
		z.b.abs = natSetWord(z.b.abs, 1)
	}
	return z
}

func (z *Rat) Abs(x *Rat) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Abs called on nil"))
	}
	z.Set(x)
	z.a.neg = false
	return z
}

func (z *Rat) Neg(x *Rat) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Neg called on nil"))
	}
	z.Set(x)
	z.a.neg = int32(len(z.a.abs)) > 0 && !z.a.neg
	return z
}

func (z *Rat) Inv(x *Rat) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Inv called on nil"))
	}
	if int32(len(x.a.abs)) == 0 {
		moxierun.Fatal(moxierun.Lit("division by zero"))
	}
	z.Set(x)
	z.a.abs, z.b.abs = z.b.abs, z.a.abs
	return z
}

func (x *Rat) Sign() (rn int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Sign called on nil"))
	}
	return x.a.Sign()
}

func (x *Rat) IsInt() (rok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).IsInt called on nil"))
	}
	return int32(len(x.b.abs)) == 0 || natCmp(x.b.abs, _natOne()) == 0
}

func (x *Rat) Num() (rint *Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Num called on nil"))
	}
	return &x.a
}

func (x *Rat) Denom() (rint *Int) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Denom called on nil"))
	}

	if int32(len(x.b.abs)) == 0 {

		return &Int{abs: []Word{1}}
	}
	return &x.b
}

func (z *Rat) norm() (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).norm called on nil"))
	}
	switch {
	case int32(len(z.a.abs)) == 0:

		z.a.neg = false
		z.b.abs = natSetWord(z.b.abs, 1)
	case int32(len(z.b.abs)) == 0:

		z.b.abs = natSetWord(z.b.abs, 1)
	default:

		stk := getStack()
		defer stk.free()
		neg := z.a.neg
		z.a.neg = false
		z.b.neg = false
		if f := func() *Int {
			__moxie_recv := NewInt(0)
			_ = __moxie_recv
			return __moxie_recv.lehmerGCD(nil, nil, &z.a, &z.b)
		}(); f.Cmp(_intOne()) != 0 {
			z.a.abs, _ = natDiv(z.a.abs, stk, nil, z.a.abs, f.abs)
			z.b.abs, _ = natDiv(z.b.abs, stk, nil, z.b.abs, f.abs)
		}
		z.a.neg = neg
	}
	return z
}

func mulDenom(stk *stack, z []Word, x []Word, y []Word) (rnat []Word) {
	switch {
	case int32(len(x)) == 0 && int32(len(y)) == 0:
		return natSetWord(z, 1)
	case int32(len(x)) == 0:
		return natSet(z, y)
	case int32(len(y)) == 0:
		return natSet(z, x)
	}
	return natMul(z, stk, x, y)
}

func (z *Int) scaleDenom(stk *stack, x *Int, f []Word) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).scaleDenom called on nil"))
	}
	if int32(len(f)) == 0 {
		z.Set(x)
		return
	}
	z.abs = natMul(z.abs, stk, x.abs, f)
	z.neg = x.neg
}

func (x *Rat) Cmp(y *Rat) (rn int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Cmp called on nil"))
	}
	var a, b Int
	_ = a
	_ = b
	stk := getStack()
	_ = stk
	defer stk.free()
	a.scaleDenom(stk, &x.a, y.b.abs)
	b.scaleDenom(stk, &y.a, x.b.abs)
	return a.Cmp(&b)
}

func (z *Rat) Add(x *Rat, y *Rat) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Add called on nil"))
	}
	stk := getStack()
	_ = stk
	defer stk.free()
	var a1, a2 Int
	_ = a1
	_ = a2
	a1.scaleDenom(stk, &x.a, y.b.abs)
	a2.scaleDenom(stk, &y.a, x.b.abs)
	z.a.Add(&a1, &a2)
	z.b.abs = mulDenom(stk, z.b.abs, x.b.abs, y.b.abs)
	return z.norm()
}

func (z *Rat) Sub(x *Rat, y *Rat) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Sub called on nil"))
	}
	stk := getStack()
	_ = stk
	defer stk.free()
	var a1, a2 Int
	_ = a1
	_ = a2
	a1.scaleDenom(stk, &x.a, y.b.abs)
	a2.scaleDenom(stk, &y.a, x.b.abs)
	z.a.Sub(&a1, &a2)
	z.b.abs = mulDenom(stk, z.b.abs, x.b.abs, y.b.abs)
	return z.norm()
}

func (z *Rat) Mul(x *Rat, y *Rat) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Mul called on nil"))
	}
	stk := getStack()
	_ = stk
	defer stk.free()
	if x == y {

		z.a.neg = false
		z.a.abs = natSqr(z.a.abs, stk, x.a.abs)
		if int32(len(x.b.abs)) == 0 {
			z.b.abs = natSetWord(z.b.abs, 1)
		} else {
			z.b.abs = natSqr(z.b.abs, stk, x.b.abs)
		}
		return z
	}

	z.a.mul(stk, &x.a, &y.a)
	z.b.abs = mulDenom(stk, z.b.abs, x.b.abs, y.b.abs)
	return z.norm()
}

func (z *Rat) Quo(x *Rat, y *Rat) (rrat *Rat) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).Quo called on nil"))
	}
	stk := getStack()
	_ = stk
	defer stk.free()
	if int32(len(y.a.abs)) == 0 {
		moxierun.Fatal(moxierun.Lit("division by zero"))
	}
	var a, b Int
	_ = a
	_ = b
	a.scaleDenom(stk, &x.a, y.b.abs)
	b.scaleDenom(stk, &y.a, x.b.abs)
	z.a.abs = a.abs
	z.b.abs = b.abs
	z.a.neg = a.neg != b.neg
	return z.norm()
}
