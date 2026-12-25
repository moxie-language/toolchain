package btcec

import (
	"moxieout/fmt"
	"moxieout/moxierun"

	"moxieout/crypto/ec/secp256k1"
)

type JacobianPoint = secp256k1.JacobianPoint

func _infinityPoint() (out JacobianPoint) { return JacobianPoint{} }

func MakeJacobianPoint(x *FieldVal, y *FieldVal, z *FieldVal) (out JacobianPoint) {
	return secp256k1.MakeJacobianPoint(x, y, z)
}

func AddNonConst(p1 *JacobianPoint, p2 *JacobianPoint, result *JacobianPoint) {
	secp256k1.AddNonConst(p1, p2, result)
}

func DecompressY(x *FieldVal, odd bool, resultY *FieldVal) (ok bool) {
	return secp256k1.DecompressY(x, odd, resultY)
}

func DoubleNonConst(p *JacobianPoint, result *JacobianPoint) {
	secp256k1.DoubleNonConst(p, result)
}

func ScalarBaseMultNonConst(k *ModNScalar, result *JacobianPoint) {
	secp256k1.ScalarBaseMultNonConst(k, result)
}

func ScalarMultNonConst(k *ModNScalar, point *JacobianPoint, result *JacobianPoint) {
	secp256k1.ScalarMultNonConst(k, point, result)
}

func ParseJacobian(point []byte) (out JacobianPoint, derr error) {
	var result JacobianPoint
	_ = result
	if int32(len(point)) != 33 {
		str := fmt.Sprintf(moxierun.Lit("invalid nonce: invalid length: %v"), int32(len(point)))
		_ = str
		return JacobianPoint{}, func() error {
			__moxie_iface := makeError([]byte(secp256k1.ErrPubKeyInvalidLen), str)
			return &__moxie_iface
		}()
	}
	if point[0] == 0x00 {
		return _infinityPoint(), nil
	}
	noncePk, err := secp256k1.ParsePubKey(point)
	_ = noncePk
	_ = err
	if err != nil {
		return JacobianPoint{}, err
	}
	noncePk.AsJacobian(&result)
	return result, nil
}

func JacobianToByteSlice(point JacobianPoint) (b []byte) {
	inf := _infinityPoint()
	_ = inf

	if point.X.Equals(&inf.X) && point.Y.Equals(&inf.Y) {
		return make([]byte, 33)
	}
	point.ToAffine()
	return []byte(func() []byte {
		__moxie_recv := NewPublicKey(&point.X, &point.Y)
		_ = __moxie_recv
		return __moxie_recv.SerializeCompressed()
	}())
}

func GeneratorJacobian(jacobian *JacobianPoint) {
	var k ModNScalar
	_ = k
	k.SetInt(1)
	ScalarBaseMultNonConst(&k, jacobian)
}
