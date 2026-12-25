package btcec

import (
	"moxieout/crypto/ec/secp256k1"
)

func GenerateSharedSecret(privkey *SecretKey, pubkey *PublicKey) (b []byte) {
	return []byte(secp256k1.GenerateSharedSecret(privkey, pubkey))
}
