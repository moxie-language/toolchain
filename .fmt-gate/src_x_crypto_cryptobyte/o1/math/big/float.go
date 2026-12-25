package big

import (
	"moxieout/fmt"
	"moxieout/math"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

var debugFloat = false

type Float struct {
	prec uint32
	mode RoundingMode
	acc  Accuracy
	form form
	neg  bool
	mant []Word
	exp  int32
}

type ErrNaN struct {
	msg []byte
}

func (err ErrNaN) Error() (rs string) { return string(err.msg) }

func (err ErrNaN) String() (rs string) { return string(err.Error()) }

func NewFloat(x float64) (rfloat *Float) {
	if math.IsNaN(x) {
		moxierun.Fatal(func() string {
			__moxie_recv := (&ErrNaN{moxierun.Lit("NewFloat(NaN)")})
			_ = __moxie_recv
			return __moxie_recv.Error()
		}())
	}
	return func() *Float {
		__moxie_recv := (&Float{})
		_ = __moxie_recv
		return __moxie_recv.SetFloat64(x)
	}()
}

var MaxExp int32 = math.MaxInt32

var MinExp int32 = math.MinInt32

var MaxPrec = math.MaxUint32

type form byte

const (
	zero   form = 0
	finite      = form(1)
	inf         = form(2)
)

type RoundingMode byte

const (
	ToNearestEven RoundingMode = 0
	ToNearestAway              = RoundingMode(1)
	ToZero                     = RoundingMode(2)
	AwayFromZero               = RoundingMode(3)
	ToNegativeInf              = RoundingMode(4)
	ToPositiveInf              = RoundingMode(5)
)

//go:generate stringer -type=RoundingMode

type Accuracy int8

var Below Accuracy = -1

var Exact Accuracy = 0

var Above Accuracy = +1

//go:generate stringer -type=Accuracy

func (z *Float) SetPrec(prec uint32) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetPrec called on nil"))
	}
	z.acc = Exact

	if prec == 0 {
		z.prec = 0
		if z.form == finite {

			z.acc = makeAcc(z.neg)
			z.form = zero
		}
		return z
	}

	if prec > MaxPrec {
		prec = MaxPrec
	}
	old := z.prec
	_ = old
	z.prec = uint32(prec)
	if z.prec < old {
		z.round(0)
	}
	return z
}

func makeAcc(above bool) (raccuracy Accuracy) {
	if above {
		return Above
	}
	return Below
}

func (z *Float) SetMode(mode RoundingMode) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetMode called on nil"))
	}
	z.mode = mode
	z.acc = Exact
	return z
}

func (x *Float) Prec() (rn uint32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Prec called on nil"))
	}
	return uint32(x.prec)
}

func (x *Float) MinPrec() (rn uint32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).MinPrec called on nil"))
	}
	if x.form != finite {
		return 0
	}
	return uint32(int32(len(x.mant)))*uint32(_W) - natTrailingZeroBits(x.mant)
}

func (x *Float) Mode() (rroundingMode RoundingMode) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Mode called on nil"))
	}
	return x.mode
}

func (x *Float) Acc() (raccuracy Accuracy) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Acc called on nil"))
	}
	return x.acc
}

func (x *Float) Sign() (rn int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Sign called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	if x.form == zero {
		return 0
	}
	if x.neg {
		return -1
	}
	return 1
}

func (x *Float) MantExp(mant *Float) (rexp int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).MantExp called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	if x.form == finite {
		rexp = int32(x.exp)
	}
	if mant != nil {
		mant.Copy(x)
		if mant.form == finite {
			mant.exp = 0
		}
	}
	return
}

func (z *Float) setExpAndRound(exp int64, sbit uint32) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).setExpAndRound called on nil"))
	}
	if exp < int64(MinExp) {

		z.acc = makeAcc(z.neg)
		z.form = zero
		return
	}
	if exp > int64(MaxExp) {

		z.acc = makeAcc(!z.neg)
		z.form = inf
		return
	}
	z.form = finite
	z.exp = int32(exp)
	z.round(sbit)
}

func (z *Float) SetMantExp(mant *Float, exp int32) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetMantExp called on nil"))
	}
	if debugFloat {
		z.validate()
		mant.validate()
	}
	z.Copy(mant)
	if z.form == finite {

		z.setExpAndRound(int64(z.exp)+int64(exp), 0)
	}
	return z
}

func (x *Float) Signbit() (rok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Signbit called on nil"))
	}
	return x.neg
}

func (x *Float) IsInf() (rok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).IsInf called on nil"))
	}
	return x.form == inf
}

func (x *Float) IsInt() (rok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).IsInt called on nil"))
	}
	if debugFloat {
		x.validate()
	}

	if x.form != finite {
		return x.form == zero
	}

	if x.exp <= 0 {
		return false
	}

	return x.prec <= uint32(x.exp) || x.MinPrec() <= uint32(x.exp)
}

func (x *Float) validate() {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).validate called on nil"))
	}
	if !debugFloat {
		moxierun.Fatal(moxierun.Lit("validate called but debugFloat is not set"))
	}
	if msg := x.validate0(); int32(len(msg)) != 0 {
		moxierun.Fatal(msg)
	}
}

func (x *Float) validate0() (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).validate0 called on nil"))
	}
	if x.form != finite {
		return moxierun.Lit("")
	}
	var m int32 = int32(len(x.mant))
	_ = m
	if m == 0 {
		return moxierun.Lit("nonzero finite number with empty mantissa")
	}
	var msb Word = 1 << uint32(_W-1)
	_ = msb
	if x.mant[m-1]&msb == 0 {
		return []byte(fmt.Sprintf(moxierun.Lit("msb not set in last word %#x of %s"), x.mant[m-1], x.Text('p', 0)))
	}
	if x.prec == 0 {
		return moxierun.Lit("zero precision finite number")
	}
	return moxierun.Lit("")
}

func (z *Float) round(sbit uint32) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).round called on nil"))
	}
	if debugFloat {
		z.validate()
	}
	z.acc = Exact
	if z.form != finite {

		return
	}

	m := uint32(int32(len(z.mant)))
	_ = m
	nb := m * uint32(_W)
	_ = nb
	if nb <= z.prec {

		return
	}

	r := uint32(nb - z.prec - 1)
	_ = r
	rbit := natBit(z.mant, r) & 1
	_ = rbit

	if sbit == 0 && (rbit == 0 || z.mode == ToNearestEven) {
		sbit = natSticky(z.mant, r)
	}
	sbit &= 1

	n := (z.prec + uint32(_W-1)) / uint32(_W)
	_ = n
	if m > n {

		for i := uint32(0); i < n; i++ {
			z.mant[i] = z.mant[m-n+i]
		}
		z.mant = moxierun.Resize(z.mant, int32(n))
	}

	ntz := n*uint32(_W) - z.prec
	_ = ntz
	lsb := Word(1) << ntz
	_ = lsb

	if rbit|sbit != 0 {

		inc := false
		_ = inc
		switch z.mode {
		case ToNegativeInf:
			inc = z.neg
		case ToZero:

		case ToNearestEven:
			inc = rbit != 0 && (sbit != 0 || z.mant[0]&lsb != 0)
		case ToNearestAway:
			inc = rbit != 0
		case AwayFromZero:
			inc = true
		case ToPositiveInf:
			inc = !z.neg
		default:
			moxierun.Fatal(moxierun.Lit("unreachable"))
		}

		z.acc = makeAcc(inc != z.neg)
		if inc {

			if addVW(z.mant, z.mant, lsb) != 0 {

				if z.exp >= MaxExp {

					z.form = inf
					return
				}
				z.exp++

				rshVU(z.mant, z.mant, 1)

				var msb Word = 1 << uint32(_W-1)
				_ = msb
				z.mant[n-1] |= msb
			}
		}
	}

	z.mant[0] &^= lsb - 1
	if debugFloat {
		z.validate()
	}
}

func (z *Float) setBits64(neg bool, x uint64) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).setBits64 called on nil"))
	}
	if z.prec == 0 {
		z.prec = 64
	}
	z.acc = Exact
	z.neg = neg
	if x == 0 {
		z.form = zero
		return z
	}

	z.form = finite
	s := bits.LeadingZeros64(x)
	_ = s
	z.mant = natSetUint64(z.mant, x<<uint32(s))
	z.exp = int32(64 - s)
	if z.prec < 64 {
		z.round(0)
	}
	return z
}

func (z *Float) SetUint64(x uint64) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetUint64 called on nil"))
	}
	return z.setBits64(false, x)
}

func (z *Float) SetInt64(x int64) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetInt64 called on nil"))
	}
	u := x
	_ = u
	if u < 0 {
		u = -u
	}

	return z.setBits64(x < 0, uint64(u))
}

func (z *Float) SetFloat64(x float64) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetFloat64 called on nil"))
	}
	if z.prec == 0 {
		z.prec = 53
	}
	if math.IsNaN(x) {
		moxierun.Fatal(func() string {
			__moxie_recv := (&ErrNaN{moxierun.Lit("Float.SetFloat64(NaN)")})
			_ = __moxie_recv
			return __moxie_recv.Error()
		}())
	}
	z.acc = Exact
	z.neg = math.Signbit(x)
	if x == 0 {
		z.form = zero
		return z
	}
	if math.IsInf(x, 0) {
		z.form = inf
		return z
	}

	z.form = finite
	fmant, exp := math.Frexp(x)
	_ = fmant
	_ = exp
	z.mant = natSetUint64(z.mant, 1<<63|math.Float64bits(fmant)<<11)
	z.exp = int32(exp)
	if z.prec < 53 {
		z.round(0)
	}
	return z
}

func fnorm(m []Word) (rn int64) {
	if debugFloat && (int32(len(m)) == 0 || m[int32(len(m))-1] == 0) {
		moxierun.Fatal(moxierun.Lit("msw of mantissa is 0"))
	}
	s := nlz(m[int32(len(m))-1])
	_ = s
	if s > 0 {
		c := lshVU(m, m, s)
		_ = c
		if debugFloat && c != 0 {
			moxierun.Fatal(moxierun.Lit("nlz or lshVU incorrect"))
		}
	}
	return int64(s)
}

func (z *Float) SetInt(x *Int) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetInt called on nil"))
	}

	nb := uint32(x.BitLen())
	_ = nb
	if z.prec == 0 {
		z.prec = max(nb, 64)
	}
	z.acc = Exact
	z.neg = x.neg
	if int32(len(x.abs)) == 0 {
		z.form = zero
		return z
	}

	z.mant = natSet(z.mant, x.abs)
	fnorm(z.mant)
	z.setExpAndRound(int64(nb), 0)
	return z
}

func (z *Float) SetRat(x *Rat) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetRat called on nil"))
	}
	if x.IsInt() {
		return z.SetInt(x.Num())
	}
	var a, b Float
	_ = a
	_ = b
	a.SetInt(x.Num())
	b.SetInt(x.Denom())
	if z.prec == 0 {
		z.prec = max(a.prec, b.prec)
	}
	return z.Quo(&a, &b)
}

func (z *Float) SetInf(signbit bool) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).SetInf called on nil"))
	}
	z.acc = Exact
	z.form = inf
	z.neg = signbit
	return z
}

func (z *Float) Set(x *Float) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Set called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	z.acc = Exact
	if z != x {
		z.form = x.form
		z.neg = x.neg
		if x.form == finite {
			z.exp = x.exp
			z.mant = natSet(z.mant, x.mant)
		}
		if z.prec == 0 {
			z.prec = x.prec
		} else if z.prec < x.prec {
			z.round(0)
		}
	}
	return z
}

func (z *Float) Copy(x *Float) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Copy called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	if z != x {
		z.prec = x.prec
		z.mode = x.mode
		z.acc = x.acc
		z.form = x.form
		z.neg = x.neg
		if z.form == finite {
			z.mant = natSet(z.mant, x.mant)
			z.exp = x.exp
		}
	}
	return z
}

func msb32(x []Word) (rn uint32) {
	var i int32 = int32(len(x)) - 1
	_ = i
	if i < 0 {
		return 0
	}
	if debugFloat && x[i]&(1<<(_W-1)) == 0 {
		moxierun.Fatal(moxierun.Lit("x not normalized"))
	}
	switch _W {
	case 32:
		return uint32(x[i])
	case 64:
		return uint32(x[i] >> 32)
	}
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func msb64(x []Word) (rn uint64) {
	var i int32 = int32(len(x)) - 1
	_ = i
	if i < 0 {
		return 0
	}
	if debugFloat && x[i]&(1<<(_W-1)) == 0 {
		moxierun.Fatal(moxierun.Lit("x not normalized"))
	}
	switch _W {
	case 32:
		v := uint64(x[i]) << 32
		if i > 0 {
			v |= uint64(x[i-1])
		}
		return v
	case 64:
		return uint64(x[i])
	}
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func (x *Float) Uint64() (rn uint64, raccuracy Accuracy) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Uint64 called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	switch x.form {
	case finite:
		if x.neg {
			return 0, Above
		}

		if x.exp <= 0 {

			return 0, Below
		}

		if x.exp <= 64 {

			u := msb64(x.mant) >> (64 - uint32(x.exp))
			_ = u
			if x.MinPrec() <= 64 {
				return u, Exact
			}
			return u, Below
		}

		return math.MaxUint64, Below
	case zero:
		return 0, Exact
	case inf:
		if x.neg {
			return 0, Above
		}
		return math.MaxUint64, Below
	}
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func (x *Float) Int64() (rn int64, raccuracy Accuracy) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Int64 called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	switch x.form {
	case finite:

		acc := makeAcc(x.neg)
		if x.exp <= 0 {

			return 0, acc
		}

		if x.exp <= 63 {

			i := int64(msb64(x.mant) >> (64 - uint32(x.exp)))
			_ = i
			if x.neg {
				i = -i
			}
			if x.MinPrec() <= uint32(x.exp) {
				return i, Exact
			}
			return i, acc
		}
		if x.neg {

			if x.exp == 64 && x.MinPrec() == 1 {
				acc = Exact
			}
			return math.MinInt64, acc
		}

		return math.MaxInt64, Below
	case zero:
		return 0, Exact
	case inf:
		if x.neg {
			return math.MinInt64, Above
		}
		return math.MaxInt64, Below
	}
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func (x *Float) Float32() (rfloat32 float32, raccuracy Accuracy) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Float32 called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	switch x.form {
	case finite:

		var (
			fbits int32 = 32
			mbits int32 = 23
			ebits int32 = fbits - mbits - 1
			bias  int32 = 1<<(ebits-1) - 1
			dmin  int32 = 1 - bias - mbits
			emin  int32 = 1 - bias
			emax  int32 = bias
		)
		_ = dmin

		e := x.exp - 1
		var p int32 = mbits + 1
		if e < emin {

			p = mbits + 1 - emin + int32(e)

			if p < 0 || p == 0 && natSticky(x.mant, uint32(int32(len(x.mant)))*uint32(_W)-1) == 0 {

				if x.neg {
					var z float32
					_ = z
					return -z, Above
				}
				return 0.0, Below
			}

			if p == 0 {
				if x.neg {
					return float32(-math.SmallestNonzeroFloat32), Below
				}
				return float32(math.SmallestNonzeroFloat32), Above
			}
		}

		var r Float
		r.prec = uint32(p)
		r.Set(x)
		e = r.exp - 1

		if r.form == inf || e > emax {

			if x.neg {
				return float32(math.Inf(-1)), Below
			}
			return float32(math.Inf(+1)), Above
		}

		var sign, bexp, mant uint32
		if x.neg {
			sign = 1 << (fbits - 1)
		}

		if e < emin {

			p = mbits + 1 - emin + int32(e)
			mant = msb32(r.mant) >> uint32(fbits-p)
		} else {

			bexp = uint32(e+bias) << mbits
			mant = msb32(r.mant) >> ebits & (1<<mbits - 1)
		}
		return math.Float32frombits(sign | bexp | mant), r.acc
	case zero:
		if x.neg {
			var z float32
			_ = z
			return -z, Exact
		}
		return 0.0, Exact
	case inf:
		if x.neg {
			return float32(math.Inf(-1)), Exact
		}
		return float32(math.Inf(+1)), Exact
	}
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func (x *Float) Float64() (rfloat64 float64, raccuracy Accuracy) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Float64 called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	switch x.form {
	case finite:

		var (
			fbits int32 = 64
			mbits int32 = 52
			ebits int32 = fbits - mbits - 1
			bias  int32 = 1<<(ebits-1) - 1
			dmin  int32 = 1 - bias - mbits
			emin  int32 = 1 - bias
			emax  int32 = bias
		)
		_ = dmin

		e := x.exp - 1
		var p int32 = mbits + 1
		if e < emin {

			p = mbits + 1 - emin + int32(e)

			if p < 0 || p == 0 && natSticky(x.mant, uint32(int32(len(x.mant)))*uint32(_W)-1) == 0 {

				if x.neg {
					var z float64
					_ = z
					return -z, Above
				}
				return 0.0, Below
			}

			if p == 0 {
				if x.neg {
					return -math.SmallestNonzeroFloat64, Below
				}
				return math.SmallestNonzeroFloat64, Above
			}
		}

		var r Float
		r.prec = uint32(p)
		r.Set(x)
		e = r.exp - 1

		if r.form == inf || e > emax {

			if x.neg {
				return math.Inf(-1), Below
			}
			return math.Inf(+1), Above
		}

		var sign, bexp, mant uint64
		if x.neg {
			sign = 1 << (fbits - 1)
		}

		if e < emin {

			p = mbits + 1 - emin + int32(e)
			mant = msb64(r.mant) >> uint32(fbits-p)
		} else {

			bexp = uint64(e+bias) << mbits
			mant = msb64(r.mant) >> ebits & (1<<mbits - 1)
		}
		return math.Float64frombits(sign | bexp | mant), r.acc
	case zero:
		if x.neg {
			var z float64
			_ = z
			return -z, Exact
		}
		return 0.0, Exact
	case inf:
		if x.neg {
			return math.Inf(-1), Exact
		}
		return math.Inf(+1), Exact
	}
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func (x *Float) Int() (rint *Int, raccuracy Accuracy) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Int called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	z := &Int{}
	_ = z
	switch x.form {
	case finite:

		acc := makeAcc(x.neg)
		if x.exp <= 0 {

			return z.SetInt64(0), acc
		}

		allBits := uint32(int32(len(x.mant))) * uint32(_W)
		exp := uint32(x.exp)
		if x.MinPrec() <= exp {
			acc = Exact
		}

		z.neg = x.neg
		switch {
		case exp > allBits:
			z.abs = natLsh(z.abs, x.mant, exp-allBits)
		default:
			z.abs = natSet(z.abs, x.mant)
		case exp < allBits:
			z.abs = natRsh(z.abs, x.mant, allBits-exp)
		}
		return z, acc
	case zero:
		return z.SetInt64(0), Exact
	case inf:
		return nil, makeAcc(x.neg)
	}
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func (x *Float) Rat(z *Rat) (rrat *Rat, raccuracy Accuracy) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Rat called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	if z == nil && x.form <= finite {
		z = &Rat{}
	}
	switch x.form {
	case finite:

		allBits := int32(int32(len(x.mant))) * _W

		z.a.neg = x.neg
		switch {
		case x.exp > allBits:
			z.a.abs = natLsh(z.a.abs, x.mant, uint32(x.exp-allBits))
			z.b.abs = moxierun.Resize(z.b.abs, 0)

		default:
			z.a.abs = natSet(z.a.abs, x.mant)
			z.b.abs = moxierun.Resize(z.b.abs, 0)

		case x.exp < allBits:
			z.a.abs = natSet(z.a.abs, x.mant)
			t := natSetUint64(z.b.abs, 1)
			z.b.abs = natLsh(t, t, uint32(allBits-x.exp))
			z.norm()
		}
		return z, Exact
	case zero:
		return z.SetInt64(0), Exact
	case inf:
		return nil, makeAcc(x.neg)
	}
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func (z *Float) Abs(x *Float) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Abs called on nil"))
	}
	z.Set(x)
	z.neg = false
	return z
}

func (z *Float) Neg(x *Float) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Neg called on nil"))
	}
	z.Set(x)
	z.neg = !z.neg
	return z
}

func validateBinaryOperands(x *Float, y *Float) {
	if !debugFloat {
		moxierun.Fatal(moxierun.Lit("validateBinaryOperands called but debugFloat is not set"))
	}
	if int32(len(x.mant)) == 0 {
		moxierun.Fatal(moxierun.Lit("empty mantissa for x"))
	}
	if int32(len(y.mant)) == 0 {
		moxierun.Fatal(moxierun.Lit("empty mantissa for y"))
	}
}

func (z *Float) uadd(x *Float, y *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).uadd called on nil"))
	}

	if debugFloat {
		validateBinaryOperands(x, y)
	}

	ex := int64(x.exp) - int64(int32(len(x.mant)))*int64(_W)
	_ = ex
	ey := int64(y.exp) - int64(int32(len(y.mant)))*int64(_W)
	_ = ey
	al := alias(z.mant, x.mant) || alias(z.mant, y.mant)
	_ = al

	switch {
	case ex < ey:
		if al {
			t := natLsh([]Word(nil), y.mant, uint32(ey-ex))
			_ = t
			z.mant = natAdd(z.mant, x.mant, t)
		} else {
			z.mant = natLsh(z.mant, y.mant, uint32(ey-ex))
			z.mant = natAdd(z.mant, x.mant, z.mant)
		}
	default:

		z.mant = natAdd(z.mant, x.mant, y.mant)
	case ex > ey:
		if al {
			t := natLsh([]Word(nil), x.mant, uint32(ex-ey))
			_ = t
			z.mant = natAdd(z.mant, t, y.mant)
		} else {
			z.mant = natLsh(z.mant, x.mant, uint32(ex-ey))
			z.mant = natAdd(z.mant, z.mant, y.mant)
		}
		ex = ey
	}

	z.setExpAndRound(ex+int64(int32(len(z.mant)))*int64(_W)-fnorm(z.mant), 0)
}

func (z *Float) usub(x *Float, y *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).usub called on nil"))
	}

	if debugFloat {
		validateBinaryOperands(x, y)
	}
	ex := int64(x.exp) - int64(int32(len(x.mant)))*int64(_W)
	_ = ex
	ey := int64(y.exp) - int64(int32(len(y.mant)))*int64(_W)
	_ = ey
	al := alias(z.mant, x.mant) || alias(z.mant, y.mant)
	_ = al
	switch {
	case ex < ey:
		if al {
			t := natLsh([]Word(nil), y.mant, uint32(ey-ex))
			_ = t
			z.mant = natSub(t, x.mant, t)
		} else {
			z.mant = natLsh(z.mant, y.mant, uint32(ey-ex))
			z.mant = natSub(z.mant, x.mant, z.mant)
		}
	default:

		z.mant = natSub(z.mant, x.mant, y.mant)
	case ex > ey:
		if al {
			t := natLsh([]Word(nil), x.mant, uint32(ex-ey))
			_ = t
			z.mant = natSub(t, t, y.mant)
		} else {
			z.mant = natLsh(z.mant, x.mant, uint32(ex-ey))
			z.mant = natSub(z.mant, z.mant, y.mant)
		}
		ex = ey
	}

	if int32(len(z.mant)) == 0 {
		z.acc = Exact
		z.form = zero
		z.neg = false
		return
	}

	z.setExpAndRound(ex+int64(int32(len(z.mant)))*int64(_W)-fnorm(z.mant), 0)
}

func (z *Float) umul(x *Float, y *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).umul called on nil"))
	}
	if debugFloat {
		validateBinaryOperands(x, y)
	}

	e := int64(x.exp) + int64(y.exp)
	_ = e
	if x == y {
		z.mant = natSqr(z.mant, nil, x.mant)
	} else {
		z.mant = natMul(z.mant, nil, x.mant, y.mant)
	}
	z.setExpAndRound(e-fnorm(z.mant), 0)
}

func (z *Float) uquo(x *Float, y *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).uquo called on nil"))
	}
	if debugFloat {
		validateBinaryOperands(x, y)
	}

	n := int32(z.prec/uint32(_W)) + 1
	_ = n

	xadj := x.mant
	_ = xadj
	if nd := n - int32(len(x.mant)) + int32(len(y.mant)); nd > 0 {

		xadj = make([]Word, int32(len(x.mant))+nd)
		for i := int32(0); i < int32(int32(len(x.mant))); i++ {
			xadj[nd+i] = x.mant[i]
		}
	}
	var d int32 = int32(len(xadj)) - int32(len(y.mant))
	_ = d

	stk := getStack()
	_ = stk
	defer stk.free()
	var r []Word
	_ = r
	z.mant, r = natDiv(z.mant, stk, nil, xadj, y.mant)
	e := int64(x.exp) - int64(y.exp) - int64(d-int32(len(z.mant)))*int64(_W)
	_ = e

	var sbit uint32
	_ = sbit
	if int32(len(r)) > 0 {
		sbit = 1
	}
	z.setExpAndRound(e-fnorm(z.mant), sbit)
}

func (x *Float) ucmp(y *Float) (rn int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).ucmp called on nil"))
	}
	if debugFloat {
		validateBinaryOperands(x, y)
	}
	switch {
	case x.exp < y.exp:
		return -1
	case x.exp > y.exp:
		return +1
	}
	var i int32 = int32(len(x.mant))
	_ = i
	var j int32 = int32(len(y.mant))
	_ = j
	for i > 0 || j > 0 {
		var xm, ym Word
		_ = xm
		_ = ym
		if i > 0 {
			i--
			xm = x.mant[i]
		}
		if j > 0 {
			j--
			ym = y.mant[j]
		}
		switch {
		case xm < ym:
			return -1
		case xm > ym:
			return +1
		}
	}
	return 0
}

func (z *Float) Add(x *Float, y *Float) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Add called on nil"))
	}
	if debugFloat {
		x.validate()
		y.validate()
	}
	if z.prec == 0 {
		z.prec = max(x.prec, y.prec)
	}
	if x.form == finite && y.form == finite {

		yneg := y.neg
		_ = yneg
		z.neg = x.neg
		if x.neg == yneg {

			z.uadd(x, y)
		} else {

			if x.ucmp(y) > 0 {
				z.usub(x, y)
			} else {
				z.neg = !z.neg
				z.usub(y, x)
			}
		}
		if z.form == zero && z.mode == ToNegativeInf && z.acc == Exact {
			z.neg = true
		}
		return z
	}
	if x.form == inf && y.form == inf && x.neg != y.neg {

		z.acc = Exact
		z.form = zero
		z.neg = false
		moxierun.Fatal(func() string {
			__moxie_recv := (&ErrNaN{moxierun.Lit("addition of infinities with opposite signs")})
			_ = __moxie_recv
			return __moxie_recv.Error()
		}())
	}
	if x.form == zero && y.form == zero {

		z.acc = Exact
		z.form = zero
		z.neg = x.neg && y.neg
		return z
	}
	if x.form == inf || y.form == zero {

		return z.Set(x)
	}

	return z.Set(y)
}

func (z *Float) Sub(x *Float, y *Float) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Sub called on nil"))
	}
	if debugFloat {
		x.validate()
		y.validate()
	}
	if z.prec == 0 {
		z.prec = max(x.prec, y.prec)
	}
	if x.form == finite && y.form == finite {

		yneg := y.neg
		_ = yneg
		z.neg = x.neg
		if x.neg != yneg {

			z.uadd(x, y)
		} else {

			if x.ucmp(y) > 0 {
				z.usub(x, y)
			} else {
				z.neg = !z.neg
				z.usub(y, x)
			}
		}
		if z.form == zero && z.mode == ToNegativeInf && z.acc == Exact {
			z.neg = true
		}
		return z
	}
	if x.form == inf && y.form == inf && x.neg == y.neg {

		z.acc = Exact
		z.form = zero
		z.neg = false
		moxierun.Fatal(func() string {
			__moxie_recv := (&ErrNaN{moxierun.Lit("subtraction of infinities with equal signs")})
			_ = __moxie_recv
			return __moxie_recv.Error()
		}())
	}
	if x.form == zero && y.form == zero {

		z.acc = Exact
		z.form = zero
		z.neg = x.neg && !y.neg
		return z
	}
	if x.form == inf || y.form == zero {

		return z.Set(x)
	}

	return z.Neg(y)
}

func (z *Float) Mul(x *Float, y *Float) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Mul called on nil"))
	}
	if debugFloat {
		x.validate()
		y.validate()
	}
	if z.prec == 0 {
		z.prec = max(x.prec, y.prec)
	}
	z.neg = x.neg != y.neg
	if x.form == finite && y.form == finite {

		z.umul(x, y)
		return z
	}
	z.acc = Exact
	if x.form == zero && y.form == inf || x.form == inf && y.form == zero {

		z.form = zero
		z.neg = false
		moxierun.Fatal(func() string {
			__moxie_recv := (&ErrNaN{moxierun.Lit("multiplication of zero with infinity")})
			_ = __moxie_recv
			return __moxie_recv.Error()
		}())
	}
	if x.form == inf || y.form == inf {

		z.form = inf
		return z
	}

	z.form = zero
	return z
}

func (z *Float) Quo(x *Float, y *Float) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Quo called on nil"))
	}
	if debugFloat {
		x.validate()
		y.validate()
	}
	if z.prec == 0 {
		z.prec = max(x.prec, y.prec)
	}
	z.neg = x.neg != y.neg
	if x.form == finite && y.form == finite {

		z.uquo(x, y)
		return z
	}
	z.acc = Exact
	if x.form == zero && y.form == zero || x.form == inf && y.form == inf {

		z.form = zero
		z.neg = false
		moxierun.Fatal(func() string {
			__moxie_recv := (&ErrNaN{moxierun.Lit("division of zero by zero or infinity by infinity")})
			_ = __moxie_recv
			return __moxie_recv.Error()
		}())
	}
	if x.form == zero || y.form == inf {

		z.form = zero
		return z
	}

	z.form = inf
	return z
}

func (x *Float) Cmp(y *Float) (rn int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Cmp called on nil"))
	}
	if debugFloat {
		x.validate()
		y.validate()
	}
	mx := x.ord()
	_ = mx
	my := y.ord()
	_ = my
	switch {
	case mx < my:
		return -1
	case mx > my:
		return +1
	}

	switch mx {
	case -1:
		return y.ucmp(x)
	case +1:
		return x.ucmp(y)
	}
	return 0
}

func (x *Float) ord() (rn int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).ord called on nil"))
	}
	var m int32
	_ = m
	switch x.form {
	case finite:
		m = 1
	case zero:
		return 0
	case inf:
		m = 2
	}
	if x.neg {
		m = -m
	}
	return m
}
