package big

import (
	"moxieout/internal/byteorder"
	"moxieout/math/bits"
	"moxieout/math/rand"
	"moxieout/moxierun"
	"moxieout/slices"
)

func _natOne() (rnat []Word) { return []Word{1} }

func _natTwo() (rnat []Word) { return []Word{2} }

func _natFive() (rnat []Word) { return []Word{5} }

func _natTen() (rnat []Word) { return []Word{10} }

func natString(z []Word) (rs []byte) {
	return []byte(moxierun.Concat(moxierun.Lit("0x"), []byte(natItoa(z, false, 16))))
}

func natNorm(z []Word) (rnat []Word) {
	var i int32 = int32(len(z))
	_ = i
	for i > 0 && z[i-1] == 0 {
		i--
	}

	return moxierun.Resize(z, i)
}

func natAlloc(z []Word, n int32) (rnat []Word) {
	if n <= int32(cap(z)) {

		return moxierun.Resize(z, n)
	}
	if n == 1 {
		return make([]Word, 1)
	}
	var e int32 = 4
	_ = e
	return make([]Word, n, n+e)
}

func natSetWord(z []Word, x Word) (rnat []Word) {
	if x == 0 {
		return moxierun.Resize(z, 0)
	}
	z = natAlloc(z, 1)
	z[0] = x
	return z
}

func natSetUint64(z []Word, x uint64) (rnat []Word) {

	if w := Word(x); uint64(w) == x {
		return natSetWord(z, w)
	}

	z = natAlloc(z, 2)
	z[1] = Word(x >> 32)
	z[0] = Word(x)
	return z
}

func natSet(z []Word, x []Word) (rnat []Word) {
	z = natAlloc(z, int32(len(x)))
	copy(z, x)
	return z
}

func natAdd(z []Word, x []Word, y []Word) (rnat []Word) {
	var m int32 = int32(len(x))
	_ = m
	var n int32 = int32(len(y))
	_ = n
	switch {
	case m < n:
		return natAdd(z, y, x)
	case m == 0:

		return moxierun.Resize(z, 0)
	case n == 0:

		return natSet(z, x)
	}

	z = natAlloc(z, m+1)
	c := addVVAt(z, 0, x, 0, y, 0, n)
	_ = c
	if m > n {
		c = addVWAt(z, n, x, n, m-n, c)
	}
	z[m] = c
	return natNorm(z)
}

func natSub(z []Word, x []Word, y []Word) (rnat []Word) {
	var m int32 = int32(len(x))
	_ = m
	var n int32 = int32(len(y))
	_ = n
	switch {
	case m < n:
		moxierun.Fatal(moxierun.Lit("underflow"))
	case m == 0:

		return moxierun.Resize(z, 0)
	case n == 0:

		return natSet(z, x)
	}

	z = natAlloc(z, m)
	c := subVVAt(z, 0, x, 0, y, 0, n)
	_ = c
	if m > n {
		c = subVWAt(z, n, x, n, m-n, c)
	}
	if c != 0 {
		moxierun.Fatal(moxierun.Lit("underflow"))
	}
	return natNorm(z)
}

func natCmp(x []Word, y []Word) (r int32) {
	var m int32 = int32(len(x))
	_ = m
	var n int32 = int32(len(y))
	_ = n
	if m != n || m == 0 {
		switch {
		case m < n:
			r = -1
		case m > n:
			r = 1
		}
		return
	}
	var i int32 = m - 1
	_ = i
	for i > 0 && x[i] == y[i] {
		i--
	}
	switch {
	case x[i] < y[i]:
		r = -1
	case x[i] > y[i]:
		r = 1
	}
	return
}

func natMontgomery(z []Word, x []Word, y []Word, m []Word, k Word, n int32) (rnat []Word) {

	if int32(len(x)) != n || int32(len(y)) != n || int32(len(m)) != n {
		moxierun.Fatal(moxierun.Lit("math/big: mismatched montgomery number lengths"))
	}
	z = natAlloc(z, n*2)
	clear(z)
	var c Word
	_ = c
	for i := int32(0); i < n; i++ {
		d := y[i]
		_ = d

		c2 := addMulVVWWAt(z, i, z, i, x, 0, n, d, 0)
		_ = c2
		t := z[i] * k
		_ = t
		c3 := addMulVVWWAt(z, i, z, i, m, 0, n, t, 0)
		_ = c3
		cx := c + c2
		_ = cx
		cy := cx + c3
		_ = cy
		z[n+i] = cy
		if cx < c2 || cy < c3 {
			c = 1
		} else {
			c = 0
		}
	}
	if c != 0 {
		subVVAt(z, 0, z, n, m, 0, n)
	} else {
		for i := int32(0); i < n && n+i < int32(int32(len(z))); i++ {
			z[i] = z[n+i]
		}
	}
	return moxierun.Resize(z, n)
}

func alias(x []Word, y []Word) (rok bool) {
	return int32(cap(x)) > 0 && int32(cap(x)) == int32(cap(y)) && &x[0] == &y[0]
}

func addTo(z []Word, x []Word) { addToAt(z, 0, int32(len(z)), x, 0, int32(len(x))) }

func natMulRange(z []Word, stk *stack, a uint64, b uint64) (rnat []Word) {
	switch {
	case a == 0:

		return natSetUint64(z, 0)
	case a > b:
		return natSetUint64(z, 1)
	case a == b:
		return natSetUint64(z, a)
	case a+1 == b:
		return natMul(z, stk, natSetUint64([]Word(nil), a), natSetUint64([]Word(nil), b))
	}
	if stk == nil {
		stk = getStack()
		defer stk.free()
	}
	m := a + (b-a)/2
	_ = m
	return natMul(z, stk, natMulRange([]Word(nil), stk, a, m), natMulRange([]Word(nil), stk, m+1, b))
}

type stack struct {
	w []Word
}

func getStack() (rstack *stack) { return &stack{} }

func (s *stack) free() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*stack).free called on nil"))
	}
}

func (s *stack) save() (rn int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*stack).save called on nil"))
	}
	return int32(len(s.w))
}

func (s *stack) restore(n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*stack).restore called on nil"))
	}
	s.w = moxierun.Resize(s.w, n)
}

func (s *stack) nat(n int32) (rnat []Word) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*stack).nat called on nil"))
	}
	nr := (n + 3) &^ 3
	_ = nr
	var off int32 = int32(len(s.w))
	_ = off
	s.w = slices.Grow(s.w, nr)
	s.w = moxierun.Resize(s.w, off+nr)
	x := moxierun.Reslice3(s.w, int32(off), int32(off+n), int32(off+n))
	_ = x
	if n > 0 {
		x[0] = 0xfedcb
	}
	return x
}

func natBitLen(x []Word) (rn int32) {

	if i := int32(int32(len(x)) - 1); i >= 0 {

		top := uint32(x[i])
		_ = top
		top |= top >> 1
		top |= top >> 2
		top |= top >> 4
		top |= top >> 8
		top |= top >> 16
		top |= top >> 16 >> 16
		return i*_W + bits.Len(top)
	}
	return 0
}

func natTrailingZeroBits(x []Word) (rn uint32) {
	if int32(len(x)) == 0 {
		return 0
	}
	var i uint32
	_ = i
	for x[i] == 0 {
		i++
	}

	return i*uint32(_W) + uint32(bits.TrailingZeros(uint32(x[i])))
}

func natIsPow2(x []Word) (rn uint32, rok bool) {
	var i uint32
	_ = i
	for x[i] == 0 {
		i++
	}
	if i == uint32(int32(len(x)))-1 && x[i]&(x[i]-1) == 0 {
		return i*uint32(_W) + uint32(bits.TrailingZeros(uint32(x[i]))), true
	}
	return 0, false
}

func same(x []Word, y []Word) (rok bool) {
	return int32(len(x)) == int32(len(y)) && int32(len(x)) > 0 && &x[0] == &y[0]
}

func natLsh(z []Word, x []Word, s uint32) (rnat []Word) {
	if s == 0 {
		if same(z, x) {
			return z
		}
		if !alias(z, x) {
			return natSet(z, x)
		}
	}
	var m int32 = int32(len(x))
	_ = m
	if m == 0 {
		return moxierun.Resize(z, 0)
	}
	var n int32 = m + int32(s/uint32(_W))
	_ = n
	z = natAlloc(z, n+1)
	if s %= uint32(_W); s == 0 {

		for i := int32(m - 1); i >= 0 && i < int32(int32(len(x))); i-- {
			z[n-m+i] = x[i]
		}
		z[n] = 0
	} else {
		z[n] = lshVUAt(z, n-m, m, x, 0, s)
	}
	zeroWordsAt(z, 0, n-m)
	return natNorm(z)
}

func natRsh(z []Word, x []Word, s uint32) (rnat []Word) {
	if s == 0 {
		if same(z, x) {
			return z
		}
		if !alias(z, x) {
			return natSet(z, x)
		}
	}
	var m int32 = int32(len(x))
	_ = m
	var n int32 = m - int32(s/uint32(_W))
	_ = n
	if n <= 0 {
		return moxierun.Resize(z, 0)
	}

	z = natAlloc(z, n)
	if s %= uint32(_W); s == 0 {
		for i := int32(0); i < n; i++ {
			z[i] = x[m-n+i]
		}
	} else {
		rshVUAt(z, 0, n, x, m-n, s)
	}
	return natNorm(z)
}

func natSetBit(z []Word, x []Word, i uint32, b uint32) (rnat []Word) {
	j := int32(i / uint32(_W))
	_ = j
	m := Word(1) << (i % uint32(_W))
	_ = m
	var n int32 = int32(len(x))
	_ = n
	switch b {
	case 0:
		z = natAlloc(z, n)
		copy(z, x)
		if j >= n {

			return z
		}
		z[j] &^= m
		return natNorm(z)
	case 1:
		if j >= n {
			z = natAlloc(z, j+1)
			zeroWordsAt(z, n, j+1-n)
		} else {
			z = natAlloc(z, n)
		}
		copy(z, x)
		z[j] |= m

		return z
	}
	moxierun.Fatal(moxierun.Lit("set bit is not 0 or 1"))
	panic("moxie: unreachable")
}

func natBit(x []Word, i uint32) (rn uint32) {
	j := i / uint32(_W)
	_ = j
	if j >= uint32(int32(len(x))) {
		return 0
	}

	return uint32(x[j] >> (i % uint32(_W)) & 1)
}

func natSticky(x []Word, i uint32) (rn uint32) {
	j := i / uint32(_W)
	_ = j
	if j >= uint32(int32(len(x))) {
		if int32(len(x)) == 0 {
			return 0
		}
		return 1
	}

	for k := uint32(0); k < j; k++ {
		if x[k] != 0 {
			return 1
		}
	}
	if x[j]<<(uint32(_W)-i%uint32(_W)) != 0 {
		return 1
	}
	return 0
}

func natAnd(z []Word, x []Word, y []Word) (rnat []Word) {
	var m int32 = int32(len(x))
	_ = m
	var n int32 = int32(len(y))
	_ = n
	if m > n {
		m = n
	}

	z = natAlloc(z, m)
	for i := int32(0); i < m; i++ {
		z[i] = x[i] & y[i]
	}
	return natNorm(z)
}

func natTrunc(z []Word, x []Word, n uint32) (rnat []Word) {
	w := (n + uint32(_W) - 1) / uint32(_W)
	_ = w
	if uint32(int32(len(x))) < w {
		return natSet(z, x)
	}
	z = natAlloc(z, int32(w))
	copy(z, x)
	if n%uint32(_W) != 0 {
		z[int32(len(z))-1] &= 1<<(n%uint32(_W)) - 1
	}
	return natNorm(z)
}

func natAndNot(z []Word, x []Word, y []Word) (rnat []Word) {
	var m int32 = int32(len(x))
	_ = m
	var n int32 = int32(len(y))
	_ = n
	if n > m {
		n = m
	}

	z = natAlloc(z, m)
	for i := int32(0); i < n; i++ {
		z[i] = x[i] &^ y[i]
	}
	for i := int32(n); i < m && i < int32(int32(len(x))); i++ {
		z[i] = x[i]
	}
	return natNorm(z)
}

func natOr(z []Word, x []Word, y []Word) (rnat []Word) {
	var m int32 = int32(len(x))
	_ = m
	var n int32 = int32(len(y))
	_ = n
	s := x
	_ = s
	if m < n {
		n, m = m, n
		s = y
	}

	z = natAlloc(z, m)
	for i := int32(0); i < n; i++ {
		z[i] = x[i] | y[i]
	}
	for i := int32(n); i < m && i < int32(int32(len(s))); i++ {
		z[i] = s[i]
	}
	return natNorm(z)
}

func natXor(z []Word, x []Word, y []Word) (rnat []Word) {
	var m int32 = int32(len(x))
	_ = m
	var n int32 = int32(len(y))
	_ = n
	s := x
	_ = s
	if m < n {
		n, m = m, n
		s = y
	}

	z = natAlloc(z, m)
	for i := int32(0); i < n; i++ {
		z[i] = x[i] ^ y[i]
	}
	for i := int32(n); i < m && i < int32(int32(len(s))); i++ {
		z[i] = s[i]
	}
	return natNorm(z)
}

func natRandom(z []Word, rnd *rand.Rand, limit []Word, n int32) (rnat []Word) {
	if alias(z, limit) {
		z = nil
	}
	z = natAlloc(z, int32(len(limit)))
	bitLengthOfMSW := uint32(n % _W)
	_ = bitLengthOfMSW
	if bitLengthOfMSW == 0 {
		bitLengthOfMSW = uint32(_W)
	}
	mask := Word((1 << bitLengthOfMSW) - 1)
	_ = mask
	for {
		switch _W {
		case 32:
			for __moxie_i := range z {
				_ = __moxie_i
				var i int32 = int32(__moxie_i)
				_ = i
				z[i] = Word(rnd.Uint32())
			}
		case 64:
			for __moxie_i := range z {
				_ = __moxie_i
				var i int32 = int32(__moxie_i)
				_ = i
				z[i] = Word(rnd.Uint32()) | Word(rnd.Uint32())<<32
			}
		default:
			moxierun.Fatal(moxierun.Lit("unknown word size"))
		}
		z[int32(len(limit))-1] &= mask
		if natCmp(z, limit) < 0 {
			break
		}
	}
	return natNorm(z)
}

func natExpNN(z []Word, stk *stack, x []Word, y []Word, m []Word, slow bool) (rnat []Word) {
	if alias(z, x) || alias(z, y) {

		z = nil
	}

	if int32(len(m)) == 1 && m[0] == 1 {
		return natSetWord(z, 0)
	}

	if int32(len(y)) == 0 {
		return natSetWord(z, 1)
	}

	if int32(len(x)) == 0 {
		return natSetWord(z, 0)
	}

	if int32(len(x)) == 1 && x[0] == 1 {
		return natSetWord(z, 1)
	}

	if int32(len(y)) == 1 && y[0] == 1 && int32(len(m)) == 0 {
		return natSet(z, x)
	}
	if stk == nil {
		stk = getStack()
		defer stk.free()
	}
	if int32(len(y)) == 1 && y[0] == 1 {

		return natRem(z, stk, x, m)
	}

	if int32(len(m)) != 0 {

		z = natAlloc(z, int32(len(m)))

		if int32(len(y)) > 1 && !slow {
			if m[0]&1 == 1 {
				return natExpNNMontgomery(z, stk, x, y, m)
			}
			if logM, ok := natIsPow2(m); ok {
				return natExpNNWindowed(z, stk, x, y, logM)
			}
			return natExpNNMontgomeryEven(z, stk, x, y, m)
		}
	}
	z = natSet(z, x)
	v := y[int32(len(y))-1]
	_ = v
	shift := nlz(v) + 1
	_ = shift
	v <<= shift
	var q []Word
	_ = q
	var mask Word = 1 << uint32(_W-1)
	_ = mask
	var w int32 = _W - int32(shift)
	_ = w

	var zz, r []Word
	_ = zz
	_ = r
	for j := int32(0); j < w; j++ {
		zz = natSqr(zz, stk, z)
		zz, z = z, zz
		if v&mask != 0 {
			zz = natMul(zz, stk, z, x)
			zz, z = z, zz
		}
		if int32(len(m)) != 0 {
			zz, r = natDiv(zz, stk, r, z, m)
			zz, r, q, z = q, z, zz, r
		}
		v <<= 1
	}
	for i := int32(int32(len(y)) - 2); i >= 0; i-- {
		v = y[i]
		for j := int32(0); j < _W; j++ {
			zz = natSqr(zz, stk, z)
			zz, z = z, zz
			if v&mask != 0 {
				zz = natMul(zz, stk, z, x)
				zz, z = z, zz
			}
			if int32(len(m)) != 0 {
				zz, r = natDiv(zz, stk, r, z, m)
				zz, r, q, z = q, z, zz, r
			}
			v <<= 1
		}
	}
	return natNorm(z)
}

func natExpNNMontgomeryEven(z []Word, stk *stack, x []Word, y []Word, m []Word) (rnat []Word) {

	n := natTrailingZeroBits(m)
	_ = n
	m1 := natLsh([]Word(nil), _natOne(), n)
	_ = m1
	m2 := natRsh([]Word(nil), m, n)
	_ = m2

	z1 := natExpNN([]Word(nil), stk, x, y, m1, false)
	_ = z1
	z2 := natExpNN([]Word(nil), stk, x, y, m2, false)
	_ = z2

	z = natSet(z, z2)

	z1 = natSubMod2N(z1, z1, z2, n)

	m2inv := natModInverse([]Word(nil), m2, m1)
	_ = m2inv
	z2 = natMul(z2, stk, z1, m2inv)
	z2 = natTrunc(z2, z2, n)

	z = natAdd(z, z, natMul(z1, stk, z2, m2))
	return z
}

func natExpNNWindowed(z []Word, stk *stack, x []Word, y []Word, logM uint32) (rnat []Word) {
	if int32(len(y)) <= 1 {
		moxierun.Fatal(moxierun.Lit("big: misuse of expNNWindowed"))
	}
	if x[0]&1 == 0 {

		return natSetWord(z, 0)
	}
	if logM == 1 {
		return natSetWord(z, 1)
	}

	defer stk.restore(stk.save())
	w := int32((logM + uint32(_W) - 1) / uint32(_W))
	_ = w
	zz := stk.nat(w)
	_ = zz
	var n int32 = 4
	_ = n

	powers := make([][]Word, 1<<n)
	_ = powers
	for __moxie_i := range powers {
		_ = __moxie_i
		var pi int32 = int32(__moxie_i)
		_ = pi
		powers[pi] = stk.nat(w)
	}
	powers[0] = natSet(powers[0], _natOne())
	powers[1] = natTrunc(powers[1], x, logM)
	for pi := int32(2); pi < 1<<n; pi += 2 {
		p2, p, p1 := &powers[pi/2], &powers[pi], &powers[pi+1]
		_ = p2
		_ = p
		_ = p1
		*p = natSqr(*p, stk, *p2)
		*p = natTrunc(*p, *p, logM)
		*p1 = natMul(*p1, stk, *p, x)
		*p1 = natTrunc(*p1, *p1, logM)
	}
	var i int32 = int32(len(y)) - 1
	_ = i
	mtop := int32((logM - 2) / uint32(_W))
	_ = mtop
	mmask := ^Word(0)
	_ = mmask
	if mbits := (logM - 1) & (uint32(_W) - 1); mbits != 0 {
		mmask = (1 << mbits) - 1
	}
	if i > mtop {
		i = mtop
	}
	advance := false
	_ = advance
	z = natSetWord(z, 1)
	for ; i >= 0; i-- {
		yi := y[i]
		_ = yi
		if i == mtop {
			yi &= mmask
		}
		for j := int32(0); j < _W; j += n {
			if advance {

				zz = natSqr(zz, stk, z)
				zz, z = z, zz
				z = natTrunc(z, z, logM)
				zz = natSqr(zz, stk, z)
				zz, z = z, zz
				z = natTrunc(z, z, logM)
				zz = natSqr(zz, stk, z)
				zz, z = z, zz
				z = natTrunc(z, z, logM)
				zz = natSqr(zz, stk, z)
				zz, z = z, zz
				z = natTrunc(z, z, logM)
			}
			zz = natMul(zz, stk, z, powers[yi>>(_W-n)])
			zz, z = z, zz
			z = natTrunc(z, z, logM)
			yi <<= n
			advance = true
		}
	}
	return natNorm(z)
}

func natExpNNMontgomery(z []Word, stk *stack, x []Word, y []Word, m []Word) (rnat []Word) {
	var numWords int32 = int32(len(m))
	_ = numWords

	if int32(len(x)) > numWords {
		_, x = natDiv([]Word(nil), stk, nil, x, m)

	}
	if int32(len(x)) < numWords {
		rr := make([]Word, numWords)
		_ = rr
		copy(rr, x)
		x = rr
	}

	k0 := 2 - m[0]
	_ = k0
	t := m[0] - 1
	_ = t
	for i := int32(1); i < _W; i <<= 1 {
		t *= t
		k0 *= (t + 1)
	}
	k0 = -k0

	RR := natSetWord([]Word(nil), 1)
	_ = RR
	zz := natLsh([]Word(nil), RR, uint32(2*numWords*_W))
	_ = zz
	_, RR = natDiv([]Word(nil), stk, RR, zz, m)
	if int32(len(RR)) < numWords {
		zz = natAlloc(zz, numWords)
		copy(zz, RR)
		RR = zz
	}

	one := make([]Word, numWords)
	_ = one
	one[0] = 1
	var n int32 = 4
	_ = n

	powers := make([][]Word, 1<<n)
	_ = powers
	powers[0] = natMontgomery(powers[0], one, RR, m, k0, numWords)
	powers[1] = natMontgomery(powers[1], x, RR, m, k0, numWords)
	for i := int32(2); i < 1<<n; i++ {
		powers[i] = natMontgomery(powers[i], powers[i-1], powers[1], m, k0, numWords)
	}

	z = natAlloc(z, numWords)
	copy(z, powers[0])
	zz = natAlloc(zz, numWords)

	for i := int32(int32(len(y)) - 1); i >= 0; i-- {
		yi := y[i]
		_ = yi
		for j := int32(0); j < _W; j += n {
			if i != int32(len(y))-1 || j != 0 {
				zz = natMontgomery(zz, z, z, m, k0, numWords)
				z = natMontgomery(z, zz, zz, m, k0, numWords)
				zz = natMontgomery(zz, z, z, m, k0, numWords)
				z = natMontgomery(z, zz, zz, m, k0, numWords)
			}
			zz = natMontgomery(zz, z, powers[yi>>(_W-n)], m, k0, numWords)
			z, zz = zz, z
			yi <<= n
		}
	}

	zz = natMontgomery(zz, z, one, m, k0, numWords)

	if natCmp(zz, m) >= 0 {

		zz = natSub(zz, zz, m)
		if natCmp(zz, m) >= 0 {
			_, zz = natDiv([]Word(nil), stk, nil, zz, m)
		}
	}
	return natNorm(zz)
}

func natBytes(z []Word, buf []byte) (i int32) { return natBytesAt(z, buf, 0) }

func natBytesAt(z []Word, buf []byte, off int32) (i int32) {

	i = int32(len(buf)) - off
	for _, d := range z {
		_ = d
		for j := int32(0); j < _S; j++ {
			i--
			if i >= 0 {
				buf[off+i] = byte(d)
			} else if byte(d) != 0 {
				moxierun.Fatal(moxierun.Lit("math/big: buffer too small to fit value"))
			}
			d >>= 8
		}
	}
	if i < 0 {
		i = 0
	}

	for i < int32(len(buf)) && buf[i] == 0 {
		i++
	}
	return
}

func bigEndianWord(buf []byte) (rword Word) {
	if _W == 64 {
		return Word(byteorder.BEUint64(buf))
	}
	return Word(byteorder.BEUint32(buf))
}

func natSetBytes(z []Word, buf []byte) (rnat []Word) {
	var n int32 = (int32(len(buf)) + _S - 1) / _S
	_ = n
	z = natAlloc(z, n)
	var i int32 = int32(len(buf))
	_ = i
	var k int32 = 0
	_ = k
	for ; i >= _S; k++ {
		i -= _S
		var w Word
		_ = w
		w = Word(buf[i])
		w = w<<8 | Word(buf[i+1])
		w = Word(buf[i+2]) | w<<8
		w = Word(buf[i+3]) | w<<8
		if _S == 8 {
			w = Word(buf[i+4]) | w<<8
			w = Word(buf[i+5]) | w<<8
			w = Word(buf[i+6]) | w<<8
			w = Word(buf[i+7]) | w<<8
		}
		z[k] = w
	}
	if i > 0 {
		var d Word
		_ = d
		for s := uint32(0); i > 0; s += 8 {
			d |= Word(buf[i-1]) << s
			i--
		}
		z[n-1] = d
	}
	return natNorm(z)
}

func natSqrt(z []Word, stk *stack, x []Word) (rnat []Word) {
	if natCmp(x, _natOne()) <= 0 {
		return natSet(z, x)
	}
	if alias(z, x) {
		z = nil
	}
	if stk == nil {
		stk = getStack()
		defer stk.free()
	}

	var z1, z2 []Word
	_ = z1
	_ = z2
	z1 = z
	z1 = natSetUint64(z1, 1)
	z1 = natLsh(z1, z1, uint32(natBitLen(x)+1)/2)
	for n := int32(0); ; n++ {
		z2, _ = natDiv(z2, stk, nil, x, z1)
		z2 = natAdd(z2, z2, z1)
		z2 = natRsh(z2, z2, 1)
		if natCmp(z2, z1) >= 0 {

			if n&1 == 0 {
				return z1
			}
			return natSet(z, z1)
		}
		z1, z2 = z2, z1
	}
	panic("moxie: unreachable")
}

func natSubMod2N(z []Word, x []Word, y []Word, n uint32) (rnat []Word) {
	if uint32(natBitLen(x)) > n {
		if alias(z, x) {

			x = natTrunc(x, x, n)
		} else {
			x = natTrunc([]Word(nil), x, n)
		}
	}
	if uint32(natBitLen(y)) > n {
		if alias(z, y) {

			y = natTrunc(y, y, n)
		} else {
			y = natTrunc([]Word(nil), y, n)
		}
	}
	if natCmp(x, y) >= 0 {
		return natSub(z, x, y)
	}

	z = natSub(z, y, x)
	for uint32(int32(len(z)))*uint32(_W) < n {
		z = moxierun.Push(z, 0)
	}
	for __moxie_i := range z {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		z[i] = ^z[i]
	}
	z = natTrunc(z, z, n)
	return natAdd(z, z, _natOne())
}

//mxtogo:generated stringer
func (v stack) String() string {
	return string(moxierun.Render(v))
}
