package rsa

import (
	"moxieout/crypto"
	"moxieout/crypto/internal/fips140/rsa"
	"moxieout/crypto/internal/fips140hash"
	"moxieout/crypto/internal/fips140only"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/io"
	"moxieout/moxierun"
)

var PSSSaltLengthAuto int32 = 0

var PSSSaltLengthEqualsHash int32 = -1

type PSSOptions struct {
	SaltLength int32
	Hash       crypto.Hash
}

func (opts *PSSOptions) HashFunc() (out crypto.Hash) {
	if opts == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PSSOptions).HashFunc called on nil"))
	}
	return opts.Hash
}

func saltLengthOf(opts *PSSOptions) (n int32) {
	if opts == nil {
		return PSSSaltLengthAuto
	}
	return opts.SaltLength
}

func SignPSS(random io.Reader, priv *PrivateKey, h crypto.Hash, digest []byte, opts *PSSOptions) (b []byte, derr error) {
	if err4 := checkPublicKeySize(&priv.PublicKey); err4 != nil {
		return nil, err4
	}
	if opts != nil && opts.Hash != 0 {
		h = opts.Hash
	}
	dh := fips140hash.Unwrap(crypto.HashNew(h))
	_ = dh
	if err3 := checkFIPS140OnlyPrivateKey(priv); err3 != nil {
		return nil, err3
	}
	if fips140only.Enabled && !fips140only.ApprovedHash(dh) {
		return nil, errors.New(moxierun.Lit("crypto/rsa: use of h functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
	}
	if fips140only.Enabled && !fips140only.ApprovedRandomReader(random) {
		return nil, errors.New(moxierun.Lit("crypto/rsa: only crypto/rand.Reader is allowed in FIPS 140-only mode"))
	}
	k, err2 := fipsPrivateKey(priv)
	_ = k
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	saltLength := saltLengthOf(opts)
	_ = saltLength
	if fips140only.Enabled && saltLength > dh.Size() {
		return nil, errors.New(moxierun.Lit("crypto/rsa: use of PSS salt longer than the h is not allowed in FIPS 140-only mode"))
	}
	switch saltLength {
	case PSSSaltLengthAuto:
		saltLength, err2 = rsa.PSSMaxSaltLength(k.PublicKey(), dh)
		if err2 != nil {
			return nil, fipsError(err2)
		}
	case PSSSaltLengthEqualsHash:
		saltLength = dh.Size()
	default:

		if saltLength <= 0 {
			return nil, errors.New(moxierun.Lit("crypto/rsa: invalid PSS salt length"))
		}
	}
	return fipsError2(rsa.SignPSS(random, k, dh, digest, saltLength))
}

func VerifyPSS(pub *PublicKey, h crypto.Hash, digest []byte, sig []byte, opts *PSSOptions) (derr error) {
	if err5 := checkPublicKeySize(pub); err5 != nil {
		return err5
	}
	dh := fips140hash.Unwrap(crypto.HashNew(h))
	_ = dh
	if err4 := checkFIPS140OnlyPublicKey(pub); err4 != nil {
		return err4
	}
	if fips140only.Enabled && !fips140only.ApprovedHash(dh) {
		return errors.New(moxierun.Lit("crypto/rsa: use of h functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
	}
	k, err3 := fipsPublicKey(pub)
	_ = k
	_ = err3
	if err3 != nil {
		return err3
	}
	saltLength := saltLengthOf(opts)
	_ = saltLength
	if fips140only.Enabled && saltLength > dh.Size() {
		return errors.New(moxierun.Lit("crypto/rsa: use of PSS salt longer than the h is not allowed in FIPS 140-only mode"))
	}
	switch saltLength {
	case PSSSaltLengthAuto:
		return fipsError(rsa.VerifyPSS(k, dh, digest, sig))
	case PSSSaltLengthEqualsHash:
		return fipsError(rsa.VerifyPSSWithSaltLength(k, dh, digest, sig, dh.Size()))
	default:
		return fipsError(rsa.VerifyPSSWithSaltLength(k, dh, digest, sig, saltLength))
	}
	panic("moxie: unreachable")
}

func EncryptOAEP(h hash.Hash, random io.Reader, pub *PublicKey, msg []byte, label []byte) (b []byte, derr error) {
	if err4 := checkPublicKeySize(pub); err4 != nil {
		return nil, err4
	}
	defer h.Reset()
	h = fips140hash.Unwrap(h)
	if err3 := checkFIPS140OnlyPublicKey(pub); err3 != nil {
		return nil, err3
	}
	if fips140only.Enabled && !fips140only.ApprovedHash(h) {
		return nil, errors.New(moxierun.Lit("crypto/rsa: use of h functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
	}
	if fips140only.Enabled && !fips140only.ApprovedRandomReader(random) {
		return nil, errors.New(moxierun.Lit("crypto/rsa: only crypto/rand.Reader is allowed in FIPS 140-only mode"))
	}
	k2, err2 := fipsPublicKey(pub)
	_ = k2
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	return fipsError2(rsa.EncryptOAEP(h, h, random, k2, msg, label))
}

func DecryptOAEP(h hash.Hash, random io.Reader, priv *PrivateKey, ciphertext []byte, label []byte) (b []byte, derr error) {
	defer h.Reset()
	return decryptOAEP(h, h, priv, ciphertext, label)
}

func decryptOAEP(h hash.Hash, mgfHash hash.Hash, priv *PrivateKey, ciphertext []byte, label []byte) (b []byte, derr error) {
	if err5 := checkPublicKeySize(&priv.PublicKey); err5 != nil {
		return nil, err5
	}
	h = fips140hash.Unwrap(h)
	mgfHash = fips140hash.Unwrap(mgfHash)
	if err4 := checkFIPS140OnlyPrivateKey(priv); err4 != nil {
		return nil, err4
	}
	if fips140only.Enabled {
		if !fips140only.ApprovedHash(h) || !fips140only.ApprovedHash(mgfHash) {
			return nil, errors.New(moxierun.Lit("crypto/rsa: use of h functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
		}
	}
	k2, err3 := fipsPrivateKey(priv)
	_ = k2
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	return fipsError2(rsa.DecryptOAEP(h, mgfHash, k2, ciphertext, label))
}

func SignPKCS1v15(random io.Reader, priv *PrivateKey, h crypto.Hash, hashed []byte) (b []byte, derr error) {
	var hashName []byte
	_ = hashName
	if h != crypto.Hash(0) {
		if int32(len(hashed)) != crypto.HashSize(h) {
			return nil, errors.New(moxierun.Lit("crypto/rsa: input must be hashed message"))
		}
		hashName = []byte(crypto.HashString(h))
	}
	if err4 := checkPublicKeySize(&priv.PublicKey); err4 != nil {
		return nil, err4
	}
	if err3 := checkFIPS140OnlyPrivateKey(priv); err3 != nil {
		return nil, err3
	}
	if fips140only.Enabled && !fips140only.ApprovedHash(fips140hash.Unwrap(crypto.HashNew(h))) {
		return nil, errors.New(moxierun.Lit("crypto/rsa: use of h functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
	}
	k, err2 := fipsPrivateKey(priv)
	_ = k
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	return fipsError2(rsa.SignPKCS1v15(k, hashName, hashed))
}

func VerifyPKCS1v15(pub *PublicKey, h crypto.Hash, hashed []byte, sig []byte) (derr error) {
	var hashName []byte
	_ = hashName
	if h != crypto.Hash(0) {
		if int32(len(hashed)) != crypto.HashSize(h) {
			return errors.New(moxierun.Lit("crypto/rsa: input must be hashed message"))
		}
		hashName = []byte(crypto.HashString(h))
	}
	if err5 := checkPublicKeySize(pub); err5 != nil {
		return err5
	}
	if err4 := checkFIPS140OnlyPublicKey(pub); err4 != nil {
		return err4
	}
	if fips140only.Enabled && !fips140only.ApprovedHash(fips140hash.Unwrap(crypto.HashNew(h))) {
		return errors.New(moxierun.Lit("crypto/rsa: use of h functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
	}
	k, err3 := fipsPublicKey(pub)
	_ = k
	_ = err3
	if err3 != nil {
		return err3
	}
	return fipsError(rsa.VerifyPKCS1v15(k, hashName, hashed, sig))
}

func fipsError(err error) (derr error) {
	switch err {
	case rsa.ErrDecryption:
		return ErrDecryption
	case rsa.ErrVerification:
		return ErrVerification
	case rsa.ErrMessageTooLong:
		return ErrMessageTooLong
	}
	return err
}

func fipsError2[T any](x T, err error) (out T, derr error) {
	return moxierun.Clone(x), fipsError(err)
}

func checkFIPS140OnlyPublicKey(pub *PublicKey) (derr error) {
	if !fips140only.Enabled {
		return nil
	}
	if pub.N == nil {
		return errors.New(moxierun.Lit("crypto/rsa: public key missing N"))
	}
	if pub.N.BitLen() < 2048 {
		return errors.New(moxierun.Lit("crypto/rsa: use of keys smaller than 2048 bits is not allowed in FIPS 140-only mode"))
	}
	if pub.N.BitLen()%2 == 1 {
		return errors.New(moxierun.Lit("crypto/rsa: use of keys with odd size is not allowed in FIPS 140-only mode"))
	}
	if pub.E <= 1<<16 {
		return errors.New(moxierun.Lit("crypto/rsa: use of public exponent <= 2¹⁶ is not allowed in FIPS 140-only mode"))
	}
	if pub.E&1 == 0 {
		return errors.New(moxierun.Lit("crypto/rsa: use of even public exponent is not allowed in FIPS 140-only mode"))
	}
	return nil
}

func checkFIPS140OnlyPrivateKey(priv *PrivateKey) (derr error) {
	if !fips140only.Enabled {
		return nil
	}
	if err := checkFIPS140OnlyPublicKey(&priv.PublicKey); err != nil {
		return err
	}
	if int32(len(priv.Primes)) != 2 {
		return errors.New(moxierun.Lit("crypto/rsa: use of multi-prime keys is not allowed in FIPS 140-only mode"))
	}
	if priv.Primes[0] == nil || priv.Primes[1] == nil || priv.Primes[0].BitLen() != priv.Primes[1].BitLen() {
		return errors.New(moxierun.Lit("crypto/rsa: use of primes of different sizes is not allowed in FIPS 140-only mode"))
	}
	return nil
}

//mxtogo:generated stringer
func (v PSSOptions) String() string {
	return string(moxierun.Render(v))
}
