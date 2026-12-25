package btcec

import (
	"moxieout/crypto/ec/secp256k1"
)

var PubKeyBytesLenCompressed int32 = 33

var pubkeyCompressed byte = 0x2

var pubkeyUncompressed byte = 0x4

var pubkeyHybrid byte = 0x6

func IsCompressedPubKey(pubKey []byte) (ok bool) {

	return int32(len(pubKey)) == PubKeyBytesLenCompressed && (pubKey[0]&^byte(0x1) == pubkeyCompressed)
}

func ParsePubKey(pubKeyStr []byte) (out *PublicKey, derr error) {
	return secp256k1.ParsePubKey(pubKeyStr)
}

type PublicKey = secp256k1.PublicKey

func NewPublicKey(x *FieldVal, y *FieldVal) (out *PublicKey) {
	return secp256k1.NewPublicKey(x, y)
}
