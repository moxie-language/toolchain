package big

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
)

func natRem(z []Word, stk *stack, u []Word, v []Word) (r []Word) {
	if alias(z, u) {
		z = nil
	}
	defer stk.restore(stk.save())
	q := stk.nat(max(1, int32(len(u))-(int32(len(v))-1)))
	_ = q
	_, r = natDiv(q, stk, z, u, v)
	return r
}

func natDiv(z []Word, stk *stack, z2 []Word, u []Word, v []Word) (q []Word, r []Word) {
	if int32(len(v)) == 0 {
		moxierun.Fatal(moxierun.Lit("division by zero"))
	}
	if int32(len(v)) == 1 {

		var r2 Word
		_ = r2
		q, r2 = natDivW(z, u, v[0])
		r = natSetWord(z2, r2)
		return q, r
	}
	if natCmp(u, v) < 0 {
		q = moxierun.Resize(z, 0)
		r = natSet(z2, u)
		return q, r
	}
	if stk == nil {
		stk = getStack()
		defer stk.free()
	}
	q, r = natDivLarge(z, stk, z2, u, v)
	return q, r
}

func natDivW(z []Word, x []Word, y Word) (q []Word, r Word) {
	var m int32 = int32(len(x))
	_ = m
	switch {
	case y == 0:
		moxierun.Fatal(moxierun.Lit("division by zero"))
	case y == 1:
		q = natSet(z, x)
		return q, r
	case m == 0:
		q = moxierun.Resize(z, 0)
		return q, r
	}

	z = natAlloc(z, m)
	r = divWVW(z, 0, x, y)
	q = natNorm(z)
	return q, r
}

func natModW(x []Word, d Word) (r Word) {

	var q []Word
	_ = q
	q = natAlloc(q, int32(len(x)))
	return divWVW(q, 0, x, d)
}

func divWVW(z []Word, xn Word, x []Word, y Word) (r Word) {
	r = xn
	if int32(len(x)) == 1 {
		qq, rr := bits.Div(uint32(r), uint32(x[0]), uint32(y))
		_ = qq
		_ = rr
		z[0] = Word(qq)
		return Word(rr)
	}
	rec := reciprocalWord(y)
	_ = rec
	for i := int32(int32(len(z)) - 1); i >= 0; i-- {
		z[i], r = divWW(r, x[i], y, rec)
	}
	return r
}

func natDivLarge(z []Word, stk *stack, u []Word, uIn []Word, vIn []Word) (q []Word, r []Word) {
	var n int32 = int32(len(vIn))
	_ = n
	var m int32 = int32(len(uIn)) - n
	_ = m

	defer stk.restore(stk.save())
	shift := nlz(vIn[n-1])
	_ = shift
	v := stk.nat(n)
	_ = v
	u = natAlloc(u, int32(len(uIn))+1)
	if shift == 0 {
		copy(v, vIn)
		for i := int32(0); i < int32(len(uIn)) && i < int32(int32(len(u))); i++ {
			u[i] = uIn[i]
		}
		u[int32(len(uIn))] = 0
	} else {
		lshVU(v, vIn, shift)
		u[int32(len(uIn))] = lshVUAt(u, 0, int32(len(uIn)), uIn, 0, shift)
	}

	if alias(z, u) {
		z = nil
	}
	q = natAlloc(z, m+1)

	if n < divRecursiveThreshold {
		natDivBasic(q, stk, u, 0, int32(len(u)), v)
	} else {
		natDivRecursive(q, stk, u, 0, int32(len(u)), v)
	}
	q = natNorm(q)

	if shift != 0 {
		rshVU(u, u, shift)
	}
	r = natNorm(u)
	return moxierun.Clone(q), moxierun.Clone(r)
}

func natNormLen(u []Word, off int32, n int32) (rn int32) {
	rn = n
	for rn > 0 && u[off+rn-1] == 0 {
		rn--
	}
	return
}

func addVVAt(z []Word, zo int32, x []Word, xo int32, y []Word, yo int32, n int32) (c Word) {
	for i := int32(0); i < n; i++ {
		zi, cc := bits.Add(uint32(x[xo+i]), uint32(y[yo+i]), uint32(c))
		_ = zi
		_ = cc
		z[zo+i] = Word(zi)
		c = Word(cc)
	}
	return
}

func subVVAt(z []Word, zo int32, x []Word, xo int32, y []Word, yo int32, n int32) (c Word) {
	for i := int32(0); i < n; i++ {
		zi, cc := bits.Sub(uint32(x[xo+i]), uint32(y[yo+i]), uint32(c))
		_ = zi
		_ = cc
		z[zo+i] = Word(zi)
		c = Word(cc)
	}
	return
}

func addVWAt(z []Word, zo int32, x []Word, xo int32, n int32, y Word) (c Word) {
	for i := int32(0); i < n; i++ {
		zi, cc := bits.Add(uint32(x[xo+i]), uint32(c), uint32(y))
		_ = zi
		_ = cc
		y = 0
		z[zo+i] = Word(zi)
		c = Word(cc)
	}
	return
}

func subVWAt(z []Word, zo int32, x []Word, xo int32, n int32, y Word) (c Word) {
	for i := int32(0); i < n; i++ {
		zi, cc := bits.Sub(uint32(x[xo+i]), uint32(y), uint32(c))
		_ = zi
		_ = cc
		y = 0
		z[zo+i] = Word(zi)
		c = Word(cc)
	}
	return
}

func addToAt(z []Word, zo int32, zn int32, x []Word, xo int32, xn int32) {
	if xn == 0 {
		return
	}
	if c := addVVAt(z, zo, z, zo, x, xo, xn); c != 0 {
		if xn < zn {
			addVWAt(z, zo+xn, z, zo+xn, zn-xn, c)
		}
	}
}

func mulAddVWWAt(z []Word, zo int32, n int32, x []Word, xo int32, y Word, r Word) (c Word) {
	c = r
	for i := int32(0); i < n; i++ {
		c, z[zo+i] = mulAddWWW_g(x[xo+i], y, c)
	}
	return
}

func addMulVVWWAt(z []Word, zo int32, x []Word, xo int32, y []Word, yo int32, n int32, m Word, a Word) (c Word) {
	c = a
	for i := int32(0); i < n; i++ {
		z1, z0 := mulAddWWW_g(y[yo+i], m, x[xo+i])
		_ = z1
		_ = z0
		lo, cc := bits.Add(uint32(z0), uint32(c), 0)
		_ = lo
		_ = cc
		c, z[zo+i] = Word(cc), Word(lo)
		c += z1
	}
	return
}

func copyWordsAt(dst []Word, off int32, src []Word) {
	for i := int32(0); i < int32(int32(len(src))); i++ {
		dst[off+i] = src[i]
	}
}

func zeroWordsAt(dst []Word, off int32, n int32) {
	for i := int32(0); i < n; i++ {
		dst[off+i] = 0
	}
}

func natCmpAt(x []Word, xo int32, xn int32, y []Word, yo int32, yn int32) (r int32) {
	if xn != yn || xn == 0 {
		switch {
		case xn < yn:
			r = -1
		case xn > yn:
			r = 1
		}
		return
	}
	i := xn - 1
	_ = i
	for i > 0 && x[xo+i] == y[yo+i] {
		i--
	}
	switch {
	case x[xo+i] < y[yo+i]:
		r = -1
	case x[xo+i] > y[yo+i]:
		r = 1
	}
	return
}

func rshVUAt(z []Word, zo int32, n int32, x []Word, xo int32, s uint32) (c Word) {
	if s == 0 {
		for i := int32(0); i < n; i++ {
			z[zo+i] = x[xo+i]
		}
		return
	}
	if n == 0 {
		return
	}
	s &= uint32(_W) - 1
	sh := uint32(_W) - s
	_ = sh
	sh &= uint32(_W) - 1
	c = x[xo] << sh
	for i := int32(1); i < n; i++ {
		z[zo+i-1] = x[xo+i-1]>>s | x[xo+i]<<sh
	}
	z[zo+n-1] = x[xo+n-1] >> s
	return
}

func lshVUAt(z []Word, zo int32, n int32, x []Word, xo int32, s uint32) (c Word) {
	if s == 0 {
		for i := int32(0); i < n; i++ {
			z[zo+i] = x[xo+i]
		}
		return
	}
	if n == 0 {
		return
	}
	s &= uint32(_W) - 1
	sh := uint32(_W) - s
	_ = sh
	sh &= uint32(_W) - 1
	c = x[xo+n-1] >> sh
	for i := n - 1; i > 0; i-- {
		z[zo+i] = x[xo+i]<<s | x[xo+i-1]>>sh
	}
	z[zo] = x[xo] << s
	return
}

func natDivBasic(q []Word, stk *stack, u []Word, uOff int32, uLen int32, v []Word) {
	var n int32 = int32(len(v))
	_ = n
	m := uLen - n
	_ = m
	defer stk.restore(stk.save())
	qhatv := stk.nat(n + 1)
	_ = qhatv

	vn1 := v[n-1]
	_ = vn1
	rec := reciprocalWord(vn1)
	_ = rec

	ujn := Word(0)
	_ = ujn
	var qhat Word
	_ = qhat
	var rhat Word
	_ = rhat
	var vn2 Word
	_ = vn2
	var x1 Word
	_ = x1
	var x2 Word
	_ = x2
	var ujn2 Word
	_ = ujn2
	var prevRhat Word
	_ = prevRhat
	var qhl int32
	_ = qhl
	var c Word
	_ = c

	for j := m; j >= 0; j-- {

		qhat = Word(_M)

		if ujn != vn1 {
			qhat, rhat = divWW(ujn, u[uOff+j+n-1], vn1, rec)

			vn2 = v[n-2]
			x1, x2 = mulWW(qhat, vn2)
			ujn2 = u[uOff+j+n-2]
			for greaterThan(x1, x2, rhat, ujn2) {

				qhat--
				prevRhat = rhat
				rhat += vn1

				if rhat < prevRhat {
					break
				}

				x1, x2 = mulWW(qhat, vn2)
			}
		}

		qhatv[n] = mulAddVWWAt(qhatv, 0, n, v, 0, qhat, 0)
		qhl = int32(len(qhatv))
		if j+qhl > uLen && qhatv[n] == 0 {
			qhl--
		}

		c = subVVAt(u, uOff+j, u, uOff+j, qhatv, 0, qhl)
		if c != 0 {
			c = addVVAt(u, uOff+j, u, uOff+j, v, 0, n)

			if n < qhl {
				u[uOff+j+n] += c
			}
			qhat--
		}
		ujn = u[uOff+j+n-1]

		if j == m && m == int32(len(q)) && qhat == 0 {
			continue
		}
		q[j] = qhat
	}
}

func greaterThan(x1 Word, x2 Word, y1 Word, y2 Word) (rok bool) {
	return x1 > y1 || x1 == y1 && x2 > y2
}

var divRecursiveThreshold int32 = 40

func natDivRecursive(z []Word, stk *stack, u []Word, uOff int32, uLen int32, v []Word) {
	clear(z)
	natDivRecursiveStep(z, stk, u, uOff, uLen, v, 0)
}

func natDivRecursiveStep(z []Word, stk *stack, u []Word, uOff int32, uLen int32, v []Word, depth int32) {

	uLen = natNormLen(u, uOff, uLen)
	v = natNorm(v)
	if uLen == 0 {
		clear(z)
		return
	}
	var n int32 = int32(len(v))
	_ = n
	if n < divRecursiveThreshold {
		natDivBasic(z, stk, u, uOff, uLen, v)
		return
	}

	m := uLen - n
	_ = m
	if m < 0 {
		return
	}
	var B int32 = n / 2
	_ = B

	defer stk.restore(stk.save())
	qhat0 := stk.nat(B + 1)
	_ = qhat0

	j := m
	_ = j
	for j > B {
		var s int32 = (B - 1)
		_ = s

		uuOff := uOff + j - B
		_ = uuOff
		uuLen := uLen - (j - B)
		_ = uuLen

		qhat := qhat0
		_ = qhat
		clear(qhat)
		natDivRecursiveStep(qhat, stk, u, uuOff+s, B+n-s, moxierun.Reslice(v, int32(s), int32(len(v))), depth+1)
		qhat = natNorm(qhat)

		mark := stk.save()
		_ = mark
		qhatv := stk.nat(3 * n)
		_ = qhatv
		clear(qhatv)
		qhatv = natMul(qhatv, stk, qhat, moxierun.Reslice(v, int32(0), int32(s)))
		for i := int32(0); i < 2; i++ {
			e := natCmpAt(qhatv, 0, int32(len(qhatv)), u, uuOff, natNormLen(u, uuOff, uuLen))
			_ = e
			if e <= 0 {
				break
			}
			subVW(qhat, qhat, 1)
			cb := subVVAt(qhatv, 0, qhatv, 0, v, 0, s)
			_ = cb
			if int32(len(qhatv)) > s {
				subVWAt(qhatv, s, qhatv, s, int32(len(qhatv))-s, cb)
			}
			addToAt(u, uuOff+s, uuLen-s, v, s, int32(len(v))-s)
		}
		if natCmpAt(qhatv, 0, int32(len(qhatv)), u, uuOff, natNormLen(u, uuOff, uuLen)) > 0 {
			moxierun.Fatal(moxierun.Lit("impossible"))
		}
		c := subVVAt(u, uuOff, u, uuOff, qhatv, 0, int32(len(qhatv)))
		_ = c
		if c > 0 {
			subVWAt(u, uuOff+int32(len(qhatv)), u, uuOff+int32(len(qhatv)), uuLen-int32(len(qhatv)), c)
		}
		addToAt(z, j-B, int32(len(z))-(j-B), qhat, 0, int32(len(qhat)))
		j -= B
		stk.restore(mark)
	}
	var sh int32 = B - 1
	_ = sh
	qh := qhat0
	_ = qh
	clear(qh)
	natDivRecursiveStep(qh, stk, u, uOff+sh, natNormLen(u, uOff+sh, uLen-sh), moxierun.Reslice(v, int32(sh), int32(len(v))), depth+1)
	qh = natNorm(qh)
	qhv := stk.nat(3 * n)
	_ = qhv
	clear(qhv)
	qhv = natMul(qhv, stk, qh, moxierun.Reslice(v, int32(0), int32(sh)))

	for i := int32(0); i < 2; i++ {
		if e := natCmpAt(qhv, 0, int32(len(qhv)), u, uOff, natNormLen(u, uOff, uLen)); e > 0 {
			subVW(qh, qh, 1)
			c := subVVAt(qhv, 0, qhv, 0, v, 0, sh)
			_ = c
			if int32(len(qhv)) > sh {
				subVWAt(qhv, sh, qhv, sh, int32(len(qhv))-sh, c)
			}
			addToAt(u, uOff+sh, uLen-sh, v, sh, int32(len(v))-sh)
		}
	}
	if natCmpAt(qhv, 0, int32(len(qhv)), u, uOff, natNormLen(u, uOff, uLen)) > 0 {
		moxierun.Fatal(moxierun.Lit("impossible"))
	}
	cw := subVVAt(u, uOff, u, uOff, qhv, 0, int32(len(qhv)))
	_ = cw
	if cw > 0 {
		cw = subVWAt(u, uOff+int32(len(qhv)), u, uOff+int32(len(qhv)), uLen-int32(len(qhv)), cw)
	}
	if cw > 0 {
		moxierun.Fatal(moxierun.Lit("impossible"))
	}

	addToAt(z, 0, int32(len(z)), qh, 0, natNormLen(qh, 0, int32(len(qh))))
}
