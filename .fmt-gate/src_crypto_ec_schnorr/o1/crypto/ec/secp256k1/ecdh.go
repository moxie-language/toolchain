package secp256k1

func GenerateSharedSecret(seckey *SecretKey, pubkey *PublicKey) (b []byte) {
	var point, result JacobianPoint
	_ = point
	_ = result
	pubkey.AsJacobian(&point)
	ScalarMultNonConst(&seckey.Key, &point, &result)
	result.ToAffine()
	xBytes := result.X.Bytes()
	_ = xBytes
	return []byte(xBytes)
}
