package big

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type Word uint32

var _W int32 = bits.UintSize

var _S int32 = _W / 8

var _B Word = Word(1) << uint32(_W)

var _M Word = _B - 1

func mulWW(x Word, y Word) (z1 Word, z0 Word) {
	hi, lo := bits.Mul(uint32(x), uint32(y))
	_ = hi
	_ = lo
	return Word(hi), Word(lo)
}

func mulAddWWW_g(x Word, y Word, c Word) (z1 Word, z0 Word) {
	hi, lo := bits.Mul(uint32(x), uint32(y))
	_ = hi
	_ = lo
	var cc uint32
	_ = cc
	lo, cc = bits.Add(lo, uint32(c), 0)
	return Word(hi + cc), Word(lo)
}

func nlz(x Word) (rn uint32) { return uint32(bits.LeadingZeros(uint32(x))) }

func addVV_g(z []Word, x []Word, y []Word) (c Word) {
	if int32(len(x)) != int32(len(z)) || int32(len(y)) != int32(len(z)) {
		moxierun.Fatal(moxierun.Lit("addVV len"))
	}
	for __moxie_i := range z {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		zi, cc := bits.Add(uint32(x[i]), uint32(y[i]), uint32(c))
		_ = zi
		_ = cc
		z[i] = Word(zi)
		c = Word(cc)
	}
	return
}

func subVV_g(z []Word, x []Word, y []Word) (c Word) {
	if int32(len(x)) != int32(len(z)) || int32(len(y)) != int32(len(z)) {
		moxierun.Fatal(moxierun.Lit("subVV len"))
	}
	for __moxie_i := range z {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		zi, cc := bits.Sub(uint32(x[i]), uint32(y[i]), uint32(c))
		_ = zi
		_ = cc
		z[i] = Word(zi)
		c = Word(cc)
	}
	return
}

func addVW(z []Word, x []Word, y Word) (c Word) {
	if int32(len(x)) != int32(len(z)) {
		moxierun.Fatal(moxierun.Lit("addVW len"))
	}
	if int32(len(z)) == 0 {
		return y
	}
	zi, cc := bits.Add(uint32(x[0]), uint32(y), 0)
	_ = zi
	_ = cc
	z[0] = Word(zi)
	if cc == 0 {
		if &z[0] != &x[0] {
			for j := int32(1); j < int32(len(z)); j++ {
				z[j] = x[j]
			}
		}
		return 0
	}
	for i := int32(1); i < int32(len(z)); i++ {
		xi := x[i]
		_ = xi
		if xi != ^Word(0) {
			z[i] = xi + 1
			if &z[0] != &x[0] {
				for j := int32(i + 1); j < int32(len(z)); j++ {
					z[j] = x[j]
				}
			}
			return 0
		}
		z[i] = 0
	}
	return 1
}

func addVW_ref(z []Word, x []Word, y Word) (c Word) {
	c = y
	for __moxie_i := range z {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		zi, cc := bits.Add(uint32(x[i]), uint32(c), 0)
		_ = zi
		_ = cc
		z[i] = Word(zi)
		c = Word(cc)
	}
	return
}

func subVW(z []Word, x []Word, y Word) (c Word) {
	if int32(len(x)) != int32(len(z)) {
		moxierun.Fatal(moxierun.Lit("subVW len"))
	}
	if int32(len(z)) == 0 {
		return y
	}
	zi, cc := bits.Sub(uint32(x[0]), uint32(y), 0)
	_ = zi
	_ = cc
	z[0] = Word(zi)
	if cc == 0 {
		if &z[0] != &x[0] {
			for j := int32(1); j < int32(len(z)); j++ {
				z[j] = x[j]
			}
		}
		return 0
	}
	for i := int32(1); i < int32(len(z)); i++ {
		xi := x[i]
		_ = xi
		if xi != 0 {
			z[i] = xi - 1
			if &z[0] != &x[0] {
				for j := int32(i + 1); j < int32(len(z)); j++ {
					z[j] = x[j]
				}
			}
			return 0
		}
		z[i] = ^Word(0)
	}
	return 1
}

func subVW_ref(z []Word, x []Word, y Word) (c Word) {
	c = y
	for __moxie_i := range z {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		zi, cc := bits.Sub(uint32(x[i]), uint32(c), 0)
		_ = zi
		_ = cc
		z[i] = Word(zi)
		c = Word(cc)
	}
	return c
}

func lshVU_g(z []Word, x []Word, s uint32) (c Word) {
	if int32(len(x)) != int32(len(z)) {
		moxierun.Fatal(moxierun.Lit("lshVU len"))
	}
	if s == 0 {
		copy(z, x)
		return
	}
	if int32(len(z)) == 0 {
		return
	}
	s &= uint32(_W) - 1
	ŝ := uint32(_W) - s
	_ = ŝ
	ŝ &= uint32(_W) - 1
	c = x[int32(len(z))-1] >> ŝ
	for i := int32(int32(len(z)) - 1); i > 0; i-- {
		z[i] = x[i]<<s | x[i-1]>>ŝ
	}
	z[0] = x[0] << s
	return
}

func rshVU_g(z []Word, x []Word, s uint32) (c Word) {
	if int32(len(x)) != int32(len(z)) {
		moxierun.Fatal(moxierun.Lit("rshVU len"))
	}
	if s == 0 {
		copy(z, x)
		return
	}
	if int32(len(z)) == 0 {
		return
	}
	s &= uint32(_W) - 1
	ŝ := uint32(_W) - s
	_ = ŝ
	ŝ &= uint32(_W) - 1
	c = x[0] << ŝ
	for i := int32(1); i < int32(len(z)); i++ {
		z[i-1] = x[i-1]>>s | x[i]<<ŝ
	}
	z[int32(len(z))-1] = x[int32(len(z))-1] >> s
	return
}

func mulAddVWW_g(z []Word, x []Word, y Word, r Word) (c Word) {
	if int32(len(x)) != int32(len(z)) {
		moxierun.Fatal(moxierun.Lit("mulAddVWW len"))
	}
	c = r
	for __moxie_i := range z {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		c, z[i] = mulAddWWW_g(x[i], y, c)
	}
	return
}

func addMulVVWW_g(z []Word, x []Word, y []Word, m Word, a Word) (c Word) {
	if int32(len(x)) != int32(len(z)) || int32(len(y)) != int32(len(z)) {
		moxierun.Fatal(moxierun.Lit("rshVU len"))
	}
	c = a
	for __moxie_i := range z {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		z1, z0 := mulAddWWW_g(y[i], m, x[i])
		_ = z1
		_ = z0
		lo, cc := bits.Add(uint32(z0), uint32(c), 0)
		_ = lo
		_ = cc
		c, z[i] = Word(cc), Word(lo)
		c += z1
	}
	return
}

func divWW(x1 Word, x0 Word, y Word, m Word) (q Word, r Word) {
	s := nlz(y)
	_ = s
	if s != 0 {
		x1 = x1<<s | x0>>(uint32(_W)-s)
		x0 <<= s
		y <<= s
	}
	d := uint32(y)
	_ = d

	t1, t0 := bits.Mul(uint32(m), uint32(x1))
	_ = t1
	_ = t0
	_, c := bits.Add(t0, uint32(x0), 0)
	_ = c
	t1, _ = bits.Add(t1, uint32(x1), c)

	qq := t1
	_ = qq

	dq1, dq0 := bits.Mul(d, qq)
	_ = dq1
	_ = dq0
	r0, b := bits.Sub(uint32(x0), dq0, 0)
	_ = r0
	_ = b
	r1, _ := bits.Sub(uint32(x1), dq1, b)
	_ = r1

	if r1 != 0 {
		qq++
		r0 -= d
	}

	if r0 >= d {
		qq++
		r0 -= d
	}
	return Word(qq), Word(r0 >> s)
}

func reciprocalWord(d1 Word) (rword Word) {
	u := uint32(d1 << nlz(d1))
	_ = u
	x1 := ^u
	_ = x1
	x0 := uint32(_M)
	_ = x0
	rec, _ := bits.Div(x1, x0, u)
	_ = rec
	return Word(rec)
}
