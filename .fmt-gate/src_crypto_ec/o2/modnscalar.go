package btcec

import (
	"moxieout/crypto/ec/secp256k1"
)

type ModNScalar = secp256k1.ModNScalar

func NonceRFC6979(privKey []byte, hash []byte, extra []byte, version []byte, extraIterations uint32) (out *ModNScalar) {
	return secp256k1.NonceRFC6979(privKey, hash, extra, version, extraIterations)
}
