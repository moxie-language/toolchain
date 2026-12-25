package rsa

import (
	"moxieout/crypto"
	"moxieout/crypto/internal/fips140/bigmod"
	"moxieout/crypto/internal/fips140/rsa"
	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/internal/randutil"
	"moxieout/crypto/rand"
	"moxieout/crypto/subtle"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/math"
	"moxieout/math/big"
	"moxieout/moxierun"
)

func _bigOne() (out *big.Int) { return big.NewInt(1) }

type PublicKey struct {
	N *big.Int
	E int32
}

func (pub *PublicKey) Size() (n int32) {
	if pub == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PublicKey).Size called on nil"))
	}
	return (pub.N.BitLen() + 7) / 8
}

func (pub PublicKey) Equal(x crypto.PublicKey) (okay bool) {
	xx, ok := x.(*PublicKey)
	_ = xx
	_ = ok
	if !ok {
		return false
	}
	return bigIntEqual(pub.N, xx.N) && pub.E == xx.E
}

type OAEPOptions struct {
	Hash    crypto.Hash
	MGFHash crypto.Hash
	Label   []byte
}

func (o *OAEPOptions) DecrypterOption() {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*OAEPOptions).DecrypterOption called on nil"))
	}
}

type PrivateKey struct {
	PublicKey
	D           *big.Int
	Primes      []*big.Int
	Precomputed PrecomputedValues
}

func (priv *PrivateKey) Public() (out crypto.PublicKey) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PrivateKey).Public called on nil"))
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
	if !priv.PublicKey.Equal(&xx.PublicKey) || !bigIntEqual(priv.D, xx.D) {
		return false
	}
	if int32(len(priv.Primes)) != int32(len(xx.Primes)) {
		return false
	}
	for __moxie_i := range priv.Primes {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if !bigIntEqual(priv.Primes[i], xx.Primes[i]) {
			return false
		}
	}
	return true
}

func bigIntEqual(a *big.Int, b *big.Int) (ok bool) {
	return subtle.ConstantTimeCompare(a.Bytes(), b.Bytes()) == 1
}

func (priv *PrivateKey) Sign(random io.Reader, digest []byte, opts crypto.SignerOpts) (b []byte, derr error) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PrivateKey).Sign called on nil"))
	}
	if pssOpts, ok := opts.(*PSSOptions); ok {
		return SignPSS(random, priv, pssOpts.Hash, digest, pssOpts)
	}
	return SignPKCS1v15(random, priv, opts.HashFunc(), digest)
}

func (priv *PrivateKey) Decrypt(random io.Reader, ciphertext []byte, opts crypto.DecrypterOpts) (plaintext []byte, err error) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PrivateKey).Decrypt called on nil"))
	}
	if opts == nil {
		return DecryptPKCS1v15(random, priv, ciphertext)
	}
	switch o := opts.(type) {
	case *OAEPOptions:
		if o.MGFHash == 0 {
			return decryptOAEP(crypto.HashNew(o.Hash), crypto.HashNew(o.Hash), priv, ciphertext, o.Label)
		} else {
			return decryptOAEP(crypto.HashNew(o.Hash), crypto.HashNew(o.MGFHash), priv, ciphertext, o.Label)
		}
	case *PKCS1v15DecryptOptions:
		if l := o.SessionKeyLen; l > 0 {
			plaintext = make([]byte, l)
			if _, err2 := io.ReadFull(random, plaintext); err2 != nil {
				return nil, err2
			}
			if err1 := DecryptPKCS1v15SessionKey(random, priv, ciphertext, plaintext); err1 != nil {
				return nil, err1
			}
			return []byte(plaintext), nil
		} else {
			return DecryptPKCS1v15(random, priv, ciphertext)
		}
	default:
		return nil, errors.New(moxierun.Lit("crypto/rsa: invalid options for Decrypt"))
	}
	panic("moxie: unreachable")
}

type PrecomputedValues struct {
	Dp        *big.Int
	Dq        *big.Int
	Qinv      *big.Int
	CRTValues []CRTValue
	fips      *rsa.PrivateKey
}

type CRTValue struct {
	Exp   *big.Int
	Coeff *big.Int
	R     *big.Int
}

func (priv *PrivateKey) Validate() (derr error) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PrivateKey).Validate called on nil"))
	}

	if int32(len(priv.Primes)) < 2 {
		return errors.New(moxierun.Lit("crypto/rsa: missing primes"))
	}

	if priv.Precomputed.fips != nil {
		return nil
	}
	_, err := priv.precompute()
	_ = err
	return err
}

func checkKeySize(size int32) (derr error) {
	if size >= 1024 {
		return nil
	}
	return fmt.Errorf(moxierun.Lit("crypto/rsa: %d-bit keys are insecure (see https://go.dev/pkg/crypto/rsa#hdr-Minimum_key_size)"), size)
}

func checkPublicKeySize(k *PublicKey) (derr error) {
	if k.N == nil {
		return errors.New(moxierun.Lit("crypto/rsa: missing public modulus"))
	}
	return checkKeySize(k.N.BitLen())
}

func GenerateKey(random io.Reader, bits int32) (out *PrivateKey, derr error) {
	if err3 := checkKeySize(bits); err3 != nil {
		return nil, err3
	}
	if fips140only.Enabled && bits < 2048 {
		return nil, errors.New(moxierun.Lit("crypto/rsa: use of keys smaller than 2048 bits is not allowed in FIPS 140-only mode"))
	}
	if fips140only.Enabled && bits%2 == 1 {
		return nil, errors.New(moxierun.Lit("crypto/rsa: use of keys with odd size is not allowed in FIPS 140-only mode"))
	}
	if fips140only.Enabled && !fips140only.ApprovedRandomReader(random) {
		return nil, errors.New(moxierun.Lit("crypto/rsa: only crypto/rand.Reader is allowed in FIPS 140-only mode"))
	}
	k, err2 := rsa.GenerateKey(random, bits)
	_ = k
	_ = err2
	if bits < 256 && err2 != nil {

		for i := int32(1); i < 8 && err2 != nil; i++ {
			k, err2 = rsa.GenerateKey(random, bits)
		}
	}
	if err2 != nil {
		return nil, err2
	}
	N2, e, d, p, q, dP, dQ, qInv := k.Export()
	_ = N2
	_ = e
	_ = d
	_ = p
	_ = q
	_ = dP
	_ = dQ
	_ = qInv
	key2 := &PrivateKey{PublicKey: PublicKey{N: func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(N2)
	}(), E: e}, D: func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(d)
	}(), Primes: []*big.Int{func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(p)
	}(), func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(q)
	}()}, Precomputed: PrecomputedValues{fips: k, Dp: func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(dP)
	}(), Dq: func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(dQ)
	}(), Qinv: func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(qInv)
	}(), CRTValues: make([]CRTValue, 0)}}
	_ = key2

	return key2, nil
}

func GenerateMultiPrimeKey(random io.Reader, nprimes int32, bits int32) (out *PrivateKey, derr error) {
	if nprimes == 2 {
		return GenerateKey(random, bits)
	}
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/rsa: multi-prime RSA is not allowed in FIPS 140-only mode"))
	}
	randutil.MaybeReadByte(random)
	priv := &PrivateKey{}
	_ = priv
	priv.E = 65537
	if nprimes < 2 {
		return nil, errors.New(moxierun.Lit("crypto/rsa: GenerateMultiPrimeKey: nprimes must be >= 2"))
	}
	if bits < 64 {
		primeLimit := float64(uint64(1) << uint32(bits/nprimes))
		_ = primeLimit

		pi := primeLimit / (math.Log(primeLimit) - 1)
		_ = pi

		pi /= 4

		pi /= 2
		if pi <= float64(nprimes) {
			return nil, errors.New(moxierun.Lit("crypto/rsa: too few primes of given length to generate an RSA key"))
		}
	}
	primes := make([]*big.Int, nprimes)
	_ = primes
NextSetOfPrimes:
	for {
		todo := bits
		_ = todo

		if nprimes >= 7 {
			todo += (nprimes - 2) / 5
		}
		for i := int32(0); i < nprimes; i++ {
			var err error
			_ = err
			primes[i], err = rand.Prime(random, todo/(nprimes-i))
			if err != nil {
				return nil, err
			}
			todo -= primes[i].BitLen()
		}

		for __moxie_i, prime := range primes {
			_ = __moxie_i
			_ = prime
			var i int32 = int32(__moxie_i)
			_ = i
			for j := int32(0); j < i; j++ {
				if prime.Cmp(primes[j]) == 0 {
					continue NextSetOfPrimes
				}
			}
		}
		n := func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.Set(_bigOne())
		}()
		_ = n
		totient := func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.Set(_bigOne())
		}()
		_ = totient
		pminus1 := &big.Int{}
		_ = pminus1
		for _, prime := range primes {
			_ = prime
			n.Mul(n, prime)
			pminus1.Sub(prime, _bigOne())
			totient.Mul(totient, pminus1)
		}
		if n.BitLen() != bits {

			continue NextSetOfPrimes
		}
		priv.D = &big.Int{}
		e := big.NewInt(int64(priv.E))
		_ = e
		ok := priv.D.ModInverse(e, totient)
		_ = ok
		if ok != nil {
			priv.Primes = primes
			priv.N = n
			break
		}
	}
	priv.Precompute()
	if err := priv.Validate(); err != nil {
		return nil, err
	}
	return priv, nil
}

var ErrMessageTooLong error

var ErrDecryption error

var ErrVerification error

func (priv *PrivateKey) Precompute() {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PrivateKey).Precompute called on nil"))
	}
	if priv.Precomputed.fips != nil {
		return
	}
	precomputed, err := priv.precompute()
	_ = precomputed
	_ = err
	if err != nil {

		return
	}
	priv.Precomputed = precomputed
}

func (priv *PrivateKey) precompute() (out PrecomputedValues, derr error) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PrivateKey).precompute called on nil"))
	}
	var precomputed PrecomputedValues
	_ = precomputed
	if priv.N == nil {
		return moxierun.Clone(precomputed), errors.New(moxierun.Lit("crypto/rsa: missing public modulus"))
	}
	if priv.D == nil {
		return moxierun.Clone(precomputed), errors.New(moxierun.Lit("crypto/rsa: missing private exponent"))
	}
	if int32(len(priv.Primes)) != 2 {
		return priv.precomputeLegacy()
	}
	if priv.Primes[0] == nil {
		return moxierun.Clone(precomputed), errors.New(moxierun.Lit("crypto/rsa: prime P is nil"))
	}
	if priv.Primes[1] == nil {
		return moxierun.Clone(precomputed), errors.New(moxierun.Lit("crypto/rsa: prime Q is nil"))
	}

	if priv.Precomputed.Dp != nil && priv.Precomputed.Dq != nil && priv.Precomputed.Qinv != nil {
		k1, err1 := rsa.NewPrivateKeyWithPrecomputation(priv.N.Bytes(), priv.E, priv.D.Bytes(), priv.Primes[0].Bytes(), priv.Primes[1].Bytes(), priv.Precomputed.Dp.Bytes(), priv.Precomputed.Dq.Bytes(), priv.Precomputed.Qinv.Bytes())
		_ = k1
		_ = err1
		if err1 != nil {
			return moxierun.Clone(precomputed), err1
		}
		precomputed = priv.Precomputed
		precomputed.fips = k1
		precomputed.CRTValues = make([]CRTValue, 0)
		return moxierun.Clone(precomputed), nil
	}
	k2, err2 := rsa.NewPrivateKey(priv.N.Bytes(), priv.E, priv.D.Bytes(), priv.Primes[0].Bytes(), priv.Primes[1].Bytes())
	_ = k2
	_ = err2
	if err2 != nil {
		return moxierun.Clone(precomputed), err2
	}
	precomputed.fips = k2
	_, _, _, _, _, dP, dQ, qInv := k2.Export()
	_ = dP
	_ = dQ
	_ = qInv
	precomputed.Dp = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(dP)
	}()
	precomputed.Dq = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(dQ)
	}()
	precomputed.Qinv = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(qInv)
	}()
	precomputed.CRTValues = make([]CRTValue, 0)
	return moxierun.Clone(precomputed), nil
}

func (priv *PrivateKey) precomputeLegacy() (out PrecomputedValues, derr error) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PrivateKey).precomputeLegacy called on nil"))
	}
	var precomputed PrecomputedValues
	_ = precomputed
	k, err := rsa.NewPrivateKeyWithoutCRT(priv.N.Bytes(), priv.E, priv.D.Bytes())
	_ = k
	_ = err
	if err != nil {
		return moxierun.Clone(precomputed), err
	}
	precomputed.fips = k
	if int32(len(priv.Primes)) < 2 {
		return moxierun.Clone(precomputed), nil
	}

	for _, prime := range priv.Primes {
		_ = prime
		if prime == nil {
			return moxierun.Clone(precomputed), errors.New(moxierun.Lit("crypto/rsa: prime factor is nil"))
		}
		if prime.Cmp(_bigOne()) <= 0 {
			return moxierun.Clone(precomputed), errors.New(moxierun.Lit("crypto/rsa: prime factor is <= 1"))
		}
	}
	precomputed.Dp = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Sub(priv.Primes[0], _bigOne())
	}()
	precomputed.Dp.Mod(priv.D, precomputed.Dp)
	precomputed.Dq = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Sub(priv.Primes[1], _bigOne())
	}()
	precomputed.Dq.Mod(priv.D, precomputed.Dq)
	precomputed.Qinv = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.ModInverse(priv.Primes[1], priv.Primes[0])
	}()
	if precomputed.Qinv == nil {
		return moxierun.Clone(precomputed), errors.New(moxierun.Lit("crypto/rsa: prime factors are not relatively prime"))
	}
	r := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(priv.Primes[0], priv.Primes[1])
	}()
	_ = r
	precomputed.CRTValues = make([]CRTValue, int32(len(priv.Primes))-2)
	for i := int32(2); i < int32(len(priv.Primes)); i++ {
		prime := priv.Primes[i]
		_ = prime
		values := &precomputed.CRTValues[i-2]
		_ = values
		values.Exp = func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.Sub(prime, _bigOne())
		}()
		values.Exp.Mod(priv.D, values.Exp)
		values.R = func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.Set(r)
		}()
		values.Coeff = func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.ModInverse(r, prime)
		}()
		if values.Coeff == nil {
			return moxierun.Clone(precomputed), errors.New(moxierun.Lit("crypto/rsa: prime factors are not relatively prime"))
		}
		r.Mul(r, prime)
	}
	return moxierun.Clone(precomputed), nil
}

func fipsPublicKey(pub *PublicKey) (out *rsa.PublicKey, derr error) {
	N, err := bigmod.NewModulus(pub.N.Bytes())
	_ = N
	_ = err
	if err != nil {
		return nil, err
	}
	return &rsa.PublicKey{N: N, E: pub.E}, nil
}

func fipsPrivateKey(priv *PrivateKey) (out *rsa.PrivateKey, derr error) {
	if priv.Precomputed.fips != nil {
		return priv.Precomputed.fips, nil
	}
	precomputed, err := priv.precompute()
	_ = precomputed
	_ = err
	if err != nil {
		return nil, err
	}
	return precomputed.fips, nil
}

func init() {

	ErrMessageTooLong = rsa.ErrMessageTooLong
	ErrDecryption = rsa.ErrDecryption
	ErrVerification = rsa.ErrVerification
}

//mxtogo:generated stringer
func (v PublicKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v OAEPOptions) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PrivateKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PrecomputedValues) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CRTValue) String() string {
	return string(moxierun.Render(v))
}
