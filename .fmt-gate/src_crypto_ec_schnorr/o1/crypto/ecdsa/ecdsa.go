package ecdsa

import (
	"moxieout/crypto"
	"moxieout/crypto/ecdh"
	"moxieout/crypto/elliptic"
	"moxieout/crypto/internal/fips140/ecdsa"
	"moxieout/crypto/internal/fips140/nistec"
	"moxieout/crypto/internal/fips140hash"
	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/internal/randutil"
	"moxieout/crypto/md5"
	"moxieout/crypto/sha1"
	"moxieout/crypto/sha256"
	"moxieout/crypto/sha3"
	"moxieout/crypto/sha512"
	"moxieout/crypto/subtle"
	"moxieout/errors"
	stdhash "moxieout/hash"
	"moxieout/io"
	"moxieout/math/big"
	"moxieout/moxierun"
	"reflect"
	"unsafe"

	"moxieout/x/crypto/cryptobyte"
	"moxieout/x/crypto/cryptobyte/asn1"
)

type PublicKey struct {
	elliptic.Curve
	X *big.Int
	Y *big.Int
}

func (k *PublicKey) ECDH() (out *ecdh.PublicKey, derr error) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*PublicKey).ECDH called on nil"))
	}
	c := curveToECDH(k.Curve)
	_ = c
	if c == nil {
		return nil, errors.New(moxierun.Lit("ecdsa: unsupported curve by crypto/ecdh"))
	}
	if !k.Curve.IsOnCurve(k.X, k.Y) {
		return nil, errors.New(moxierun.Lit("ecdsa: invalid public key"))
	}
	return c.NewPublicKey(elliptic.Marshal(k.Curve, k.X, k.Y))
}

func (pub PublicKey) Equal(x crypto.PublicKey) (okay bool) {
	xx, ok := x.(*PublicKey)
	_ = xx
	_ = ok
	if !ok {
		return false
	}
	return bigIntEqual(pub.X, xx.X) && bigIntEqual(pub.Y, xx.Y) && pub.Curve == xx.Curve

}

func ParseUncompressedPublicKey(curve elliptic.Curve, data []byte) (out *PublicKey, derr error) {
	if int32(len(data)) < 1 || data[0] != 4 {
		return nil, errors.New(moxierun.Lit("ecdsa: invalid uncompressed public key"))
	}
	switch curve {
	case elliptic.P224():
		return parseUncompressedPublicKey(ecdsa.P224(), curve, data)
	case elliptic.P256():
		return parseUncompressedPublicKey(ecdsa.P256(), curve, data)
	case elliptic.P384():
		return parseUncompressedPublicKey(ecdsa.P384(), curve, data)
	case elliptic.P521():
		return parseUncompressedPublicKey(ecdsa.P521(), curve, data)
	default:
		return nil, errors.New(moxierun.Lit("ecdsa: curve not supported by ParseUncompressedPublicKey"))
	}
	panic("moxie: unreachable")
}

func parseUncompressedPublicKey[P ecdsa.Point[P]](c *ecdsa.Curve[P], curve elliptic.Curve, data []byte) (out *PublicKey, derr error) {
	k, err := ecdsa.NewPublicKey(c, data)
	_ = k
	_ = err
	if err != nil {
		return nil, err
	}
	return publicKeyFromFIPS(curve, k)
}

func (pub *PublicKey) Bytes() (b []byte, derr error) {
	if pub == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*PublicKey).Bytes called on nil"))
	}
	switch pub.Curve {
	case elliptic.P224():
		return publicKeyBytes(ecdsa.P224(), pub)
	case elliptic.P256():
		return publicKeyBytes(ecdsa.P256(), pub)
	case elliptic.P384():
		return publicKeyBytes(ecdsa.P384(), pub)
	case elliptic.P521():
		return publicKeyBytes(ecdsa.P521(), pub)
	default:
		return nil, errors.New(moxierun.Lit("ecdsa: curve not supported by PublicKey.Bytes"))
	}
	panic("moxie: unreachable")
}

func publicKeyBytes[P ecdsa.Point[P]](c *ecdsa.Curve[P], pub *PublicKey) (b []byte, derr error) {
	k, err := publicKeyToFIPS(c, pub)
	_ = k
	_ = err
	if err != nil {
		return nil, err
	}
	return []byte(k.Bytes()), nil
}

type PrivateKey struct {
	PublicKey
	D *big.Int
}

func (k *PrivateKey) ECDH() (out *ecdh.PrivateKey, derr error) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*PrivateKey).ECDH called on nil"))
	}
	c := curveToECDH(k.Curve)
	_ = c
	if c == nil {
		return nil, errors.New(moxierun.Lit("ecdsa: unsupported curve by crypto/ecdh"))
	}
	size := (k.Curve.Params().N.BitLen() + 7) / 8
	_ = size
	if k.D.BitLen() > size*8 {
		return nil, errors.New(moxierun.Lit("ecdsa: invalid private key"))
	}
	return c.NewPrivateKey(k.D.FillBytes(make([]byte, size)))
}

func curveToECDH(c elliptic.Curve) (out ecdh.Curve) {
	switch c {
	case elliptic.P256():
		return ecdh.P256()
	case elliptic.P384():
		return ecdh.P384()
	case elliptic.P521():
		return ecdh.P521()
	default:
		return nil
	}
	panic("moxie: unreachable")
}

func (priv *PrivateKey) Public() (out crypto.PublicKey) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*PrivateKey).Public called on nil"))
	}
	return &priv.PublicKey
}

func (priv PrivateKey) Equal(x crypto.PrivateKey) (okay bool) {
	xx, ok := x.(*PrivateKey)
	_ = xx
	_ = ok
	if !ok {
		return false
	}
	return priv.PublicKey.Equal(&xx.PublicKey) && bigIntEqual(priv.D, xx.D)
}

func bigIntEqual(a *big.Int, b *big.Int) (ok bool) {
	return subtle.ConstantTimeCompare(a.Bytes(), b.Bytes()) == 1
}

func ParseRawPrivateKey(curve elliptic.Curve, data []byte) (out *PrivateKey, derr error) {
	switch curve {
	case elliptic.P224():
		return parseRawPrivateKey(ecdsa.P224(), nistec.NewP224Point, curve, data)
	case elliptic.P256():
		return parseRawPrivateKey(ecdsa.P256(), nistec.NewP256Point, curve, data)
	case elliptic.P384():
		return parseRawPrivateKey(ecdsa.P384(), nistec.NewP384Point, curve, data)
	case elliptic.P521():
		return parseRawPrivateKey(ecdsa.P521(), nistec.NewP521Point, curve, data)
	default:
		return nil, errors.New(moxierun.Lit("ecdsa: curve not supported by ParseRawPrivateKey"))
	}
	panic("moxie: unreachable")
}

func parseRawPrivateKey[P ecdsa.Point[P]](c *ecdsa.Curve[P], newPoint func() P, curve elliptic.Curve, data []byte) (out *PrivateKey, derr error) {
	q, err := newPoint().ScalarBaseMult(data)
	_ = q
	_ = err
	if err != nil {
		return nil, err
	}
	k, err := ecdsa.NewPrivateKey(c, data, q.Bytes())
	_ = k
	_ = err
	if err != nil {
		return nil, err
	}
	return privateKeyFromFIPS(curve, k)
}

func (priv *PrivateKey) Bytes() (b []byte, derr error) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*PrivateKey).Bytes called on nil"))
	}
	switch priv.Curve {
	case elliptic.P224():
		return privateKeyBytes(ecdsa.P224(), priv)
	case elliptic.P256():
		return privateKeyBytes(ecdsa.P256(), priv)
	case elliptic.P384():
		return privateKeyBytes(ecdsa.P384(), priv)
	case elliptic.P521():
		return privateKeyBytes(ecdsa.P521(), priv)
	default:
		return nil, errors.New(moxierun.Lit("ecdsa: curve not supported by PrivateKey.Bytes"))
	}
	panic("moxie: unreachable")
}

func privateKeyBytes[P ecdsa.Point[P]](c *ecdsa.Curve[P], priv *PrivateKey) (b []byte, derr error) {
	k, err := privateKeyToFIPS(c, priv)
	_ = k
	_ = err
	if err != nil {
		return nil, err
	}
	return []byte(k.Bytes()), nil
}

func (priv *PrivateKey) Sign(rnd io.Reader, digest []byte, opts crypto.SignerOpts) (b []byte, derr error) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*PrivateKey).Sign called on nil"))
	}
	if rnd == nil {
		return signRFC6979(priv, digest, opts)
	}
	return SignASN1(rnd, priv, digest)
}

func GenerateKey(c elliptic.Curve, rnd io.Reader) (out *PrivateKey, derr error) {
	randutil.MaybeReadByte(rnd)
	switch c.Params() {
	case elliptic.P224().Params():
		return generateFIPS(c, ecdsa.P224(), rnd)
	case elliptic.P256().Params():
		return generateFIPS(c, ecdsa.P256(), rnd)
	case elliptic.P384().Params():
		return generateFIPS(c, ecdsa.P384(), rnd)
	case elliptic.P521().Params():
		return generateFIPS(c, ecdsa.P521(), rnd)
	default:
		return generateLegacy(c, rnd)
	}
	panic("moxie: unreachable")
}

func generateFIPS[P ecdsa.Point[P]](curve elliptic.Curve, c *ecdsa.Curve[P], rnd io.Reader) (out *PrivateKey, derr error) {
	if fips140only.Enabled && !fips140only.ApprovedRandomReader(rnd) {
		return nil, errors.New(moxierun.Lit("crypto/ecdsa: only crypto/rand.Reader is allowed in FIPS 140-only mode"))
	}
	privateKey, err := ecdsa.GenerateKey(c, rnd)
	_ = privateKey
	_ = err
	if err != nil {
		return nil, err
	}
	return privateKeyFromFIPS(curve, privateKey)
}

var errNoAsm error

func SignASN1(rnd io.Reader, priv *PrivateKey, hash []byte) (buf []byte, derr error) {
	randutil.MaybeReadByte(rnd)
	switch priv.Curve.Params() {
	case elliptic.P224().Params():
		return signFIPS(ecdsa.P224(), priv, rnd, hash)
	case elliptic.P256().Params():
		return signFIPS(ecdsa.P256(), priv, rnd, hash)
	case elliptic.P384().Params():
		return signFIPS(ecdsa.P384(), priv, rnd, hash)
	case elliptic.P521().Params():
		return signFIPS(ecdsa.P521(), priv, rnd, hash)
	default:
		return signLegacy(priv, rnd, hash)
	}
	panic("moxie: unreachable")
}

func signFIPS[P ecdsa.Point[P]](c *ecdsa.Curve[P], priv *PrivateKey, rnd io.Reader, hash []byte) (b []byte, derr error) {
	if fips140only.Enabled && !fips140only.ApprovedRandomReader(rnd) {
		return nil, errors.New(moxierun.Lit("crypto/ecdsa: only crypto/rand.Reader is allowed in FIPS 140-only mode"))
	}
	k, err := privateKeyToFIPS(c, priv)
	_ = k
	_ = err
	if err != nil {
		return nil, err
	}

	sig, err := ecdsa.Sign(c, sha512.New, k, rnd, hash)
	_ = sig
	_ = err
	if err != nil {
		return nil, err
	}
	return encodeSignature(sig.R, sig.S)
}

func signRFC6979(priv *PrivateKey, hash []byte, opts crypto.SignerOpts) (b []byte, derr error) {
	if opts == nil {
		return nil, errors.New(moxierun.Lit("ecdsa: Sign called with nil opts"))
	}
	h := opts.HashFunc()
	_ = h
	if crypto.HashSize(h) != int32(len(hash)) {
		return nil, errors.New(moxierun.Lit("ecdsa: hash length does not match hash function"))
	}
	switch priv.Curve.Params() {
	case elliptic.P224().Params():
		return signFIPSDeterministic(ecdsa.P224(), h, priv, hash)
	case elliptic.P256().Params():
		return signFIPSDeterministic(ecdsa.P256(), h, priv, hash)
	case elliptic.P384().Params():
		return signFIPSDeterministic(ecdsa.P384(), h, priv, hash)
	case elliptic.P521().Params():
		return signFIPSDeterministic(ecdsa.P521(), h, priv, hash)
	default:
		return nil, errors.New(moxierun.Lit("ecdsa: curve not supported by deterministic signatures"))
	}
	panic("moxie: unreachable")
}

func signFIPSDeterministic[P ecdsa.Point[P]](c *ecdsa.Curve[P], hashFunc crypto.Hash, priv *PrivateKey, hash []byte) (b []byte, derr error) {
	k, err := privateKeyToFIPS(c, priv)
	_ = k
	_ = err
	if err != nil {
		return nil, err
	}
	hf, herr := hashConstructor(hashFunc)
	_ = hf
	_ = herr
	if herr != nil {
		return nil, herr
	}
	if fips140only.Enabled && !fips140only.ApprovedHash(fips140hash.Unwrap(hf())) {
		return nil, errors.New(moxierun.Lit("crypto/ecdsa: use of hash functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
	}
	sig, err := ecdsa.SignDeterministic(c, hf, k, hash)
	_ = sig
	_ = err
	if err != nil {
		return nil, err
	}
	return encodeSignature(sig.R, sig.S)
}

func hashConstructor(h crypto.Hash) (f func() stdhash.Hash, derr error) {
	switch h {
	case crypto.MD5:
		return md5.New, nil
	case crypto.SHA1:
		return sha1.New, nil
	case crypto.SHA224:
		return sha256.New224, nil
	case crypto.SHA256:
		return sha256.New, nil
	case crypto.SHA384:
		return sha512.New384, nil
	case crypto.SHA512:
		return sha512.New, nil
	case crypto.SHA512_224:
		return sha512.New512_224, nil
	case crypto.SHA512_256:
		return sha512.New512_256, nil
	case crypto.SHA3_224:
		return func() stdhash.Hash { return sha3.New224() }, nil
	case crypto.SHA3_256:
		return func() stdhash.Hash { return sha3.New256() }, nil
	case crypto.SHA3_384:
		return func() stdhash.Hash { return sha3.New384() }, nil
	case crypto.SHA3_512:
		return func() stdhash.Hash { return sha3.New512() }, nil
	}
	return nil, errors.New(moxierun.Lit("crypto/ecdsa: unsupported hash function"))
}

func encodeSignature(r []byte, s []byte) (b []byte, derr error) {
	var inner cryptobyte.Builder
	_ = inner
	addASN1IntBytes(&inner, r)
	addASN1IntBytes(&inner, s)
	innerBytes, ierr := inner.Bytes()
	_ = innerBytes
	_ = ierr
	if ierr != nil {
		return nil, ierr
	}
	var bld cryptobyte.Builder
	_ = bld
	addASN1TagLen(&bld, uint8(asn1.SEQUENCE), int32(int32(len(innerBytes))))
	bld.AddBytes(innerBytes)
	return bld.Bytes()
}

func addASN1TagLen(b *cryptobyte.Builder, tag uint8, n int32) {
	b.AddUint8(tag)
	if n < 0x80 {
		b.AddUint8(uint8(n))
		return
	}
	tmp := make([]byte, 4)
	_ = tmp
	i := int32(4)
	_ = i
	for n > 0 {
		i--
		tmp[i] = byte(n)
		n >>= 8
	}
	b.AddUint8(0x80 | uint8(4-i))
	b.AddBytes(moxierun.Reslice(tmp, int32(i), int32(4)))
}

func addASN1IntBytes(b *cryptobyte.Builder, bytes []byte) {
	for int32(len(bytes)) > 0 && bytes[0] == 0 {
		bytes = moxierun.Reslice(bytes, int32(1), int32(len(bytes)))
	}
	if int32(len(bytes)) == 0 {
		b.SetError(errors.New(moxierun.Lit("invalid integer")))
		return
	}
	n := int32(int32(len(bytes)))
	_ = n
	if bytes[0]&0x80 != 0 {
		addASN1TagLen(b, uint8(asn1.INTEGER), n+1)
		b.AddUint8(0)
	} else {
		addASN1TagLen(b, uint8(asn1.INTEGER), n)
	}
	b.AddBytes(bytes)
}

func VerifyASN1(pub *PublicKey, hash []byte, sig []byte) (ok bool) {
	switch pub.Curve.Params() {
	case elliptic.P224().Params():
		return verifyFIPS(ecdsa.P224(), pub, hash, sig)
	case elliptic.P256().Params():
		return verifyFIPS(ecdsa.P256(), pub, hash, sig)
	case elliptic.P384().Params():
		return verifyFIPS(ecdsa.P384(), pub, hash, sig)
	case elliptic.P521().Params():
		return verifyFIPS(ecdsa.P521(), pub, hash, sig)
	default:
		return verifyLegacy(pub, hash, sig)
	}
	panic("moxie: unreachable")
}

func verifyFIPS[P ecdsa.Point[P]](c *ecdsa.Curve[P], pub *PublicKey, hash []byte, sig []byte) (ok bool) {
	r, s, err := parseSignature(sig)
	_ = r
	_ = s
	_ = err
	if err != nil {
		return false
	}
	k, kerr := publicKeyToFIPS(c, pub)
	_ = k
	_ = kerr
	if kerr != nil {
		return false
	}
	if verr := ecdsa.Verify(c, k, hash, &ecdsa.Signature{R: r, S: s}); verr != nil {
		return false
	}
	return true
}

func parseSignature(sig []byte) (r []byte, s []byte, err error) {
	var inner cryptobyte.String
	_ = inner
	input := cryptobyte.String(sig)
	_ = input
	if !input.ReadASN1(&inner, asn1.SEQUENCE) || !input.Empty() || !inner.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(r)), unsafe.Pointer(&r)) || !inner.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(s)), unsafe.Pointer(&s)) || !inner.Empty() {
		return nil, nil, errors.New(moxierun.Lit("invalid ASN.1"))
	}
	return []byte(r), []byte(s), nil
}

func publicKeyFromFIPS(curve elliptic.Curve, pub *ecdsa.PublicKey) (out *PublicKey, derr error) {
	x, y, err := pointToAffine(curve, pub.Bytes())
	_ = x
	_ = y
	_ = err
	if err != nil {
		return nil, err
	}
	return &PublicKey{Curve: curve, X: x, Y: y}, nil
}

func privateKeyFromFIPS(curve elliptic.Curve, priv *ecdsa.PrivateKey) (out *PrivateKey, derr error) {
	pub, err := publicKeyFromFIPS(curve, priv.PublicKey())
	_ = pub
	_ = err
	if err != nil {
		return nil, err
	}
	return &PrivateKey{PublicKey: *pub, D: func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(priv.Bytes())
	}()}, nil
}

func publicKeyToFIPS[P ecdsa.Point[P]](c *ecdsa.Curve[P], pub *PublicKey) (out *ecdsa.PublicKey, derr error) {
	Q, err := pointFromAffine(pub.Curve, pub.X, pub.Y)
	_ = Q
	_ = err
	if err != nil {
		return nil, err
	}
	return ecdsa.NewPublicKey(c, Q)
}

func privateKeyToFIPS[P ecdsa.Point[P]](c *ecdsa.Curve[P], priv *PrivateKey) (out *ecdsa.PrivateKey, derr error) {
	Q, err := pointFromAffine(priv.Curve, priv.X, priv.Y)
	_ = Q
	_ = err
	if err != nil {
		return nil, err
	}
	return ecdsa.NewPrivateKey(c, priv.D.Bytes(), Q)
}

func leftPadBytesEqual(a []byte, b []byte) (ok bool) {
	if int32(len(a)) < int32(len(b)) {
		a, b = b, a
	}
	if int32(len(a)) > int32(len(b)) {
		x := make([]byte, 0, 66)
		_ = x
		x = moxierun.Push(x, make([]byte, int32(len(a))-int32(len(b)))...)
		x = moxierun.Push(x, b...)
		b = x
	}
	return subtle.ConstantTimeCompare(a, b) == 1
}

func pointFromAffine(curve elliptic.Curve, x *big.Int, y *big.Int) (b []byte, derr error) {
	bitSize := curve.Params().BitSize
	_ = bitSize

	if x.Sign() < 0 || y.Sign() < 0 {
		return nil, errors.New(moxierun.Lit("negative coordinate"))
	}
	if x.BitLen() > bitSize || y.BitLen() > bitSize {
		return nil, errors.New(moxierun.Lit("overflowing coordinate"))
	}

	byteLen := (bitSize + 7) / 8
	_ = byteLen
	buf := make([]byte, 1+2*byteLen)
	_ = buf
	buf[0] = 4
	x.FillBytesAt(buf, 1, byteLen)
	y.FillBytesAt(buf, 1+byteLen, byteLen)
	return []byte(buf), nil
}

func pointToAffine(curve elliptic.Curve, p []byte) (x *big.Int, y *big.Int, err error) {
	if int32(len(p)) == 1 && p[0] == 0 {

		return nil, nil, errors.New(moxierun.Lit("ecdsa: public key point is the infinity"))
	}
	byteLen := (curve.Params().BitSize + 7) / 8
	_ = byteLen
	x = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(moxierun.Reslice(p, int32(1), int32(1+byteLen)))
	}()
	y = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(moxierun.Reslice(p, int32(1+byteLen), int32(len(p))))
	}()
	return x, y, nil
}

func init() {
	errNoAsm = errors.New(moxierun.Lit("no assembly implementation available"))
	errZeroParam = errors.New(moxierun.Lit("zero parameter"))
}

//mxtogo:generated stringer
func (v PublicKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PrivateKey) String() string {
	return string(moxierun.Render(v))
}
