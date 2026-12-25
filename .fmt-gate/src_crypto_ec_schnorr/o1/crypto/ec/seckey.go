package btcec

import (
	"moxieout/crypto/ec/secp256k1"
)

type SecretKey = secp256k1.SecretKey

type PrivateKey = SecretKey

func SecKeyFromBytes(pk []byte) (out *SecretKey, res *PublicKey) {
	privKey := secp256k1.SecKeyFromBytes(pk)
	_ = privKey
	return privKey, privKey.PubKey()
}

func PrivKeyFromBytes(pk []byte) (out *SecretKey, res *PublicKey) {
	return SecKeyFromBytes(pk)
}

func NewSecretKey() (out *SecretKey, derr error) {
	return secp256k1.GenerateSecretKey()
}

func NewPrivateKey() (out *SecretKey, derr error) { return NewSecretKey() }

func SecKeyFromScalar(key *ModNScalar) (out *SecretKey) {
	return &SecretKey{Key: *key}
}

func PrivKeyFromScalar(key *ModNScalar) (out *SecretKey) {
	return SecKeyFromScalar(key)
}

var SecKeyBytesLen int32 = 32

var PrivKeyBytesLen int32 = SecKeyBytesLen
