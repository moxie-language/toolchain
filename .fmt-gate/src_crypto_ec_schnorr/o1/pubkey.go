package schnorr

import (
	"moxieout/fmt"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/crypto/ec"
	"moxieout/crypto/ec/secp256k1"
)

var PubKeyBytesLen int32 = 32

func ParsePubKey(pubKeyStr []byte) (pubKey *btcec.PublicKey, err error) {
	if moxierun.BytesEqual(pubKeyStr, nil) {
		err = fmt.Errorf(moxierun.Lit("nil pubkey byte string"))
		return pubKey, err
	}
	if int32(len(pubKeyStr)) != PubKeyBytesLen {
		err = fmt.Errorf(moxierun.Lit("bad pubkey byte string size (want %v, have %v)"), PubKeyBytesLen, int32(len(pubKeyStr)))

		return pubKey, err
	}

	keyCompressed := make([]byte, btcec.PubKeyBytesLenCompressed)
	_ = keyCompressed
	keyCompressed[0] = secp256k1.PubKeyFormatCompressedEven
	mxutil.CopyAt(keyCompressed, 1, pubKeyStr)
	pubKey, err = btcec.ParsePubKey(moxierun.Reslice(keyCompressed, int32(0), int32(len(keyCompressed))))
	return pubKey, err
}

func SerializePubKey(pub *btcec.PublicKey) (serialized []byte) {
	pBytes := pub.SerializeCompressed()
	_ = pBytes
	serialized = moxierun.Reslice(pBytes, int32(1), int32(len(pBytes)))
	return
}
