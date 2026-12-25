package btcec

import (
	"moxieout/crypto/ec/secp256k1"
)

type KoblitzCurve = secp256k1.KoblitzCurve

func S256() (out *KoblitzCurve) { return secp256k1.S256() }

type CurveParams = secp256k1.CurveParams

func Params() (out *CurveParams) { return secp256k1.Params() }

func Generator() (out *PublicKey) {
	var (
		result JacobianPoint
		k      secp256k1.ModNScalar
	)
	_ = result
	_ = k

	k.SetInt(1)
	ScalarBaseMultNonConst(&k, &result)
	result.ToAffine()
	return NewPublicKey(&result.X, &result.Y)
}
