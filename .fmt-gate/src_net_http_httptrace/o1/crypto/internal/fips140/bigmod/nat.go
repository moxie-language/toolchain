package bigmod

import (
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/errors"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

var _W int32 = bits.UintSize

var _S int32 = _W / 8

type choice uint32

func not(c choice) (ret0 choice) { return 1 ^ c }

var yes = choice(1)

var no = choice(0)

func ctMask(on choice) (ret0 uint32) { return -uint32(on) }

func ctEq(x uint32, y uint32) (ret0 choice) {

	_, c1 := bits.Sub(x, y, 0)
	_ = c1
	_, c2 := bits.Sub(y, x, 0)
	_ = c2
	return not(choice(c1 | c2))
}

type Nat struct {
	limbs []uint32
}

var preallocTarget int32 = 2048

var preallocLimbs int32 = (preallocTarget + _W - 1) / _W

func NewNat() (ret0 *Nat) {
	limbs := make([]uint32, 0, preallocLimbs)
	_ = limbs
	return &Nat{limbs}
}

func (x *Nat) expand(n int32) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).expand called on nil"))
	}
	if int32(len(x.limbs)) > n {
		moxierun.Fatal(moxierun.Lit("bigmod: internal error: shrinking nat"))
	}
	if int32(cap(x.limbs)) < n {
		newLimbs := make([]uint32, n)
		_ = newLimbs
		copy(newLimbs, x.limbs)
		x.limbs = newLimbs
		return x
	}
	var old int32 = int32(len(x.limbs))
	_ = old
	x.limbs = moxierun.Resize(x.limbs, n)
	for i := int32(old); i < n; i++ {
		x.limbs[i] = 0
	}
	return x
}

func (x *Nat) reset(n int32) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).reset called on nil"))
	}
	if int32(cap(x.limbs)) < n {
		x.limbs = make([]uint32, n)
		return x
	}

	if n > int32(len(x.limbs)) {
		x.limbs = moxierun.Resize(x.limbs, n)
	}
	for i := int32(0); i < int32(len(x.limbs)); i++ {
		x.limbs[i] = 0
	}
	x.limbs = moxierun.Resize(x.limbs, n)
	return x
}

func (x *Nat) resetToBytes(b []byte) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).resetToBytes called on nil"))
	}
	x.reset((int32(len(b)) + _S - 1) / _S)
	if err := x.setBytes(b); err != nil {
		moxierun.Fatal(moxierun.Lit("bigmod: internal error: bad arithmetic"))
	}
	return x.trim()
}

func (x *Nat) trim() (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).trim called on nil"))
	}

	for i := int32(int32(len(x.limbs)) - 1); i >= 0; i-- {
		if x.limbs[i] != 0 {
			break
		}
		x.limbs = moxierun.Resize(x.limbs, i)
	}
	return x
}

func (x *Nat) set(y *Nat) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).set called on nil"))
	}
	x.reset(int32(len(y.limbs)))
	copy(x.limbs, y.limbs)
	return x
}

func (x *Nat) Bits() (ret0 []uint32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).Bits called on nil"))
	}
	return x.limbs
}

func (x *Nat) Bytes(m *Modulus) (ret0 []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).Bytes called on nil"))
	}
	i := m.Size()
	_ = i
	bytes := make([]byte, i)
	_ = bytes
	for _, limb := range x.limbs {
		_ = limb
		for j := int32(0); j < _S; j++ {
			i--
			if i < 0 {
				if limb == 0 {
					break
				}
				moxierun.Fatal(moxierun.Lit("bigmod: modulus is smaller than nat"))
			}
			bytes[i] = byte(limb)
			limb >>= 8
		}
	}
	return []byte(bytes)
}

func (x *Nat) SetBytes(b []byte, m *Modulus) (ret0 *Nat, ret1 error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).SetBytes called on nil"))
	}
	x.resetFor(m)
	if err := x.setBytes(b); err != nil {
		return nil, err
	}
	if x.cmpGeq(m.nat) == yes {
		return nil, errors.New(moxierun.Lit("input overflows the modulus"))
	}
	return x, nil
}

func (x *Nat) SetOverflowingBytes(b []byte, m *Modulus) (ret0 *Nat, ret1 error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).SetOverflowingBytes called on nil"))
	}
	x.resetFor(m)
	if err := x.setBytes(b); err != nil {
		return nil, err
	}

	if bitLen(x.limbs[int32(len(x.limbs))-1]) > bitLen(m.nat.limbs[int32(len(m.nat.limbs))-1]) {
		return nil, errors.New(moxierun.Lit("input overflows the modulus size"))
	}
	x.maybeSubtractModulus(no, m)
	return x, nil
}

func bigEndianUint(buf []byte) (ret0 uint32) {
	if _W == 64 {
		return uint32(byteorder.BEUint64(buf))
	}
	return uint32(byteorder.BEUint32(buf))
}

func (x *Nat) setBytes(b []byte) (ret0 error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).setBytes called on nil"))
	}
	var (
		i int32 = int32(int32(len(b)))
		k int32 = int32(0)
	)
	_ = i
	_ = k
	for k < int32(len(x.limbs)) && i >= _S {
		x.limbs[k] = bigEndianUint(moxierun.Reslice(b, int32(i-_S), int32(i)))
		i -= _S
		k++
	}
	for s := int32(0); s < _W && k < int32(len(x.limbs)) && i > 0; s += 8 {
		x.limbs[k] |= uint32(b[i-1]) << s
		i--
	}
	if i > 0 {
		return errors.New(moxierun.Lit("input overflows the modulus size"))
	}
	return nil
}

func (x *Nat) SetUint(y uint32) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).SetUint called on nil"))
	}
	x.reset(1)
	x.limbs[0] = y
	return x
}

func (x Nat) Equal(y *Nat) (ret0 choice) {
	var size int32 = int32(len(x.limbs))
	_ = size
	equal := yes
	_ = equal
	for i := int32(0); i < size; i++ {
		equal &= ctEq(x.limbs[i], y.limbs[i])
	}
	return equal
}

func (x *Nat) IsZero() (ret0 choice) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).IsZero called on nil"))
	}
	var size int32 = int32(len(x.limbs))
	_ = size
	zero := yes
	_ = zero
	for i := int32(0); i < size; i++ {
		zero &= ctEq(x.limbs[i], 0)
	}
	return zero
}

func (x *Nat) IsOne() (ret0 choice) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).IsOne called on nil"))
	}
	var size int32 = int32(len(x.limbs))
	_ = size
	if size == 0 {
		return no
	}
	one := ctEq(x.limbs[0], 1)
	_ = one
	for i := int32(1); i < size; i++ {
		one &= ctEq(x.limbs[i], 0)
	}
	return one
}

func (x *Nat) IsMinusOne(m *Modulus) (ret0 choice) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).IsMinusOne called on nil"))
	}
	minusOne := m.Nat()
	_ = minusOne
	minusOne.SubOne(m)
	return x.Equal(minusOne)
}

func (x *Nat) IsOdd() (ret0 choice) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).IsOdd called on nil"))
	}
	if int32(len(x.limbs)) == 0 {
		return no
	}
	return choice(x.limbs[0] & 1)
}

func (x *Nat) TrailingZeroBitsVarTime() (ret0 uint32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).TrailingZeroBitsVarTime called on nil"))
	}
	var t uint32
	_ = t
	limbs := x.limbs
	_ = limbs
	for _, l := range limbs {
		_ = l
		if l == 0 {
			t += uint32(_W)
			continue
		}
		t += uint32(bits.TrailingZeros(l))
		break
	}
	return t
}

func (x *Nat) cmpGeq(y *Nat) (ret0 choice) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).cmpGeq called on nil"))
	}
	var size int32 = int32(len(x.limbs))
	_ = size
	var c uint32
	_ = c
	for i := int32(0); i < size; i++ {
		_, c = bits.Sub(x.limbs[i], y.limbs[i], c)
	}

	return not(choice(c))
}

func (x *Nat) assign(on choice, y *Nat) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).assign called on nil"))
	}
	var size int32 = int32(len(x.limbs))
	_ = size
	mask := ctMask(on)
	_ = mask
	for i := int32(0); i < size; i++ {
		x.limbs[i] ^= mask & (x.limbs[i] ^ y.limbs[i])
	}
	return x
}

func (x *Nat) add(y *Nat) (c uint32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).add called on nil"))
	}
	var size int32 = int32(len(x.limbs))
	_ = size
	for i := int32(0); i < size; i++ {
		x.limbs[i], c = bits.Add(x.limbs[i], y.limbs[i], c)
	}
	return
}

func (x *Nat) sub(y *Nat) (c uint32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).sub called on nil"))
	}
	var size int32 = int32(len(x.limbs))
	_ = size
	for i := int32(0); i < size; i++ {
		x.limbs[i], c = bits.Sub(x.limbs[i], y.limbs[i], c)
	}
	return
}

func (x *Nat) ShiftRightVarTime(n uint32) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).ShiftRightVarTime called on nil"))
	}
	var size int32 = int32(len(x.limbs))
	_ = size
	shift := int32(n % uint32(_W))
	_ = shift
	shiftLimbs := int32(n / uint32(_W))
	_ = shiftLimbs

	var j int32
	_ = j
	for i := int32(0); i < size; i++ {
		j = i + shiftLimbs
		if j >= size {
			x.limbs[i] = 0
			continue
		}
		x.limbs[i] = x.limbs[j] >> shift
		if j+1 < size {
			x.limbs[i] |= x.limbs[j+1] << (_W - shift)
		}
	}
	return x
}

func (x *Nat) BitLenVarTime() (ret0 int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).BitLenVarTime called on nil"))
	}
	var size int32 = int32(len(x.limbs))
	_ = size
	for i := int32(size - 1); i >= 0; i-- {
		if x.limbs[i] != 0 {
			return i*_W + bitLen(x.limbs[i])
		}
	}
	return 0
}

func bitLen(n uint32) (ret0 int32) {
	var nb int32 = 0
	_ = nb

	for n != 0 {
		nb++
		n >>= 1
	}
	return nb
}

type Modulus struct {
	nat   *Nat
	odd   bool
	m0inv uint32
	rr    *Nat
}

func rr(m *Modulus) (ret0 *Nat) {
	r2 := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.ExpandFor(m)
	}()
	_ = r2
	n := uint32(int32(len(r2.limbs)))
	_ = n
	mLen := uint32(m.BitLen())
	_ = mLen
	logR := uint32(_W) * n
	_ = logR

	r2.limbs[n-1] = 1 << ((mLen - 1) % uint32(_W))

	for j := mLen - 1; j < logR; j++ {
		r2.Add(r2, m)
	}

	threshold := n / 4
	_ = threshold

	i := uint32(bits.UintSize)
	_ = i
	for logR>>i <= threshold {
		i--
	}
	for k := uint32(0); k < logR>>i; k++ {
		r2.Add(r2, m)
	}

	for i > 0 {
		r2.montgomeryMul(r2, r2, m)
		i--
		if logR>>i&1 != 0 {
			r2.Add(r2, m)
		}
	}
	return r2
}

func minusInverseModW(x uint32) (ret0 uint32) {

	y := x
	_ = y
	for i := int32(0); i < 5; i++ {
		y = y * (2 - x*y)
	}
	return -y
}

func NewModulus(b []byte) (ret0 *Modulus, ret1 error) {
	n := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.resetToBytes(b)
	}()
	_ = n
	return newModulus(n)
}

func NewModulusProduct(a []byte, b []byte) (ret0 *Modulus, ret1 error) {
	x := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.resetToBytes(a)
	}()
	_ = x
	y := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.resetToBytes(b)
	}()
	_ = y
	n := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.reset(int32(len(x.limbs)) + int32(len(y.limbs)))
	}()
	_ = n
	for __moxie_i := range y.limbs {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		n.limbs[i+int32(len(x.limbs))] = addMulVVW(n.limbs, i, x.limbs, y.limbs[i])
	}
	return newModulus(n.trim())
}

func newModulus(n *Nat) (ret0 *Modulus, ret1 error) {
	m := &Modulus{nat: n}
	_ = m
	if m.nat.IsZero() == yes || m.nat.IsOne() == yes {
		return nil, errors.New(moxierun.Lit("modulus must be > 1"))
	}
	if m.nat.IsOdd() == 1 {
		m.odd = true
		m.m0inv = minusInverseModW(m.nat.limbs[0])
		m.rr = rr(m)
	}
	return m, nil
}

func (m *Modulus) Size() (ret0 int32) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Modulus).Size called on nil"))
	}
	return (m.BitLen() + 7) / 8
}

func (m *Modulus) BitLen() (ret0 int32) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Modulus).BitLen called on nil"))
	}
	return m.nat.BitLenVarTime()
}

func (m *Modulus) Nat() (ret0 *Nat) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Modulus).Nat called on nil"))
	}

	n := NewNat()
	_ = n
	n.set(m.nat)
	return n
}

func (x *Nat) shiftIn(y uint32, m *Modulus) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).shiftIn called on nil"))
	}
	d := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.resetFor(m)
	}()
	_ = d
	var size int32 = int32(len(m.nat.limbs))
	_ = size

	needSubtraction := no
	_ = needSubtraction
	var carry uint32
	_ = carry
	var borrow uint32
	_ = borrow
	var mask uint32
	_ = mask
	var l uint32
	_ = l
	for i := int32(_W - 1); i >= 0; i-- {
		carry = (y >> i) & 1
		borrow = 0
		mask = ctMask(needSubtraction)
		for j := int32(0); j < size; j++ {
			l = x.limbs[j] ^ (mask & (x.limbs[j] ^ d.limbs[j]))
			x.limbs[j], carry = bits.Add(l, l, carry)
			d.limbs[j], borrow = bits.Sub(x.limbs[j], m.nat.limbs[j], borrow)
		}

		needSubtraction = not(choice(borrow)) | choice(carry)
	}
	return x.assign(needSubtraction, d)
}

func (out *Nat) Mod(x *Nat, m *Modulus) (ret0 *Nat) {
	if out == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).Mod called on nil"))
	}
	out.resetFor(m)
	var i int32 = int32(len(x.limbs)) - 1
	_ = i
	var start int32 = int32(len(m.nat.limbs)) - 2
	_ = start
	if i < start {
		start = i
	}
	for j := int32(start); j >= 0; j-- {
		out.limbs[j] = x.limbs[i]
		i--
	}

	for i >= 0 {
		out.shiftIn(x.limbs[i], m)
		i--
	}
	return out
}

func (x *Nat) ExpandFor(m *Modulus) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).ExpandFor called on nil"))
	}
	return x.expand(int32(len(m.nat.limbs)))
}

func (out *Nat) resetFor(m *Modulus) (ret0 *Nat) {
	if out == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).resetFor called on nil"))
	}
	return out.reset(int32(len(m.nat.limbs)))
}

func (x *Nat) maybeSubtractModulus(always choice, m *Modulus) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).maybeSubtractModulus called on nil"))
	}
	t := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.set(x)
	}()
	_ = t
	underflow := t.sub(m.nat)
	_ = underflow

	keep := not(choice(underflow)) | choice(always)
	_ = keep
	x.assign(keep, t)
}

func (x *Nat) Sub(y *Nat, m *Modulus) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).Sub called on nil"))
	}
	underflow := x.sub(y)
	_ = underflow

	t := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.set(x)
	}()
	_ = t
	t.add(m.nat)
	x.assign(choice(underflow), t)
	return x
}

func (x *Nat) SubOne(m *Modulus) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).SubOne called on nil"))
	}
	one := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.ExpandFor(m)
	}()
	_ = one
	one.limbs[0] = 1

	return x.Sub(one, m)
}

func (x *Nat) Add(y *Nat, m *Modulus) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).Add called on nil"))
	}
	overflow := x.add(y)
	_ = overflow
	x.maybeSubtractModulus(choice(overflow), m)
	return x
}

func (x *Nat) montgomeryRepresentation(m *Modulus) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).montgomeryRepresentation called on nil"))
	}

	return x.montgomeryMul(x, m.rr, m)
}

func (x *Nat) montgomeryReduction(m *Modulus) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).montgomeryReduction called on nil"))
	}

	one := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.ExpandFor(m)
	}()
	_ = one
	one.limbs[0] = 1
	return x.montgomeryMul(x, one, m)
}

func (x *Nat) montgomeryMul(a *Nat, b *Nat, m *Modulus) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).montgomeryMul called on nil"))
	}
	var n int32 = int32(len(m.nat.limbs))
	_ = n
	switch n {
	default:

		T := make([]uint32, n*2)

		var c, d, c1, c2, Y uint32
		for i := int32(0); i < n; i++ {
			_ = T[n+i]

			d = b.limbs[i]
			c1 = addMulVVW(T, i, a.limbs, d)

			Y = T[i] * m.m0inv

			c2 = addMulVVW(T, i, m.nat.limbs, Y)
			T[n+i], c = bits.Add(c1, c2, c)
		}

		x.reset(n)
		cnt := int32(int32(len(T))) - n
		if cnt > int32(int32(len(x.limbs))) {
			cnt = int32(int32(len(x.limbs)))
		}
		for i := int32(0); i < cnt; i++ {
			x.limbs[i] = T[n+i]
		}
		x.maybeSubtractModulus(choice(c), m)

	case 1024 / _W:
		var nLimbs int32 = 1024 / _W
		T := make([]uint32, nLimbs*2)
		var c, d, c1, c2, Y uint32
		for i := int32(0); i < nLimbs; i++ {
			d = b.limbs[i]
			c1 = addMulVVW1024(&T[i], &a.limbs[0], d)
			Y = T[i] * m.m0inv
			c2 = addMulVVW1024(&T[i], &m.nat.limbs[0], Y)
			T[nLimbs+i], c = bits.Add(c1, c2, c)
		}

		x.reset(nLimbs)
		cnt := int32(int32(len(T))) - nLimbs
		if cnt > int32(int32(len(x.limbs))) {
			cnt = int32(int32(len(x.limbs)))
		}
		for i := int32(0); i < cnt; i++ {
			x.limbs[i] = T[nLimbs+i]
		}
		x.maybeSubtractModulus(choice(c), m)
	case 1536 / _W:
		var nLimbs int32 = 1536 / _W
		T := make([]uint32, nLimbs*2)
		var c, d, c1, c2, Y uint32
		for i := int32(0); i < nLimbs; i++ {
			d = b.limbs[i]
			c1 = addMulVVW1536(&T[i], &a.limbs[0], d)
			Y = T[i] * m.m0inv
			c2 = addMulVVW1536(&T[i], &m.nat.limbs[0], Y)
			T[nLimbs+i], c = bits.Add(c1, c2, c)
		}

		x.reset(nLimbs)
		cnt := int32(int32(len(T))) - nLimbs
		if cnt > int32(int32(len(x.limbs))) {
			cnt = int32(int32(len(x.limbs)))
		}
		for i := int32(0); i < cnt; i++ {
			x.limbs[i] = T[nLimbs+i]
		}
		x.maybeSubtractModulus(choice(c), m)
	case 2048 / _W:
		var nLimbs int32 = 2048 / _W
		T := make([]uint32, nLimbs*2)
		var c, d, c1, c2, Y uint32
		for i := int32(0); i < nLimbs; i++ {
			d = b.limbs[i]
			c1 = addMulVVW2048(&T[i], &a.limbs[0], d)
			Y = T[i] * m.m0inv
			c2 = addMulVVW2048(&T[i], &m.nat.limbs[0], Y)
			T[nLimbs+i], c = bits.Add(c1, c2, c)
		}

		x.reset(nLimbs)
		cnt := int32(int32(len(T))) - nLimbs
		if cnt > int32(int32(len(x.limbs))) {
			cnt = int32(int32(len(x.limbs)))
		}
		for i := int32(0); i < cnt; i++ {
			x.limbs[i] = T[nLimbs+i]
		}
		x.maybeSubtractModulus(choice(c), m)
	}
	return x
}

func addMulVVW(z []uint32, off int32, x []uint32, y uint32) (carry uint32) {
	for __moxie_i := range x {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		hi, lo := bits.Mul(x[i], y)
		_ = hi
		_ = lo
		lo, c := bits.Add(lo, z[off+i], 0)
		_ = lo
		_ = c

		hi, _ = bits.Add(hi, 0, c)
		lo, c = bits.Add(lo, carry, 0)
		hi, _ = bits.Add(hi, 0, c)
		carry = hi
		z[off+i] = lo
	}
	return carry
}

func (x *Nat) Mul(y *Nat, m *Modulus) (ret0 *Nat) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).Mul called on nil"))
	}
	if m.odd {

		xR := func() *Nat {
			__moxie_recv := func() *Nat {
				__moxie_recv := NewNat()
				return __moxie_recv.set(x)
			}()
			_ = __moxie_recv
			return __moxie_recv.montgomeryRepresentation(m)
		}()
		_ = xR
		return x.montgomeryMul(xR, y, m)
	}
	var n int32 = int32(len(m.nat.limbs))
	_ = n
	switch n {
	default:

		T := make([]uint32, n*2)

		for i := int32(0); i < n; i++ {
			T[n+i] = addMulVVW(T, i, x.limbs, y.limbs[i])
		}

		return x.Mod(&Nat{limbs: T}, m)

	case 1024 / _W:
		var nLimbs int32 = 1024 / _W
		T := make([]uint32, nLimbs*2)
		for i := int32(0); i < nLimbs; i++ {
			T[nLimbs+i] = addMulVVW1024(&T[i], &x.limbs[0], y.limbs[i])
		}
		return x.Mod(&Nat{limbs: T}, m)
	case 1536 / _W:
		var nLimbs int32 = 1536 / _W
		T := make([]uint32, nLimbs*2)
		for i := int32(0); i < nLimbs; i++ {
			T[nLimbs+i] = addMulVVW1536(&T[i], &x.limbs[0], y.limbs[i])
		}
		return x.Mod(&Nat{limbs: T}, m)
	case 2048 / _W:
		var nLimbs int32 = 2048 / _W
		T := make([]uint32, nLimbs*2)
		for i := int32(0); i < nLimbs; i++ {
			T[nLimbs+i] = addMulVVW2048(&T[i], &x.limbs[0], y.limbs[i])
		}
		return x.Mod(&Nat{limbs: T}, m)
	}
	panic("moxie: unreachable")
}

func (out *Nat) Exp(x *Nat, e []byte, m *Modulus) (ret0 *Nat) {
	if out == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).Exp called on nil"))
	}
	if !m.odd {
		moxierun.Fatal(moxierun.Lit("bigmod: modulus for Exp must be odd"))
	}

	table := []*Nat{NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat(), NewNat()}
	_ = table

	table[0].set(x)
	table[0].montgomeryRepresentation(m)
	for i := int32(1); i < int32(len(table)); i++ {
		table[i].montgomeryMul(table[i-1], table[0], m)
	}
	out.resetFor(m)
	out.limbs[0] = 1
	out.montgomeryRepresentation(m)
	tmp := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.ExpandFor(m)
	}()
	_ = tmp
	var k uint32
	_ = k

	var nibbleBits = int32(4)
	_ = nibbleBits
	for _, b := range e {
		_ = b
		for _, j := range []int32{4, 0} {
			_ = j

			for d := int32(0); d < nibbleBits; d++ {
				out.montgomeryMul(out, out, m)
			}

			k = uint32((b >> j) & 0b1111)
			for __moxie_i := range table {
				_ = __moxie_i
				var i int32 = int32(__moxie_i)
				_ = i
				tmp.assign(ctEq(k, uint32(i+1)), table[i])
			}

			tmp.montgomeryMul(out, tmp, m)
			out.assign(not(ctEq(k, 0)), tmp)
		}
	}
	return out.montgomeryReduction(m)
}

func (out *Nat) ExpShortVarTime(x *Nat, e uint32, m *Modulus) (ret0 *Nat) {
	if out == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).ExpShortVarTime called on nil"))
	}
	if !m.odd {
		moxierun.Fatal(moxierun.Lit("bigmod: modulus for ExpShortVarTime must be odd"))
	}

	xR := NewNat()
	_ = xR
	xR.set(x)
	xR.montgomeryRepresentation(m)
	out.set(xR)
	for i := int32(bits.UintSize - bits.Len(e) + 1); i < bits.UintSize; i++ {
		out.montgomeryMul(out, out, m)
		if k := (e >> (bits.UintSize - i - 1)) & 1; k != 0 {
			out.montgomeryMul(out, xR, m)
		}
	}
	return out.montgomeryReduction(m)
}

func (x *Nat) InverseVarTime(a *Nat, m *Modulus) (ret0 *Nat, ret1 bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).InverseVarTime called on nil"))
	}
	u, A, err := extendedGCD(a, m.nat)
	_ = u
	_ = A
	_ = err
	if err != nil {
		return x, false
	}
	if u.IsOne() == no {
		return x, false
	}
	return x.set(A), true
}

func (x *Nat) GCDVarTime(a *Nat, b *Nat) (ret0 *Nat, ret1 error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).GCDVarTime called on nil"))
	}
	u, _, err := extendedGCD(a, b)
	_ = u
	_ = err
	if err != nil {
		return nil, err
	}
	return x.set(u), nil
}

func extendedGCD(a *Nat, m *Nat) (u *Nat, A *Nat, err error) {

	if a.IsZero() == yes || m.IsZero() == yes {
		return nil, nil, errors.New(moxierun.Lit("extendedGCD: a or m is zero"))
	}
	if a.IsOdd() == no && m.IsOdd() == no {
		return nil, nil, errors.New(moxierun.Lit("extendedGCD: both a and m are even"))
	}
	var size int32 = max(int32(len(a.limbs)), int32(len(m.limbs)))
	_ = size
	u = func() *Nat {
		__moxie_recv := func() *Nat {
			__moxie_recv := NewNat()
			return __moxie_recv.set(a)
		}()
		_ = __moxie_recv
		return __moxie_recv.expand(size)
	}()
	v := func() *Nat {
		__moxie_recv := func() *Nat {
			__moxie_recv := NewNat()
			return __moxie_recv.set(m)
		}()
		_ = __moxie_recv
		return __moxie_recv.expand(size)
	}()
	_ = v
	A = func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.reset(int32(len(m.limbs)))
	}()
	A.limbs[0] = 1
	B := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.reset(int32(len(a.limbs)))
	}()
	_ = B
	C := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.reset(int32(len(m.limbs)))
	}()
	_ = C
	D := func() *Nat {
		__moxie_recv := NewNat()
		_ = __moxie_recv
		return __moxie_recv.reset(int32(len(a.limbs)))
	}()
	_ = D
	D.limbs[0] = 1

	for {

		if u.IsOdd() == yes && v.IsOdd() == yes {
			if v.cmpGeq(u) == no {
				u.sub(v)
				A.Add(C, &Modulus{nat: m})
				B.Add(D, &Modulus{nat: a})
			} else {
				v.sub(u)
				C.Add(A, &Modulus{nat: m})
				D.Add(B, &Modulus{nat: a})
			}
		}

		if u.IsOdd() == v.IsOdd() {
			moxierun.Fatal(moxierun.Lit("bigmod: internal error: u and v are not in the expected state"))
		}

		if u.IsOdd() == no {
			rshift1(u, 0)
			if A.IsOdd() == yes || B.IsOdd() == yes {
				rshift1(A, A.add(m))
				rshift1(B, B.add(a))
			} else {
				rshift1(A, 0)
				rshift1(B, 0)
			}
		} else {

			rshift1(v, 0)
			if C.IsOdd() == yes || D.IsOdd() == yes {
				rshift1(C, C.add(m))
				rshift1(D, D.add(a))
			} else {
				rshift1(C, 0)
				rshift1(D, 0)
			}
		}
		if v.IsZero() == yes {
			return u, A, nil
		}
	}
	panic("moxie: unreachable")
}

func rshift1(a *Nat, carry uint32) {
	var size int32 = int32(len(a.limbs))
	_ = size
	for i := int32(0); i < size; i++ {
		a.limbs[i] >>= 1
		if i+1 < size {
			a.limbs[i] |= a.limbs[i+1] << (_W - 1)
		} else {
			a.limbs[i] |= carry << (_W - 1)
		}
	}
}

func (x *Nat) DivShortVarTime(y uint32) (ret0 uint32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bigmod.(*Nat).DivShortVarTime called on nil"))
	}
	if y == 0 {
		moxierun.Fatal(moxierun.Lit("bigmod: division by zero"))
	}
	var r uint32
	_ = r
	for i := int32(int32(len(x.limbs)) - 1); i >= 0; i-- {
		x.limbs[i], r = bits.Div(r, x.limbs[i], y)
	}
	return r
}

//mxtogo:generated stringer
func (v Nat) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Modulus) String() string {
	return string(moxierun.Render(v))
}
