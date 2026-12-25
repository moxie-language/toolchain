package ecdh

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/drbg"
	"moxieout/crypto/internal/fips140/nistec"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type PrivateKey struct {
	pub PublicKey
	d   []byte
}

func (priv *PrivateKey) Bytes() (ret0 []byte) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PrivateKey).Bytes called on nil"))
	}
	return []byte(priv.d)
}

func (priv *PrivateKey) PublicKey() (ret0 *PublicKey) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PrivateKey).PublicKey called on nil"))
	}
	return &priv.pub
}

type PublicKey struct {
	curve curveID
	q     []byte
}

func (pub *PublicKey) Bytes() (ret0 []byte) {
	if pub == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdh.(*PublicKey).Bytes called on nil"))
	}
	return []byte(pub.q)
}

type curveID []byte

var p224 curveID = moxierun.Lit("P-224")

var p256 curveID = moxierun.Lit("P-256")

var p384 curveID = moxierun.Lit("P-384")

var p521 curveID = moxierun.Lit("P-521")

type Curve[P Point[P]] struct {
	curve    curveID
	newPoint func() P
	N        []byte
}

type Point[P any] interface {
	*nistec.P224Point | *nistec.P256Point | *nistec.P384Point | *nistec.P521Point
	Bytes() []byte
	BytesX() ([]byte, error)
	SetBytes([]byte) (P, error)
	ScalarMult(P, []byte) (P, error)
	ScalarBaseMult([]byte) (P, error)
}

func newCurve[P Point[P]](id curveID, np func() P, order []byte) (ret0 *Curve[P]) {
	return &Curve[P]{curve: curveID(string(id)), newPoint: np, N: order}
}

func P224() (ret0 *Curve[*nistec.P224Point]) {
	o := _p224Order()
	_ = o
	return newCurve(curveID(string(p224)), nistec.NewP224Point, o)
}

func P256() (ret0 *Curve[*nistec.P256Point]) {
	o := _p256Order()
	_ = o
	return newCurve(curveID(string(p256)), nistec.NewP256Point, o)
}

func P384() (ret0 *Curve[*nistec.P384Point]) {
	o := _p384Order()
	_ = o
	return newCurve(curveID(string(p384)), nistec.NewP384Point, o)
}

func P521() (ret0 *Curve[*nistec.P521Point]) {
	o := _p521Order()
	_ = o
	return newCurve(curveID(string(p521)), nistec.NewP521Point, o)
}

func GenerateKey[P Point[P]](c *Curve[P], rand io.Reader) (ret0 *PrivateKey, ret1 error) {
	fips140.RecordApproved()

	for {
		key := make([]byte, int32(len(c.N)))
		_ = key
		if rerr := drbg.ReadWithReader(rand, key); rerr != nil {
			return nil, rerr
		}

		key[1] ^= 0x42

		if moxierun.BytesEqual([]byte(c.curve), []byte(p521)) && c.N[0]&0b1111_1110 == 0 {
			key[0] &= 0b0000_0001
		}
		privateKey, err := NewPrivateKey(c, key)
		_ = privateKey
		_ = err
		if err != nil {
			continue
		}

		var pctErr error
		_ = pctErr
		if fips140.Enabled {
			p1, perr := c.newPoint().ScalarBaseMult(privateKey.d)
			_ = p1
			_ = perr
			if perr != nil {
				pctErr = perr
			} else if !bytes.Equal(p1.Bytes(), privateKey.pub.q) {
				pctErr = errors.New(moxierun.Lit("crypto/ecdh: public key does not match private key"))
			}
		}
		fips140.PCT(moxierun.Lit("ECDH PCT"), pctErr)
		return privateKey, nil
	}
	panic("moxie: unreachable")
}

func NewPrivateKey[P Point[P]](c *Curve[P], key []byte) (ret0 *PrivateKey, ret1 error) {

	if int32(len(key)) != int32(len(c.N)) || isZero(key) || !isLess(key, c.N) {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: invalid private key"))
	}
	p, err := c.newPoint().ScalarBaseMult(key)
	_ = p
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("crypto/ecdh: internal error: nistec ScalarBaseMult failed for a fixed-size input"))
	}
	publicKey := p.Bytes()
	_ = publicKey
	if int32(len(publicKey)) == 1 {
		moxierun.Fatal(moxierun.Lit("crypto/ecdh: internal error: public key is the identity element"))
	}
	k := &PrivateKey{d: bytes.Clone(key), pub: PublicKey{curve: curveID(string(c.curve)), q: publicKey}}
	_ = k
	return k, nil
}

func NewPublicKey[P Point[P]](c *Curve[P], key []byte) (ret0 *PublicKey, ret1 error) {

	if int32(len(key)) == 0 || key[0] != 4 {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: invalid public key"))
	}

	if _, err := c.newPoint().SetBytes(key); err != nil {
		return nil, err
	}
	return &PublicKey{curve: curveID(string(c.curve)), q: bytes.Clone(key)}, nil
}

func ECDH[P Point[P]](c *Curve[P], k *PrivateKey, peer *PublicKey) (ret0 []byte, ret1 error) {
	fipsSelfTest()
	fips140.RecordApproved()
	return ecdh(c, k, peer)
}

func ecdh[P Point[P]](c *Curve[P], k *PrivateKey, peer *PublicKey) (ret0 []byte, ret1 error) {
	if !moxierun.BytesEqual([]byte(c.curve), []byte(k.pub.curve)) {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: mismatched curves"))
	}
	if !moxierun.BytesEqual([]byte(k.pub.curve), []byte(peer.curve)) {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: mismatched curves"))
	}

	if int32(len(k.pub.q)) == 1 {
		return nil, errors.New(moxierun.Lit("crypto/ecdh: public key is the identity element"))
	}

	p, err := c.newPoint().SetBytes(peer.q)
	_ = p
	_ = err
	if err != nil {
		return nil, err
	}

	if _, serr := p.ScalarMult(p, k.d); serr != nil {
		return nil, serr
	}

	return p.BytesX()
}

func isZero(x []byte) (ret0 bool) {
	var acc byte
	_ = acc
	for _, b := range x {
		_ = b
		acc |= b
	}
	return acc == 0
}

func isLess(a []byte, b []byte) (ret0 bool) {
	if int32(len(a)) != int32(len(b)) {
		moxierun.Fatal(moxierun.Lit("crypto/ecdh: internal error: mismatched isLess inputs"))
	}

	if int32(len(a)) > 72 {
		moxierun.Fatal(moxierun.Lit("crypto/ecdh: internal error: isLess input too large"))
	}
	bufA, bufB := make([]byte, 72), make([]byte, 72)
	_ = bufA
	_ = bufB
	for __moxie_i := range a {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		bufA[i], bufB[i] = a[int32(len(a))-i-1], b[int32(len(b))-i-1]
	}

	var borrow uint64
	_ = borrow
	for i := int32(0); i < int32(len(bufA)); i += 8 {
		limbA, limbB := byteorder.LEUint64At(bufA, i), byteorder.LEUint64At(bufB, i)
		_ = limbA
		_ = limbB
		_, borrow = bits.Sub64(limbA, limbB, borrow)
	}

	return borrow == 1
}

var p224OrderTbl []byte

var p256OrderTbl []byte

var p384OrderTbl []byte

var p521OrderTbl []byte

func init() {
	p224OrderTbl = []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x16, 0xa2, 0xe0, 0xb8, 0xf0, 0x3e, 0x13, 0xdd, 0x29, 0x45, 0x5c, 0x5c, 0x2a, 0x3d}
	p256OrderTbl = []byte{0xff, 0xff, 0xff, 0xff, 0x00, 0x00, 0x00, 0x00, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xbc, 0xe6, 0xfa, 0xad, 0xa7, 0x17, 0x9e, 0x84, 0xf3, 0xb9, 0xca, 0xc2, 0xfc, 0x63, 0x25, 0x51}
	p384OrderTbl = []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xc7, 0x63, 0x4d, 0x81, 0xf4, 0x37, 0x2d, 0xdf, 0x58, 0x1a, 0x0d, 0xb2, 0x48, 0xb0, 0xa7, 0x7a, 0xec, 0xec, 0x19, 0x6a, 0xcc, 0xc5, 0x29, 0x73}
	p521OrderTbl = []byte{0x01, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xfa, 0x51, 0x86, 0x87, 0x83, 0xbf, 0x2f, 0x96, 0x6b, 0x7f, 0xcc, 0x01, 0x48, 0xf7, 0x09, 0xa5, 0xd0, 0x3b, 0xb5, 0xc9, 0xb8, 0x89, 0x9c, 0x47, 0xae, 0xbb, 0x6f, 0xb7, 0x1e, 0x91, 0x38, 0x64, 0x09}
}

func _p224Order() (r []byte) { return []byte(p224OrderTbl) }

func _p256Order() (r []byte) { return []byte(p256OrderTbl) }

func _p384Order() (r []byte) { return []byte(p384OrderTbl) }

func _p521Order() (r []byte) { return []byte(p521OrderTbl) }

//mxtogo:generated stringer
func (v PrivateKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PublicKey) String() string {
	return string(moxierun.Render(v))
}
