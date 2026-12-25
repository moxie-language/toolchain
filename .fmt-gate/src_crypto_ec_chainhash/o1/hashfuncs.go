package chainhash

import (
	"moxieout/crypto/sha256"
)

func HashB(b []byte) (buf []byte) { return []byte(sha256.Sum256(b)) }

func HashH(b []byte) (out Hash) { return hashOf(sha256.Sum256(b)) }

func DoubleHashB(b []byte) (buf []byte) {
	return []byte(sha256.Sum256(sha256.Sum256(b)))
}

func DoubleHashH(b []byte) (out Hash) {
	return hashOf(sha256.Sum256(sha256.Sum256(b)))
}
