package ed25519

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/drbg"
	"moxieout/crypto/internal/fips140/edwards25519"
	"moxieout/crypto/internal/fips140/sha512"
	"moxieout/errors"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/strconv"
)

var seedSize int32 = 32

var publicKeySize int32 = 32

var privateKeySize int32 = seedSize + publicKeySize

var signatureSize int32 = 64

var sha512Size int32 = 64

type PrivateKey struct {
	seed   []byte
	pub    []byte
	s      edwards25519.Scalar
	prefix []byte
}

func newPrivateKeyStorage() (out *PrivateKey) {
	return &PrivateKey{seed: make([]byte, seedSize), pub: make([]byte, publicKeySize), prefix: make([]byte, sha512Size/2)}
}

func (priv *PrivateKey) Bytes() (ret0 []byte) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*PrivateKey).Bytes called on nil"))
	}
	k := make([]byte, 0, privateKeySize)
	_ = k
	k = moxierun.Push(k, priv.seed...)
	k = moxierun.Push(k, priv.pub...)
	return []byte(k)
}

func (priv *PrivateKey) Seed() (ret0 []byte) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*PrivateKey).Seed called on nil"))
	}
	return []byte(priv.seed)
}

func (priv *PrivateKey) PublicKey() (ret0 []byte) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*PrivateKey).PublicKey called on nil"))
	}
	return []byte(priv.pub)
}

type PublicKey struct {
	a      edwards25519.Point
	aBytes []byte
}

func newPublicKeyStorage() (out *PublicKey) {
	return &PublicKey{aBytes: make([]byte, publicKeySize)}
}

func (pub *PublicKey) Bytes() (ret0 []byte) {
	if pub == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*PublicKey).Bytes called on nil"))
	}
	return []byte(pub.aBytes)
}

func GenerateKey() (ret0 *PrivateKey, ret1 error) {
	priv := newPrivateKeyStorage()
	_ = priv
	return generateKey(priv)
}

func generateKey(priv *PrivateKey) (ret0 *PrivateKey, ret1 error) {
	fips140.RecordApproved()
	drbg.Read(priv.seed)
	precomputePrivateKey(priv)
	fipsPCT(priv)
	return priv, nil
}

func NewPrivateKeyFromSeed(seed []byte) (ret0 *PrivateKey, ret1 error) {
	priv := newPrivateKeyStorage()
	_ = priv
	return newPrivateKeyFromSeed(priv, seed)
}

func newPrivateKeyFromSeed(priv *PrivateKey, seed []byte) (ret0 *PrivateKey, ret1 error) {
	fips140.RecordApproved()
	if l := int32(int32(len(seed))); l != seedSize {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad seed length: "), []byte(strconv.Itoa(l))))
	}
	copy(priv.seed, seed)
	precomputePrivateKey(priv)
	return priv, nil
}

func precomputePrivateKey(priv *PrivateKey) {
	hs := sha512.New()
	_ = hs
	hs.Write(priv.seed)
	h := hs.Sum(make([]byte, 0, sha512Size))
	_ = h
	s, err := priv.s.SetBytesWithClamping(moxierun.Reslice(h, int32(0), int32(32)))
	_ = s
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("ed25519: internal error: setting scalar failed"))
	}
	A := func() *edwards25519.Point {
		__moxie_recv := (&edwards25519.Point{})
		_ = __moxie_recv
		return __moxie_recv.ScalarBaseMult(s)
	}()
	_ = A
	copy(priv.pub, A.Bytes())
	mxutil.CopyFrom(priv.prefix, h, 32)
}

func NewPrivateKey(priv []byte) (ret0 *PrivateKey, ret1 error) {
	p := newPrivateKeyStorage()
	_ = p
	return newPrivateKey(p, priv)
}

func newPrivateKey(priv *PrivateKey, privBytes []byte) (ret0 *PrivateKey, ret1 error) {
	fips140.RecordApproved()
	if l := int32(int32(len(privBytes))); l != privateKeySize {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad private key length: "), []byte(strconv.Itoa(l))))
	}
	copy(priv.seed, moxierun.Reslice(privBytes, int32(0), int32(32)))
	hs := sha512.New()
	_ = hs
	hs.Write(priv.seed)
	h := hs.Sum(make([]byte, 0, sha512Size))
	_ = h
	if _, err := priv.s.SetBytesWithClamping(moxierun.Reslice(h, int32(0), int32(32))); err != nil {
		moxierun.Fatal(moxierun.Lit("ed25519: internal error: setting scalar failed"))
	}

	mxutil.CopyFrom(priv.pub, privBytes, 32)
	mxutil.CopyFrom(priv.prefix, h, 32)
	return priv, nil
}

func NewPublicKey(pub []byte) (ret0 *PublicKey, ret1 error) {
	p := newPublicKeyStorage()
	_ = p
	return newPublicKey(p, pub)
}

func newPublicKey(pub *PublicKey, pubBytes []byte) (ret0 *PublicKey, ret1 error) {
	if l := int32(int32(len(pubBytes))); l != publicKeySize {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad public key length: "), []byte(strconv.Itoa(l))))
	}

	if _, err := pub.a.SetBytes(pubBytes); err != nil {
		return nil, errors.New(moxierun.Lit("ed25519: bad public key"))
	}
	copy(pub.aBytes, pubBytes)
	return pub, nil
}

var domPrefixPure = moxierun.Lit("")

var domPrefixPh = moxierun.Lit("SigEd25519 no Ed25519 collisions\x01")

var domPrefixCtx = moxierun.Lit("SigEd25519 no Ed25519 collisions\x00")

func Sign(priv *PrivateKey, message []byte) (ret0 []byte) {

	signature := make([]byte, signatureSize)
	_ = signature
	return []byte(sign(signature, priv, message))
}

func sign(signature []byte, priv *PrivateKey, message []byte) (ret0 []byte) {
	fipsSelfTest()
	fips140.RecordApproved()
	return []byte(signWithDom(signature, priv, message, domPrefixPure, moxierun.Lit("")))
}

func SignPH(priv *PrivateKey, message []byte, context []byte) (ret0 []byte, ret1 error) {

	signature := make([]byte, signatureSize)
	_ = signature
	return signPH(signature, priv, message, []byte(context))
}

func signPH(signature []byte, priv *PrivateKey, message []byte, context []byte) (ret0 []byte, ret1 error) {
	fipsSelfTest()
	fips140.RecordApproved()
	if l := int32(int32(len(message))); l != sha512Size {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad Ed25519ph message hash length: "), []byte(strconv.Itoa(l))))
	}
	if l := int32(int32(len(context))); l > 255 {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad Ed25519ph context length: "), []byte(strconv.Itoa(l))))
	}
	return []byte(signWithDom(signature, priv, message, domPrefixPh, []byte(context))), nil
}

func SignCtx(priv *PrivateKey, message []byte, context []byte) (ret0 []byte, ret1 error) {

	signature := make([]byte, signatureSize)
	_ = signature
	return signCtx(signature, priv, message, []byte(context))
}

func signCtx(signature []byte, priv *PrivateKey, message []byte, context []byte) (ret0 []byte, ret1 error) {
	fipsSelfTest()

	fips140.RecordNonApproved()

	if l := int32(int32(len(context))); l > 255 {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad Ed25519ctx context length: "), []byte(strconv.Itoa(l))))
	}
	return []byte(signWithDom(signature, priv, message, domPrefixCtx, []byte(context))), nil
}

func signWithDom(signature []byte, priv *PrivateKey, message []byte, domPrefix []byte, context []byte) (ret0 []byte) {
	mh := sha512.New()
	_ = mh
	if !moxierun.BytesEqual([]byte(domPrefix), domPrefixPure) {
		mh.Write([]byte(domPrefix))
		mh.Write([]byte{byte(int32(len(context)))})
		mh.Write([]byte(context))
	}
	mh.Write(priv.prefix)
	mh.Write(message)
	messageDigest := make([]byte, 0, sha512Size)
	_ = messageDigest
	messageDigest = mh.Sum(messageDigest)
	r, err := func() (*edwards25519.Scalar, error) {
		__moxie_recv := edwards25519.NewScalar()
		_ = __moxie_recv
		return __moxie_recv.SetUniformBytes(messageDigest)
	}()
	_ = r
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("ed25519: internal error: setting scalar failed"))
	}
	R := func() *edwards25519.Point {
		__moxie_recv := (&edwards25519.Point{})
		_ = __moxie_recv
		return __moxie_recv.ScalarBaseMult(r)
	}()
	_ = R
	kh := sha512.New()
	_ = kh
	if !moxierun.BytesEqual([]byte(domPrefix), domPrefixPure) {
		kh.Write([]byte(domPrefix))
		kh.Write([]byte{byte(int32(len(context)))})
		kh.Write([]byte(context))
	}
	kh.Write(R.Bytes())
	kh.Write(priv.pub)
	kh.Write(message)
	hramDigest := make([]byte, 0, sha512Size)
	_ = hramDigest
	hramDigest = kh.Sum(hramDigest)
	k, err := func() (*edwards25519.Scalar, error) {
		__moxie_recv := edwards25519.NewScalar()
		_ = __moxie_recv
		return __moxie_recv.SetUniformBytes(hramDigest)
	}()
	_ = k
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("ed25519: internal error: setting scalar failed"))
	}
	S := func() *edwards25519.Scalar {
		__moxie_recv := edwards25519.NewScalar()
		_ = __moxie_recv
		return __moxie_recv.MultiplyAdd(k, &priv.s, r)
	}()
	_ = S
	mxutil.CopyAt(signature, 0, R.Bytes())
	mxutil.CopyAt(signature, 32, S.Bytes())
	return []byte(signature)
}

func Verify(pub *PublicKey, message []byte, sig []byte) (ret0 error) {
	return verify(pub, message, sig)
}

func verify(pub *PublicKey, message []byte, sig []byte) (ret0 error) {
	fipsSelfTest()
	fips140.RecordApproved()
	return verifyWithDom(pub, message, sig, domPrefixPure, moxierun.Lit(""))
}

func VerifyPH(pub *PublicKey, message []byte, sig []byte, context []byte) (ret0 error) {
	fipsSelfTest()
	fips140.RecordApproved()
	if l := int32(int32(len(message))); l != sha512Size {
		return errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad Ed25519ph message hash length: "), []byte(strconv.Itoa(l))))
	}
	if l := int32(int32(len(context))); l > 255 {
		return errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad Ed25519ph context length: "), []byte(strconv.Itoa(l))))
	}
	return verifyWithDom(pub, message, sig, domPrefixPh, []byte(context))
}

func VerifyCtx(pub *PublicKey, message []byte, sig []byte, context []byte) (ret0 error) {
	fipsSelfTest()

	fips140.RecordNonApproved()
	if l := int32(int32(len(context))); l > 255 {
		return errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad Ed25519ctx context length: "), []byte(strconv.Itoa(l))))
	}
	return verifyWithDom(pub, message, sig, domPrefixCtx, []byte(context))
}

func verifyWithDom(pub *PublicKey, message []byte, sig []byte, domPrefix []byte, context []byte) (ret0 error) {
	if l := int32(int32(len(sig))); l != signatureSize {
		return errors.New(moxierun.Concat(moxierun.Lit("ed25519: bad signature length: "), []byte(strconv.Itoa(l))))
	}
	if sig[63]&224 != 0 {
		return errors.New(moxierun.Lit("ed25519: invalid signature"))
	}
	kh := sha512.New()
	_ = kh
	if !moxierun.BytesEqual([]byte(domPrefix), domPrefixPure) {
		kh.Write([]byte(domPrefix))
		kh.Write([]byte{byte(int32(len(context)))})
		kh.Write([]byte(context))
	}
	kh.Write(moxierun.Reslice(sig, int32(0), int32(32)))
	kh.Write(pub.aBytes)
	kh.Write(message)
	hramDigest := make([]byte, 0, sha512Size)
	_ = hramDigest
	hramDigest = kh.Sum(hramDigest)
	k, err := func() (*edwards25519.Scalar, error) {
		__moxie_recv := edwards25519.NewScalar()
		_ = __moxie_recv
		return __moxie_recv.SetUniformBytes(hramDigest)
	}()
	_ = k
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("ed25519: internal error: setting scalar failed"))
	}
	S, err := func() (*edwards25519.Scalar, error) {
		__moxie_recv := edwards25519.NewScalar()
		_ = __moxie_recv
		return __moxie_recv.SetCanonicalBytes(moxierun.Reslice(sig, int32(32), int32(len(sig))))
	}()
	_ = S
	_ = err
	if err != nil {
		return errors.New(moxierun.Lit("ed25519: invalid signature"))
	}

	minusA := func() *edwards25519.Point {
		__moxie_recv := (&edwards25519.Point{})
		_ = __moxie_recv
		return __moxie_recv.Negate(&pub.a)
	}()
	_ = minusA
	R := func() *edwards25519.Point {
		__moxie_recv := (&edwards25519.Point{})
		_ = __moxie_recv
		return __moxie_recv.VarTimeDoubleScalarBaseMult(k, minusA, S)
	}()
	_ = R
	if !bytes.Equal(moxierun.Reslice(sig, int32(0), int32(32)), R.Bytes()) {
		return errors.New(moxierun.Lit("ed25519: invalid signature"))
	}
	return nil
}

//mxtogo:generated stringer
func (v PrivateKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PublicKey) String() string {
	return string(moxierun.Render(v))
}
