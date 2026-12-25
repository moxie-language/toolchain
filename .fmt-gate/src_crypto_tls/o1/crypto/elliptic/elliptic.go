package elliptic

import (
	"moxieout/io"
	"moxieout/math/big"
	"moxieout/moxierun"
)

type Curve interface {
	Params() *CurveParams
	IsOnCurve(x *big.Int, y *big.Int) bool
	Add(x1 *big.Int, y1 *big.Int, x2 *big.Int, y2 *big.Int) (x *big.Int, y *big.Int)
	Double(x1 *big.Int, y1 *big.Int) (x *big.Int, y *big.Int)
	ScalarMult(x1 *big.Int, y1 *big.Int, k []byte) (x *big.Int, y *big.Int)
	ScalarBaseMult(k []byte) (x *big.Int, y *big.Int)
}

func _mask() (out []byte) {
	return []byte([]byte{0xff, 0x1, 0x3, 0x7, 0xf, 0x1f, 0x3f, 0x7f})
}

func GenerateKey(curve Curve, rand io.Reader) (priv []byte, x *big.Int, y *big.Int, err error) {
	N := curve.Params().N
	_ = N
	bitSize := N.BitLen()
	_ = bitSize
	byteLen := (bitSize + 7) / 8
	_ = byteLen
	priv = make([]byte, byteLen)
	for x == nil {
		_, err = io.ReadFull(rand, priv)
		if err != nil {
			return priv, x, y, err
		}

		m := _mask()
		_ = m
		priv[0] &= m[bitSize%8]

		priv[1] ^= 0x42

		if func() int32 {
			__moxie_recv := func() *big.Int {
				__moxie_recv := (&big.Int{})
				return __moxie_recv.SetBytes(priv)
			}()
			_ = __moxie_recv
			return __moxie_recv.Cmp(N)
		}() >= 0 {
			continue
		}
		x, y = curve.ScalarBaseMult(priv)
	}
	return priv, x, y, err
}

func Marshal(curve Curve, x *big.Int, y *big.Int) (b []byte) {
	panicIfNotOnCurve(curve, x, y)
	byteLen := (curve.Params().BitSize + 7) / 8
	_ = byteLen
	ret := make([]byte, 1+2*byteLen)
	_ = ret
	ret[0] = 4
	x.FillBytesAt(ret, 1, byteLen)
	y.FillBytesAt(ret, 1+byteLen, byteLen)
	return []byte(ret)
}

func MarshalCompressed(curve Curve, x *big.Int, y *big.Int) (b []byte) {
	panicIfNotOnCurve(curve, x, y)
	byteLen := (curve.Params().BitSize + 7) / 8
	_ = byteLen
	compressed := make([]byte, 1+byteLen)
	_ = compressed
	compressed[0] = byte(y.Bit(0)) | 2
	x.FillBytesAt(compressed, 1, int32(int32(len(compressed)))-1)
	return []byte(compressed)
}

type unmarshaler interface {
	Unmarshal([]byte) (x *big.Int, y *big.Int)
	UnmarshalCompressed([]byte) (x *big.Int, y *big.Int)
}

func Unmarshal(curve Curve, data []byte) (x *big.Int, y *big.Int) {
	if c, ok := curve.(unmarshaler); ok {
		return c.Unmarshal(data)
	}
	byteLen := (curve.Params().BitSize + 7) / 8
	_ = byteLen
	if int32(len(data)) != 1+2*byteLen {
		return nil, nil
	}
	if data[0] != 4 {

		return nil, nil
	}
	p := curve.Params().P
	_ = p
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
	if x.Cmp(p) >= 0 || y.Cmp(p) >= 0 {
		return nil, nil
	}
	if !curve.IsOnCurve(x, y) {
		return nil, nil
	}
	return x, y
}

func UnmarshalCompressed(curve Curve, data []byte) (x *big.Int, y *big.Int) {
	if c, ok := curve.(unmarshaler); ok {
		return c.UnmarshalCompressed(data)
	}
	byteLen := (curve.Params().BitSize + 7) / 8
	_ = byteLen
	if int32(len(data)) != 1+byteLen {
		return nil, nil
	}
	if data[0] != 2 && data[0] != 3 {

		return nil, nil
	}
	p := curve.Params().P
	_ = p
	x = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(moxierun.Reslice(data, int32(1), int32(len(data))))
	}()
	if x.Cmp(p) >= 0 {
		return nil, nil
	}

	y = func() *big.Int {
		__moxie_recv := curve.Params()
		_ = __moxie_recv
		return __moxie_recv.polynomial(x)
	}()
	y = y.ModSqrt(y, p)
	if y == nil {
		return nil, nil
	}
	if byte(y.Bit(0)) != data[0]&1 {
		func() *big.Int {
			__moxie_recv := y.Neg(y)
			_ = __moxie_recv
			return __moxie_recv.Mod(y, p)
		}()
	}
	if !curve.IsOnCurve(x, y) {
		return nil, nil
	}
	return x, y
}

func panicIfNotOnCurve(curve Curve, x *big.Int, y *big.Int) {

	if x.Sign() == 0 && y.Sign() == 0 {
		return
	}
	if !curve.IsOnCurve(x, y) {
		moxierun.Fatal(moxierun.Lit("crypto/elliptic: attempted operation on invalid point"))
	}
}

var _cachedCurves *nistCurves

func init() { _cachedCurves = _curves() }

func _allCurves() (out *nistCurves) { return _cachedCurves }

func P224() (out Curve) { return _allCurves().p224 }

func P256() (out Curve) { return _allCurves().p256 }

func P384() (out Curve) { return _allCurves().p384 }

func P521() (out Curve) { return _allCurves().p521 }
