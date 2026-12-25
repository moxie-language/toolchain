package ed25519

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/moxierun"
)

func fipsPCT(k *PrivateKey) {
	var pctErr error
	_ = pctErr
	if fips140.Enabled {
		pctErr = pairwiseTest(k)
	}
	fips140.PCT(moxierun.Lit("Ed25519 sign and verify PCT"), pctErr)
}

func pairwiseTest(k *PrivateKey) (ret0 error) {
	msg := moxierun.Lit("PCT")
	_ = msg
	sig := Sign(k, msg)
	_ = sig

	pub, err := NewPublicKey(k.PublicKey())
	_ = pub
	_ = err
	if err != nil {
		return err
	}
	return Verify(pub, msg, sig)
}

func signWithoutSelfTest(priv *PrivateKey, message []byte) (ret0 []byte) {
	signature := make([]byte, signatureSize)
	_ = signature
	return []byte(signWithDom(signature, priv, message, domPrefixPure, moxierun.Lit("")))
}

func verifyWithoutSelfTest(pub *PublicKey, message []byte, sig []byte) (ret0 error) {
	return verifyWithDom(pub, message, sig, domPrefixPure, moxierun.Lit(""))
}

func fipsSelfTest() {
}
