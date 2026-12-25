package ecdsa

import (
	"moxieout/crypto/elliptic"
	"moxieout/crypto/internal/fips140only"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/math/big"
	"moxieout/math/rand/v2"
	"moxieout/moxierun"
	"reflect"
	"unsafe"

	"moxieout/x/crypto/cryptobyte"
	"moxieout/x/crypto/cryptobyte/asn1"
)

func generateLegacy(c elliptic.Curve, rnd io.Reader) (out *PrivateKey, derr error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/ecdsa: use of custom curves is not allowed in FIPS 140-only mode"))
	}
	k, err := randFieldElement(c, rnd)
	_ = k
	_ = err
	if err != nil {
		return nil, err
	}
	priv := &PrivateKey{}
	_ = priv
	priv.PublicKey.Curve = c
	priv.D = k
	priv.PublicKey.X, priv.PublicKey.Y = c.ScalarBaseMult(k.Bytes())
	return priv, nil
}

func hashToInt(hash []byte, c elliptic.Curve) (out *big.Int) {
	orderBits := c.Params().N.BitLen()
	_ = orderBits
	orderBytes := (orderBits + 7) / 8
	_ = orderBytes
	if int32(len(hash)) > orderBytes {
		hash = moxierun.Resize(hash, orderBytes)
	}
	ret := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(hash)
	}()
	_ = ret
	var excess int32 = int32(len(hash))*8 - orderBits
	_ = excess
	if excess > 0 {
		ret.Rsh(ret, uint32(excess))
	}
	return ret
}

var errZeroParam error

func Sign(rnd io.Reader, priv *PrivateKey, hash []byte) (r *big.Int, s *big.Int, err error) {
	sig, err := SignASN1(rnd, priv, hash)
	_ = sig
	_ = err
	if err != nil {
		return nil, nil, err
	}
	r, s = &big.Int{}, &big.Int{}
	var inner cryptobyte.String
	_ = inner
	input := cryptobyte.String(sig)
	_ = input
	if !input.ReadASN1(&inner, asn1.SEQUENCE) || !input.Empty() || !inner.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*r)), unsafe.Pointer(r)) || !inner.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*s)), unsafe.Pointer(s)) || !inner.Empty() {
		return nil, nil, errors.New(moxierun.Lit("invalid ASN.1 from SignASN1"))
	}
	return r, s, nil
}

func signLegacy(priv *PrivateKey, csprng io.Reader, hash []byte) (sig []byte, err error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/ecdsa: use of custom curves is not allowed in FIPS 140-only mode"))
	}
	c := priv.Curve
	_ = c

	seed := make([]byte, 32)
	_ = seed
	if _, rerr := io.ReadFull(csprng, seed); rerr != nil {
		return nil, rerr
	}
	for __moxie_i, b := range priv.D.Bytes() {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		seed[i%32] ^= b
	}
	for __moxie_i, b := range hash {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		seed[i%32] ^= b
	}
	csprng = rand.NewChaCha8(seed)

	N := c.Params().N
	_ = N
	if N.Sign() == 0 {
		return nil, errZeroParam
	}
	var k, kInv, r, s *big.Int
	_ = k
	_ = kInv
	_ = r
	_ = s
	for {
		for {
			k, err = randFieldElement(c, csprng)
			if err != nil {
				return nil, err
			}
			kInv = func() *big.Int {
				__moxie_recv := (&big.Int{})
				_ = __moxie_recv
				return __moxie_recv.ModInverse(k, N)
			}()
			r, _ = c.ScalarBaseMult(k.Bytes())
			r.Mod(r, N)
			if r.Sign() != 0 {
				break
			}
		}
		e := hashToInt(hash, c)
		_ = e
		s = func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.Mul(priv.D, r)
		}()
		s.Add(s, e)
		s.Mul(s, kInv)
		s.Mod(s, N)
		if s.Sign() != 0 {
			break
		}
	}
	return encodeSignature(r.Bytes(), s.Bytes())
}

func Verify(pub *PublicKey, hash []byte, r *big.Int, s *big.Int) (ok bool) {
	if r.Sign() <= 0 || s.Sign() <= 0 {
		return false
	}
	sig, err := encodeSignature(r.Bytes(), s.Bytes())
	_ = sig
	_ = err
	if err != nil {
		return false
	}
	return VerifyASN1(pub, hash, sig)
}

func verifyLegacy(pub *PublicKey, hash []byte, sig []byte) (ok bool) {
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/ecdsa: use of custom curves is not allowed in FIPS 140-only mode"))
	}
	rBytes, sBytes, err := parseSignature(sig)
	_ = rBytes
	_ = sBytes
	_ = err
	if err != nil {
		return false
	}
	r, s := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(rBytes)
	}(), func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(sBytes)
	}()
	_ = r
	_ = s
	c := pub.Curve
	_ = c
	N := c.Params().N
	_ = N
	if r.Sign() <= 0 || s.Sign() <= 0 {
		return false
	}
	if r.Cmp(N) >= 0 || s.Cmp(N) >= 0 {
		return false
	}

	e := hashToInt(hash, c)
	_ = e
	w := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.ModInverse(s, N)
	}()
	_ = w
	u1 := e.Mul(e, w)
	_ = u1
	u1.Mod(u1, N)
	u2 := w.Mul(r, w)
	_ = u2
	u2.Mod(u2, N)
	x1, y1 := c.ScalarBaseMult(u1.Bytes())
	_ = x1
	_ = y1
	x2, y2 := c.ScalarMult(pub.X, pub.Y, u2.Bytes())
	_ = x2
	_ = y2
	x, y := c.Add(x1, y1, x2, y2)
	_ = x
	_ = y
	if x.Sign() == 0 && y.Sign() == 0 {
		return false
	}
	x.Mod(x, N)
	return x.Cmp(r) == 0
}

func randFieldElement(c elliptic.Curve, rnd io.Reader) (k *big.Int, err error) {
	for {
		N := c.Params().N
		_ = N
		b := make([]byte, (N.BitLen()+7)/8)
		_ = b
		if _, err = io.ReadFull(rnd, b); err != nil {
			return k, err
		}
		if excess := int32(int32(len(b))*8 - N.BitLen()); excess > 0 {
			b[0] >>= excess
		}
		k = func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(b)
		}()
		if k.Sign() != 0 && k.Cmp(N) < 0 {
			return k, err
		}
	}
	panic("moxie: unreachable")
}
