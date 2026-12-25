package ecdh

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140/ecdh"
	"moxieout/crypto/internal/fips140only"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
)

type curveID uint8

const (
	curveP256 curveID = 0
	curveP384         = curveID(1)
	curveP521         = curveID(2)
)

type curveKind uint8

const (
	kindX25519 curveKind = 0 + 1
	kindP256             = curveKind(1 + 1)
	kindP384             = curveKind(2 + 1)
	kindP521             = curveKind(3 + 1)
)

var p256Curve *nistCurve

var p384Curve *nistCurve

var p521Curve *nistCurve

func init() {
	p256Curve = &nistCurve{curveP256}
	p384Curve = &nistCurve{curveP384}
	p521Curve = &nistCurve{curveP521}
	x25519 = &x25519Curve{}
}

type nistCurve struct {
	id curveID
}

func (c *nistCurve) kind() (k curveKind) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*nistCurve).kind called on nil"))
	}
	switch c.id {
	case curveP256:
		return kindP256
	case curveP384:
		return kindP384
	case curveP521:
		return kindP521
	}
	return 0
}

func (c nistCurve) String() (s string) {
	switch c.id {
	case curveP256:
		return string(moxierun.Lit("P-256"))
	case curveP384:
		return string(moxierun.Lit("P-384"))
	case curveP521:
		return string(moxierun.Lit("P-521"))
	}
	return string(moxierun.Lit(""))
}

func (c *nistCurve) fipsGenerateKey(rand io.Reader) (out *ecdh.PrivateKey, derr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*nistCurve).fipsGenerateKey called on nil"))
	}
	switch c.id {
	case curveP256:
		return ecdh.GenerateKey(ecdh.P256(), rand)
	case curveP384:
		return ecdh.GenerateKey(ecdh.P384(), rand)
	case curveP521:
		return ecdh.GenerateKey(ecdh.P521(), rand)
	}
	return nil, errors.New(moxierun.Lit("crypto/ecdh: unknown curve"))
}

func (c *nistCurve) fipsNewPrivateKey(key []byte) (out *ecdh.PrivateKey, derr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*nistCurve).fipsNewPrivateKey called on nil"))
	}
	switch c.id {
	case curveP256:
		return ecdh.NewPrivateKey(ecdh.P256(), key)
	case curveP384:
		return ecdh.NewPrivateKey(ecdh.P384(), key)
	case curveP521:
		return ecdh.NewPrivateKey(ecdh.P521(), key)
	}
	return nil, errors.New(moxierun.Lit("crypto/ecdh: unknown curve"))
}

func (c *nistCurve) fipsNewPublicKey(key []byte) (out *ecdh.PublicKey, derr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*nistCurve).fipsNewPublicKey called on nil"))
	}
	switch c.id {
	case curveP256:
		return ecdh.NewPublicKey(ecdh.P256(), key)
	case curveP384:
		return ecdh.NewPublicKey(ecdh.P384(), key)
	case curveP521:
		return ecdh.NewPublicKey(ecdh.P521(), key)
	}
	return nil, errors.New(moxierun.Lit("crypto/ecdh: unknown curve"))
}

func (c *nistCurve) fipsECDH(priv *ecdh.PrivateKey, pub *ecdh.PublicKey) (b []byte, derr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*nistCurve).fipsECDH called on nil"))
	}
	switch c.id {
	case curveP256:
		return ecdh.ECDH(ecdh.P256(), priv, pub)
	case curveP384:
		return ecdh.ECDH(ecdh.P384(), priv, pub)
	case curveP521:
		return ecdh.ECDH(ecdh.P521(), priv, pub)
	}
	return nil, errors.New(moxierun.Lit("crypto/ecdh: unknown curve"))
}

func (c *nistCurve) GenerateKey(rand io.Reader) (out *PrivateKey, derr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*nistCurve).GenerateKey called on nil"))
	}
	if fips140only.Enabled && !fips140only.ApprovedRandomReader(rand) {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: only crypto/rand.Reader is allowed in FIPS 140-only mode"))
	}
	privateKey, kerr := c.fipsGenerateKey(rand)
	_ = privateKey
	_ = kerr
	if kerr != nil {
		return nil, kerr
	}
	priv := &PrivateKey{curve: c, privateKey: privateKey.Bytes(), fips: privateKey, publicKey: &PublicKey{curve: c, publicKey: func() []byte {
		__moxie_recv := privateKey.PublicKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}(), fips: privateKey.PublicKey()}}
	_ = priv
	return priv, nil
}

func (c *nistCurve) NewPrivateKey(key []byte) (out *PrivateKey, derr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*nistCurve).NewPrivateKey called on nil"))
	}
	fk, kerr := c.fipsNewPrivateKey(key)
	_ = fk
	_ = kerr
	if kerr != nil {
		return nil, kerr
	}
	priv := &PrivateKey{curve: c, privateKey: bytes.Clone(key), fips: fk, publicKey: &PublicKey{curve: c, publicKey: func() []byte {
		__moxie_recv := fk.PublicKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}(), fips: fk.PublicKey()}}
	_ = priv
	return priv, nil
}

func (c *nistCurve) NewPublicKey(key []byte) (out *PublicKey, derr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*nistCurve).NewPublicKey called on nil"))
	}
	if int32(len(key)) == 0 || key[0] != 4 {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: invalid public key"))
	}
	k := &PublicKey{curve: c, publicKey: bytes.Clone(key)}
	_ = k
	fk, err := c.fipsNewPublicKey(key)
	_ = fk
	_ = err
	if err != nil {
		return nil, err
	}
	k.fips = fk
	return k, nil
}

func (c *nistCurve) ecdh(local *PrivateKey, remote *PublicKey) (b []byte, derr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*nistCurve).ecdh called on nil"))
	}
	return c.fipsECDH(local.fips, remote.fips)
}

func P256() (out Curve) { return p256Curve }

func P384() (out Curve) { return p384Curve }

func P521() (out Curve) { return p521Curve }
