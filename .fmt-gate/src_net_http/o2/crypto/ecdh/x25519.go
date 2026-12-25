package ecdh

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140/edwards25519/field"
	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/internal/randutil"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
)

var x25519PublicKeySize int32 = 32

var x25519PrivateKeySize int32 = 32

var x25519SharedSecretSize int32 = 32

var x25519 Curve

func X25519() (out Curve) { return x25519 }

type x25519Curve struct {
}

func (c x25519Curve) kind() (k curveKind) { return kindX25519 }

func (c x25519Curve) String() (s string) { return string(moxierun.Lit("X25519")) }

func (c x25519Curve) GenerateKey(rand io.Reader) (out *PrivateKey, derr error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode"))
	}
	key := make([]byte, x25519PrivateKeySize)
	_ = key
	randutil.MaybeReadByte(rand)
	if _, err := io.ReadFull(rand, key); err != nil {
		return nil, err
	}
	return c.NewPrivateKey(key)
}

func (c x25519Curve) NewPrivateKey(key []byte) (out *PrivateKey, derr error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode"))
	}
	if int32(len(key)) != x25519PrivateKeySize {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: invalid private key size"))
	}
	publicKey := make([]byte, x25519PublicKeySize)
	_ = publicKey

	x25519Basepoint := make([]byte, x25519PublicKeySize)
	_ = x25519Basepoint
	x25519Basepoint[0] = 9
	x25519ScalarMult(publicKey, key, x25519Basepoint)

	return &PrivateKey{curve: c, privateKey: bytes.Clone(key), publicKey: &PublicKey{curve: c, publicKey: publicKey}}, nil
}

func (c x25519Curve) NewPublicKey(key []byte) (out *PublicKey, derr error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode"))
	}
	if int32(len(key)) != x25519PublicKeySize {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: invalid public key"))
	}
	return &PublicKey{curve: c, publicKey: bytes.Clone(key)}, nil
}

func (c x25519Curve) ecdh(local *PrivateKey, remote *PublicKey) (b []byte, derr error) {
	out := make([]byte, x25519SharedSecretSize)
	_ = out
	x25519ScalarMult(out, local.privateKey, remote.publicKey)
	if isZero(out) {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: bad X25519 remote ECDH input: low order point"))
	}
	return []byte(out), nil
}

func x25519ScalarMult(dst []byte, scalar []byte, point []byte) {
	e := make([]byte, 32)
	_ = e
	copy(e, scalar)
	e[0] &= 248
	e[31] &= 127
	e[31] |= 64
	var x1, x2, z2, x3, z3, tmp0, tmp1 field.Element
	_ = x1
	_ = x2
	_ = z2
	_ = x3
	_ = z3
	_ = tmp0
	_ = tmp1
	x1.SetBytes(point)
	x2.One()
	x3.Set(&x1)
	z3.One()
	var swap int32 = 0
	_ = swap
	for pos := int32(254); pos >= 0; pos-- {
		b := e[pos/8] >> uint32(pos&7)
		_ = b
		b &= 1
		swap ^= int32(b)
		x2.Swap(&x3, swap)
		z2.Swap(&z3, swap)
		swap = int32(b)
		tmp0.Subtract(&x3, &z3)
		tmp1.Subtract(&x2, &z2)
		x2.Add(&x2, &z2)
		z2.Add(&x3, &z3)
		z3.Multiply(&tmp0, &x2)
		z2.Multiply(&z2, &tmp1)
		tmp0.Square(&tmp1)
		tmp1.Square(&x2)
		x3.Add(&z3, &z2)
		z2.Subtract(&z3, &z2)
		x2.Multiply(&tmp1, &tmp0)
		tmp1.Subtract(&tmp1, &tmp0)
		z2.Square(&z2)
		z3.Mult32(&tmp1, 121666)
		x3.Square(&x3)
		tmp0.Add(&tmp0, &z3)
		z3.Multiply(&x1, &z2)
		z2.Multiply(&tmp1, &tmp0)
	}
	x2.Swap(&x3, swap)
	z2.Swap(&z3, swap)
	z2.Invert(&z2)
	x2.Multiply(&x2, &z2)
	copy(dst, x2.Bytes())
}

func isZero(x []byte) (ok bool) {
	var acc byte
	_ = acc
	for _, b := range x {
		_ = b
		acc |= b
	}
	return acc == 0
}
