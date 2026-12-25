package schnorr

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"unsafe"

	"moxieout/crypto/ec"
	"moxieout/crypto/ec/chainhash"
	"moxieout/crypto/ec/secp256k1"
)

var SignatureSize int32 = 64

var scalarSize int32 = 32

func _rfc6979ExtraDataV0() (data []uint8) {
	data = []uint8{0xa3, 0xeb, 0x4c, 0x18, 0x2f, 0xae, 0x7e, 0xf4,
		0xe8, 0x10, 0xc6, 0xee, 0x13, 0xb0, 0xe9, 0x26,
		0x68, 0x6d, 0x71, 0xe8, 0x7f, 0x39, 0x4f, 0x79,
		0x9c, 0x00, 0xa5, 0x21, 0x03, 0xcb, 0x4e, 0x17,
	}
	return
}

type Signature struct {
	r btcec.FieldVal
	s btcec.ModNScalar
}

func NewSignature(r *btcec.FieldVal, s *btcec.ModNScalar) (sig *Signature) {
	var sval Signature
	_ = sval
	func() *secp256k1.FieldVal {
		__moxie_recv := sval.r.Set(r)
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	sval.s.Set(s)
	sig = &sval
	return
}

func (sig *Signature) Serialize() (serialized []byte) {
	if sig == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: schnorr.(*Signature).Serialize called on nil"))
	}

	b := make([]byte, SignatureSize)
	_ = b
	sig.r.PutBytesUnchecked(unsafe.Slice(&b[0], 32))
	sig.s.PutBytesUnchecked(unsafe.Slice(&b[32], 32))
	serialized = moxierun.Reslice(b, int32(0), int32(len(b)))
	return
}

func ParseSignature(sig []byte) (parsed *Signature, err error) {
	var sigLen int32 = int32(len(sig))
	_ = sigLen
	if sigLen < SignatureSize {
		str := fmt.Sprintf(moxierun.Lit("malformed signature: too short: %d < %d"), sigLen,
			SignatureSize)
		_ = str

		err = signatureError(ErrSigTooShort, str)
		return parsed, err
	}
	if sigLen > SignatureSize {
		str := fmt.Sprintf(moxierun.Lit("malformed signature: too long: %d > %d"), sigLen,
			SignatureSize)
		_ = str

		err = signatureError(ErrSigTooLong, str)
		return parsed, err
	}

	var r btcec.FieldVal
	_ = r
	if overflow := r.SetByteSlice(moxierun.Reslice(sig, int32(0), int32(32))); overflow {
		str := moxierun.Lit("invalid signature: r >= field prime")
		_ = str
		err = signatureError(ErrSigRTooBig, str)
		return parsed, err
	}
	var s btcec.ModNScalar
	_ = s
	s.SetByteSlice(moxierun.Reslice(sig, int32(32), int32(64)))

	parsed = NewSignature(&r, &s)
	return parsed, err
}

func (sig *Signature) IsEqual(otherSig *Signature) (equal bool) {
	if sig == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: schnorr.(*Signature).IsEqual called on nil"))
	}
	equal = sig.r.Equals(&otherSig.r) && sig.s.Equals(&otherSig.s)
	return
}

func schnorrVerify(sig *Signature, hash []byte, pubKeyBytes []byte) (err error) {

	var pubKey *btcec.PublicKey
	_ = pubKey
	pubKey, err = ParsePubKey(pubKeyBytes)
	if err != nil {
		return
	}
	if !pubKey.IsOnCurve() {
		str := moxierun.Lit("pubkey point is not on curve")
		_ = str
		err = signatureError(ErrPubKeyNotOnCurve, str)
		return
	}

	rBytes := make([]byte, 32)
	_ = rBytes
	sig.r.PutBytesUnchecked(rBytes)
	pBytes := SerializePubKey(pubKey)
	_ = pBytes
	commitment := chainhash.TaggedHash(chainhash.TagBIP0340Challenge, rBytes, pBytes, hash)
	_ = commitment

	var e btcec.ModNScalar
	_ = e
	e.SetBytes([]byte(*commitment))

	e.Negate()

	var P, R, sG, eP btcec.JacobianPoint
	_ = P
	_ = R
	_ = sG
	_ = eP
	pubKey.AsJacobian(&P)
	btcec.ScalarBaseMultNonConst(&sig.s, &sG)
	btcec.ScalarMultNonConst(&e, &P, &eP)
	btcec.AddNonConst(&sG, &eP, &R)

	if (R.X.IsZero() && R.Y.IsZero()) || R.Z.IsZero() {
		str := moxierun.Lit("calculated R point is the point at infinity")
		_ = str
		err = signatureError(ErrSigRNotOnCurve, str)
		return
	}

	R.ToAffine()
	if R.Y.IsOdd() {
		str := moxierun.Lit("calculated R y-value is odd")
		_ = str
		err = signatureError(ErrSigRYIsOdd, str)
		return
	}

	if !sig.r.Equals(&R.X) {
		str := moxierun.Lit("calculated R point was not given R")
		_ = str
		err = signatureError(ErrUnequalRValues, str)
		return
	}

	return
}

func (sig *Signature) Verify(hash []byte, pubKey *btcec.PublicKey) (valid bool) {
	if sig == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: schnorr.(*Signature).Verify called on nil"))
	}
	pubkeyBytes := SerializePubKey(pubKey)
	_ = pubkeyBytes
	valid = schnorrVerify(sig, hash, pubkeyBytes) == nil
	return
}

func zeroArray(a []byte) {
	for i := int32(0); i < int32(len(a)); i++ {
		a[i] = 0x00
	}
}

func schnorrSign(privKey *btcec.ModNScalar, nonce *btcec.ModNScalar, pubKey *btcec.PublicKey,
	hash []byte, opts *signOptions) (sigResult *Signature, err error) {

	var R btcec.JacobianPoint
	_ = R
	k := *nonce
	_ = k
	btcec.ScalarBaseMultNonConst(&k, &R)

	R.ToAffine()
	if R.Y.IsOdd() {
		k.Negate()
	}

	rBytes := make([]byte, 32)
	_ = rBytes
	r := &R.X
	_ = r
	r.PutBytesUnchecked(rBytes)
	pBytes := SerializePubKey(pubKey)
	_ = pBytes
	commitment := chainhash.TaggedHash(chainhash.TagBIP0340Challenge, rBytes, pBytes, hash)
	_ = commitment

	var e btcec.ModNScalar
	_ = e
	if overflow := e.SetBytes([]byte(*commitment)); overflow != 0 {
		k.Zero()
		str := moxierun.Lit("hash of (r || P || m) too big")
		_ = str
		err = signatureError(ErrSchnorrHashValue, str)
		return sigResult, err
	}

	var sVal btcec.ModNScalar
	_ = sVal
	s := func() *secp256k1.ModNScalar {
		__moxie_recv := sVal.Mul2(&e, privKey)
		_ = __moxie_recv
		return __moxie_recv.Add(&k)
	}()
	_ = s
	k.Zero()
	sigResult = NewSignature(r, s)

	if !opts.fastSign {
		if err = schnorrVerify(sigResult, hash, pBytes); err != nil {
			return sigResult, err
		}
	}

	return sigResult, err
}

type SignOption interface {
	apply(o *signOptions)
}

type signOptionFunc func(*signOptions)

func (f *signOptionFunc) apply(o *signOptions) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: schnorr.(*signOptionFunc).apply called on nil"))
	}
	(*f)(o)
}

type signOptions struct {
	fastSign bool

	authNonce []byte
}

func defaultSignOptions() (o *signOptions) {
	o = &signOptions{}
	return
}

func FastSign() (option SignOption) {
	var sf signOptionFunc = func(o *signOptions) { o.fastSign = true }
	_ = sf
	option = &sf
	return
}

type customNonceOption struct {
	auxData []byte
}

func (o *customNonceOption) apply(sigOpts *signOptions) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: schnorr.(*customNonceOption).apply called on nil"))
	}
	sigOpts.authNonce = o.auxData
}

func CustomNonce(auxData []byte) (option SignOption) {
	if int32(len(auxData)) != 32 {
		moxierun.Fatal(moxierun.Lit("schnorr: CustomNonce needs 32 bytes of aux data"))
	}
	option = &customNonceOption{auxData: auxData}
	return
}

func Sign(privKey *btcec.SecretKey, hash []byte,
	signOpts ...SignOption) (sig *Signature, err error) {

	opts := defaultSignOptions()
	_ = opts
	for _, option := range signOpts {
		_ = option
		option.apply(opts)
	}

	var privKeyScalar btcec.ModNScalar
	_ = privKeyScalar
	privKeyScalar.Set(&privKey.Key)

	if privKeyScalar.IsZero() {
		str := moxierun.Lit("secret key is zero")
		_ = str
		err = signatureError(ErrSecretKeyIsZero, str)
		return sig, err
	}

	pub := privKey.PubKey()
	_ = pub

	pubKeyBytes := pub.SerializeCompressed()
	_ = pubKeyBytes
	if pubKeyBytes[0] == secp256k1.PubKeyFormatCompressedOdd {
		privKeyScalar.Negate()
	}

	if !moxierun.BytesEqual(opts.authNonce, nil) {

		privBytes := privKeyScalar.Bytes()
		_ = privBytes
		tp := chainhash.TaggedHash(chainhash.TagBIP0340Aux, opts.authNonce)
		_ = tp

		t := *tp
		_ = t
		for i := int32(0); i < int32(len(t)); i++ {
			t[i] ^= privBytes[i]
		}

		rand := chainhash.TaggedHash(chainhash.TagBIP0340Nonce, moxierun.Reslice(t, int32(0), int32(len(t))), moxierun.Reslice(pubKeyBytes, int32(1), int32(len(pubKeyBytes))), hash)
		_ = rand

		var kPrime btcec.ModNScalar
		_ = kPrime
		kPrime.SetBytes(moxierun.Reslice((*rand), int32(0), int32(len((*rand)))))

		if kPrime.IsZero() {
			str := fmt.Sprintf(moxierun.Lit("generated nonce is zero"))
			_ = str
			err = signatureError(ErrSchnorrHashValue, str)
			return sig, err
		}
		sig, err = schnorrSign(&privKeyScalar, &kPrime, pub, hash, opts)
		kPrime.Zero()
		if err != nil {
			return sig, err
		}
		return sig, err
	}
	privKeyBytes := make([]byte, scalarSize)
	_ = privKeyBytes
	privKeyScalar.PutBytes(privKeyBytes)
	defer zeroArray(privKeyBytes)
	for iteration := uint32(0); ; iteration++ {
		var k *secp256k1.ModNScalar
		_ = k

		extraData := _rfc6979ExtraDataV0()
		_ = extraData
		k = btcec.NonceRFC6979(moxierun.Reslice(privKeyBytes, int32(0), int32(len(privKeyBytes))), hash, moxierun.Reslice(extraData, int32(0), int32(len(extraData))), nil, iteration)

		sig, err = schnorrSign(&privKeyScalar, k, pub, hash, opts)
		k.Zero()
		if err != nil {

			continue
		}
		return sig, err
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v Signature) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v signOptionFunc) String() string {
	return string("func(*signOptions)")
}

//mxtogo:generated stringer
func (v signOptions) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v customNonceOption) String() string {
	return string(moxierun.Render(v))
}
