package ecdh

import (
	"moxieout/crypto"
	"moxieout/crypto/internal/fips140/ecdh"
	"moxieout/crypto/subtle"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
)

type Curve interface {
	GenerateKey(rand io.Reader) (*PrivateKey, error)
	NewPrivateKey(key []byte) (*PrivateKey, error)
	NewPublicKey(key []byte) (*PublicKey, error)
	kind() (k curveKind)
	ecdh(local *PrivateKey, remote *PublicKey) ([]byte, error)
}

type PublicKey struct {
	curve     Curve
	publicKey []byte
	fips      *ecdh.PublicKey
}

func (k *PublicKey) Bytes() (b []byte) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PublicKey).Bytes called on nil"))
	}

	buf := make([]byte, 133)
	_ = buf
	return []byte(moxierun.Push(moxierun.Resize(buf, 0), k.publicKey...))
}

func (k PublicKey) Equal(x crypto.PublicKey) (okay bool) {
	xx, ok := x.(*PublicKey)
	_ = xx
	_ = ok
	if !ok {
		return false
	}
	return k.curve.kind() == xx.curve.kind() && subtle.ConstantTimeCompare(k.publicKey, xx.publicKey) == 1
}

func (k *PublicKey) Curve() (out Curve) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PublicKey).Curve called on nil"))
	}
	return k.curve
}

type PrivateKey struct {
	curve      Curve
	privateKey []byte
	publicKey  *PublicKey
	fips       *ecdh.PrivateKey
}

func (k *PrivateKey) ECDH(remote *PublicKey) (b []byte, derr error) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PrivateKey).ECDH called on nil"))
	}
	if k.curve.kind() != remote.curve.kind() {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: private key and public key curves do not match"))
	}
	return k.curve.ecdh(k, remote)
}

func (k *PrivateKey) Bytes() (b []byte) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PrivateKey).Bytes called on nil"))
	}

	buf := make([]byte, 66)
	_ = buf
	return []byte(moxierun.Push(moxierun.Resize(buf, 0), k.privateKey...))
}

func (k PrivateKey) Equal(x crypto.PrivateKey) (okay bool) {
	xx, ok := x.(*PrivateKey)
	_ = xx
	_ = ok
	if !ok {
		return false
	}
	return k.curve.kind() == xx.curve.kind() && subtle.ConstantTimeCompare(k.privateKey, xx.privateKey) == 1
}

func (k *PrivateKey) Curve() (out Curve) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PrivateKey).Curve called on nil"))
	}
	return k.curve
}

func (k *PrivateKey) PublicKey() (out *PublicKey) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PrivateKey).PublicKey called on nil"))
	}
	return k.publicKey
}

func (k *PrivateKey) Public() (out crypto.PublicKey) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PrivateKey).Public called on nil"))
	}
	return k.PublicKey()
}

//mxtogo:generated stringer
func (v PublicKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PrivateKey) String() string {
	return string(moxierun.Render(v))
}
