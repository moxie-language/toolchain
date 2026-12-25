package x509

import (
	"moxieout/crypto/rsa"
	"moxieout/encoding/asn1"
	"moxieout/errors"
	"moxieout/math/big"
	"moxieout/moxierun"
	"reflect"
	"unsafe"
)

type pkcs1PrivateKey struct {
	Version          int32
	N                *big.Int
	E                int32
	D                *big.Int
	P                *big.Int
	Q                *big.Int
	Dp               *big.Int                  `asn1:"optional"`
	Dq               *big.Int                  `asn1:"optional"`
	Qinv             *big.Int                  `asn1:"optional"`
	AdditionalPrimes []pkcs1AdditionalRSAPrime `asn1:"optional,omitempty"`
}

type pkcs1AdditionalRSAPrime struct {
	Prime *big.Int
	Exp   *big.Int
	Coeff *big.Int
}

type pkcs1PublicKey struct {
	N *big.Int
	E int32
}

func ParsePKCS1PrivateKey(der []byte) (rprivateKey *rsa.PrivateKey, rerr error) {
	var priv pkcs1PrivateKey
	_ = priv
	rest, err4 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(priv)), unsafe.Pointer(&priv))
	_ = rest
	_ = err4
	if int32(len(rest)) > 0 {
		return nil, &asn1.SyntaxError{Msg: moxierun.Lit("trailing data")}
	}
	if err4 != nil {
		if _, err2 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(ecPrivateKey{})), unsafe.Pointer(&ecPrivateKey{})); err2 == nil {
			return nil, errors.New(moxierun.Lit("x509: failed to parse private key (use ParseECPrivateKey instead for this key format)"))
		}
		if _, err1 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(pkcs8{})), unsafe.Pointer(&pkcs8{})); err1 == nil {
			return nil, errors.New(moxierun.Lit("x509: failed to parse private key (use ParsePKCS8PrivateKey instead for this key format)"))
		}
		return nil, err4
	}
	if priv.Version > 1 {
		return nil, errors.New(moxierun.Lit("x509: unsupported private key version"))
	}
	if priv.N.Sign() <= 0 || priv.D.Sign() <= 0 || priv.P.Sign() <= 0 || priv.Q.Sign() <= 0 || priv.Dp != nil && priv.Dp.Sign() <= 0 || priv.Dq != nil && priv.Dq.Sign() <= 0 || priv.Qinv != nil && priv.Qinv.Sign() <= 0 {
		return nil, errors.New(moxierun.Lit("x509: private key contains zero or negative value"))
	}
	key := &rsa.PrivateKey{}
	_ = key
	key.PublicKey = rsa.PublicKey{E: priv.E, N: priv.N}
	key.D = priv.D
	key.Primes = make([]*big.Int, 2+int32(len(priv.AdditionalPrimes)))
	key.Primes[0] = priv.P
	key.Primes[1] = priv.Q
	key.Precomputed.Dp = priv.Dp
	key.Precomputed.Dq = priv.Dq
	key.Precomputed.Qinv = priv.Qinv
	for __moxie_i, a := range priv.AdditionalPrimes {
		_ = __moxie_i
		_ = a
		var i int32 = int32(__moxie_i)
		_ = i
		if a.Prime.Sign() <= 0 {
			return nil, errors.New(moxierun.Lit("x509: private key contains zero or negative prime"))
		}
		key.Primes[i+2] = a.Prime

	}
	key.Precompute()
	if err3 := key.Validate(); err3 != nil {
		return nil, err3
	}
	return key, nil
}

func MarshalPKCS1PrivateKey(key *rsa.PrivateKey) (rb []byte) {
	key.Precompute()
	var version int32 = 0
	_ = version
	if int32(len(key.Primes)) > 2 {
		version = 1
	}
	priv := pkcs1PrivateKey{Version: version, N: key.N, E: key.PublicKey.E, D: key.D, P: key.Primes[0], Q: key.Primes[1], Dp: key.Precomputed.Dp, Dq: key.Precomputed.Dq, Qinv: key.Precomputed.Qinv}
	_ = priv
	priv.AdditionalPrimes = make([]pkcs1AdditionalRSAPrime, int32(len(key.Precomputed.CRTValues)))
	for __moxie_i, values := range key.Precomputed.CRTValues {
		_ = __moxie_i
		_ = values
		var i int32 = int32(__moxie_i)
		_ = i
		priv.AdditionalPrimes[i].Prime = key.Primes[2+i]
		priv.AdditionalPrimes[i].Exp = values.Exp
		priv.AdditionalPrimes[i].Coeff = values.Coeff
	}
	b, _ := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(priv)), unsafe.Pointer(&priv))
	_ = b
	return []byte(b)
}

func ParsePKCS1PublicKey(der []byte) (rpublicKey *rsa.PublicKey, rerr error) {
	var pub pkcs1PublicKey
	_ = pub
	rest, err2 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(pub)), unsafe.Pointer(&pub))
	_ = rest
	_ = err2
	if err2 != nil {
		if _, err1 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(publicKeyInfo{})), unsafe.Pointer(&publicKeyInfo{})); err1 == nil {
			return nil, errors.New(moxierun.Lit("x509: failed to parse public key (use ParsePKIXPublicKey instead for this key format)"))
		}
		return nil, err2
	}
	if int32(len(rest)) > 0 {
		return nil, &asn1.SyntaxError{Msg: moxierun.Lit("trailing data")}
	}
	if pub.N.Sign() <= 0 || pub.E <= 0 {
		return nil, errors.New(moxierun.Lit("x509: public key contains zero or negative value"))
	}
	if pub.E > 1<<31-1 {
		return nil, errors.New(moxierun.Lit("x509: public key contains large public exponent"))
	}
	return &rsa.PublicKey{E: pub.E, N: pub.N}, nil
}

func MarshalPKCS1PublicKey(key *rsa.PublicKey) (rb []byte) {
	pk := pkcs1PublicKey{N: key.N, E: key.E}
	_ = pk
	derBytes, _ := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(pk)), unsafe.Pointer(&pk))
	_ = derBytes
	return []byte(derBytes)
}

//mxtogo:generated stringer
func (v pkcs1PrivateKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pkcs1AdditionalRSAPrime) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pkcs1PublicKey) String() string {
	return string(moxierun.Render(v))
}
