package big

import "moxieout/moxierun"

var karatsubaThreshold int32 = 40

func natMul(z []Word, stk *stack, x []Word, y []Word) (rnat []Word) {
	var m int32 = int32(len(x))
	_ = m
	var n int32 = int32(len(y))
	_ = n
	switch {
	case m < n:
		return natMul(z, stk, y, x)
	case m == 0 || n == 0:
		return moxierun.Resize(z, 0)
	case n == 1:
		return natMulAddWW(z, x, y[0], 0)
	}

	if alias(z, x) || alias(z, y) {
		z = nil
	}
	z = natAlloc(z, m+n)

	if n < karatsubaThreshold {
		basicMul(z, x, y)
		return natNorm(z)
	}
	if stk == nil {
		stk = getStack()
		defer stk.free()
	}

	karatsuba(stk, z, x, y, 2*n, n)
	if n < m {
		zeroWordsAt(z, 2*n, int32(len(z))-2*n)
		defer stk.restore(stk.save())
		t := stk.nat(2 * n)
		_ = t
		for i := int32(n); i < m; i += n {
			t = natMul(t, stk, moxierun.Reslice(x, int32(i), int32(min(i+n, int32(len(x))))), y)
			addToAt(z, i, int32(len(z))-i, t, 0, int32(len(t)))
		}
	}
	return natNorm(z)
}

var basicSqrThreshold int32 = 12

var karatsubaSqrThreshold int32 = 80

func natSqr(z []Word, stk *stack, x []Word) (rnat []Word) {
	var n int32 = int32(len(x))
	_ = n
	switch {
	case n == 0:
		return moxierun.Resize(z, 0)
	case n == 1:
		d := x[0]
		z = natAlloc(z, 2)
		z[1], z[0] = mulWW(d, d)
		return natNorm(z)
	}
	if alias(z, x) {
		z = nil
	}
	z = natAlloc(z, 2*n)
	if n < basicSqrThreshold && n < karatsubaSqrThreshold {
		basicMul(z, x, x)
		return natNorm(z)
	}
	if stk == nil {
		stk = getStack()
		defer stk.free()
	}
	if n < karatsubaSqrThreshold {
		basicSqr(stk, z, x)
		return natNorm(z)
	}
	karatsubaSqr(stk, z, x)
	return natNorm(z)
}

func basicSqr(stk *stack, z []Word, x []Word) {
	var n int32 = int32(len(x))
	_ = n
	if n < basicSqrThreshold {
		basicMul(z, x, x)
		return
	}
	defer stk.restore(stk.save())
	t := stk.nat(2 * n)
	_ = t
	clear(t)
	z[1], z[0] = mulWW(x[0], x[0])
	for i := int32(1); i < n; i++ {
		d := x[i]
		_ = d

		z[2*i+1], z[2*i] = mulWW(d, d)

		t[2*i] = addMulVVWWAt(t, i, t, i, x, 0, i, d, 0)
	}
	t[2*n-1] = lshVUAt(t, 1, 2*n-2, t, 1, 1)
	addVV(z, z, t)
}

func natMulAddWW(z []Word, x []Word, y Word, r Word) (rnat []Word) {
	var m int32 = int32(len(x))
	_ = m
	if m == 0 || y == 0 {
		return natSetWord(z, r)
	}

	z = natAlloc(z, m+1)
	z[m] = mulAddVWWAt(z, 0, m, x, 0, y, r)
	return natNorm(z)
}

func basicMul(z []Word, x []Word, y []Word) {
	zeroWordsAt(z, 0, int32(len(x))+int32(len(y)))
	for __moxie_i, d := range y {
		_ = __moxie_i
		_ = d
		var i int32 = int32(__moxie_i)
		_ = i
		if d != 0 {
			z[int32(len(x))+i] = addMulVVWWAt(z, i, z, i, x, 0, int32(len(x)), d, 0)
		}
	}
}

func karatsuba(stk *stack, z []Word, x []Word, y []Word, zn int32, xn int32) {
	var n int32 = int32(len(y))
	_ = n
	if int32(int32(len(x))) != xn || int32(int32(len(z))) < zn || zn != 2*n {
		moxierun.Fatal(moxierun.Lit("bad karatsuba length"))
	}

	if n < karatsubaThreshold || n < 2 {
		basicMul(z, x, y)
		return
	}
	var n2 int32 = (n + 1) / 2
	_ = n2
	x0, x1 := &Int{abs: natNorm(moxierun.Reslice(x, int32(0), int32(n2)))}, &Int{abs: natNorm(moxierun.Reslice(x, int32(n2), int32(xn)))}
	_ = x0
	_ = x1
	y0, y1 := &Int{abs: natNorm(moxierun.Reslice(y, int32(0), int32(n2)))}, &Int{abs: natNorm(moxierun.Reslice(y, int32(n2), int32(len(y))))}
	_ = y0
	_ = y1
	defer stk.restore(stk.save())
	z1 := &Int{abs: stk.nat(2*n2 + 1)}
	_ = z1
	tx := &Int{abs: stk.nat(n2)}
	_ = tx
	ty := &Int{abs: stk.nat(n2)}
	_ = ty
	tx.Sub(x0, x1)
	ty.Sub(y1, y0)
	z1.mul(stk, tx, ty)
	zeroWordsAt(z, 0, zn)
	z0 := &Int{abs: make([]Word, 2*n2)}
	_ = z0
	z2 := &Int{abs: make([]Word, 2*(n-n2))}
	_ = z2
	z0.mul(stk, x0, y0)
	z2.mul(stk, x1, y1)
	z1.Add(z1, z0)
	z1.Add(z1, z2)
	copyWordsAt(z, 0, z0.abs)
	copyWordsAt(z, 2*n2, z2.abs)
	addToAt(z, n2, zn-n2, z1.abs, 0, int32(len(z1.abs)))

	var debug = false
	_ = debug
	if debug {
		zz := make([]Word, int32(len(z)))
		_ = zz
		basicMul(zz, x, y)
		if natCmp(z, zz) != 0 {

			z0 = &Int{}
			z0.mul(stk, x0, y0)
			tx = func() *Int {
				__moxie_recv := (&Int{})
				_ = __moxie_recv
				return __moxie_recv.Sub(x1, x0)
			}()
			ty = func() *Int {
				__moxie_recv := (&Int{})
				_ = __moxie_recv
				return __moxie_recv.Sub(y0, y1)
			}()
			z2 = &Int{}
			z2.mul(stk, x1, y1)
			moxierun.Print(moxierun.Lit("karatsuba wrong\n"))
			trace(moxierun.Lit("x "), &Int{abs: x})
			trace(moxierun.Lit("y "), &Int{abs: y})
			trace(moxierun.Lit("z "), &Int{abs: z})
			trace(moxierun.Lit("zz"), &Int{abs: zz})
			trace(moxierun.Lit("x0"), x0)
			trace(moxierun.Lit("x1"), x1)
			trace(moxierun.Lit("y0"), y0)
			trace(moxierun.Lit("y1"), y1)
			trace(moxierun.Lit("tx"), tx)
			trace(moxierun.Lit("ty"), ty)
			trace(moxierun.Lit("z0"), z0)
			trace(moxierun.Lit("z1"), z1)
			trace(moxierun.Lit("z2"), z2)
			moxierun.Fatal(moxierun.Lit("karatsuba"))
		}
	}
}

func karatsubaSqr(stk *stack, z []Word, x []Word) {
	var n int32 = int32(len(x))
	_ = n
	if int32(len(z)) != 2*n {
		moxierun.Fatal(moxierun.Lit("bad karatsubaSqr length"))
	}
	if n < karatsubaSqrThreshold || n < 2 {
		basicSqr(stk, z, x)
		return
	}
	var n2 int32 = (n + 1) / 2
	_ = n2
	x0, x1 := &Int{abs: natNorm(moxierun.Reslice(x, int32(0), int32(n2)))}, &Int{abs: natNorm(moxierun.Reslice(x, int32(n2), int32(len(x))))}
	_ = x0
	_ = x1
	defer stk.restore(stk.save())
	z1 := &Int{abs: stk.nat(2*n2 + 1)}
	_ = z1
	tx := &Int{abs: stk.nat(n2)}
	_ = tx
	tx.Sub(x0, x1)
	z1.abs = natSqr(z1.abs, stk, tx.abs)
	z1.neg = true
	zeroWordsAt(z, 0, int32(len(z)))
	z0 := &Int{abs: make([]Word, 2*n2)}
	_ = z0
	z2 := &Int{abs: make([]Word, 2*(n-n2))}
	_ = z2
	z0.abs = natSqr(z0.abs, stk, x0.abs)
	z2.abs = natSqr(z2.abs, stk, x1.abs)
	z1.Add(z1, z0)
	z1.Add(z1, z2)
	copyWordsAt(z, 0, z0.abs)
	copyWordsAt(z, 2*n2, z2.abs)
	addToAt(z, n2, int32(len(z))-n2, z1.abs, 0, int32(len(z1.abs)))

	var debug = false
	_ = debug
	if debug {
		zz := make([]Word, int32(len(z)))
		_ = zz
		basicSqr(stk, zz, x)
		if natCmp(z, zz) != 0 {

			tx = func() *Int {
				__moxie_recv := (&Int{})
				_ = __moxie_recv
				return __moxie_recv.Sub(x0, x1)
			}()
			z0 = func() *Int {
				__moxie_recv := (&Int{})
				_ = __moxie_recv
				return __moxie_recv.Mul(x0, x0)
			}()
			z2 = func() *Int {
				__moxie_recv := (&Int{})
				_ = __moxie_recv
				return __moxie_recv.Mul(x1, x1)
			}()
			z1 = func() *Int {
				__moxie_recv := (&Int{})
				_ = __moxie_recv
				return __moxie_recv.Mul(tx, tx)
			}()
			z1.Neg(z1)
			z1.Add(z1, z0)
			z1.Add(z1, z2)
			moxierun.Print(moxierun.Lit("karatsubaSqr wrong\n"))
			trace(moxierun.Lit("x "), &Int{abs: x})
			trace(moxierun.Lit("z "), &Int{abs: z})
			trace(moxierun.Lit("zz"), &Int{abs: zz})
			trace(moxierun.Lit("x0"), x0)
			trace(moxierun.Lit("x1"), x1)
			trace(moxierun.Lit("z0"), z0)
			trace(moxierun.Lit("z1"), z1)
			trace(moxierun.Lit("z2"), z2)
			moxierun.Fatal(moxierun.Lit("karatsubaSqr"))
		}
	}
}

func ifmt(x *Int) (rb []byte) {
	neg, s, t := moxierun.Lit(""), x.Text(16), moxierun.Lit("")
	_ = neg
	_ = s
	_ = t
	if int32(len(s)) == 0 {

		s = moxierun.Lit("0x0")
	}
	if s[0] == '-' {
		neg, s = moxierun.Lit("-"), moxierun.Reslice(s, int32(1), int32(len(s)))
	}

	var D int32 = _W / 4
	_ = D
	for int32(len(s)) > D {
		s, t = moxierun.Reslice(s, int32(0), int32(int32(len(s))-D)), moxierun.ConcatN([][]byte{moxierun.Reslice(s, int32(int32(len(s))-D), int32(len(s))), moxierun.Lit("_"), []byte(t)})
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(neg), []byte(s), []byte(t)}))
}

func trace(name []byte, x *Int) { moxierun.Print(name, moxierun.Lit("="), ifmt(x), moxierun.Lit("\n")) }
