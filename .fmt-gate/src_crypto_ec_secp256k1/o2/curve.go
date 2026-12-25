package secp256k1

import (
	"moxieout/math/bits"
	"moxieout/moxierun"

	"moxieout/encoding/hex"
)

func hexToFieldVal(s []byte) (out *FieldVal) {
	b, err := hex.DecodeString(s)
	_ = b
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("invalid hex in source file: "), []byte(s)))
	}
	var f FieldVal
	_ = f
	if overflow := f.SetByteSlice(b); overflow {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("hex in source file overflows mod P: "), []byte(s)))
	}
	return &f
}

func hexToModNScalar(s []byte) (out *ModNScalar) {
	var isNegative bool
	_ = isNegative
	if int32(len(s)) > 0 && s[0] == '-' {
		isNegative = true
		s = []byte(s[1:])
	}
	if int32(len(s))%2 != 0 {
		s = moxierun.Concat(moxierun.Lit("0"), []byte(s))
	}
	b, err := hex.DecodeString(s)
	_ = b
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("invalid hex in source file: "), []byte(s)))
	}
	var scalar ModNScalar
	_ = scalar
	if overflow := scalar.SetByteSlice(b); overflow {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("hex in source file overflows mod N scalar: "), []byte(s)))
	}
	if isNegative {
		scalar.Negate()
	}
	return &scalar
}

func _endoNegLambda() (out *ModNScalar) {
	return hexToModNScalar(moxierun.Lit("-5363ad4cc05c30e0a5261c028812645a122e22ea20816678df02967c1b23bd72"))
}

func _endoBeta() (out *FieldVal) {
	return hexToFieldVal(moxierun.Lit("7ae96a2b657c07106e64479eac3434e99cf0497512f58995c1396c28719501ee"))
}

func _endoNegB1() (out *ModNScalar) {
	return hexToModNScalar(moxierun.Lit("e4437ed6010e88286f547fa90abfe4c3"))
}

func _endoNegB2() (out *ModNScalar) {
	return hexToModNScalar(moxierun.Lit("-3086d221a7d46bcde86c90e49284eb15"))
}

func _endoZ1() (out *ModNScalar) {
	return hexToModNScalar(moxierun.Lit("3086d221a7d46bcde86c90e49284eb153daa8a1471e8ca7f"))
}

func _endoZ2() (out *ModNScalar) {
	return hexToModNScalar(moxierun.Lit("e4437ed6010e88286f547fa90abfe4c4221208ac9df506c6"))
}

type JacobianPoint struct {
	X FieldVal
	Y FieldVal
	Z FieldVal
}

func MakeJacobianPoint(x *FieldVal, y *FieldVal, z *FieldVal) (out JacobianPoint) {
	var p JacobianPoint
	_ = p
	p.X.Set(x)
	p.Y.Set(y)
	p.Z.Set(z)
	return p
}

func (p *JacobianPoint) Set(other *JacobianPoint) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*JacobianPoint).Set called on nil"))
	}
	p.X.Set(&other.X)
	p.Y.Set(&other.Y)
	p.Z.Set(&other.Z)
}

func (p *JacobianPoint) ToAffine() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*JacobianPoint).ToAffine called on nil"))
	}

	var zInv, tempZ FieldVal
	_ = zInv
	_ = tempZ
	func() *FieldVal {
		__moxie_recv := zInv.Set(&p.Z)
		_ = __moxie_recv
		return __moxie_recv.Inverse()
	}()
	tempZ.SquareVal(&zInv)
	p.X.Mul(&tempZ)
	p.Y.Mul(tempZ.Mul(&zInv))
	p.Z.SetInt(1)

	p.X.Normalize()
	p.Y.Normalize()
}

func addZ1AndZ2EqualsOne(p1 *JacobianPoint, p2 *JacobianPoint, result *JacobianPoint) {

	x1, y1 := &p1.X, &p1.Y
	_ = x1
	_ = y1
	x2, y2 := &p2.X, &p2.Y
	_ = x2
	_ = y2
	x3, y3, z3 := &result.X, &result.Y, &result.Z
	_ = x3
	_ = y3
	_ = z3

	if x1.Equals(x2) {
		if y1.Equals(y2) {

			DoubleNonConst(p1, result)
			return
		}

		x3.SetInt(0)
		y3.SetInt(0)
		z3.SetInt(0)
		return
	}

	var h, i, j, r, v FieldVal
	_ = h
	_ = i
	_ = j
	_ = r
	_ = v
	var negJ, neg2V, negX3 FieldVal
	_ = negJ
	_ = neg2V
	_ = negX3
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := h.Set(x1)
			return __moxie_recv.Negate(1)
		}()
		_ = __moxie_recv
		return __moxie_recv.Add(x2)
	}()
	func() *FieldVal {
		__moxie_recv := i.SquareVal(&h)
		_ = __moxie_recv
		return __moxie_recv.MulInt(4)
	}()
	j.Mul2(&h, &i)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := r.Set(y1)
				return __moxie_recv.Negate(1)
			}()
			return __moxie_recv.Add(y2)
		}()
		_ = __moxie_recv
		return __moxie_recv.MulInt(2)
	}()
	v.Mul2(x1, &i)
	func() *FieldVal {
		__moxie_recv := negJ.Set(&j)
		_ = __moxie_recv
		return __moxie_recv.Negate(1)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := neg2V.Set(&v)
			return __moxie_recv.MulInt(2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(2)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := x3.Set(&r)
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Add(&negJ)
		}()
		_ = __moxie_recv
		return __moxie_recv.Add(&neg2V)
	}()
	func() *FieldVal {
		__moxie_recv := negX3.Set(x3)
		_ = __moxie_recv
		return __moxie_recv.Negate(6)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := j.Mul(y1)
			return __moxie_recv.MulInt(2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(2)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := y3.Set(&v)
				return __moxie_recv.Add(&negX3)
			}()
			return __moxie_recv.Mul(&r)
		}()
		_ = __moxie_recv
		return __moxie_recv.Add(&j)
	}()
	func() *FieldVal {
		__moxie_recv := z3.Set(&h)
		_ = __moxie_recv
		return __moxie_recv.MulInt(2)
	}()

	x3.Normalize()
	y3.Normalize()
	z3.Normalize()
}

func addZ1EqualsZ2(p1 *JacobianPoint, p2 *JacobianPoint, result *JacobianPoint) {

	x1, y1, z1 := &p1.X, &p1.Y, &p1.Z
	_ = x1
	_ = y1
	_ = z1
	x2, y2 := &p2.X, &p2.Y
	_ = x2
	_ = y2
	x3, y3, z3 := &result.X, &result.Y, &result.Z
	_ = x3
	_ = y3
	_ = z3

	if x1.Equals(x2) {
		if y1.Equals(y2) {

			DoubleNonConst(p1, result)
			return
		}

		x3.SetInt(0)
		y3.SetInt(0)
		z3.SetInt(0)
		return
	}

	var a, b, c, d, err, f FieldVal
	_ = a
	_ = b
	_ = c
	_ = d
	_ = err
	_ = f
	var negX1, negY1, negE, negX3 FieldVal
	_ = negX1
	_ = negY1
	_ = negE
	_ = negX3
	func() *FieldVal {
		__moxie_recv := negX1.Set(x1)
		_ = __moxie_recv
		return __moxie_recv.Negate(1)
	}()
	func() *FieldVal {
		__moxie_recv := negY1.Set(y1)
		_ = __moxie_recv
		return __moxie_recv.Negate(1)
	}()
	func() *FieldVal {
		__moxie_recv := a.Set(&negX1)
		_ = __moxie_recv
		return __moxie_recv.Add(x2)
	}()
	b.SquareVal(&a)
	func() *FieldVal {
		__moxie_recv := c.Set(&negY1)
		_ = __moxie_recv
		return __moxie_recv.Add(y2)
	}()
	d.SquareVal(&c)
	err.Mul2(x1, &b)
	func() *FieldVal {
		__moxie_recv := negE.Set(&err)
		_ = __moxie_recv
		return __moxie_recv.Negate(1)
	}()
	f.Mul2(x2, &b)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := x3.Add2(&err, &f)
			return __moxie_recv.Negate(2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Add(&d)
	}()
	func() *FieldVal {
		__moxie_recv := negX3.Set(x3)
		_ = __moxie_recv
		return __moxie_recv.Negate(4)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := y3.Set(y1)
			return __moxie_recv.Mul(f.Add(&negE))
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(1)
	}()
	y3.Add(func() *FieldVal {
		__moxie_recv := err.Add(&negX3)
		_ = __moxie_recv
		return __moxie_recv.Mul(&c)
	}())
	z3.Mul2(z1, &a)

	x3.Normalize()
	y3.Normalize()
	z3.Normalize()
}

func addZ2EqualsOne(p1 *JacobianPoint, p2 *JacobianPoint, result *JacobianPoint) {

	x1, y1, z1 := &p1.X, &p1.Y, &p1.Z
	_ = x1
	_ = y1
	_ = z1
	x2, y2 := &p2.X, &p2.Y
	_ = x2
	_ = y2
	x3, y3, z3 := &result.X, &result.Y, &result.Z
	_ = x3
	_ = y3
	_ = z3

	var z1z1, u2, s2 FieldVal
	_ = z1z1
	_ = u2
	_ = s2
	z1z1.SquareVal(z1)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := u2.Set(x2)
			return __moxie_recv.Mul(&z1z1)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := s2.Set(y2)
				return __moxie_recv.Mul(&z1z1)
			}()
			return __moxie_recv.Mul(z1)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	if x1.Equals(&u2) {
		if y1.Equals(&s2) {

			DoubleNonConst(p1, result)
			return
		}

		x3.SetInt(0)
		y3.SetInt(0)
		z3.SetInt(0)
		return
	}

	var h, hh, i, j, r, rr, v FieldVal
	_ = h
	_ = hh
	_ = i
	_ = j
	_ = r
	_ = rr
	_ = v
	var negX1, negY1, negX3 FieldVal
	_ = negX1
	_ = negY1
	_ = negX3
	func() *FieldVal {
		__moxie_recv := negX1.Set(x1)
		_ = __moxie_recv
		return __moxie_recv.Negate(1)
	}()
	h.Add2(&u2, &negX1)
	hh.SquareVal(&h)
	func() *FieldVal {
		__moxie_recv := i.Set(&hh)
		_ = __moxie_recv
		return __moxie_recv.MulInt(4)
	}()
	j.Mul2(&h, &i)
	func() *FieldVal {
		__moxie_recv := negY1.Set(y1)
		_ = __moxie_recv
		return __moxie_recv.Negate(1)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := r.Set(&s2)
			return __moxie_recv.Add(&negY1)
		}()
		_ = __moxie_recv
		return __moxie_recv.MulInt(2)
	}()
	rr.SquareVal(&r)
	v.Mul2(x1, &i)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := x3.Set(&v)
				return __moxie_recv.MulInt(2)
			}()
			return __moxie_recv.Add(&j)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(3)
	}()
	x3.Add(&rr)
	func() *FieldVal {
		__moxie_recv := negX3.Set(x3)
		_ = __moxie_recv
		return __moxie_recv.Negate(5)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := y3.Set(y1)
				return __moxie_recv.Mul(&j)
			}()
			return __moxie_recv.MulInt(2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(2)
	}()
	y3.Add(func() *FieldVal {
		__moxie_recv := v.Add(&negX3)
		_ = __moxie_recv
		return __moxie_recv.Mul(&r)
	}())
	func() *FieldVal {
		__moxie_recv := z3.Add2(z1, &h)
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	z3.Add(func() *FieldVal {
		__moxie_recv := z1z1.Add(&hh)
		_ = __moxie_recv
		return __moxie_recv.Negate(2)
	}())

	x3.Normalize()
	y3.Normalize()
	z3.Normalize()
}

func addGeneric(p1 *JacobianPoint, p2 *JacobianPoint, result *JacobianPoint) {

	x1, y1, z1 := &p1.X, &p1.Y, &p1.Z
	_ = x1
	_ = y1
	_ = z1
	x2, y2, z2 := &p2.X, &p2.Y, &p2.Z
	_ = x2
	_ = y2
	_ = z2
	x3, y3, z3 := &result.X, &result.Y, &result.Z
	_ = x3
	_ = y3
	_ = z3

	var z1z1, z2z2, u1, u2, s1, s2 FieldVal
	_ = z1z1
	_ = z2z2
	_ = u1
	_ = u2
	_ = s1
	_ = s2
	z1z1.SquareVal(z1)
	z2z2.SquareVal(z2)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := u1.Set(x1)
			return __moxie_recv.Mul(&z2z2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := u2.Set(x2)
			return __moxie_recv.Mul(&z1z1)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := s1.Set(y1)
				return __moxie_recv.Mul(&z2z2)
			}()
			return __moxie_recv.Mul(z2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := s2.Set(y2)
				return __moxie_recv.Mul(&z1z1)
			}()
			return __moxie_recv.Mul(z1)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	if u1.Equals(&u2) {
		if s1.Equals(&s2) {

			DoubleNonConst(p1, result)
			return
		}

		x3.SetInt(0)
		y3.SetInt(0)
		z3.SetInt(0)
		return
	}

	var h, i, j, r, rr, v FieldVal
	_ = h
	_ = i
	_ = j
	_ = r
	_ = rr
	_ = v
	var negU1, negS1, negX3 FieldVal
	_ = negU1
	_ = negS1
	_ = negX3
	func() *FieldVal {
		__moxie_recv := negU1.Set(&u1)
		_ = __moxie_recv
		return __moxie_recv.Negate(1)
	}()
	h.Add2(&u2, &negU1)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := i.Set(&h)
			return __moxie_recv.MulInt(2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	j.Mul2(&h, &i)
	func() *FieldVal {
		__moxie_recv := negS1.Set(&s1)
		_ = __moxie_recv
		return __moxie_recv.Negate(1)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := r.Set(&s2)
			return __moxie_recv.Add(&negS1)
		}()
		_ = __moxie_recv
		return __moxie_recv.MulInt(2)
	}()
	rr.SquareVal(&r)
	v.Mul2(&u1, &i)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := x3.Set(&v)
				return __moxie_recv.MulInt(2)
			}()
			return __moxie_recv.Add(&j)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(3)
	}()
	x3.Add(&rr)
	func() *FieldVal {
		__moxie_recv := negX3.Set(x3)
		_ = __moxie_recv
		return __moxie_recv.Negate(5)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := y3.Mul2(&s1, &j)
			return __moxie_recv.MulInt(2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(2)
	}()
	y3.Add(func() *FieldVal {
		__moxie_recv := v.Add(&negX3)
		_ = __moxie_recv
		return __moxie_recv.Mul(&r)
	}())
	func() *FieldVal {
		__moxie_recv := z3.Add2(z1, z2)
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	z3.Add(func() *FieldVal {
		__moxie_recv := z1z1.Add(&z2z2)
		_ = __moxie_recv
		return __moxie_recv.Negate(2)
	}())
	z3.Mul(&h)

	x3.Normalize()
	y3.Normalize()
	z3.Normalize()
}

func AddNonConst(p1 *JacobianPoint, p2 *JacobianPoint, result *JacobianPoint) {

	if (p1.X.IsZero() && p1.Y.IsZero()) || p1.Z.IsZero() {
		result.Set(p2)
		return
	}
	if (p2.X.IsZero() && p2.Y.IsZero()) || p2.Z.IsZero() {
		result.Set(p1)
		return
	}

	isZ1One := p1.Z.IsOne()
	_ = isZ1One
	isZ2One := p2.Z.IsOne()
	_ = isZ2One
	switch {
	case isZ1One && isZ2One:
		addZ1AndZ2EqualsOne(p1, p2, result)
		return
	case p1.Z.Equals(&p2.Z):
		addZ1EqualsZ2(p1, p2, result)
		return
	case isZ2One:
		addZ2EqualsOne(p1, p2, result)
		return
	}

	addGeneric(p1, p2, result)
}

func doubleZ1EqualsOne(p *JacobianPoint, result *JacobianPoint) {

	x1, y1 := &p.X, &p.Y
	_ = x1
	_ = y1
	x3, y3, z3 := &result.X, &result.Y, &result.Z
	_ = x3
	_ = y3
	_ = z3
	var a, b, c, d, err, f FieldVal
	_ = a
	_ = b
	_ = c
	_ = d
	_ = err
	_ = f
	func() *FieldVal {
		__moxie_recv := z3.Set(y1)
		_ = __moxie_recv
		return __moxie_recv.MulInt(2)
	}()
	a.SquareVal(x1)
	b.SquareVal(y1)
	c.SquareVal(&b)
	func() *FieldVal {
		__moxie_recv := b.Add(x1)
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := d.Set(&a)
			return __moxie_recv.Add(&c)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(2)
	}()
	func() *FieldVal {
		__moxie_recv := d.Add(&b)
		_ = __moxie_recv
		return __moxie_recv.MulInt(2)
	}()
	func() *FieldVal {
		__moxie_recv := err.Set(&a)
		_ = __moxie_recv
		return __moxie_recv.MulInt(3)
	}()
	f.SquareVal(&err)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := x3.Set(&d)
			return __moxie_recv.MulInt(2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(16)
	}()
	x3.Add(&f)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := f.Set(x3)
				return __moxie_recv.Negate(18)
			}()
			return __moxie_recv.Add(&d)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := y3.Set(&c)
			return __moxie_recv.MulInt(8)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(8)
	}()
	y3.Add(f.Mul(&err))

	x3.Normalize()
	y3.Normalize()
	z3.Normalize()
}

func doubleGeneric(p *JacobianPoint, result *JacobianPoint) {

	x1, y1, z1 := &p.X, &p.Y, &p.Z
	_ = x1
	_ = y1
	_ = z1
	x3, y3, z3 := &result.X, &result.Y, &result.Z
	_ = x3
	_ = y3
	_ = z3
	var a, b, c, d, err, f FieldVal
	_ = a
	_ = b
	_ = c
	_ = d
	_ = err
	_ = f
	func() *FieldVal {
		__moxie_recv := z3.Mul2(y1, z1)
		_ = __moxie_recv
		return __moxie_recv.MulInt(2)
	}()
	a.SquareVal(x1)
	b.SquareVal(y1)
	c.SquareVal(&b)
	func() *FieldVal {
		__moxie_recv := b.Add(x1)
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := d.Set(&a)
			return __moxie_recv.Add(&c)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(2)
	}()
	func() *FieldVal {
		__moxie_recv := d.Add(&b)
		_ = __moxie_recv
		return __moxie_recv.MulInt(2)
	}()
	func() *FieldVal {
		__moxie_recv := err.Set(&a)
		_ = __moxie_recv
		return __moxie_recv.MulInt(3)
	}()
	f.SquareVal(&err)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := x3.Set(&d)
			return __moxie_recv.MulInt(2)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(16)
	}()
	x3.Add(&f)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := f.Set(x3)
				return __moxie_recv.Negate(18)
			}()
			return __moxie_recv.Add(&d)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := y3.Set(&c)
			return __moxie_recv.MulInt(8)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate(8)
	}()
	y3.Add(f.Mul(&err))

	x3.Normalize()
	y3.Normalize()
	z3.Normalize()
}

func DoubleNonConst(p *JacobianPoint, result *JacobianPoint) {

	if p.Y.IsZero() || p.Z.IsZero() {
		result.X.SetInt(0)
		result.Y.SetInt(0)
		result.Z.SetInt(0)
		return
	}

	if p.Z.IsOne() {
		doubleZ1EqualsOne(p, result)
		return
	}

	doubleGeneric(p, result)
}

func mulAdd64(digit1 uint64, digit2 uint64, m uint64) (hi uint64, lo uint64) {

	var c uint64
	_ = c
	hi, lo = bits.Mul64(digit1, digit2)
	lo, c = bits.Add64(lo, m, 0)
	hi, _ = bits.Add64(hi, 0, c)
	return hi, lo
}

func mulAdd64Carry(digit1 uint64, digit2 uint64, m uint64, c uint64) (hi uint64, lo uint64) {

	var c2 uint64
	_ = c2
	hi, lo = mulAdd64(digit1, digit2, m)
	lo, c2 = bits.Add64(lo, c, 0)
	hi, _ = bits.Add64(hi, 0, c2)
	return hi, lo
}

func mul512Rsh320Round(n1 *ModNScalar, n2 *ModNScalar) (out ModNScalar) {

	n1Digit0 := uint64(n1.n0) | uint64(n1.n1)<<32
	_ = n1Digit0
	n1Digit1 := uint64(n1.n2) | uint64(n1.n3)<<32
	_ = n1Digit1
	n1Digit2 := uint64(n1.n4) | uint64(n1.n5)<<32
	_ = n1Digit2
	n1Digit3 := uint64(n1.n6) | uint64(n1.n7)<<32
	_ = n1Digit3
	n2Digit0 := uint64(n2.n0) | uint64(n2.n1)<<32
	_ = n2Digit0
	n2Digit1 := uint64(n2.n2) | uint64(n2.n3)<<32
	_ = n2Digit1
	n2Digit2 := uint64(n2.n4) | uint64(n2.n5)<<32
	_ = n2Digit2
	n2Digit3 := uint64(n2.n6) | uint64(n2.n7)<<32
	_ = n2Digit3

	var r0, r1, r2, r3, r4, r5, r6, r7, c uint64
	_ = r0
	_ = r1
	_ = r2
	_ = r3
	_ = r4
	_ = r5
	_ = r6
	_ = r7
	_ = c

	c, _ = bits.Mul64(n2Digit0, n1Digit0)
	c, r1 = mulAdd64(n2Digit0, n1Digit1, c)
	c, r2 = mulAdd64(n2Digit0, n1Digit2, c)
	r4, r3 = mulAdd64(n2Digit0, n1Digit3, c)

	c, _ = mulAdd64(n2Digit1, n1Digit0, r1)
	c, r2 = mulAdd64Carry(n2Digit1, n1Digit1, r2, c)
	c, r3 = mulAdd64Carry(n2Digit1, n1Digit2, r3, c)
	r5, r4 = mulAdd64Carry(n2Digit1, n1Digit3, r4, c)

	c, _ = mulAdd64(n2Digit2, n1Digit0, r2)
	c, r3 = mulAdd64Carry(n2Digit2, n1Digit1, r3, c)
	c, r4 = mulAdd64Carry(n2Digit2, n1Digit2, r4, c)
	r6, r5 = mulAdd64Carry(n2Digit2, n1Digit3, r5, c)

	c, _ = mulAdd64(n2Digit3, n1Digit0, r3)
	c, r4 = mulAdd64Carry(n2Digit3, n1Digit1, r4, c)
	c, r5 = mulAdd64Carry(n2Digit3, n1Digit2, r5, c)
	r7, r6 = mulAdd64Carry(n2Digit3, n1Digit3, r6, c)

	roundBit := r4 >> 63
	_ = roundBit
	r2, r1, r0 = r7, r6, r5

	r0, c = bits.Add64(r0, roundBit, 0)
	r1, c = bits.Add64(r1, 0, c)
	r2, r3 = bits.Add64(r2, 0, c)

	var result ModNScalar
	_ = result
	result.n0 = uint32(r0)
	result.n1 = uint32(r0 >> 32)
	result.n2 = uint32(r1)
	result.n3 = uint32(r1 >> 32)
	result.n4 = uint32(r2)
	result.n5 = uint32(r2 >> 32)
	result.n6 = uint32(r3)
	result.n7 = uint32(r3 >> 32)
	return result
}

func splitK(k *ModNScalar) (out ModNScalar, res ModNScalar) {

	var k1, k2 ModNScalar
	_ = k1
	_ = k2
	ez1, ez2 := _endoZ1(), _endoZ2()
	_ = ez1
	_ = ez2
	c1 := mul512Rsh320Round(k, ez1)
	_ = c1
	c2 := mul512Rsh320Round(k, ez2)
	_ = c2
	enb1, enb2 := _endoNegB1(), _endoNegB2()
	_ = enb1
	_ = enb2
	k2.Add2(c1.Mul(enb1), c2.Mul(enb2))
	enl := _endoNegLambda()
	_ = enl
	func() *ModNScalar {
		__moxie_recv := k1.Mul2(&k2, enl)
		_ = __moxie_recv
		return __moxie_recv.Add(k)
	}()
	return k1, k2
}

type nafScalar struct {
	pos   []byte
	start uint8
	end   uint8
	neg   []byte
}

func (s *nafScalar) Pos() (b []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*nafScalar).Pos called on nil"))
	}
	return []byte(moxierun.Reslice(s.pos, int32(s.start), int32(s.end)))
}

func (s *nafScalar) Neg() (b []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*nafScalar).Neg called on nil"))
	}
	return []byte(moxierun.Reslice(s.neg, int32(s.start), int32(s.end)))
}

func naf(k []byte) (out nafScalar) {

	for int32(len(k)) > 0 && k[0] == 0x00 {
		k = moxierun.Reslice(k, int32(1), int32(len(k)))
	}
	var kLen int32 = int32(len(k))
	_ = kLen
	var result nafScalar
	_ = result

	result.pos = make([]byte, 33)
	result.neg = make([]byte, 33)
	var carry uint8
	_ = carry
	for byteNum := int32(kLen - 1); byteNum >= 0; byteNum-- {

		kc := uint16(k[byteNum]) + uint16(carry)
		_ = kc
		var nextWord uint8
		_ = nextWord
		if byteNum > 0 {
			nextWord = k[byteNum-1]
		}
		halfK := kc>>1 | uint16(nextWord<<7)
		_ = halfK

		threeHalfK := kc + halfK
		_ = threeHalfK
		nonZeroResultDigits := threeHalfK ^ halfK
		_ = nonZeroResultDigits

		result.pos[byteNum+1] = uint8(threeHalfK & nonZeroResultDigits)
		result.neg[byteNum+1] = uint8(halfK & nonZeroResultDigits)

		carry = uint8(threeHalfK >> 8)
	}
	result.pos[0] = carry

	result.start = 1 - carry
	result.end = uint8(kLen + 1)
	return result
}

func ScalarMultNonConst(k *ModNScalar, point *JacobianPoint, result *JacobianPoint) {

	p1, p1Neg := &JacobianPoint{}, &JacobianPoint{}
	_ = p1
	_ = p1Neg
	p1.Set(point)
	p1Neg.Set(p1)
	func() *FieldVal {
		__moxie_recv := p1Neg.Y.Negate(1)
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	p2, p2Neg := &JacobianPoint{}, &JacobianPoint{}
	_ = p2
	_ = p2Neg
	p2.Set(p1)
	eb := _endoBeta()
	_ = eb
	func() *FieldVal {
		__moxie_recv := p2.X.Mul(eb)
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	p2Neg.Set(p2)
	func() *FieldVal {
		__moxie_recv := p2Neg.Y.Negate(1)
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()

	k1, k2 := splitK(k)
	_ = k1
	_ = k2
	if k1.IsOverHalfOrder() {
		k1.Negate()
		p1, p1Neg = p1Neg, p1
	}
	if k2.IsOverHalfOrder() {
		k2.Negate()
		p2, p2Neg = p2Neg, p2
	}

	k1Bytes, k2Bytes := k1.Bytes(), k2.Bytes()
	_ = k1Bytes
	_ = k2Bytes
	k1NAF, k2NAF := naf(k1Bytes), naf(k2Bytes)
	_ = k1NAF
	_ = k2NAF
	k1PosNAF, k1NegNAF := k1NAF.Pos(), k1NAF.Neg()
	_ = k1PosNAF
	_ = k1NegNAF
	k2PosNAF, k2NegNAF := k2NAF.Pos(), k2NAF.Neg()
	_ = k2PosNAF
	_ = k2NegNAF
	var (
		k1Len int32 = int32(int32(len(k1PosNAF)))
		k2Len int32 = int32(int32(len(k2PosNAF)))
	)
	_ = k1Len
	_ = k2Len

	var q JacobianPoint
	_ = q
	var m int32 = k1Len
	_ = m
	if m < k2Len {
		m = k2Len
	}
	for i := int32(0); i < m; i++ {

		var k1BytePos, k1ByteNeg, k2BytePos, k2ByteNeg byte
		_ = k1BytePos
		_ = k1ByteNeg
		_ = k2BytePos
		_ = k2ByteNeg
		if i >= m-k1Len {
			k1BytePos, k1ByteNeg = k1PosNAF[i-(m-k1Len)], k1NegNAF[i-(m-k1Len)]
		}
		if i >= m-k2Len {
			k2BytePos, k2ByteNeg = k2PosNAF[i-(m-k2Len)], k2NegNAF[i-(m-k2Len)]
		}
		for mask := uint8(1 << 7); mask > 0; mask >>= 1 {

			DoubleNonConst(&q, &q)

			if k1BytePos&mask == mask {
				AddNonConst(&q, p1, &q)
			} else if k1ByteNeg&mask == mask {
				AddNonConst(&q, p1Neg, &q)
			}

			if k2BytePos&mask == mask {
				AddNonConst(&q, p2, &q)
			} else if k2ByteNeg&mask == mask {
				AddNonConst(&q, p2Neg, &q)
			}
		}
	}
	result.Set(&q)
}

func ScalarBaseMultNonConst(k *ModNScalar, result *JacobianPoint) {
	bytePoints := getBytePointTable()
	_ = bytePoints

	result.X.Zero()
	result.Y.Zero()
	result.Z.Zero()

	kb := k.Bytes()
	_ = kb
	for i := int32(0); i < int32(len(kb)); i++ {
		pt := &bytePoints[i][kb[i]]
		_ = pt
		AddNonConst(result, pt, result)
	}
}

func isOnCurve(fx *FieldVal, fy *FieldVal) (ok bool) {

	y2 := func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := (&FieldVal{})
			return __moxie_recv.SquareVal(fy)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	_ = y2
	result := func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := (&FieldVal{})
					return __moxie_recv.SquareVal(fx)
				}()
				return __moxie_recv.Mul(fx)
			}()
			return __moxie_recv.AddInt(7)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	_ = result
	return y2.Equals(result)
}

func DecompressY(x *FieldVal, odd bool, resultY *FieldVal) (ok bool) {

	x3PlusB := func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := (&FieldVal{})
				return __moxie_recv.SquareVal(x)
			}()
			return __moxie_recv.Mul(x)
		}()
		_ = __moxie_recv
		return __moxie_recv.AddInt(7)
	}()
	_ = x3PlusB
	if hasSqrt := resultY.SquareRootVal(x3PlusB); !hasSqrt {
		return false
	}
	if func() bool {
		__moxie_recv := resultY.Normalize()
		_ = __moxie_recv
		return __moxie_recv.IsOdd()
	}() != odd {
		resultY.Negate(1)
	}
	return true
}

//mxtogo:generated stringer
func (v JacobianPoint) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nafScalar) String() string {
	return string(moxierun.Render(v))
}
