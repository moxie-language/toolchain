package x509

import (
	"moxieout/crypto"
	"moxieout/crypto/ecdh"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/rsa"
	"moxieout/crypto/x509/pkix"
	"moxieout/encoding/asn1"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"reflect"
	"unsafe"
)

type pkcs8 struct {
	Version    int32
	Algo       pkix.AlgorithmIdentifier
	PrivateKey []byte
}

func ParsePKCS8PrivateKey(der []byte) (key crypto.PrivateKey, err error) {
	var privKey pkcs8
	_ = privKey
	if _, err6 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(privKey)), unsafe.Pointer(&privKey)); err6 != nil {
		if _, err5 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(ecPrivateKey{})), unsafe.Pointer(&ecPrivateKey{})); err5 == nil {
			return nil, errors.New(moxierun.Lit("x509: failed to parse private key (use ParseECPrivateKey instead for this key format)"))
		}
		if _, err4 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(pkcs1PrivateKey{})), unsafe.Pointer(&pkcs1PrivateKey{})); err4 == nil {
			return nil, errors.New(moxierun.Lit("x509: failed to parse private key (use ParsePKCS1PrivateKey instead for this key format)"))
		}
		return nil, err6
	}
	switch {
	case privKey.Algo.Algorithm.Equal(_oidPublicKeyRSA()):
		key, err = ParsePKCS1PrivateKey(privKey.PrivateKey)
		if err != nil {
			return nil, errors.New(moxierun.Concat(moxierun.Lit("x509: failed to parse RSA private key embedded in PKCS#8: "), []byte(err.Error())))
		}
		return moxierun.Clone(key), nil
	case privKey.Algo.Algorithm.Equal(_oidPublicKeyECDSA()):
		der1 := privKey.Algo.Parameters.FullBytes
		namedCurveOID := &asn1.ObjectIdentifier{}
		if _, err3 := asn1.Unmarshal(der1, moxierun.TypeDesc(reflect.TypeOf(*namedCurveOID)), unsafe.Pointer(namedCurveOID)); err3 != nil {
			namedCurveOID = nil
		}
		key, err = parseECPrivateKey(namedCurveOID, privKey.PrivateKey)
		if err != nil {
			return nil, errors.New(moxierun.Concat(moxierun.Lit("x509: failed to parse EC private key embedded in PKCS#8: "), []byte(err.Error())))
		}
		return moxierun.Clone(key), nil
	case privKey.Algo.Algorithm.Equal(_oidPublicKeyEd25519()):
		if l := int32(int32(len(privKey.Algo.Parameters.FullBytes))); l != 0 {
			return nil, errors.New(moxierun.Lit("x509: invalid Ed25519 private key parameters"))
		}
		var curvePrivateKey []byte
		if _, err2 := asn1.Unmarshal(privKey.PrivateKey, moxierun.TypeDesc(reflect.TypeOf(curvePrivateKey)), unsafe.Pointer(&curvePrivateKey)); err2 != nil {
			return nil, fmt.Errorf(moxierun.Lit("x509: invalid Ed25519 private key: %v"), err2)
		}
		if l := int32(int32(len(curvePrivateKey))); l != ed25519.SeedSize {
			return nil, fmt.Errorf(moxierun.Lit("x509: invalid Ed25519 private key length: %d"), l)
		}
		return func() crypto.PrivateKey {
			__moxie_iface := moxierun.Clone(ed25519.NewKeyFromSeed(curvePrivateKey))
			return &__moxie_iface
		}(), nil
	case privKey.Algo.Algorithm.Equal(_oidPublicKeyX25519()):
		if l := int32(int32(len(privKey.Algo.Parameters.FullBytes))); l != 0 {
			return nil, errors.New(moxierun.Lit("x509: invalid X25519 private key parameters"))
		}
		var curvePrivateKey []byte
		if _, err1 := asn1.Unmarshal(privKey.PrivateKey, moxierun.TypeDesc(reflect.TypeOf(curvePrivateKey)), unsafe.Pointer(&curvePrivateKey)); err1 != nil {
			return nil, fmt.Errorf(moxierun.Lit("x509: invalid X25519 private key: %v"), err1)
		}
		return ecdh.X25519().NewPrivateKey(curvePrivateKey)
	default:
		return nil, fmt.Errorf(moxierun.Lit("x509: PKCS#8 wrapping contained private key with unknown algorithm: %v"), privKey.Algo.Algorithm)
	}
	panic("moxie: unreachable")
}

func MarshalPKCS8PrivateKey(key crypto.PrivateKey) (rb []byte, rerr error) {
	var privKey pkcs8
	_ = privKey
	switch k := key.(type) {
	case *rsa.PrivateKey:
		privKey.Algo = pkix.AlgorithmIdentifier{Algorithm: _oidPublicKeyRSA(), Parameters: asn1.NullRawValue()}
		k.Precompute()
		if err := k.Validate(); err != nil {
			return nil, err
		}
		privKey.PrivateKey = MarshalPKCS1PrivateKey(k)
	case *ecdsa.PrivateKey:
		oid, ok := oidFromNamedCurve(k.Curve)
		if !ok {
			return nil, errors.New(moxierun.Lit("x509: unknown curve while marshaling to PKCS#8"))
		}
		oidBytes, err := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(oid)), unsafe.Pointer(&oid))
		if err != nil {
			return nil, errors.New(moxierun.Concat(moxierun.Lit("x509: failed to marshal curve OID: "), []byte(err.Error())))
		}
		privKey.Algo = pkix.AlgorithmIdentifier{Algorithm: _oidPublicKeyECDSA(), Parameters: asn1.RawValue{FullBytes: oidBytes}}
		if privKey.PrivateKey, err = marshalECPrivateKeyWithOID(k, asn1.ObjectIdentifier{}); err != nil {
			return nil, errors.New(moxierun.Concat(moxierun.Lit("x509: failed to marshal EC private key while building PKCS#8: "), []byte(err.Error())))
		}
	case *ed25519.PrivateKey:
		privKey.Algo = pkix.AlgorithmIdentifier{Algorithm: _oidPublicKeyEd25519()}
		seed := (*k).Seed()
		curvePrivateKey, err := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(seed)), unsafe.Pointer(&seed))
		if err != nil {
			return nil, fmt.Errorf(moxierun.Lit("x509: failed to marshal private key: %v"), err)
		}
		privKey.PrivateKey = curvePrivateKey
	case *ecdh.PrivateKey:
		if k.Curve() == ecdh.X25519() {
			privKey.Algo = pkix.AlgorithmIdentifier{Algorithm: _oidPublicKeyX25519()}
			var err error
			_ = err
			kb := k.Bytes()
			_ = kb
			if privKey.PrivateKey, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(kb)), unsafe.Pointer(&kb)); err != nil {
				return nil, fmt.Errorf(moxierun.Lit("x509: failed to marshal private key: %v"), err)
			}
		} else {
			oid, ok := oidFromECDHCurve(k.Curve())
			_ = oid
			_ = ok
			if !ok {
				return nil, errors.New(moxierun.Lit("x509: unknown curve while marshaling to PKCS#8"))
			}
			oidBytes, err := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(oid)), unsafe.Pointer(&oid))
			_ = oidBytes
			_ = err
			if err != nil {
				return nil, errors.New(moxierun.Concat(moxierun.Lit("x509: failed to marshal curve OID: "), []byte(err.Error())))
			}
			privKey.Algo = pkix.AlgorithmIdentifier{Algorithm: _oidPublicKeyECDSA(), Parameters: asn1.RawValue{FullBytes: oidBytes}}
			if privKey.PrivateKey, err = marshalECDHPrivateKey(k); err != nil {
				return nil, errors.New(moxierun.Concat(moxierun.Lit("x509: failed to marshal EC private key while building PKCS#8: "), []byte(err.Error())))
			}
		}
	default:

		return nil, errors.New(moxierun.Lit("x509: unknown key type while marshaling PKCS#8"))
	}
	return asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(privKey)), unsafe.Pointer(&privKey))
}

//mxtogo:generated stringer
func (v pkcs8) String() string {
	return string(moxierun.Render(v))
}
