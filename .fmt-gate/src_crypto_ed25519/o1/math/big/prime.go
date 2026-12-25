package big

import (
	"moxieout/math/rand"
	"moxieout/moxierun"
)

func (x *Int) ProbablyPrime(n int32) (rok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).ProbablyPrime called on nil"))
	}

	if n < 0 {
		moxierun.Fatal(moxierun.Lit("negative n for ProbablyPrime"))
	}
	if x.neg || int32(len(x.abs)) == 0 {
		return false
	}

	var primeBitMask uint64 = 1<<2 | 1<<3 | 1<<5 | 1<<7 | 1<<11 | 1<<13 | 1<<17 | 1<<19 | 1<<23 | 1<<29 | 1<<31 | 1<<37 | 1<<41 | 1<<43 | 1<<47 | 1<<53 | 1<<59 | 1<<61
	_ = primeBitMask
	w := x.abs[0]
	_ = w
	if int32(len(x.abs)) == 1 && w < 64 {
		return primeBitMask&(1<<w) != 0
	}
	if w&1 == 0 {
		return false
	}
	var primesA Word = 3 * 5 * 7 * 11 * 13 * 17 * 19 * 23 * 37
	_ = primesA
	var primesB Word = 29 * 31 * 41 * 43 * 47 * 53
	_ = primesB
	var rA, rB uint32
	_ = rA
	_ = rB
	switch _W {
	case 32:
		rA = uint32(natModW(x.abs, primesA))
		rB = uint32(natModW(x.abs, primesB))
	case 64:
		r := natModW(x.abs, (primesA*primesB)&_M)
		rA = uint32(r % primesA)
		rB = uint32(r % primesB)
	default:
		moxierun.Fatal(moxierun.Lit("math/big: invalid word size"))
	}
	if rA%3 == 0 || rA%5 == 0 || rA%7 == 0 || rA%11 == 0 || rA%13 == 0 || rA%17 == 0 || rA%19 == 0 || rA%23 == 0 || rA%37 == 0 || rB%29 == 0 || rB%31 == 0 || rB%41 == 0 || rB%43 == 0 || rB%47 == 0 || rB%53 == 0 {
		return false
	}
	stk := getStack()
	_ = stk
	defer stk.free()
	return natProbablyPrimeMillerRabin(x.abs, stk, n+1, true) && natProbablyPrimeLucas(x.abs, stk)
}

func natProbablyPrimeMillerRabin(n []Word, stk *stack, reps int32, force2 bool) (rok bool) {
	nm1 := natSub([]Word(nil), n, _natOne())
	_ = nm1

	k := natTrailingZeroBits(nm1)
	_ = k
	q := natRsh([]Word(nil), nm1, k)
	_ = q
	nm3 := natSub([]Word(nil), nm1, _natTwo())
	_ = nm3
	rnd := rand.New(rand.NewSource(int64(n[0])))
	_ = rnd
	var x, y, quotient []Word
	_ = x
	_ = y
	_ = quotient
	nm3Len := natBitLen(nm3)
	_ = nm3Len
NextRandom:
	for i := int32(0); i < reps; i++ {
		if i == reps-1 && force2 {
			x = natSet(x, _natTwo())
		} else {
			x = natRandom(x, rnd, nm3, nm3Len)
			x = natAdd(x, x, _natTwo())
		}
		y = natExpNN(y, stk, x, q, n, false)
		if natCmp(y, _natOne()) == 0 || natCmp(y, nm1) == 0 {
			continue
		}
		for j := uint32(1); j < k; j++ {
			y = natSqr(y, stk, y)
			quotient, y = natDiv(quotient, stk, y, y, n)
			if natCmp(y, nm1) == 0 {
				continue NextRandom
			}
			if natCmp(y, _natOne()) == 0 {
				return false
			}
		}
		return false
	}
	return true
}

func natProbablyPrimeLucas(n []Word, stk *stack) (rok bool) {

	if int32(len(n)) == 0 || natCmp(n, _natOne()) == 0 {
		return false
	}

	if n[0]&1 == 0 {
		return natCmp(n, _natTwo()) == 0
	}

	p := Word(3)
	_ = p
	d := []Word{1}
	_ = d
	t1 := []Word(nil)
	_ = t1
	intD := &Int{abs: d}
	_ = intD
	intN := &Int{abs: n}
	_ = intN
	for ; ; p++ {
		if p > 10000 {
			moxierun.Fatal(moxierun.Concat(moxierun.Lit("math/big: internal error: cannot find (D/n) = -1 for "), []byte(intN.String())))
		}
		d[0] = p*p - 4
		j := Jacobi(intD, intN)
		_ = j
		if j == -1 {
			break
		}
		if j == 0 {

			return int32(len(n)) == 1 && n[0] == p+2
		}
		if p == 40 {

			t1 = natSqrt(t1, stk, n)
			t1 = natSqr(t1, stk, t1)
			if natCmp(t1, n) == 0 {
				return false
			}
		}
	}

	s := natAdd([]Word(nil), n, _natOne())
	_ = s
	r := int32(natTrailingZeroBits(s))
	_ = r
	s = natRsh(s, s, uint32(r))
	nm2 := natSub([]Word(nil), n, _natTwo())
	_ = nm2

	natP := natSetWord([]Word(nil), p)
	_ = natP
	vk := natSetWord([]Word(nil), 2)
	_ = vk
	vk1 := natSetWord([]Word(nil), p)
	_ = vk1
	t2 := []Word(nil)
	_ = t2
	for i := int32(natBitLen(s)); i >= 0; i-- {
		if natBit(s, uint32(i)) != 0 {

			t1 = natMul(t1, stk, vk, vk1)
			t1 = natAdd(t1, t1, n)
			t1 = natSub(t1, t1, natP)
			t2, vk = natDiv(t2, stk, vk, t1, n)

			t1 = natSqr(t1, stk, vk1)
			t1 = natAdd(t1, t1, nm2)
			t2, vk1 = natDiv(t2, stk, vk1, t1, n)
		} else {

			t1 = natMul(t1, stk, vk, vk1)
			t1 = natAdd(t1, t1, n)
			t1 = natSub(t1, t1, natP)
			t2, vk1 = natDiv(t2, stk, vk1, t1, n)

			t1 = natSqr(t1, stk, vk)
			t1 = natAdd(t1, t1, nm2)
			t2, vk = natDiv(t2, stk, vk, t1, n)
		}
	}

	if natCmp(vk, _natTwo()) == 0 || natCmp(vk, nm2) == 0 {

		u1 := natMul(t1, stk, vk, natP)
		_ = u1
		u2 := natLsh(t2, vk1, 1)
		_ = u2
		if natCmp(u1, u2) < 0 {
			u1, u2 = u2, u1
		}
		u1 = natSub(u1, u1, u2)
		t3 := vk1
		_ = t3
		vk1 = nil
		_ = vk1
		u2, t3 = natDiv(u2, stk, t3, u1, n)
		if int32(len(t3)) == 0 {
			return true
		}
	}

	for t := int32(0); t < r-1; t++ {
		if int32(len(vk)) == 0 {

			return true
		}

		if int32(len(vk)) == 1 && vk[0] == 2 {

			return false
		}

		t1 = natSqr(t1, stk, vk)
		t1 = natSub(t1, t1, _natTwo())
		t2, vk = natDiv(t2, stk, vk, t1, n)
	}
	return false
}
