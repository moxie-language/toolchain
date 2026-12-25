package elliptic

import (
	"moxieout/crypto/internal/fips140/nistec"
	"moxieout/errors"
	"moxieout/math/big"
	"moxieout/moxierun"
)

type curveKind int32

const (
	curveP224 curveKind = 0
	curveP256           = curveKind(1)
	curveP384           = curveKind(2)
	curveP521           = curveKind(3)
)

type nistCurves struct {
	p224 *nistCurveImpl
	p256 *nistCurveImpl
	p384 *nistCurveImpl
	p521 *nistCurveImpl
}

type nistCurveImpl struct {
	kind   curveKind
	params *CurveParams
}

func _curves() (out *nistCurves) {
	return &nistCurves{p224: &nistCurveImpl{kind: curveP224, params: &CurveParams{Name: moxierun.Lit("P-224"), BitSize: 224, P: bigFromDecimal(moxierun.Lit("26959946667150639794667015087019630673557916260026308143510066298881")), N: bigFromDecimal(moxierun.Lit("26959946667150639794667015087019625940457807714424391721682722368061")), B: bigFromHex(moxierun.Lit("b4050a850c04b3abf54132565044b0b7d7bfd8ba270b39432355ffb4")), Gx: bigFromHex(moxierun.Lit("b70e0cbd6bb4bf7f321390b94a03c1d356c21122343280d6115c1d21")), Gy: bigFromHex(moxierun.Lit("bd376388b5f723fb4c22dfe6cd4375a05a07476444d5819985007e34"))}}, p256: &nistCurveImpl{kind: curveP256, params: &CurveParams{Name: moxierun.Lit("P-256"), BitSize: 256, P: bigFromDecimal(moxierun.Lit("115792089210356248762697446949407573530086143415290314195533631308867097853951")), N: bigFromDecimal(moxierun.Lit("115792089210356248762697446949407573529996955224135760342422259061068512044369")), B: bigFromHex(moxierun.Lit("5ac635d8aa3a93e7b3ebbd55769886bc651d06b0cc53b0f63bce3c3e27d2604b")), Gx: bigFromHex(moxierun.Lit("6b17d1f2e12c4247f8bce6e563a440f277037d812deb33a0f4a13945d898c296")), Gy: bigFromHex(moxierun.Lit("4fe342e2fe1a7f9b8ee7eb4a7c0f9e162bce33576b315ececbb6406837bf51f5"))}}, p384: &nistCurveImpl{kind: curveP384, params: &CurveParams{Name: moxierun.Lit("P-384"), BitSize: 384, P: bigFromDecimal(moxierun.Concat(moxierun.Lit("394020061963944792122790401001436138050797392704654"), moxierun.Lit("46667948293404245721771496870329047266088258938001861606973112319"))), N: bigFromDecimal(moxierun.Concat(moxierun.Lit("394020061963944792122790401001436138050797392704654"), moxierun.Lit("46667946905279627659399113263569398956308152294913554433653942643"))), B: bigFromHex(moxierun.Concat(moxierun.Lit("b3312fa7e23ee7e4988e056be3f82d19181d9c6efe8141120314088"), moxierun.Lit("f5013875ac656398d8a2ed19d2a85c8edd3ec2aef"))), Gx: bigFromHex(moxierun.Concat(moxierun.Lit("aa87ca22be8b05378eb1c71ef320ad746e1d3b628ba79b9859f741"), moxierun.Lit("e082542a385502f25dbf55296c3a545e3872760ab7"))), Gy: bigFromHex(moxierun.Concat(moxierun.Lit("3617de4a96262c6f5d9e98bf9292dc29f8f41dbd289a147ce9da31"), moxierun.Lit("13b5f0b8c00a60b1ce1d7e819d7a431d7c90ea0e5f")))}}, p521: &nistCurveImpl{kind: curveP521, params: &CurveParams{Name: moxierun.Lit("P-521"), BitSize: 521, P: bigFromDecimal(moxierun.Concat([]byte(moxierun.Concat(moxierun.Lit("68647976601306097149819007990813932172694353001433"), moxierun.Lit("0540939446345918554318339765605212255964066145455497729631139148"))), moxierun.Lit("0858037121987999716643812574028291115057151"))), N: bigFromDecimal(moxierun.Concat([]byte(moxierun.Concat(moxierun.Lit("68647976601306097149819007990813932172694353001433"), moxierun.Lit("0540939446345918554318339765539424505774633321719753296399637136"))), moxierun.Lit("3321113864768612440380340372808892707005449"))), B: bigFromHex(moxierun.Concat([]byte(moxierun.Concat(moxierun.Lit("0051953eb9618e1c9a1f929a21a0b68540eea2da725b99b315f3b8"), moxierun.Lit("b489918ef109e156193951ec7e937b1652c0bd3bb1bf073573df883d2c34f1ef"))), moxierun.Lit("451fd46b503f00"))), Gx: bigFromHex(moxierun.Concat([]byte(moxierun.Concat(moxierun.Lit("00c6858e06b70404e9cd9e3ecb662395b4429c648139053fb521f8"), moxierun.Lit("28af606b4d3dbaa14b5e77efe75928fe1dc127a2ffa8de3348b3c1856a429bf9"))), moxierun.Lit("7e7e31c2e5bd66"))), Gy: bigFromHex(moxierun.Concat([]byte(moxierun.Concat(moxierun.Lit("011839296a789a3bc0045c8a5fb42c7d1bd998f54449579b446817"), moxierun.Lit("afbd17273e662c97ee72995ef42640c550b9013fad0761353c7086a272c24088"))), moxierun.Lit("be94769fd16650")))}}}

}

type nistPoint[T pointLike] interface {
	Bytes() []byte
	SetBytes([]byte) (T, error)
	Add(T, T) T
	Double(T) T
	ScalarMult(T, []byte) (T, error)
	ScalarBaseMult([]byte) (T, error)
}

type pointLike interface {
	Bytes() []byte
}

func (curve *nistCurveImpl) Params() (out *CurveParams) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*nistCurveImpl).Params called on nil"))
	}
	return curve.params
}

func (curve *nistCurveImpl) IsOnCurve(x *big.Int, y *big.Int) (ok bool) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*nistCurveImpl).IsOnCurve called on nil"))
	}
	switch curve.kind {
	case curveP224:
		return nistIsOnCurve(nistec.NewP224Point, curve.params, x, y)
	case curveP256:
		return nistIsOnCurve(nistec.NewP256Point, curve.params, x, y)
	case curveP384:
		return nistIsOnCurve(nistec.NewP384Point, curve.params, x, y)
	}
	return nistIsOnCurve(nistec.NewP521Point, curve.params, x, y)
}

func (curve *nistCurveImpl) Add(x1 *big.Int, y1 *big.Int, x2 *big.Int, y2 *big.Int) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*nistCurveImpl).Add called on nil"))
	}
	switch curve.kind {
	case curveP224:
		return nistAdd(nistec.NewP224Point, curve.params, x1, y1, x2, y2)
	case curveP256:
		return nistAdd(nistec.NewP256Point, curve.params, x1, y1, x2, y2)
	case curveP384:
		return nistAdd(nistec.NewP384Point, curve.params, x1, y1, x2, y2)
	}
	return nistAdd(nistec.NewP521Point, curve.params, x1, y1, x2, y2)
}

func (curve *nistCurveImpl) Double(x1 *big.Int, y1 *big.Int) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*nistCurveImpl).Double called on nil"))
	}
	switch curve.kind {
	case curveP224:
		return nistDouble(nistec.NewP224Point, curve.params, x1, y1)
	case curveP256:
		return nistDouble(nistec.NewP256Point, curve.params, x1, y1)
	case curveP384:
		return nistDouble(nistec.NewP384Point, curve.params, x1, y1)
	}
	return nistDouble(nistec.NewP521Point, curve.params, x1, y1)
}

func (curve *nistCurveImpl) ScalarMult(Bx *big.Int, By *big.Int, scalar []byte) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*nistCurveImpl).ScalarMult called on nil"))
	}
	switch curve.kind {
	case curveP224:
		return nistScalarMult(nistec.NewP224Point, curve.params, Bx, By, scalar)
	case curveP256:
		return nistScalarMult(nistec.NewP256Point, curve.params, Bx, By, scalar)
	case curveP384:
		return nistScalarMult(nistec.NewP384Point, curve.params, Bx, By, scalar)
	}
	return nistScalarMult(nistec.NewP521Point, curve.params, Bx, By, scalar)
}

func (curve *nistCurveImpl) ScalarBaseMult(scalar []byte) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*nistCurveImpl).ScalarBaseMult called on nil"))
	}
	switch curve.kind {
	case curveP224:
		return nistScalarBaseMult(nistec.NewP224Point, curve.params, scalar)
	case curveP256:
		return nistScalarBaseMult(nistec.NewP256Point, curve.params, scalar)
	case curveP384:
		return nistScalarBaseMult(nistec.NewP384Point, curve.params, scalar)
	}
	return nistScalarBaseMult(nistec.NewP521Point, curve.params, scalar)
}

func (curve *nistCurveImpl) Unmarshal(data []byte) (x *big.Int, y *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*nistCurveImpl).Unmarshal called on nil"))
	}
	switch curve.kind {
	case curveP224:
		return nistUnmarshal(nistec.NewP224Point, curve.params, data)
	case curveP256:
		return nistUnmarshal(nistec.NewP256Point, curve.params, data)
	case curveP384:
		return nistUnmarshal(nistec.NewP384Point, curve.params, data)
	}
	return nistUnmarshal(nistec.NewP521Point, curve.params, data)
}

func (curve *nistCurveImpl) UnmarshalCompressed(data []byte) (x *big.Int, y *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*nistCurveImpl).UnmarshalCompressed called on nil"))
	}
	switch curve.kind {
	case curveP224:
		return nistUnmarshalCompressed(nistec.NewP224Point, curve.params, data)
	case curveP256:
		return nistUnmarshalCompressed(nistec.NewP256Point, curve.params, data)
	case curveP384:
		return nistUnmarshalCompressed(nistec.NewP384Point, curve.params, data)
	}
	return nistUnmarshalCompressed(nistec.NewP521Point, curve.params, data)
}

func nistIsOnCurve[Point nistPoint[Point]](np func() Point, params *CurveParams, x *big.Int, y *big.Int) (ok bool) {

	if x.Sign() == 0 && y.Sign() == 0 {
		return false
	}
	_, err := nistPointFromAffine(np, params, x, y)
	_ = err
	return err == nil
}

func nistPointFromAffine[Point nistPoint[Point]](np func() Point, params *CurveParams, x *big.Int, y *big.Int) (p Point, err error) {

	if x.Sign() == 0 && y.Sign() == 0 {
		return moxierun.Clone(np()), nil
	}

	if x.Sign() < 0 || y.Sign() < 0 {
		return moxierun.Clone(p), errors.New(moxierun.Lit("negative coordinate"))
	}
	if x.BitLen() > params.BitSize || y.BitLen() > params.BitSize {
		return moxierun.Clone(p), errors.New(moxierun.Lit("overflowing coordinate"))
	}

	byteLen := (params.BitSize + 7) / 8
	_ = byteLen
	buf := make([]byte, 1+2*byteLen)
	_ = buf
	buf[0] = 4
	x.FillBytesAt(buf, 1, byteLen)
	y.FillBytesAt(buf, 1+byteLen, byteLen)
	return np().SetBytes(buf)
}

func nistPointToAffine[Point nistPoint[Point]](params *CurveParams, p Point) (x *big.Int, y *big.Int) {
	out := p.Bytes()
	_ = out
	if int32(len(out)) == 1 && out[0] == 0 {

		return &big.Int{}, &big.Int{}
	}
	byteLen := (params.BitSize + 7) / 8
	_ = byteLen
	x = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(moxierun.Reslice(out, int32(1), int32(1+byteLen)))
	}()
	y = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(moxierun.Reslice(out, int32(1+byteLen), int32(len(out))))
	}()
	return x, y
}

func nistAdd[Point nistPoint[Point]](np func() Point, params *CurveParams, x1 *big.Int, y1 *big.Int, x2 *big.Int, y2 *big.Int) (out *big.Int, res *big.Int) {
	p1, err := nistPointFromAffine(np, params, x1, y1)
	_ = p1
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("crypto/elliptic: Add was called on an invalid point"))
	}
	p2, err := nistPointFromAffine(np, params, x2, y2)
	_ = p2
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("crypto/elliptic: Add was called on an invalid point"))
	}
	return nistPointToAffine(params, p1.Add(p1, p2))
}

func nistDouble[Point nistPoint[Point]](np func() Point, params *CurveParams, x1 *big.Int, y1 *big.Int) (out *big.Int, res *big.Int) {
	p, err := nistPointFromAffine(np, params, x1, y1)
	_ = p
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("crypto/elliptic: Double was called on an invalid point"))
	}
	return nistPointToAffine(params, p.Double(p))
}

func nistNormalizeScalar(params *CurveParams, scalar []byte) (b []byte) {
	byteSize := (params.N.BitLen() + 7) / 8
	_ = byteSize
	if int32(len(scalar)) == byteSize {
		return []byte(scalar)
	}
	s := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(scalar)
	}()
	_ = s
	if int32(len(scalar)) > byteSize {
		s.Mod(s, params.N)
	}
	out := make([]byte, byteSize)
	_ = out
	return []byte(s.FillBytes(out))
}

func nistScalarMult[Point nistPoint[Point]](np func() Point, params *CurveParams, Bx *big.Int, By *big.Int, scalar []byte) (out *big.Int, res *big.Int) {
	p, err := nistPointFromAffine(np, params, Bx, By)
	_ = p
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("crypto/elliptic: ScalarMult was called on an invalid point"))
	}
	scalar = nistNormalizeScalar(params, scalar)
	p, err = p.ScalarMult(p, scalar)
	if err != nil {
		moxierun.Fatal(moxierun.Lit("crypto/elliptic: nistec rejected normalized scalar"))
	}
	return nistPointToAffine(params, p)
}

func nistScalarBaseMult[Point nistPoint[Point]](np func() Point, params *CurveParams, scalar []byte) (out *big.Int, res *big.Int) {
	scalar = nistNormalizeScalar(params, scalar)
	p, err := np().ScalarBaseMult(scalar)
	_ = p
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("crypto/elliptic: nistec rejected normalized scalar"))
	}
	return nistPointToAffine(params, p)
}

func nistUnmarshal[Point nistPoint[Point]](np func() Point, params *CurveParams, data []byte) (x *big.Int, y *big.Int) {
	if int32(len(data)) == 0 || data[0] != 4 {
		return nil, nil
	}

	_, err := np().SetBytes(data)
	_ = err
	if err != nil {
		return nil, nil
	}

	byteLen := (params.BitSize + 7) / 8
	_ = byteLen
	x = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(moxierun.Reslice(data, int32(1), int32(1+byteLen)))
	}()
	y = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(moxierun.Reslice(data, int32(1+byteLen), int32(len(data))))
	}()
	return x, y
}

func nistUnmarshalCompressed[Point nistPoint[Point]](np func() Point, params *CurveParams, data []byte) (x *big.Int, y *big.Int) {
	if int32(len(data)) == 0 || (data[0] != 2 && data[0] != 3) {
		return nil, nil
	}
	p, err := np().SetBytes(data)
	_ = p
	_ = err
	if err != nil {
		return nil, nil
	}
	return nistPointToAffine(params, p)
}

func bigFromDecimal(s []byte) (out *big.Int) {
	b, ok := func() (*big.Int, bool) {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetString(s, 10)
	}()
	_ = b
	_ = ok
	if !ok {
		moxierun.Fatal(moxierun.Lit("crypto/elliptic: internal error: invalid encoding"))
	}
	return b
}

func bigFromHex(s []byte) (out *big.Int) {
	b, ok := func() (*big.Int, bool) {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetString(s, 16)
	}()
	_ = b
	_ = ok
	if !ok {
		moxierun.Fatal(moxierun.Lit("crypto/elliptic: internal error: invalid encoding"))
	}
	return b
}

//mxtogo:generated stringer
func (v nistCurves) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nistCurveImpl) String() string {
	return string(moxierun.Render(v))
}
