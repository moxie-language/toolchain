package secp256k1

import (
	"moxieout/crypto/sha256"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

var PubKeyBytesLen int32 = 32

var SignatureSize int32 = 64

func ValidateSecretKey(sk []byte) (valid bool) {
	if int32(len(sk)) != 32 {
		return
	}
	k := scalarFromBytes(sk)
	_ = k
	valid = !scalarIsZero(k) && feCmp(k, curveN()) < 0
	return
}

func ValidatePubKey(pubkey []byte) (valid bool) {
	if int32(len(pubkey)) != PubKeyBytesLen {
		return
	}
	x := feFromBytes(pubkey)
	_ = x
	if feCmp(x, feP) >= 0 {
		return
	}
	_, valid = LiftX(x)
	return
}

func VerifySchnorr(pubkey []byte, msg []byte, sig []byte) (valid bool) {
	valid = VerifySchnorrBytes(pubkey, msg, sig)
	return
}

func VerifySchnorrBytes(pubkey []byte, msg []byte, sig []byte) (valid bool) {
	if int32(len(pubkey)) != PubKeyBytesLen || int32(len(sig)) != SignatureSize {
		return
	}
	px := feFromBytes(pubkey)
	_ = px
	P, ok := LiftX(px)
	_ = P
	_ = ok
	if !ok {
		return
	}
	rx := feFromBytes(moxierun.Reslice(sig, int32(0), int32(32)))
	_ = rx
	s := scalarFromBytes(moxierun.Reslice(sig, int32(32), int32(len(sig))))
	_ = s
	if feCmp(rx, feP) >= 0 {
		return
	}
	if feCmp(s, curveN()) >= 0 {
		return
	}
	e := computeChallenge(moxierun.Reslice(sig, int32(0), int32(32)), pubkey, msg)
	_ = e
	sG := ScalarBaseMult(s)
	_ = sG
	ePPt := ScalarMult(pointFromAffine(P), e)
	_ = ePPt
	eP := ePPt.toAffine()
	_ = eP
	negEP := AffinePoint{eP.X, feNeg(eP.Y)}
	_ = negEP
	RPt := pointAdd(pointFromAffine(sG), pointFromAffine(negEP))
	_ = RPt
	R := RPt.toAffine()
	_ = R
	if feIsZero(R.X) && feIsZero(R.Y) {
		return
	}
	if !moxierun.SliceEqual(R.X, rx) {
		return
	}
	if !feIsEven(R.Y) {
		return
	}
	valid = true
	return
}

func SignSchnorr(seckey []byte, msg []byte, auxRand []byte) (sig []byte, ok bool) {
	return SignSchnorrBytes(seckey, msg, auxRand)
}

func SignSchnorrBytes(seckey []byte, msg []byte, auxRand []byte) (sig []byte, ok bool) {
	if int32(len(seckey)) != 32 || int32(len(auxRand)) != 32 {
		return sig, ok
	}
	sig = make([]byte, SignatureSize)
	sk := scalarFromBytes(seckey)
	_ = sk
	if scalarIsZero(sk) || feCmp(sk, curveN()) >= 0 {
		return []byte(sig), false
	}
	P := ScalarBaseMult(sk)
	_ = P
	d := sk
	_ = d
	if !feIsEven(P.Y) {
		d = scalarNeg(d)
	}
	pkBytes := feToBytes(P.X)
	_ = pkBytes
	t := make([]byte, 32)
	_ = t
	aux := taggedHash(moxierun.Lit("BIP0340/aux"), auxRand)
	_ = aux
	dBytes := feToBytes(d)
	_ = dBytes
	for i := int32(0); i < 32; i++ {
		t[i] = dBytes[i] ^ aux[i]
	}

	nonceInput := moxierun.ConcatN([][]byte{[]byte(t), []byte(pkBytes), []byte(msg)})
	_ = nonceInput
	kHash := taggedHash(moxierun.Lit("BIP0340/nonce"), nonceInput)
	_ = kHash
	k := scalarFromBytes(kHash)
	_ = k
	if feCmp(k, curveN()) >= 0 {
		k = scalarSub(k, curveN())
	}
	if scalarIsZero(k) {
		return []byte(sig), false
	}
	R := ScalarBaseMult(k)
	_ = R
	if !feIsEven(R.Y) {
		k = scalarNeg(k)
	}
	rxBytes := feToBytes(R.X)
	_ = rxBytes
	e := computeChallenge(rxBytes, pkBytes, msg)
	_ = e
	s := scalarAdd(k, scalarMul(e, d))
	_ = s
	sBytes := feToBytes(s)
	_ = sBytes
	mxutil.CopyAt(sig, 0, rxBytes)
	mxutil.CopyAt(sig, 32, sBytes)
	return []byte(sig), true
}

func PubKeyFromSecKey(seckey []byte) (pubkey []byte, ok bool) {
	if int32(len(seckey)) != 32 {
		return pubkey, ok
	}
	sk := scalarFromBytes(seckey)
	_ = sk
	if scalarIsZero(sk) {
		return []byte(pubkey), false
	}
	P := ScalarBaseMult(sk)
	_ = P
	return []byte(feToBytes(P.X)), true
}

func ECDH(seckey []byte, pubkey []byte) (x []byte, ok bool) {
	if int32(len(seckey)) != 32 || int32(len(pubkey)) != PubKeyBytesLen {
		return x, ok
	}
	sk := scalarFromBytes(seckey)
	_ = sk
	if scalarIsZero(sk) {
		return x, ok
	}
	px := feFromBytes(pubkey)
	_ = px
	P, err := LiftX(px)
	_ = P
	_ = err
	if !err {
		return x, ok
	}
	RPt := ScalarMult(pointFromAffine(P), sk)
	_ = RPt
	R := RPt.toAffine()
	_ = R
	if feIsZero(R.X) && feIsZero(R.Y) {
		return x, ok
	}
	x = feToBytes(R.X)
	ok = true
	return x, ok
}

func ScalarAddModN(a []byte, b []byte) (out []byte, ok bool) {
	if int32(len(a)) != 32 || int32(len(b)) != 32 {
		return out, ok
	}
	sa := scalarFromBytes(a)
	_ = sa
	sb := scalarFromBytes(b)
	_ = sb
	r := scalarAdd(sa, sb)
	_ = r
	if feCmp(r, curveN()) >= 0 {
		r = scalarSub(r, curveN())
	}
	if scalarIsZero(r) {
		return out, ok
	}
	out = feToBytes(r)
	ok = true
	return out, ok
}

func CompressedPubKey(seckey []byte) (out []byte, ok bool) {
	if int32(len(seckey)) != 32 {
		return out, ok
	}
	out = make([]byte, 33)
	sk := scalarFromBytes(seckey)
	_ = sk
	if scalarIsZero(sk) {
		return out, ok
	}
	P := ScalarBaseMult(sk)
	_ = P
	xb := feToBytes(P.X)
	_ = xb
	yb := feToBytes(P.Y)
	_ = yb
	if yb[31]&1 == 0 {
		out[0] = 0x02
	} else {
		out[0] = 0x03
	}
	mxutil.CopyAt(out, 1, xb)
	ok = true
	return out, ok
}

func taggedHash(tag []byte, msg []byte) (out []byte) {
	tagHash := sha256.Sum([]byte(tag))
	_ = tagHash
	data := moxierun.ConcatN([][]byte{[]byte(tagHash), []byte(tagHash), []byte(msg)})
	_ = data
	return []byte(sha256.Sum(data))
}

func computeChallenge(rx []byte, px []byte, msg []byte) (e Fe) {
	e = make(Fe, 4)
	input := moxierun.ConcatN([][]byte{[]byte(rx), []byte(px), []byte(msg)})
	_ = input
	hash := taggedHash(moxierun.Lit("BIP0340/challenge"), input)
	_ = hash
	e = scalarFromBytes(hash)

	if feCmp(e, curveN()) >= 0 {
		e = scalarSub(e, curveN())
	}
	return e
}
