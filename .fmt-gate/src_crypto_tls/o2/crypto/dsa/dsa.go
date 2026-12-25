package dsa

import (
	"moxieout/crypto"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/math/big"
	"moxieout/moxierun"

	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/internal/randutil"
)

type Parameters struct {
	P *big.Int
	Q *big.Int
	G *big.Int
}

type PublicKey struct {
	Parameters
	Y *big.Int
}

func (pub PublicKey) Equal(x crypto.PublicKey) (okay bool) {
	xx, ok := x.(*PublicKey)
	_ = xx
	_ = ok
	if !ok {
		return false
	}
	return pub.P.Cmp(xx.P) == 0 && pub.Q.Cmp(xx.Q) == 0 && pub.G.Cmp(xx.G) == 0 && pub.Y.Cmp(xx.Y) == 0
}

type PrivateKey struct {
	PublicKey
	X *big.Int
}

var ErrInvalidPublicKey error

type ParameterSizes int32

const (
	L1024N160 ParameterSizes = 0
	L2048N224                = ParameterSizes(1)
	L2048N256                = ParameterSizes(2)
	L3072N256                = ParameterSizes(3)
)

var numMRTests int32 = 64

func GenerateParameters(params *Parameters, rand io.Reader, sizes ParameterSizes) (derr error) {
	if fips140only.Enabled {
		return errors.New(moxierun.Lit("crypto/dsa: use of DSA is not allowed in FIPS 140-only mode"))
	}

	var L, N int32
	_ = L
	_ = N
	switch sizes {
	case L1024N160:
		L = 1024
		N = 160
	case L2048N224:
		L = 2048
		N = 224
	case L2048N256:
		L = 2048
		N = 256
	case L3072N256:
		L = 3072
		N = 256
	default:
		return errors.New(moxierun.Lit("crypto/dsa: invalid ParameterSizes"))
	}
	qBytes := make([]byte, N/8)
	_ = qBytes
	pBytes := make([]byte, L/8)
	_ = pBytes
	q := &big.Int{}
	_ = q
	p := &big.Int{}
	_ = p
	rem := &big.Int{}
	_ = rem
	one := &big.Int{}
	_ = one
	one.SetInt64(1)
GeneratePrimes:
	for {
		if _, err := io.ReadFull(rand, qBytes); err != nil {
			return err
		}
		qBytes[int32(len(qBytes))-1] |= 1
		qBytes[0] |= 0x80
		q.SetBytes(qBytes)
		if !q.ProbablyPrime(numMRTests) {
			continue
		}
		for i := int32(0); i < 4*L; i++ {
			if _, err := io.ReadFull(rand, pBytes); err != nil {
				return err
			}
			pBytes[int32(len(pBytes))-1] |= 1
			pBytes[0] |= 0x80
			p.SetBytes(pBytes)
			rem.Mod(p, q)
			rem.Sub(rem, one)
			p.Sub(p, rem)
			if p.BitLen() < L {
				continue
			}
			if !p.ProbablyPrime(numMRTests) {
				continue
			}
			params.P = p
			params.Q = q
			break GeneratePrimes
		}
	}
	h := &big.Int{}
	_ = h
	h.SetInt64(2)
	g := &big.Int{}
	_ = g
	pm1 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Sub(p, one)
	}()
	_ = pm1
	e := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Div(pm1, q)
	}()
	_ = e
	for {
		g.Exp(h, e, p)
		if g.Cmp(one) == 0 {
			h.Add(h, one)
			continue
		}
		params.G = g
		return nil
	}
	panic("moxie: unreachable")
}

func GenerateKey(priv *PrivateKey, rand io.Reader) (derr error) {
	if fips140only.Enabled {
		return errors.New(moxierun.Lit("crypto/dsa: use of DSA is not allowed in FIPS 140-only mode"))
	}
	if priv.P == nil || priv.Q == nil || priv.G == nil {
		return errors.New(moxierun.Lit("crypto/dsa: parameters not set up before generating key"))
	}
	x := &big.Int{}
	_ = x
	xBytes := make([]byte, priv.Q.BitLen()/8)
	_ = xBytes
	for {
		_, err := io.ReadFull(rand, xBytes)
		_ = err
		if err != nil {
			return err
		}
		x.SetBytes(xBytes)
		if x.Sign() != 0 && x.Cmp(priv.Q) < 0 {
			break
		}
	}
	priv.X = x
	priv.Y = &big.Int{}
	priv.Y.Exp(priv.G, x, priv.P)
	return nil
}

func fermatInverse(k *big.Int, P *big.Int) (out *big.Int) {
	two := big.NewInt(2)
	_ = two
	pMinus2 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Sub(P, two)
	}()
	_ = pMinus2
	return func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Exp(k, pMinus2, P)
	}()
}

func Sign(rand io.Reader, priv *PrivateKey, hash []byte) (r *big.Int, s *big.Int, err error) {
	if fips140only.Enabled {
		return nil, nil, errors.New(moxierun.Lit("crypto/dsa: use of DSA is not allowed in FIPS 140-only mode"))
	}
	randutil.MaybeReadByte(rand)

	n := priv.Q.BitLen()
	_ = n
	if priv.Q.Sign() <= 0 || priv.P.Sign() <= 0 || priv.G.Sign() <= 0 || priv.X.Sign() <= 0 || n%8 != 0 {
		err = ErrInvalidPublicKey
		return r, s, err
	}
	n >>= 3
	var attempts int32
	_ = attempts
	for attempts = 10; attempts > 0; attempts-- {
		k := &big.Int{}
		_ = k
		buf := make([]byte, n)
		_ = buf
		for {
			_, err = io.ReadFull(rand, buf)
			if err != nil {
				return r, s, err
			}
			k.SetBytes(buf)

			if k.Sign() > 0 && k.Cmp(priv.Q) < 0 {
				break
			}
		}
		kInv := fermatInverse(k, priv.Q)
		_ = kInv
		r = func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.Exp(priv.G, k, priv.P)
		}()
		r.Mod(r, priv.Q)
		if r.Sign() == 0 {
			continue
		}
		z := k.SetBytes(hash)
		_ = z
		s = func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.Mul(priv.X, r)
		}()
		s.Add(s, z)
		s.Mod(s, priv.Q)
		s.Mul(s, kInv)
		s.Mod(s, priv.Q)
		if s.Sign() != 0 {
			break
		}
	}

	if attempts == 0 {
		return nil, nil, ErrInvalidPublicKey
	}
	return r, s, err
}

func Verify(pub *PublicKey, hash []byte, r *big.Int, s *big.Int) (ok bool) {
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/dsa: use of DSA is not allowed in FIPS 140-only mode"))
	}

	if pub.P.Sign() == 0 {
		return false
	}
	if r.Sign() < 1 || r.Cmp(pub.Q) >= 0 {
		return false
	}
	if s.Sign() < 1 || s.Cmp(pub.Q) >= 0 {
		return false
	}
	w := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.ModInverse(s, pub.Q)
	}()
	_ = w
	if w == nil {
		return false
	}
	n := pub.Q.BitLen()
	_ = n
	if n%8 != 0 {
		return false
	}
	z := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(hash)
	}()
	_ = z
	u1 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(z, w)
	}()
	_ = u1
	u1.Mod(u1, pub.Q)
	u2 := w.Mul(r, w)
	_ = u2
	u2.Mod(u2, pub.Q)
	v := u1.Exp(pub.G, u1, pub.P)
	_ = v
	u2.Exp(pub.Y, u2, pub.P)
	v.Mul(v, u2)
	v.Mod(v, pub.P)
	v.Mod(v, pub.Q)
	return v.Cmp(r) == 0
}

func init() {
	ErrInvalidPublicKey = errors.New(moxierun.Lit("crypto/dsa: invalid public key"))
}

//mxtogo:generated stringer
func (v Parameters) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PublicKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PrivateKey) String() string {
	return string(moxierun.Render(v))
}
