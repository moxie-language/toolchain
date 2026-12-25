package rsa

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/bigmod"
	"moxieout/errors"
	"moxieout/moxierun"
)

type PublicKey struct {
	N *bigmod.Modulus
	E int32
}

func (pub *PublicKey) Size() (ret0 int32) {
	if pub == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PublicKey).Size called on nil"))
	}
	return (pub.N.BitLen() + 7) / 8
}

type PrivateKey struct {
	pub          PublicKey
	d            *bigmod.Nat
	p            *bigmod.Modulus
	q            *bigmod.Modulus
	dP           []byte
	dQ           []byte
	qInv         *bigmod.Nat
	fipsApproved bool
}

func (priv *PrivateKey) PublicKey() (ret0 *PublicKey) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PrivateKey).PublicKey called on nil"))
	}
	return &priv.pub
}

func NewPrivateKey(N []byte, e int32, d []byte, P []byte, Q []byte) (ret0 *PrivateKey, ret1 error) {
	n, err := bigmod.NewModulus(N)
	_ = n
	_ = err
	if err != nil {
		return nil, err
	}
	p, err := bigmod.NewModulus(P)
	_ = p
	_ = err
	if err != nil {
		return nil, err
	}
	q, err := bigmod.NewModulus(Q)
	_ = q
	_ = err
	if err != nil {
		return nil, err
	}
	dN, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(d, n)
	}()
	_ = dN
	_ = err
	if err != nil {
		return nil, err
	}
	return newPrivateKey(n, e, dN, p, q)
}

func newPrivateKey(n *bigmod.Modulus, e int32, d *bigmod.Nat, p *bigmod.Modulus, q *bigmod.Modulus) (ret0 *PrivateKey, ret1 error) {
	pMinusOne := func() *bigmod.Nat {
		__moxie_recv := p.Nat()
		_ = __moxie_recv
		return __moxie_recv.SubOne(p)
	}()
	_ = pMinusOne
	pMinusOneMod, err := bigmod.NewModulus(pMinusOne.Bytes(p))
	_ = pMinusOneMod
	_ = err
	if err != nil {
		return nil, err
	}
	dP := func() []byte {
		__moxie_recv := func() *bigmod.Nat {
			__moxie_recv := bigmod.NewNat()
			return __moxie_recv.Mod(d, pMinusOneMod)
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes(pMinusOneMod)
	}()
	_ = dP
	qMinusOne := func() *bigmod.Nat {
		__moxie_recv := q.Nat()
		_ = __moxie_recv
		return __moxie_recv.SubOne(q)
	}()
	_ = qMinusOne
	qMinusOneMod, err := bigmod.NewModulus(qMinusOne.Bytes(q))
	_ = qMinusOneMod
	_ = err
	if err != nil {
		return nil, err
	}
	dQ := func() []byte {
		__moxie_recv := func() *bigmod.Nat {
			__moxie_recv := bigmod.NewNat()
			return __moxie_recv.Mod(d, qMinusOneMod)
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes(qMinusOneMod)
	}()
	_ = dQ

	if func() uint32 {
		__moxie_recv := p.Nat()
		_ = __moxie_recv
		return uint32(__moxie_recv.
			IsOdd())
	}() == 0 {

		return nil, errors.New(moxierun.Lit("crypto/rsa: p is even"))
	}
	pMinusTwo := func() []byte {
		__moxie_recv := func() *bigmod.Nat {
			__moxie_recv := func() *bigmod.Nat {
				__moxie_recv := p.Nat()
				return __moxie_recv.SubOne(p)
			}()
			return __moxie_recv.SubOne(p)
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes(p)
	}()
	_ = pMinusTwo
	qInv := func() *bigmod.Nat {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.Mod(q.Nat(), p)
	}()
	_ = qInv
	qInv.Exp(qInv, pMinusTwo, p)
	pk := &PrivateKey{pub: PublicKey{N: n, E: e}, d: d, p: p, q: q, dP: dP, dQ: dQ, qInv: qInv}
	_ = pk
	if cerr := checkPrivateKey(pk); cerr != nil {
		return nil, cerr
	}
	return pk, nil
}

func NewPrivateKeyWithPrecomputation(N []byte, e int32, d []byte, P []byte, Q []byte, dP []byte, dQ []byte, qInv []byte) (ret0 *PrivateKey, ret1 error) {
	n, err := bigmod.NewModulus(N)
	_ = n
	_ = err
	if err != nil {
		return nil, err
	}
	p, err := bigmod.NewModulus(P)
	_ = p
	_ = err
	if err != nil {
		return nil, err
	}
	q, err := bigmod.NewModulus(Q)
	_ = q
	_ = err
	if err != nil {
		return nil, err
	}
	dN, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(d, n)
	}()
	_ = dN
	_ = err
	if err != nil {
		return nil, err
	}
	qInvNat, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(qInv, p)
	}()
	_ = qInvNat
	_ = err
	if err != nil {
		return nil, err
	}
	pk := &PrivateKey{pub: PublicKey{N: n, E: e}, d: dN, p: p, q: q, dP: dP, dQ: dQ, qInv: qInvNat}
	_ = pk
	if cerr := checkPrivateKey(pk); cerr != nil {
		return nil, cerr
	}
	return pk, nil
}

func NewPrivateKeyWithoutCRT(N []byte, e int32, d []byte) (ret0 *PrivateKey, ret1 error) {
	n, err := bigmod.NewModulus(N)
	_ = n
	_ = err
	if err != nil {
		return nil, err
	}
	dN, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(d, n)
	}()
	_ = dN
	_ = err
	if err != nil {
		return nil, err
	}
	pk := &PrivateKey{pub: PublicKey{N: n, E: e}, d: dN}
	_ = pk
	if cerr := checkPrivateKey(pk); cerr != nil {
		return nil, cerr
	}
	return pk, nil
}

func (priv *PrivateKey) Export() (N []byte, e int32, d []byte, P []byte, Q []byte, dP []byte, dQ []byte, qInv []byte) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PrivateKey).Export called on nil"))
	}
	N = func() []byte {
		__moxie_recv := priv.pub.N.Nat()
		_ = __moxie_recv
		return __moxie_recv.Bytes(priv.pub.N)
	}()
	e = priv.pub.E
	d = priv.d.Bytes(priv.pub.N)
	if moxierun.BytesEqual(priv.dP, nil) {
		return N, e, d, P, Q, dP, dQ, qInv
	}
	P = func() []byte {
		__moxie_recv := priv.p.Nat()
		_ = __moxie_recv
		return __moxie_recv.Bytes(priv.p)
	}()
	Q = func() []byte {
		__moxie_recv := priv.q.Nat()
		_ = __moxie_recv
		return __moxie_recv.Bytes(priv.q)
	}()
	dP = bytes.Clone(priv.dP)
	dQ = bytes.Clone(priv.dQ)
	qInv = priv.qInv.Bytes(priv.p)
	return N, e, d, P, Q, dP, dQ, qInv
}

func checkPrivateKey(priv *PrivateKey) (ret0 error) {
	priv.fipsApproved = true
	if fipsApproved, kerr := checkPublicKey(&priv.pub); kerr != nil {
		return kerr
	} else if !fipsApproved {
		priv.fipsApproved = false
	}
	if moxierun.BytesEqual(priv.dP, nil) {

		priv.fipsApproved = false
		return nil
	}
	N := priv.pub.N
	_ = N
	p := priv.p
	_ = p
	q := priv.q
	_ = q

	if p.BitLen() != q.BitLen() {
		priv.fipsApproved = false
	}

	pN := func() *bigmod.Nat {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.ExpandFor(N)
	}()
	_ = pN
	if _, serr := pN.SetBytes(func() []byte {
		__moxie_recv := p.Nat()
		_ = __moxie_recv
		return __moxie_recv.Bytes(p)
	}(), N); serr != nil {
		return errors.New(moxierun.Lit("crypto/rsa: invalid prime"))
	}
	qN := func() *bigmod.Nat {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.ExpandFor(N)
	}()
	_ = qN
	if _, qerr := qN.SetBytes(func() []byte {
		__moxie_recv := q.Nat()
		_ = __moxie_recv
		return __moxie_recv.Bytes(q)
	}(), N); qerr != nil {
		return errors.New(moxierun.Lit("crypto/rsa: invalid prime"))
	}
	if func() uint32 {
		__moxie_recv := pN.Mul(qN, N)
		_ = __moxie_recv
		return uint32(__moxie_recv.
			IsZero())
	}() != 1 {
		return errors.New(moxierun.Lit("crypto/rsa: p * q != n"))
	}

	pMinus1, err := bigmod.NewModulus(func() []byte {
		__moxie_recv := func() *bigmod.Nat {
			__moxie_recv := p.Nat()
			return __moxie_recv.SubOne(p)
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes(p)
	}())
	_ = pMinus1
	_ = err
	if err != nil {
		return errors.New(moxierun.Lit("crypto/rsa: invalid prime"))
	}
	dP, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(priv.dP, pMinus1)
	}()
	_ = dP
	_ = err
	if err != nil {
		return errors.New(moxierun.Lit("crypto/rsa: invalid CRT exponent"))
	}
	de := bigmod.NewNat()
	_ = de
	func() *bigmod.Nat {
		__moxie_recv := de.SetUint(uint32(priv.pub.E))
		_ = __moxie_recv
		return __moxie_recv.ExpandFor(pMinus1)
	}()
	de.Mul(dP, pMinus1)
	if de.IsOne() != 1 {
		return errors.New(moxierun.Lit("crypto/rsa: invalid CRT exponent"))
	}
	qMinus1, err := bigmod.NewModulus(func() []byte {
		__moxie_recv := func() *bigmod.Nat {
			__moxie_recv := q.Nat()
			return __moxie_recv.SubOne(q)
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes(q)
	}())
	_ = qMinus1
	_ = err
	if err != nil {
		return errors.New(moxierun.Lit("crypto/rsa: invalid prime"))
	}
	dQ, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(priv.dQ, qMinus1)
	}()
	_ = dQ
	_ = err
	if err != nil {
		return errors.New(moxierun.Lit("crypto/rsa: invalid CRT exponent"))
	}
	func() *bigmod.Nat {
		__moxie_recv := de.SetUint(uint32(priv.pub.E))
		_ = __moxie_recv
		return __moxie_recv.ExpandFor(qMinus1)
	}()
	de.Mul(dQ, qMinus1)
	if de.IsOne() != 1 {
		return errors.New(moxierun.Lit("crypto/rsa: invalid CRT exponent"))
	}

	qP, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetOverflowingBytes(func() []byte {
			__moxie_recv := q.Nat()
			return __moxie_recv.Bytes(q)
		}(), p)
	}()
	_ = qP
	_ = err
	if err != nil {

		qP = func() *bigmod.Nat {
			__moxie_recv := bigmod.NewNat()
			_ = __moxie_recv
			return __moxie_recv.Mod(q.Nat(), p)
		}()
	}
	if func() uint32 {
		__moxie_recv := qP.Mul(priv.qInv, p)
		_ = __moxie_recv
		return uint32(__moxie_recv.
			IsOne())
	}() != 1 {
		return errors.New(moxierun.Lit("crypto/rsa: invalid CRT coefficient"))
	}

	diff := bigmod.NewNat()
	_ = diff
	if dqP, berr := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(func() []byte {
			__moxie_recv := q.Nat()
			return __moxie_recv.Bytes(q)
		}(), p)
	}(); berr != nil {

		pQ, perr := func() (*bigmod.Nat, error) {
			__moxie_recv := bigmod.NewNat()
			_ = __moxie_recv
			return __moxie_recv.SetBytes(func() []byte {
				__moxie_recv := p.Nat()
				return __moxie_recv.Bytes(p)
			}(), q)
		}()
		_ = pQ
		_ = perr
		if perr != nil {
			return errors.New(moxierun.Lit("crypto/rsa: p == q"))
		}
		func() *bigmod.Nat {
			__moxie_recv := diff.ExpandFor(q)
			_ = __moxie_recv
			return __moxie_recv.Sub(pQ, q)
		}()
	} else {
		func() *bigmod.Nat {
			__moxie_recv := diff.ExpandFor(p)
			_ = __moxie_recv
			return __moxie_recv.Sub(dqP, p)
		}()
	}

	if diff.BitLenVarTime() <= N.BitLen()/2-100 {
		return errors.New(moxierun.Lit("crypto/rsa: |p - q| too small"))
	}

	if priv.d.BitLenVarTime() <= N.BitLen()/2 {
		return errors.New(moxierun.Lit("crypto/rsa: d too small"))
	}
	return nil
}

func checkPublicKey(pub *PublicKey) (fipsApproved bool, err error) {
	fipsApproved = true
	if pub.N == nil {
		return false, errors.New(moxierun.Lit("crypto/rsa: missing public modulus"))
	}
	if func() uint32 {
		__moxie_recv := pub.N.Nat()
		_ = __moxie_recv
		return uint32(__moxie_recv.
			IsOdd())
	}() == 0 {
		return false, errors.New(moxierun.Lit("crypto/rsa: public modulus is even"))
	}

	if pub.N.BitLen() < 2048 {
		fipsApproved = false
	}
	if pub.N.BitLen()%2 == 1 {
		fipsApproved = false
	}
	if pub.E < 2 {
		return false, errors.New(moxierun.Lit("crypto/rsa: public exponent too small or negative"))
	}

	if pub.E&1 == 0 {
		return false, errors.New(moxierun.Lit("crypto/rsa: public exponent is even"))
	}

	if pub.E <= 1<<16 {
		fipsApproved = false
	}

	if pub.E > 1<<31-1 {
		return false, errors.New(moxierun.Lit("crypto/rsa: public exponent too large"))
	}
	return fipsApproved, nil
}

func Encrypt(pub *PublicKey, plaintext []byte) (ret0 []byte, ret1 error) {
	fips140.RecordNonApproved()
	if _, err := checkPublicKey(pub); err != nil {
		return nil, err
	}
	return encrypt(pub, plaintext)
}

func encrypt(pub *PublicKey, plaintext []byte) (ret0 []byte, ret1 error) {
	m, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(plaintext, pub.N)
	}()
	_ = m
	_ = err
	if err != nil {
		return nil, err
	}
	return []byte(func() []byte {
		__moxie_recv := func() *bigmod.Nat {
			__moxie_recv := bigmod.NewNat()
			return __moxie_recv.ExpShortVarTime(m, uint32(pub.E), pub.N)
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes(pub.N)
	}()), nil
}

var ErrMessageTooLong error

var ErrDecryption error

var ErrVerification error

var withCheck = true

var noCheck = false

func DecryptWithoutCheck(priv *PrivateKey, ciphertext []byte) (ret0 []byte, ret1 error) {
	fips140.RecordNonApproved()
	return decrypt(priv, ciphertext, noCheck)
}

func DecryptWithCheck(priv *PrivateKey, ciphertext []byte) (ret0 []byte, ret1 error) {
	fips140.RecordNonApproved()
	return decrypt(priv, ciphertext, withCheck)
}

func decrypt(priv *PrivateKey, ciphertext []byte, check bool) (ret0 []byte, ret1 error) {
	if !priv.fipsApproved {
		fips140.RecordNonApproved()
	}
	var m *bigmod.Nat
	_ = m
	N, E := priv.pub.N, priv.pub.E
	_ = N
	_ = E
	c, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.SetBytes(ciphertext, N)
	}()
	_ = c
	_ = err
	if err != nil {
		return nil, ErrDecryption
	}
	if moxierun.BytesEqual(priv.dP, nil) {

		fips140.RecordNonApproved()
		m = func() *bigmod.Nat {
			__moxie_recv := bigmod.NewNat()
			_ = __moxie_recv
			return __moxie_recv.Exp(c, priv.d.Bytes(N), N)
		}()
	} else {
		P, Q := priv.p, priv.q
		_ = P
		_ = Q
		t0 := bigmod.NewNat()
		_ = t0

		m = func() *bigmod.Nat {
			__moxie_recv := bigmod.NewNat()
			_ = __moxie_recv
			return __moxie_recv.Exp(t0.Mod(c, P), priv.dP, P)
		}()

		m2 := func() *bigmod.Nat {
			__moxie_recv := bigmod.NewNat()
			_ = __moxie_recv
			return __moxie_recv.Exp(t0.Mod(c, Q), priv.dQ, Q)
		}()
		_ = m2

		m.Sub(t0.Mod(m2, P), P)

		m.Mul(priv.qInv, P)
		func() *bigmod.Nat {
			__moxie_recv := m.ExpandFor(N)
			_ = __moxie_recv
			return __moxie_recv.Mul(t0.Mod(Q.Nat(), N), N)
		}()

		m.Add(m2.ExpandFor(N), N)
	}
	if check {
		c1 := func() *bigmod.Nat {
			__moxie_recv := bigmod.NewNat()
			_ = __moxie_recv
			return __moxie_recv.ExpShortVarTime(m, uint32(E), N)
		}()
		_ = c1
		if c1.Equal(c) != 1 {
			return nil, ErrDecryption
		}
	}
	return []byte(m.Bytes(N)), nil
}

func init() {
	ErrMessageTooLong = errors.New(moxierun.Lit("crypto/rsa: message too long for RSA key size"))
	ErrDecryption = errors.New(moxierun.Lit("crypto/rsa: decryption error"))
	ErrVerification = errors.New(moxierun.Lit("crypto/rsa: verification error"))
	errDivisorTooLarge = errors.New(moxierun.Lit("divisor too large"))
}

//mxtogo:generated stringer
func (v PublicKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PrivateKey) String() string {
	return string(moxierun.Render(v))
}
