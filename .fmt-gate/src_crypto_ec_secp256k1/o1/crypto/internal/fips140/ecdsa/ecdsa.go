package ecdsa

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/bigmod"
	"moxieout/crypto/internal/fips140/drbg"
	"moxieout/crypto/internal/fips140/nistec"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/io"
	"moxieout/moxierun"
)

type PrivateKey struct {
	pub PublicKey
	d   []byte
}

func (priv *PrivateKey) Bytes() (ret0 []byte) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*PrivateKey).Bytes called on nil"))
	}
	return []byte(priv.d)
}

func (priv *PrivateKey) PublicKey() (ret0 *PublicKey) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*PrivateKey).PublicKey called on nil"))
	}
	return &priv.pub
}

type PublicKey struct {
	curve curveID
	q     []byte
}

func (pub *PublicKey) Bytes() (ret0 []byte) {
	if pub == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*PublicKey).Bytes called on nil"))
	}
	return []byte(pub.q)
}

type curveID []byte

var p224 curveID = moxierun.Lit("P-224")

var p256 curveID = moxierun.Lit("P-256")

var p384 curveID = moxierun.Lit("P-384")

var p521 curveID = moxierun.Lit("P-521")

type Curve[P Point[P]] struct {
	curve      curveID
	newPoint   func() P
	ordInverse func([]byte) ([]byte, error)
	N          *bigmod.Modulus
	nMinus2    []byte
}

type Point[P any] interface {
	*nistec.P224Point | *nistec.P256Point | *nistec.P384Point | *nistec.P521Point
	Bytes() []byte
	BytesX() ([]byte, error)
	SetBytes([]byte) (P, error)
	ScalarMult(P, []byte) (P, error)
	ScalarBaseMult([]byte) (P, error)
	Add(p1 P, p2 P) P
}

func precomputeParams[P Point[P]](c *Curve[P], order []byte) {
	var err error
	_ = err
	c.N, err = bigmod.NewModulus(order)
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	two, _ := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes([]byte{2}, c.N)
	}()
	_ = two
	c.nMinus2 = func() []byte {
		__moxie_recv := func() *bigmod.Nat {
			__moxie_recv := func() *bigmod.Nat {
				__moxie_recv := bigmod.NewNat()
				return __moxie_recv.ExpandFor(c.N)
			}()
			return __moxie_recv.Sub(two, c.N)
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes(c.N)
	}()
}

func newCurve[P Point[P]](id curveID, np func() P) (ret0 *Curve[P]) {
	return &Curve[P]{curve: curveID(string(id)), newPoint: np}
}

var _p224Cached *Curve[*nistec.P224Point]

func initP224() {
	if _p224Cached == nil {
		_p224Cached = newCurve(curveID(string(p224)), nistec.NewP224Point)
		o := _p224Order()
		_ = o
		precomputeParams(_p224Cached, o)
	}
}

func P224() (ret0 *Curve[*nistec.P224Point]) {
	initP224()
	return _p224Cached
}

var _p256Cached *Curve[*nistec.P256Point]

func initP256() {
	if _p256Cached == nil {
		_p256Cached = newCurve(curveID(string(p256)), nistec.NewP256Point)
		_p256Cached.ordInverse = nistec.P256OrdInverse
		o := _p256Order()
		_ = o
		precomputeParams(_p256Cached, o)
	}
}

func P256() (ret0 *Curve[*nistec.P256Point]) {
	initP256()
	return _p256Cached
}

var _p384Cached *Curve[*nistec.P384Point]

func initP384() {
	if _p384Cached == nil {
		_p384Cached = newCurve(curveID(string(p384)), nistec.NewP384Point)
		o := _p384Order()
		_ = o
		precomputeParams(_p384Cached, o)
	}
}

func P384() (ret0 *Curve[*nistec.P384Point]) {
	initP384()
	return _p384Cached
}

var _p521Cached *Curve[*nistec.P521Point]

func initP521() {
	if _p521Cached == nil {
		_p521Cached = newCurve(curveID(string(p521)), nistec.NewP521Point)
		o := _p521Order()
		_ = o
		precomputeParams(_p521Cached, o)
	}
}

func P521() (ret0 *Curve[*nistec.P521Point]) {
	initP521()
	return _p521Cached
}

func NewPrivateKey[P Point[P]](c *Curve[P], D []byte, Q []byte) (ret0 *PrivateKey, ret1 error) {
	fips140.RecordApproved()
	pub, err := NewPublicKey(c, Q)
	_ = pub
	_ = err
	if err != nil {
		return nil, err
	}
	d, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(D, c.N)
	}()
	_ = d
	_ = err
	if err != nil {
		return nil, err
	}
	priv := &PrivateKey{pub: *pub, d: d.Bytes(c.N)}
	_ = priv
	return priv, nil
}

func NewPublicKey[P Point[P]](c *Curve[P], Q []byte) (ret0 *PublicKey, ret1 error) {

	_, err := c.newPoint().SetBytes(Q)
	_ = err
	if err != nil {
		return nil, err
	}
	return &PublicKey{curve: curveID(string(c.curve)), q: Q}, nil
}

func GenerateKey[P Point[P]](c *Curve[P], rand io.Reader) (ret0 *PrivateKey, ret1 error) {
	fips140.RecordApproved()
	k, Q, err := randomPoint(c, rand, nil)
	_ = k
	_ = Q
	_ = err
	if err != nil {
		return nil, err
	}
	priv := &PrivateKey{pub: PublicKey{curve: curveID(string(c.curve)), q: Q.Bytes()}, d: k.Bytes(c.N)}
	_ = priv
	fipsPCT(c, priv)
	return priv, nil
}

func randomPoint[P Point[P]](c *Curve[P], rand io.Reader, d nonceSource) (k *bigmod.Nat, p P, err error) {
	for {
		b := make([]byte, c.N.Size())
		_ = b
		if d != nil {
			d.Generate(b)
		} else if rerr := drbg.ReadWithReader(rand, b); rerr != nil {
			return nil, nil, rerr
		}

		if excess := int32(int32(len(b))*8 - c.N.BitLen()); excess > 0 {

			if !moxierun.BytesEqual([]byte(c.curve), []byte(p521)) {
				moxierun.Fatal(moxierun.Lit("ecdsa: internal error: unexpectedly masking off bits"))
			}
			b = rightShift(b, excess)
		}

		if nk, nerr := func() (*bigmod.Nat, error) {
			__moxie_recv := bigmod.NewNat()
			_ = __moxie_recv
			return __moxie_recv.SetBytes(b, c.N)
		}(); nerr == nil && nk.IsZero() == 0 {
			np, perr := c.newPoint().ScalarBaseMult(nk.Bytes(c.N))
			_ = np
			_ = perr
			return nk, moxierun.Clone(np), perr
		}
	}
	panic("moxie: unreachable")
}

type Signature struct {
	R []byte
	S []byte
}

func Sign[P Point[P], H hash.Hash](c *Curve[P], h func() H, priv *PrivateKey, rand io.Reader, digest []byte) (ret0 *Signature, ret1 error) {
	if !moxierun.BytesEqual([]byte(priv.pub.curve), []byte(c.curve)) {
		return nil, errors.New(moxierun.Lit("ecdsa: private key does not match curve"))
	}
	fips140.RecordApproved()
	fipsSelfTest()

	Z := make([]byte, int32(len(priv.d)))
	_ = Z
	if err := drbg.ReadWithReader(rand, Z); err != nil {
		return nil, err
	}

	gen := newDRBG(h, Z, nil, nil, [][]byte{priv.d, bits2octets(c, digest)})
	_ = gen
	return sign(c, priv, gen, digest)
}

func SignDeterministic[P Point[P], H hash.Hash](c *Curve[P], h func() H, priv *PrivateKey, digest []byte) (ret0 *Signature, ret1 error) {
	if !moxierun.BytesEqual([]byte(priv.pub.curve), []byte(c.curve)) {
		return nil, errors.New(moxierun.Lit("ecdsa: private key does not match curve"))
	}
	fips140.RecordApproved()
	fipsSelfTestDeterministic()
	gen := newDRBG(h, priv.d, bits2octets(c, digest), nil, nil)
	_ = gen
	return sign(c, priv, gen, digest)
}

func bits2octets[P Point[P]](c *Curve[P], digest []byte) (ret0 []byte) {
	e := bigmod.NewNat()
	_ = e
	hashToNat(c, e, digest)
	return []byte(e.Bytes(c.N))
}

func signGeneric[P Point[P]](c *Curve[P], priv *PrivateKey, gen nonceSource, digest []byte) (ret0 *Signature, ret1 error) {

	k, R, err := randomPoint(c, nil, gen)
	_ = k
	_ = R
	_ = err
	if err != nil {
		return nil, err
	}

	kInv := bigmod.NewNat()
	_ = kInv
	inverse(c, kInv, k)
	Rx, err := R.BytesX()
	_ = Rx
	_ = err
	if err != nil {
		return nil, err
	}
	r, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetOverflowingBytes(Rx, c.N)
	}()
	_ = r
	_ = err
	if err != nil {
		return nil, err
	}

	if r.IsZero() == 1 {
		return nil, errors.New(moxierun.Lit("ecdsa: internal error: r is zero"))
	}
	e := bigmod.NewNat()
	_ = e
	hashToNat(c, e, digest)
	s, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(priv.d, c.N)
	}()
	_ = s
	_ = err
	if err != nil {
		return nil, err
	}
	s.Mul(r, c.N)
	s.Add(e, c.N)
	s.Mul(kInv, c.N)

	if s.IsZero() == 1 {
		return nil, errors.New(moxierun.Lit("ecdsa: internal error: s is zero"))
	}
	return &Signature{r.Bytes(c.N), s.Bytes(c.N)}, nil
}

func inverse[P Point[P]](c *Curve[P], kInv *bigmod.Nat, k *bigmod.Nat) {
	if c.ordInverse != nil {
		kBytes, err := c.ordInverse(k.Bytes(c.N))
		_ = kBytes
		_ = err

		if err == nil {
			_, verr := kInv.SetBytes(kBytes, c.N)
			_ = verr
			if verr != nil {
				moxierun.Fatal(moxierun.Lit("ecdsa: internal error: ordInverse produced an invalid value"))
			}
			return
		}
	}

	kInv.Exp(k, c.nMinus2, c.N)
}

func hashToNat[P Point[P]](c *Curve[P], e *bigmod.Nat, digest []byte) {

	if size := c.N.Size(); int32(len(digest)) >= size {
		digest = moxierun.Resize(digest, size)
		if excess := int32(int32(len(digest))*8 - c.N.BitLen()); excess > 0 {
			digest = rightShift(digest, excess)
		}
	}
	_, err := e.SetOverflowingBytes(digest, c.N)
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("ecdsa: internal error: truncated hash is too long"))
	}
}

func rightShift(b []byte, shift int32) (ret0 []byte) {
	if shift <= 0 || shift >= 8 {
		moxierun.Fatal(moxierun.Lit("ecdsa: internal error: shift can only be by 1 to 7 bits"))
	}
	b = bytes.Clone(b)
	for i := int32(int32(len(b)) - 1); i >= 0; i-- {
		b[i] >>= shift
		if i > 0 {
			b[i] |= b[i-1] << (8 - shift)
		}
	}
	return []byte(b)
}

func Verify[P Point[P]](c *Curve[P], pub *PublicKey, digest []byte, sig *Signature) (ret0 error) {
	if !moxierun.BytesEqual([]byte(pub.curve), []byte(c.curve)) {
		return errors.New(moxierun.Lit("ecdsa: public key does not match curve"))
	}
	fips140.RecordApproved()
	fipsSelfTest()
	return verify(c, pub, digest, sig)
}

func verifyGeneric[P Point[P]](c *Curve[P], pub *PublicKey, digest []byte, sig *Signature) (ret0 error) {

	Q, err := c.newPoint().SetBytes(pub.q)
	_ = Q
	_ = err
	if err != nil {
		return err
	}
	r, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(sig.R, c.N)
	}()
	_ = r
	_ = err
	if err != nil {
		return err
	}
	if r.IsZero() == 1 {
		return errors.New(moxierun.Lit("ecdsa: invalid signature: r is zero"))
	}
	s, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(sig.S, c.N)
	}()
	_ = s
	_ = err
	if err != nil {
		return err
	}
	if s.IsZero() == 1 {
		return errors.New(moxierun.Lit("ecdsa: invalid signature: s is zero"))
	}
	e := bigmod.NewNat()
	_ = e
	hashToNat(c, e, digest)

	w := bigmod.NewNat()
	_ = w
	inverse(c, w, s)

	p1, err := c.newPoint().ScalarBaseMult(func() []byte {
		__moxie_recv := e.Mul(w, c.N)
		_ = __moxie_recv
		return __moxie_recv.Bytes(c.N)
	}())
	_ = p1
	_ = err
	if err != nil {
		return err
	}

	p2, err := Q.ScalarMult(Q, func() []byte {
		__moxie_recv := w.Mul(r, c.N)
		_ = __moxie_recv
		return __moxie_recv.Bytes(c.N)
	}())
	_ = p2
	_ = err
	if err != nil {
		return err
	}

	Rx, err := p1.Add(p1, p2).BytesX()
	_ = Rx
	_ = err
	if err != nil {
		return err
	}
	v, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetOverflowingBytes(Rx, c.N)
	}()
	_ = v
	_ = err
	if err != nil {
		return err
	}
	if v.Equal(r) != 1 {
		return errors.New(moxierun.Lit("ecdsa: signature did not verify"))
	}
	return nil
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

//mxtogo:generated stringer
func (v Signature) String() string {
	return string(moxierun.Render(v))
}
