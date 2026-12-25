package x509

import (
	"moxieout/crypto/ecdh"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/elliptic"
	"moxieout/encoding/asn1"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/math/big"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"reflect"
	"unsafe"
)

var ecPrivKeyVersion int32 = 1

type ecPrivateKey struct {
	Version       int32
	PrivateKey    []byte
	NamedCurveOID asn1.ObjectIdentifier `asn1:"optional,explicit,tag:0"`
	PublicKey     asn1.BitString        `asn1:"optional,explicit,tag:1"`
}

func ParseECPrivateKey(der []byte) (rprivateKey *ecdsa.PrivateKey, rerr error) {
	return parseECPrivateKey(nil, der)
}

func MarshalECPrivateKey(key *ecdsa.PrivateKey) (rb []byte, rerr error) {
	oid, ok := oidFromNamedCurve(key.Curve)
	_ = oid
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("x509: unknown elliptic curve"))
	}
	return marshalECPrivateKeyWithOID(key, oid)
}

func marshalECPrivateKeyWithOID(key *ecdsa.PrivateKey, oid asn1.ObjectIdentifier) (rb []byte, rerr error) {
	if !key.Curve.IsOnCurve(key.X, key.Y) {
		return nil, errors.New(moxierun.Lit("invalid elliptic key public key"))
	}
	privateKey := make([]byte, (key.Curve.Params().N.BitLen()+7)/8)
	_ = privateKey
	k := ecPrivateKey{Version: 1, PrivateKey: key.D.FillBytes(privateKey), NamedCurveOID: oid, PublicKey: asn1.BitString{Bytes: elliptic.Marshal(key.Curve, key.X, key.Y)}}
	_ = k
	return asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(k)), unsafe.Pointer(&k))
}

func marshalECDHPrivateKey(key *ecdh.PrivateKey) (rb []byte, rerr error) {
	k := ecPrivateKey{Version: 1, PrivateKey: key.Bytes(), PublicKey: asn1.BitString{Bytes: func() []byte {
		__moxie_recv := key.PublicKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()}}
	_ = k
	return asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(k)), unsafe.Pointer(&k))
}

func parseECPrivateKey(namedCurveOID *asn1.ObjectIdentifier, der []byte) (key *ecdsa.PrivateKey, err error) {
	var privKey ecPrivateKey
	_ = privKey
	if _, err3 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(privKey)), unsafe.Pointer(&privKey)); err3 != nil {
		if _, err2 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(pkcs8{})), unsafe.Pointer(&pkcs8{})); err2 == nil {
			return nil, errors.New(moxierun.Lit("x509: failed to parse private key (use ParsePKCS8PrivateKey instead for this key format)"))
		}
		if _, err1 := asn1.Unmarshal(der, moxierun.TypeDesc(reflect.TypeOf(pkcs1PrivateKey{})), unsafe.Pointer(&pkcs1PrivateKey{})); err1 == nil {
			return nil, errors.New(moxierun.Lit("x509: failed to parse private key (use ParsePKCS1PrivateKey instead for this key format)"))
		}
		return nil, errors.New(moxierun.Concat(moxierun.Lit("x509: failed to parse EC private key: "), []byte(err3.Error())))
	}
	if privKey.Version != ecPrivKeyVersion {
		return nil, fmt.Errorf(moxierun.Lit("x509: unknown EC private key version %d"), privKey.Version)
	}
	var curve elliptic.Curve
	_ = curve
	if namedCurveOID != nil {
		curve = namedCurveFromOID(*namedCurveOID)
	} else {
		curve = namedCurveFromOID(privKey.NamedCurveOID)
	}
	if curve == nil {
		return nil, errors.New(moxierun.Lit("x509: unknown elliptic curve"))
	}
	k := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(privKey.PrivateKey)
	}()
	_ = k
	curveOrder := curve.Params().N
	_ = curveOrder
	if k.Cmp(curveOrder) >= 0 {
		return nil, errors.New(moxierun.Lit("x509: invalid elliptic curve private key value"))
	}
	priv := &ecdsa.PrivateKey{}
	_ = priv
	priv.Curve = curve
	priv.D = k
	privateKey := make([]byte, (curveOrder.BitLen()+7)/8)
	_ = privateKey

	for int32(len(privKey.PrivateKey)) > int32(len(privateKey)) {
		if privKey.PrivateKey[0] != 0 {
			return nil, errors.New(moxierun.Lit("x509: invalid private key length"))
		}
		privKey.PrivateKey = moxierun.Reslice(privKey.PrivateKey, int32(1), int32(len(privKey.PrivateKey)))
	}

	mxutil.CopyAt(privateKey, int32(len(privateKey))-int32(len(privKey.PrivateKey)), privKey.PrivateKey)
	priv.X, priv.Y = curve.ScalarBaseMult(privateKey)
	return priv, nil
}

//mxtogo:generated stringer
func (v ecPrivateKey) String() string {
	return string(moxierun.Render(v))
}
