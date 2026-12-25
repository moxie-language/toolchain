package secp256k1

import (
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/elliptic"
	"moxieout/math/big"
	"moxieout/moxierun"
)

type CurveParams struct {
	P *big.Int

	N *big.Int

	Gx *big.Int
	Gy *big.Int

	BitSize int32

	H int32

	ByteSize int32
}

func _curveParams() (out CurveParams) {
	return CurveParams{P: fromHex(moxierun.Lit("fffffffffffffffffffffffffffffffffffffffffffffffffffffffefffffc2f")),
		N:        fromHex(moxierun.Lit("fffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141")),
		Gx:       fromHex(moxierun.Lit("79be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798")),
		Gy:       fromHex(moxierun.Lit("483ada7726a3c4655da4fbfc0e1108a8fd17b448a68554199c47d08ffb10d4b8")),
		BitSize:  256,
		H:        1,
		ByteSize: 256 / 8,
	}
}

func Params() (out *CurveParams) { cp := _curveParams(); _ = cp; return &cp }

type KoblitzCurve struct {
	*elliptic.CurveParams
}

func bigAffineToJacobian(x *big.Int, y *big.Int, result *JacobianPoint) {
	result.X.SetByteSlice(x.Bytes())
	result.Y.SetByteSlice(y.Bytes())
	result.Z.SetInt(1)
}

func jacobianToBigAffine(point *JacobianPoint) (out *big.Int, res *big.Int) {
	point.ToAffine()

	x3, y3 := &big.Int{}, &big.Int{}
	_ = x3
	_ = y3
	xb := point.X.Bytes()
	_ = xb
	yb := point.Y.Bytes()
	_ = yb
	x3.SetBytes(xb)
	y3.SetBytes(yb)
	return x3, y3
}

func (curve *KoblitzCurve) Params() (out *elliptic.CurveParams) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*KoblitzCurve).Params called on nil"))
	}
	return curve.CurveParams
}

func (curve *KoblitzCurve) IsOnCurve(x *big.Int, y *big.Int) (ok bool) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*KoblitzCurve).IsOnCurve called on nil"))
	}

	var point JacobianPoint
	_ = point
	bigAffineToJacobian(x, y, &point)
	return isOnCurve(&point.X, &point.Y)
}

func (curve *KoblitzCurve) Add(x1 *big.Int, y1 *big.Int, x2 *big.Int, y2 *big.Int) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*KoblitzCurve).Add called on nil"))
	}

	if x1.Sign() == 0 && y1.Sign() == 0 {
		return x2, y2
	}
	if x2.Sign() == 0 && y2.Sign() == 0 {
		return x1, y1
	}

	var p1, p2, result JacobianPoint
	_ = p1
	_ = p2
	_ = result
	bigAffineToJacobian(x1, y1, &p1)
	bigAffineToJacobian(x2, y2, &p2)
	AddNonConst(&p1, &p2, &result)
	return jacobianToBigAffine(&result)
}

func (curve *KoblitzCurve) Double(x1 *big.Int, y1 *big.Int) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*KoblitzCurve).Double called on nil"))
	}
	if y1.Sign() == 0 {
		return &big.Int{}, &big.Int{}
	}

	var point, result JacobianPoint
	_ = point
	_ = result
	bigAffineToJacobian(x1, y1, &point)
	DoubleNonConst(&point, &result)
	return jacobianToBigAffine(&result)
}

func moduloReduce(k []byte) (b []byte) {

	if int32(len(k)) > Params().ByteSize {
		tmpK := func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(k)
		}()
		_ = tmpK
		tmpK.Mod(tmpK, Params().N)
		return []byte(tmpK.Bytes())
	}
	return []byte(k)
}

func (curve *KoblitzCurve) ScalarMult(Bx *big.Int, By *big.Int, k []byte) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*KoblitzCurve).ScalarMult called on nil"))
	}

	var kModN ModNScalar
	_ = kModN
	kModN.SetByteSlice(moduloReduce(k))
	var point, result JacobianPoint
	_ = point
	_ = result
	bigAffineToJacobian(Bx, By, &point)
	ScalarMultNonConst(&kModN, &point, &result)
	return jacobianToBigAffine(&result)
}

func (curve *KoblitzCurve) ScalarBaseMult(k []byte) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*KoblitzCurve).ScalarBaseMult called on nil"))
	}

	var kModN ModNScalar
	_ = kModN
	kModN.SetByteSlice(moduloReduce(k))
	var result JacobianPoint
	_ = result
	ScalarBaseMultNonConst(&kModN, &result)
	return jacobianToBigAffine(&result)
}

func (p *PublicKey) X() (out *big.Int) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*PublicKey).X called on nil"))
	}
	xb := p.x.Bytes()
	_ = xb
	return func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(xb)
	}()
}

func (p *PublicKey) Y() (out *big.Int) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*PublicKey).Y called on nil"))
	}
	yb := p.y.Bytes()
	_ = yb
	return func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(yb)
	}()
}

func (p *PublicKey) ToECDSA() (out *ecdsa.PublicKey) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*PublicKey).ToECDSA called on nil"))
	}
	return &ecdsa.PublicKey{Curve: S256(),
		X: p.X(),
		Y: p.Y(),
	}
}

func (p *SecretKey) ToECDSA() (out *ecdsa.PrivateKey) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*SecretKey).ToECDSA called on nil"))
	}
	secretKeyBytes := make([]byte, SecKeyBytesLen)
	_ = secretKeyBytes
	p.Key.PutBytes(secretKeyBytes)
	var result JacobianPoint
	_ = result
	ScalarBaseMultNonConst(&p.Key, &result)
	x, y := jacobianToBigAffine(&result)
	_ = x
	_ = y
	newSecKey := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: S256(),
		X: x,
		Y: y,
	},
		D: func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(secretKeyBytes)
		}(),
	}
	_ = newSecKey
	zeroBytes(secretKeyBytes)
	return newSecKey
}

func fromHex(s []byte) (out *big.Int) {
	if int32(len(s)) == 0 {
		return big.NewInt(0)
	}
	r, ok := func() (*big.Int, bool) {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetString(s, 16)
	}()
	_ = r
	_ = ok
	if !ok {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("invalid hex in source file: "), []byte(s)))
	}
	return r
}

func S256() (out *KoblitzCurve) {
	cp := _curveParams()
	_ = cp
	return &KoblitzCurve{CurveParams: &elliptic.CurveParams{P: cp.P,
		N:       cp.N,
		B:       fromHex(moxierun.Lit("0000000000000000000000000000000000000000000000000000000000000007")),
		Gx:      cp.Gx,
		Gy:      cp.Gy,
		BitSize: cp.BitSize,
		Name:    moxierun.Lit("secp256k1"),
	},
	}
}

//mxtogo:generated stringer
func (v CurveParams) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v KoblitzCurve) String() string {
	return string(moxierun.Render(v))
}
