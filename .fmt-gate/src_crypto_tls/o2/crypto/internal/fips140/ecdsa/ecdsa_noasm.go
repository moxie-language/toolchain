package ecdsa

func sign[P Point[P]](c *Curve[P], priv *PrivateKey, gen nonceSource, digest []byte) (ret0 *Signature, ret1 error) {
	return signGeneric(c, priv, gen, digest)
}

func verify[P Point[P]](c *Curve[P], pub *PublicKey, digest []byte, sig *Signature) (ret0 error) {
	return verifyGeneric(c, pub, digest, sig)
}
