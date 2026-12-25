package secp256k1

import (
	"moxieout/errors"
	"moxieout/moxierun"
)

func TestSignedRadix16() (err error) {

	nMinus1 := []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFE, 0xBA, 0xAE, 0xDC, 0xE6, 0xAF, 0x48, 0xA0, 0x3B, 0xBF, 0xD2, 0x5E, 0x8C, 0xD0, 0x36, 0x41, 0x40}
	_ = nMinus1

	k := scalarFromBytes(nMinus1)
	_ = k
	digits := scalarToSignedRadix16(k)
	_ = digits
	if digits[64] != 1 {
		err = errors.New(moxierun.Lit("scalarToSignedRadix16: expected digits[64]==1 for scalar n-1"))
		return
	}

	for i := int32(0); i < 64; i++ {
		if digits[i] < -8 || digits[i] > 7 {
			err = errors.New(moxierun.Lit("scalarToSignedRadix16: digit out of range"))
			return
		}
	}

	pubNM1, ok := PubKeyFromSecKey(nMinus1)
	_ = pubNM1
	_ = ok
	if !ok {
		err = errors.New(moxierun.Lit("PubKeyFromSecKey(n-1) failed"))
		return
	}

	one := make([]byte, 32)
	_ = one
	one[31] = 1
	pub1, ok := PubKeyFromSecKey(one)
	_ = pub1
	_ = ok
	if !ok {
		err = errors.New(moxierun.Lit("PubKeyFromSecKey(1) failed"))
		return
	}
	if !moxierun.BytesEqual(pubNM1, pub1) {
		err = errors.New(moxierun.Lit("PubKeyFromSecKey(n-1) != PubKeyFromSecKey(1): x-coordinate mismatch"))
		return
	}

	gx := feToBytes(G().X)
	_ = gx
	if !moxierun.BytesEqual(pubNM1, gx) {
		err = errors.New(moxierun.Lit("PubKeyFromSecKey(n-1) != Gx: wrong x-coordinate"))
		return
	}
	return
}
