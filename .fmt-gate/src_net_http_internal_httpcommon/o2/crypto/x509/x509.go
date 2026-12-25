package x509

import (
	"moxieout/bytes"
	"moxieout/crypto"
	"moxieout/crypto/dsa"
	"moxieout/crypto/ecdh"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/elliptic"
	"moxieout/crypto/rsa"
	"moxieout/crypto/sha256"
	"moxieout/crypto/x509/pkix"
	"moxieout/encoding/asn1"
	"moxieout/encoding/pem"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/math/big"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/url"
	"moxieout/strconv"
	"moxieout/time"
	"reflect"
	"unsafe"
)

type pkixPublicKey struct {
	Algo      pkix.AlgorithmIdentifier
	BitString asn1.BitString
}

func ParsePKIXPublicKey(derBytes []byte) (pub crypto.PublicKey, err error) {
	var pki publicKeyInfo
	_ = pki
	if rest, err2 := asn1.Unmarshal(derBytes, moxierun.TypeDesc(reflect.TypeOf(pki)), unsafe.Pointer(&pki)); err2 != nil {
		if _, err1 := asn1.Unmarshal(derBytes, moxierun.TypeDesc(reflect.TypeOf(pkcs1PublicKey{})), unsafe.Pointer(&pkcs1PublicKey{})); err1 == nil {
			return nil, errors.New(moxierun.Lit("x509: failed to parse public key (use ParsePKCS1PublicKey instead for this key format)"))
		}
		return nil, err2
	} else if int32(len(rest)) != 0 {
		return nil, errors.New(moxierun.Lit("x509: trailing data after ASN.1 of public-key"))
	}
	return parsePublicKey(&pki)
}

func marshalPublicKey(pub crypto.PublicKey) (publicKeyBytes []byte, publicKeyAlgorithm pkix.AlgorithmIdentifier, err error) {
	switch k := pub.(type) {
	case *rsa.PublicKey:
		pk := pkcs1PublicKey{N: k.N, E: k.E}
		publicKeyBytes, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(pk)), unsafe.Pointer(&pk))
		if err != nil {
			return nil, moxierun.Clone(pkix.AlgorithmIdentifier{}), err
		}
		publicKeyAlgorithm.Algorithm = _oidPublicKeyRSA()

		publicKeyAlgorithm.Parameters = asn1.NullRawValue()
	case *ecdsa.PublicKey:
		oid, ok := oidFromNamedCurve(k.Curve)
		if !ok {
			return nil, moxierun.Clone(pkix.AlgorithmIdentifier{}), errors.New(moxierun.Lit("x509: unsupported elliptic curve"))
		}
		if !k.Curve.IsOnCurve(k.X, k.Y) {
			return nil, moxierun.Clone(pkix.AlgorithmIdentifier{}), errors.New(moxierun.Lit("x509: invalid elliptic curve public key"))
		}
		publicKeyBytes = elliptic.Marshal(k.Curve, k.X, k.Y)
		publicKeyAlgorithm.Algorithm = _oidPublicKeyECDSA()
		var paramBytes []byte
		paramBytes, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(oid)), unsafe.Pointer(&oid))
		if err != nil {
			return publicKeyBytes, publicKeyAlgorithm, err
		}
		publicKeyAlgorithm.Parameters.FullBytes = paramBytes
	case *ed25519.PublicKey:
		publicKeyBytes = (*k).Bytes()
		publicKeyAlgorithm.Algorithm = _oidPublicKeyEd25519()
	case *ecdh.PublicKey:
		publicKeyBytes = k.Bytes()
		if k.Curve() == ecdh.X25519() {
			publicKeyAlgorithm.Algorithm = _oidPublicKeyX25519()
		} else {
			oid, ok := oidFromECDHCurve(k.Curve())
			_ = oid
			_ = ok
			if !ok {
				return nil, moxierun.Clone(pkix.AlgorithmIdentifier{}), errors.New(moxierun.Lit("x509: unsupported elliptic curve"))
			}
			publicKeyAlgorithm.Algorithm = _oidPublicKeyECDSA()
			var paramBytes []byte
			_ = paramBytes
			paramBytes, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(oid)), unsafe.Pointer(&oid))
			if err != nil {
				return publicKeyBytes, publicKeyAlgorithm, err
			}
			publicKeyAlgorithm.Parameters.FullBytes = paramBytes
		}
	default:
		return nil, moxierun.Clone(pkix.AlgorithmIdentifier{}), fmt.Errorf(moxierun.Lit("x509: unsupported public key type: %s"), publicKeyTypeName(k))
	}
	return []byte(publicKeyBytes), moxierun.Clone(publicKeyAlgorithm), nil
}

func MarshalPKIXPublicKey(pub crypto.PublicKey) (rb []byte, rerr error) {
	var publicKeyBytes []byte
	_ = publicKeyBytes
	var publicKeyAlgorithm pkix.AlgorithmIdentifier
	_ = publicKeyAlgorithm
	var err error
	_ = err
	if publicKeyBytes, publicKeyAlgorithm, err = marshalPublicKey(pub); err != nil {
		return nil, err
	}
	subject := pkixPublicKey{Algo: publicKeyAlgorithm, BitString: asn1.BitString{Bytes: publicKeyBytes, BitLength: 8 * int32(len(publicKeyBytes))}}
	_ = subject
	ret, _ := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(subject)), unsafe.Pointer(&subject))
	_ = ret
	return []byte(ret), nil
}

type certificate struct {
	TBSCertificate     tbsCertificate
	SignatureAlgorithm pkix.AlgorithmIdentifier
	SignatureValue     asn1.BitString
}

type tbsCertificate struct {
	Raw                asn1.RawContent
	Version            int32 `asn1:"optional,explicit,default:0,tag:0"`
	SerialNumber       *big.Int
	SignatureAlgorithm pkix.AlgorithmIdentifier
	Issuer             asn1.RawValue
	Validity           validity
	Subject            asn1.RawValue
	PublicKey          publicKeyInfo
	UniqueId           asn1.BitString   `asn1:"optional,tag:1"`
	SubjectUniqueId    asn1.BitString   `asn1:"optional,tag:2"`
	Extensions         []pkix.Extension `asn1:"omitempty,optional,explicit,tag:3"`
}

type dsaAlgorithmParameters struct {
	P *big.Int
	Q *big.Int
	G *big.Int
}

type validity struct {
	NotBefore time.Time
	NotAfter  time.Time
}

type publicKeyInfo struct {
	Raw       asn1.RawContent
	Algorithm pkix.AlgorithmIdentifier
	PublicKey asn1.BitString
}

type authKeyId struct {
	Id []byte `asn1:"optional,tag:0"`
}

type SignatureAlgorithm int32

const (
	UnknownSignatureAlgorithm SignatureAlgorithm = 0
	MD2WithRSA                                   = SignatureAlgorithm(1)
	MD5WithRSA                                   = SignatureAlgorithm(2)
	SHA1WithRSA                                  = SignatureAlgorithm(3)
	SHA256WithRSA                                = SignatureAlgorithm(4)
	SHA384WithRSA                                = SignatureAlgorithm(5)
	SHA512WithRSA                                = SignatureAlgorithm(6)
	DSAWithSHA1                                  = SignatureAlgorithm(7)
	DSAWithSHA256                                = SignatureAlgorithm(8)
	ECDSAWithSHA1                                = SignatureAlgorithm(9)
	ECDSAWithSHA256                              = SignatureAlgorithm(10)
	ECDSAWithSHA384                              = SignatureAlgorithm(11)
	ECDSAWithSHA512                              = SignatureAlgorithm(12)
	SHA256WithRSAPSS                             = SignatureAlgorithm(13)
	SHA384WithRSAPSS                             = SignatureAlgorithm(14)
	SHA512WithRSAPSS                             = SignatureAlgorithm(15)
	PureEd25519                                  = SignatureAlgorithm(16)
)

func (algo SignatureAlgorithm) isRSAPSS() (rok bool) {
	v := algo
	_ = v
	for _, details := range _signatureAlgorithmDetails() {
		_ = details
		if details.algo == v {
			return details.isRSAPSS
		}
	}
	return false
}

func (algo SignatureAlgorithm) hashFunc() (rhash crypto.Hash) {
	v := algo
	_ = v
	for _, details := range _signatureAlgorithmDetails() {
		_ = details
		if details.algo == v {
			return details.hash
		}
	}
	return crypto.Hash(0)
}

func (algo SignatureAlgorithm) String() (rs string) {
	v := algo
	_ = v
	for _, details := range _signatureAlgorithmDetails() {
		_ = details
		if details.algo == v {
			return string(details.name)
		}
	}
	return string(strconv.Itoa(int32(v)))
}

type PublicKeyAlgorithm int32

const (
	UnknownPublicKeyAlgorithm PublicKeyAlgorithm = 0
	RSA                                          = PublicKeyAlgorithm(1)
	DSA                                          = PublicKeyAlgorithm(2)
	ECDSA                                        = PublicKeyAlgorithm(3)
	Ed25519                                      = PublicKeyAlgorithm(4)
)

func (algo PublicKeyAlgorithm) String() (rs string) {
	v := algo
	_ = v
	names := _publicKeyAlgoName()
	_ = names
	if 0 < v && int32(v) < int32(len(names)) {
		return string(names[v])
	}
	return string(strconv.Itoa(int32(v)))
}

func _oidSignatureMD5WithRSA() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 4}
}

func _oidSignatureSHA1WithRSA() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 5}
}

func _oidSignatureSHA256WithRSA() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 11}
}

func _oidSignatureSHA384WithRSA() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 12}
}

func _oidSignatureSHA512WithRSA() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 13}
}

func _oidSignatureRSAPSS() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 10}
}

func _oidSignatureDSAWithSHA1() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 10040, 4, 3}
}

func _oidSignatureDSAWithSHA256() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 3, 2}
}

func _oidSignatureECDSAWithSHA1() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 1}
}

func _oidSignatureECDSAWithSHA256() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, 2}
}

func _oidSignatureECDSAWithSHA384() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, 3}
}

func _oidSignatureECDSAWithSHA512() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, 4}
}

func _oidSignatureEd25519() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 101, 112}
}

func _oidSHA256() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}
}

func _oidSHA384() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 2}
}

func _oidSHA512() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 3}
}

func _oidMGF1() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 8}
}

func _oidISOSignatureSHA1WithRSA() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 14, 3, 2, 29}
}

func _signatureAlgorithmDetails() (rbool []struct {
	algo       SignatureAlgorithm
	name       []byte
	oid        asn1.ObjectIdentifier
	params     asn1.RawValue
	pubKeyAlgo PublicKeyAlgorithm
	hash       crypto.Hash
	isRSAPSS   bool
}) {
	return []struct {
		algo       SignatureAlgorithm
		name       []byte
		oid        asn1.ObjectIdentifier
		params     asn1.RawValue
		pubKeyAlgo PublicKeyAlgorithm
		hash       crypto.Hash
		isRSAPSS   bool
	}{{MD5WithRSA, moxierun.Lit("MD5-RSA"), _oidSignatureMD5WithRSA(), asn1.NullRawValue(), RSA, crypto.MD5, false}, {SHA1WithRSA, moxierun.Lit("SHA1-RSA"), _oidSignatureSHA1WithRSA(), asn1.NullRawValue(), RSA, crypto.SHA1, false}, {SHA1WithRSA, moxierun.Lit("SHA1-RSA"), _oidISOSignatureSHA1WithRSA(), asn1.NullRawValue(), RSA, crypto.SHA1, false}, {SHA256WithRSA, moxierun.Lit("SHA256-RSA"), _oidSignatureSHA256WithRSA(), asn1.NullRawValue(), RSA, crypto.SHA256, false}, {SHA384WithRSA, moxierun.Lit("SHA384-RSA"), _oidSignatureSHA384WithRSA(), asn1.NullRawValue(), RSA, crypto.SHA384, false}, {SHA512WithRSA, moxierun.Lit("SHA512-RSA"), _oidSignatureSHA512WithRSA(), asn1.NullRawValue(), RSA, crypto.SHA512, false}, {SHA256WithRSAPSS, moxierun.Lit("SHA256-RSAPSS"), _oidSignatureRSAPSS(), _pssParametersSHA256(), RSA, crypto.SHA256, true}, {SHA384WithRSAPSS, moxierun.Lit("SHA384-RSAPSS"), _oidSignatureRSAPSS(), _pssParametersSHA384(), RSA, crypto.SHA384, true}, {SHA512WithRSAPSS, moxierun.Lit("SHA512-RSAPSS"), _oidSignatureRSAPSS(), _pssParametersSHA512(), RSA, crypto.SHA512, true}, {DSAWithSHA1, moxierun.Lit("DSA-SHA1"), _oidSignatureDSAWithSHA1(), _emptyRawValue(), DSA, crypto.SHA1, false}, {DSAWithSHA256, moxierun.Lit("DSA-SHA256"), _oidSignatureDSAWithSHA256(), _emptyRawValue(), DSA, crypto.SHA256, false}, {ECDSAWithSHA1, moxierun.Lit("ECDSA-SHA1"), _oidSignatureECDSAWithSHA1(), _emptyRawValue(), ECDSA, crypto.SHA1, false}, {ECDSAWithSHA256, moxierun.Lit("ECDSA-SHA256"), _oidSignatureECDSAWithSHA256(), _emptyRawValue(), ECDSA, crypto.SHA256, false}, {ECDSAWithSHA384, moxierun.Lit("ECDSA-SHA384"), _oidSignatureECDSAWithSHA384(), _emptyRawValue(), ECDSA, crypto.SHA384, false}, {ECDSAWithSHA512, moxierun.Lit("ECDSA-SHA512"), _oidSignatureECDSAWithSHA512(), _emptyRawValue(), ECDSA, crypto.SHA512, false}, {PureEd25519, moxierun.Lit("Ed25519"), _oidSignatureEd25519(), _emptyRawValue(), Ed25519, crypto.Hash(0), false}}

}

func _emptyRawValue() (rrawValue asn1.RawValue) { return asn1.RawValue{} }

func _pssParametersSHA256() (rrawValue asn1.RawValue) {
	return asn1.RawValue{FullBytes: []byte{48, 52, 160, 15, 48, 13, 6, 9, 96, 134, 72, 1, 101, 3, 4, 2, 1, 5, 0, 161, 28, 48, 26, 6, 9, 42, 134, 72, 134, 247, 13, 1, 1, 8, 48, 13, 6, 9, 96, 134, 72, 1, 101, 3, 4, 2, 1, 5, 0, 162, 3, 2, 1, 32}}
}

func _pssParametersSHA384() (rrawValue asn1.RawValue) {
	return asn1.RawValue{FullBytes: []byte{48, 52, 160, 15, 48, 13, 6, 9, 96, 134, 72, 1, 101, 3, 4, 2, 2, 5, 0, 161, 28, 48, 26, 6, 9, 42, 134, 72, 134, 247, 13, 1, 1, 8, 48, 13, 6, 9, 96, 134, 72, 1, 101, 3, 4, 2, 2, 5, 0, 162, 3, 2, 1, 48}}
}

func _pssParametersSHA512() (rrawValue asn1.RawValue) {
	return asn1.RawValue{FullBytes: []byte{48, 52, 160, 15, 48, 13, 6, 9, 96, 134, 72, 1, 101, 3, 4, 2, 3, 5, 0, 161, 28, 48, 26, 6, 9, 42, 134, 72, 134, 247, 13, 1, 1, 8, 48, 13, 6, 9, 96, 134, 72, 1, 101, 3, 4, 2, 3, 5, 0, 162, 3, 2, 1, 64}}
}

type pssParameters struct {
	Hash         pkix.AlgorithmIdentifier `asn1:"explicit,tag:0"`
	MGF          pkix.AlgorithmIdentifier `asn1:"explicit,tag:1"`
	SaltLength   int32                    `asn1:"explicit,tag:2"`
	TrailerField int32                    `asn1:"optional,explicit,tag:3,default:1"`
}

func getSignatureAlgorithmFromAI(ai pkix.AlgorithmIdentifier) (rsignatureAlgorithm SignatureAlgorithm) {
	if ai.Algorithm.Equal(_oidSignatureEd25519()) {

		if int32(len(ai.Parameters.FullBytes)) != 0 {
			return UnknownSignatureAlgorithm
		}
	}
	if !ai.Algorithm.Equal(_oidSignatureRSAPSS()) {
		for _, details := range _signatureAlgorithmDetails() {
			_ = details
			if ai.Algorithm.Equal(details.oid) {
				return details.algo
			}
		}
		return UnknownSignatureAlgorithm
	}

	var params pssParameters
	_ = params
	if _, err := asn1.Unmarshal(ai.Parameters.FullBytes, moxierun.TypeDesc(reflect.TypeOf(params)), unsafe.Pointer(&params)); err != nil {
		return UnknownSignatureAlgorithm
	}
	var mgf1HashFunc pkix.AlgorithmIdentifier
	_ = mgf1HashFunc
	if _, err := asn1.Unmarshal(params.MGF.Parameters.FullBytes, moxierun.TypeDesc(reflect.TypeOf(mgf1HashFunc)), unsafe.Pointer(&mgf1HashFunc)); err != nil {
		return UnknownSignatureAlgorithm
	}

	if (int32(len(params.Hash.Parameters.FullBytes)) != 0 && !bytes.Equal(params.Hash.Parameters.FullBytes, asn1.NullBytes())) || !params.MGF.Algorithm.Equal(_oidMGF1()) || !mgf1HashFunc.Algorithm.Equal(params.Hash.Algorithm) || (int32(len(mgf1HashFunc.Parameters.FullBytes)) != 0 && !bytes.Equal(mgf1HashFunc.Parameters.FullBytes, asn1.NullBytes())) || params.TrailerField != 1 {
		return UnknownSignatureAlgorithm
	}
	switch {
	case params.Hash.Algorithm.Equal(_oidSHA256()) && params.SaltLength == 32:
		return SHA256WithRSAPSS
	case params.Hash.Algorithm.Equal(_oidSHA384()) && params.SaltLength == 48:
		return SHA384WithRSAPSS
	case params.Hash.Algorithm.Equal(_oidSHA512()) && params.SaltLength == 64:
		return SHA512WithRSAPSS
	}
	return UnknownSignatureAlgorithm
}

func _oidPublicKeyRSA() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 1}
}

func _oidPublicKeyDSA() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 10040, 4, 1}
}

func _oidPublicKeyECDSA() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1}
}

func _oidPublicKeyX25519() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 101, 110}
}

func _oidPublicKeyEd25519() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 101, 112}
}

func getPublicKeyAlgorithmFromOID(oid asn1.ObjectIdentifier) (rpublicKeyAlgorithm PublicKeyAlgorithm) {
	switch {
	case oid.Equal(_oidPublicKeyRSA()):
		return RSA
	case oid.Equal(_oidPublicKeyDSA()):
		return DSA
	case oid.Equal(_oidPublicKeyECDSA()):
		return ECDSA
	case oid.Equal(_oidPublicKeyEd25519()):
		return Ed25519
	}
	return UnknownPublicKeyAlgorithm
}

func _oidNamedCurveP224() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 132, 0, 33}
}

func _oidNamedCurveP256() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 10045, 3, 1, 7}
}

func _oidNamedCurveP384() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 132, 0, 34}
}

func _oidNamedCurveP521() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 132, 0, 35}
}

func namedCurveFromOID(oid asn1.ObjectIdentifier) (rcurve elliptic.Curve) {
	switch {
	case oid.Equal(_oidNamedCurveP224()):
		return elliptic.P224()
	case oid.Equal(_oidNamedCurveP256()):
		return elliptic.P256()
	case oid.Equal(_oidNamedCurveP384()):
		return elliptic.P384()
	case oid.Equal(_oidNamedCurveP521()):
		return elliptic.P521()
	}
	return nil
}

func oidFromNamedCurve(curve elliptic.Curve) (robjectIdentifier asn1.ObjectIdentifier, rok bool) {
	switch curve {
	case elliptic.P224():
		return moxierun.Clone(_oidNamedCurveP224()), true
	case elliptic.P256():
		return moxierun.Clone(_oidNamedCurveP256()), true
	case elliptic.P384():
		return moxierun.Clone(_oidNamedCurveP384()), true
	case elliptic.P521():
		return moxierun.Clone(_oidNamedCurveP521()), true
	}
	return moxierun.Clone(asn1.ObjectIdentifier{}), false
}

func oidFromECDHCurve(curve ecdh.Curve) (robjectIdentifier asn1.ObjectIdentifier, rok bool) {
	switch curve {
	case ecdh.X25519():
		return moxierun.Clone(_oidPublicKeyX25519()), true
	case ecdh.P256():
		return moxierun.Clone(_oidNamedCurveP256()), true
	case ecdh.P384():
		return moxierun.Clone(_oidNamedCurveP384()), true
	case ecdh.P521():
		return moxierun.Clone(_oidNamedCurveP521()), true
	}
	return moxierun.Clone(asn1.ObjectIdentifier{}), false
}

type KeyUsage int32

const (
	KeyUsageDigitalSignature  KeyUsage = 1 << 0
	KeyUsageContentCommitment          = KeyUsage(1 << 1)
	KeyUsageKeyEncipherment            = KeyUsage(1 << 2)
	KeyUsageDataEncipherment           = KeyUsage(1 << 3)
	KeyUsageKeyAgreement               = KeyUsage(1 << 4)
	KeyUsageCertSign                   = KeyUsage(1 << 5)
	KeyUsageCRLSign                    = KeyUsage(1 << 6)
	KeyUsageEncipherOnly               = KeyUsage(1 << 7)
	KeyUsageDecipherOnly               = KeyUsage(1 << 8)
)

func _oidExtKeyUsageAny() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 37, 0}
}

func _oidExtKeyUsageServerAuth() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 1}
}

func _oidExtKeyUsageClientAuth() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 2}
}

func _oidExtKeyUsageCodeSigning() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 3}
}

func _oidExtKeyUsageEmailProtection() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 4}
}

func _oidExtKeyUsageIPSECEndSystem() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 5}
}

func _oidExtKeyUsageIPSECTunnel() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 6}
}

func _oidExtKeyUsageIPSECUser() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 7}
}

func _oidExtKeyUsageTimeStamping() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 8}
}

func _oidExtKeyUsageOCSPSigning() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 9}
}

func _oidExtKeyUsageMicrosoftServerGatedCrypto() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 311, 10, 3, 3}
}

func _oidExtKeyUsageNetscapeServerGatedCrypto() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 16, 840, 1, 113730, 4, 1}
}

func _oidExtKeyUsageMicrosoftCommercialCodeSigning() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 311, 2, 1, 22}
}

func _oidExtKeyUsageMicrosoftKernelCodeSigning() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 311, 61, 1, 1}
}

type ExtKeyUsage int32

const (
	ExtKeyUsageAny                            ExtKeyUsage = 0
	ExtKeyUsageServerAuth                                 = ExtKeyUsage(1)
	ExtKeyUsageClientAuth                                 = ExtKeyUsage(2)
	ExtKeyUsageCodeSigning                                = ExtKeyUsage(3)
	ExtKeyUsageEmailProtection                            = ExtKeyUsage(4)
	ExtKeyUsageIPSECEndSystem                             = ExtKeyUsage(5)
	ExtKeyUsageIPSECTunnel                                = ExtKeyUsage(6)
	ExtKeyUsageIPSECUser                                  = ExtKeyUsage(7)
	ExtKeyUsageTimeStamping                               = ExtKeyUsage(8)
	ExtKeyUsageOCSPSigning                                = ExtKeyUsage(9)
	ExtKeyUsageMicrosoftServerGatedCrypto                 = ExtKeyUsage(10)
	ExtKeyUsageNetscapeServerGatedCrypto                  = ExtKeyUsage(11)
	ExtKeyUsageMicrosoftCommercialCodeSigning             = ExtKeyUsage(12)
	ExtKeyUsageMicrosoftKernelCodeSigning                 = ExtKeyUsage(13)
)

func _extKeyUsageOIDs() (robjectIdentifier []struct {
	extKeyUsage ExtKeyUsage
	oid         asn1.ObjectIdentifier
}) {
	return []struct {
		extKeyUsage ExtKeyUsage
		oid         asn1.ObjectIdentifier
	}{{ExtKeyUsageAny, _oidExtKeyUsageAny()}, {ExtKeyUsageServerAuth, _oidExtKeyUsageServerAuth()}, {ExtKeyUsageClientAuth, _oidExtKeyUsageClientAuth()}, {ExtKeyUsageCodeSigning, _oidExtKeyUsageCodeSigning()}, {ExtKeyUsageEmailProtection, _oidExtKeyUsageEmailProtection()}, {ExtKeyUsageIPSECEndSystem, _oidExtKeyUsageIPSECEndSystem()}, {ExtKeyUsageIPSECTunnel, _oidExtKeyUsageIPSECTunnel()}, {ExtKeyUsageIPSECUser, _oidExtKeyUsageIPSECUser()}, {ExtKeyUsageTimeStamping, _oidExtKeyUsageTimeStamping()}, {ExtKeyUsageOCSPSigning, _oidExtKeyUsageOCSPSigning()}, {ExtKeyUsageMicrosoftServerGatedCrypto, _oidExtKeyUsageMicrosoftServerGatedCrypto()}, {ExtKeyUsageNetscapeServerGatedCrypto, _oidExtKeyUsageNetscapeServerGatedCrypto()}, {ExtKeyUsageMicrosoftCommercialCodeSigning, _oidExtKeyUsageMicrosoftCommercialCodeSigning()}, {ExtKeyUsageMicrosoftKernelCodeSigning, _oidExtKeyUsageMicrosoftKernelCodeSigning()}}
}

func extKeyUsageFromOID(oid asn1.ObjectIdentifier) (eku ExtKeyUsage, ok bool) {
	for _, pair := range _extKeyUsageOIDs() {
		_ = pair
		if oid.Equal(pair.oid) {
			return pair.extKeyUsage, true
		}
	}
	return eku, ok
}

func oidFromExtKeyUsage(eku ExtKeyUsage) (oid asn1.ObjectIdentifier, ok bool) {
	for _, pair := range _extKeyUsageOIDs() {
		_ = pair
		if eku == pair.extKeyUsage {
			return moxierun.Clone(pair.oid), true
		}
	}
	return oid, ok
}

type Certificate struct {
	Raw                         []byte
	RawTBSCertificate           []byte
	RawSubjectPublicKeyInfo     []byte
	RawSubject                  []byte
	RawIssuer                   []byte
	Signature                   []byte
	SignatureAlgorithm          SignatureAlgorithm
	PublicKeyAlgorithm          PublicKeyAlgorithm
	PublicKey                   crypto.PublicKey
	Version                     int32
	SerialNumber                *big.Int
	Issuer                      pkix.Name
	Subject                     pkix.Name
	NotBefore                   time.Time
	NotAfter                    time.Time
	KeyUsage                    KeyUsage
	Extensions                  []pkix.Extension
	ExtraExtensions             []pkix.Extension
	UnhandledCriticalExtensions []asn1.ObjectIdentifier
	ExtKeyUsage                 []ExtKeyUsage
	UnknownExtKeyUsage          []asn1.ObjectIdentifier
	BasicConstraintsValid       bool
	IsCA                        bool
	MaxPathLen                  int32
	MaxPathLenZero              bool
	SubjectKeyId                []byte
	AuthorityKeyId              []byte
	OCSPServer                  [][]byte
	IssuingCertificateURL       [][]byte
	DNSNames                    [][]byte
	EmailAddresses              [][]byte
	IPAddresses                 []net.IP
	URIs                        []*url.URL
	PermittedDNSDomainsCritical bool
	PermittedDNSDomains         [][]byte
	ExcludedDNSDomains          [][]byte
	PermittedIPRanges           []*net.IPNet
	ExcludedIPRanges            []*net.IPNet
	PermittedEmailAddresses     [][]byte
	ExcludedEmailAddresses      [][]byte
	PermittedURIDomains         [][]byte
	ExcludedURIDomains          [][]byte
	CRLDistributionPoints       [][]byte
	PolicyIdentifiers           []asn1.ObjectIdentifier
	Policies                    []OID
	InhibitAnyPolicy            int32
	InhibitAnyPolicyZero        bool
	InhibitPolicyMapping        int32
	InhibitPolicyMappingZero    bool
	RequireExplicitPolicy       int32
	RequireExplicitPolicyZero   bool
	PolicyMappings              []PolicyMapping
}

type PolicyMapping struct {
	IssuerDomainPolicy  OID
	SubjectDomainPolicy OID
}

var ErrUnsupportedAlgorithm error

type InsecureAlgorithmError SignatureAlgorithm

func (e InsecureAlgorithmError) Error() (rs string) {
	v := SignatureAlgorithm(e)
	_ = v
	return string(moxierun.Concat(moxierun.Lit("x509: cannot verify signature: insecure algorithm "), []byte(v.String())))
}

func (e InsecureAlgorithmError) String() (rs string) { return string(e.Error()) }

type ConstraintViolationError struct {
}

func (e ConstraintViolationError) Error() (rs string) {
	return string(moxierun.Lit("x509: invalid signature: parent certificate cannot sign this kind of certificate"))
}

func (e ConstraintViolationError) String() (rs string) { return string(e.Error()) }

func (c *Certificate) Equal(other *Certificate) (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).Equal called on nil"))
	}
	if c == nil || other == nil {
		return c == other
	}
	return bytes.Equal(c.Raw, other.Raw)
}

func (c *Certificate) hasSANExtension() (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).hasSANExtension called on nil"))
	}
	return oidInExtensions(_oidExtensionSubjectAltName(), c.Extensions)
}

func (c *Certificate) CheckSignatureFrom(parent *Certificate) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).CheckSignatureFrom called on nil"))
	}

	if parent.Version == 3 && !parent.BasicConstraintsValid || parent.BasicConstraintsValid && !parent.IsCA {
		return &ConstraintViolationError{}
	}
	if parent.KeyUsage != 0 && parent.KeyUsage&KeyUsageCertSign == 0 {
		return &ConstraintViolationError{}
	}
	if parent.PublicKeyAlgorithm == UnknownPublicKeyAlgorithm {
		return ErrUnsupportedAlgorithm
	}
	return checkSignature(c.SignatureAlgorithm, c.RawTBSCertificate, c.Signature, parent.PublicKey, false)
}

func (c *Certificate) CheckSignature(algo SignatureAlgorithm, signed []byte, signature []byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).CheckSignature called on nil"))
	}
	return checkSignature(algo, signed, signature, c.PublicKey, true)
}

func (c *Certificate) hasNameConstraints() (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).hasNameConstraints called on nil"))
	}
	return oidInExtensions(_oidExtensionNameConstraints(), c.Extensions)
}

func (c *Certificate) getSANExtension() (rb []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).getSANExtension called on nil"))
	}
	for _, e := range c.Extensions {
		_ = e
		if e.Id.Equal(_oidExtensionSubjectAltName()) {
			return []byte(e.Value)
		}
	}
	return nil
}

func signaturePublicKeyAlgoMismatchError(expectedPubKeyAlgo PublicKeyAlgorithm, pubKey crypto.PublicKey) (rerr error) {
	return fmt.Errorf(moxierun.Lit("x509: signature algorithm specifies an %s public key, but have public key of type %s"), expectedPubKeyAlgo.String(), publicKeyTypeName(pubKey))
}

func checkSignature(algo SignatureAlgorithm, signed []byte, signature []byte, publicKey crypto.PublicKey, allowSHA1 bool) (err error) {
	var hashType crypto.Hash
	_ = hashType
	var pubKeyAlgo PublicKeyAlgorithm
	_ = pubKeyAlgo
	for _, details := range _signatureAlgorithmDetails() {
		_ = details
		if details.algo == algo {
			hashType = details.hash
			pubKeyAlgo = details.pubKeyAlgo
			break
		}
	}
	switch hashType {
	case crypto.Hash(0):
		if pubKeyAlgo != Ed25519 {
			return ErrUnsupportedAlgorithm
		}
	case crypto.MD5:
		e := InsecureAlgorithmError(algo)
		return &e
	case crypto.SHA1:

		if !allowSHA1 {
			e := InsecureAlgorithmError(algo)
			_ = e
			return &e
		}
		if !crypto.HashAvailable(hashType) {
			return ErrUnsupportedAlgorithm
		}
		h := crypto.HashNew(hashType)
		h.Write(signed)
		signed = h.Sum(nil)
	default:
		if !crypto.HashAvailable(hashType) {
			return ErrUnsupportedAlgorithm
		}
		h := crypto.HashNew(hashType)
		h.Write(signed)
		signed = h.Sum(nil)
	}
	switch pub := publicKey.(type) {
	case *rsa.PublicKey:
		if pubKeyAlgo != RSA {
			return signaturePublicKeyAlgoMismatchError(pubKeyAlgo, pub)
		}
		if algo.isRSAPSS() {
			return rsa.VerifyPSS(pub, hashType, signed, signature, &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash})
		} else {
			return rsa.VerifyPKCS1v15(pub, hashType, signed, signature)
		}
	case *ecdsa.PublicKey:
		if pubKeyAlgo != ECDSA {
			return signaturePublicKeyAlgoMismatchError(pubKeyAlgo, pub)
		}
		if !ecdsa.VerifyASN1(pub, signed, signature) {
			return errors.New(moxierun.Lit("x509: ECDSA verification failure"))
		}
		return
	case *ed25519.PublicKey:
		if pubKeyAlgo != Ed25519 {
			return signaturePublicKeyAlgoMismatchError(pubKeyAlgo, (*pub))
		}
		if !ed25519.Verify((*pub), signed, signature) {
			return errors.New(moxierun.Lit("x509: Ed25519 verification failure"))
		}
		return
	}
	return ErrUnsupportedAlgorithm
}

func (c *Certificate) CheckCRLSignature(crl *pkix.CertificateList) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).CheckCRLSignature called on nil"))
	}
	algo := getSignatureAlgorithmFromAI(crl.SignatureAlgorithm)
	_ = algo
	return c.CheckSignature(algo, crl.TBSCertList.Raw, crl.SignatureValue.RightAlign())
}

type UnhandledCriticalExtension struct {
}

func (h UnhandledCriticalExtension) Error() (rs string) {
	return string(moxierun.Lit("x509: unhandled critical extension"))
}

func (h UnhandledCriticalExtension) String() (rs string) { return string(h.Error()) }

type basicConstraints struct {
	IsCA       bool  `asn1:"optional"`
	MaxPathLen int32 `asn1:"optional,default:-1"`
}

type policyInformation struct {
	Policy asn1.ObjectIdentifier
}

var nameTypeEmail int32 = 1

var nameTypeDNS int32 = 2

var nameTypeURI int32 = 6

var nameTypeIP int32 = 7

type authorityInfoAccess struct {
	Method   asn1.ObjectIdentifier
	Location asn1.RawValue
}

type distributionPoint struct {
	DistributionPoint distributionPointName `asn1:"optional,tag:0"`
	Reason            asn1.BitString        `asn1:"optional,tag:1"`
	CRLIssuer         asn1.RawValue         `asn1:"optional,tag:2"`
}

type distributionPointName struct {
	FullName     []asn1.RawValue                `asn1:"optional,tag:0"`
	RelativeName [][]pkix.AttributeTypeAndValue `asn1:"optional,tag:1"`
}

func reverseBitsInAByte(in byte) (rn byte) {
	b1 := in>>4 | in<<4
	_ = b1
	b2 := b1>>2&0x33 | b1<<2&0xcc
	_ = b2
	b3 := b2>>1&0x55 | b2<<1&0xaa
	_ = b3
	return b3
}

func asn1BitLength(bitString []byte) (rn int32) {
	var bitLen int32 = int32(len(bitString)) * 8
	_ = bitLen
	for __moxie_i := range bitString {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		b := bitString[int32(len(bitString))-i-1]
		_ = b
		for bit := uint32(0); bit < 8; bit++ {
			if (b>>bit)&1 == 1 {
				return bitLen
			}
			bitLen--
		}
	}
	return 0
}

func _oidExtensionSubjectKeyId() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 14}
}

func _oidExtensionKeyUsage() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 15}
}

func _oidExtensionExtendedKeyUsage() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 37}
}

func _oidExtensionAuthorityKeyId() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 35}
}

func _oidExtensionBasicConstraints() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 19}
}

func _oidExtensionSubjectAltName() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 17}
}

func _oidExtensionCertificatePolicies() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 32}
}

func _oidExtensionNameConstraints() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 30}
}

func _oidExtensionCRLDistributionPoints() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 31}
}

func _oidExtensionAuthorityInfoAccess() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 1, 1}
}

func _oidExtensionCRLNumber() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 20}
}

func _oidExtensionReasonCode() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 29, 21}
}

func _oidAuthorityInfoAccessOcsp() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 48, 1}
}

func _oidAuthorityInfoAccessIssuers() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 48, 2}
}

func oidInExtensions(oid asn1.ObjectIdentifier, extensions []pkix.Extension) (rok bool) {
	for _, e := range extensions {
		_ = e
		if e.Id.Equal(oid) {
			return true
		}
	}
	return false
}

func marshalSANs(dnsNames [][]byte, emailAddresses [][]byte, ipAddresses []net.IP, uris []*url.URL) (derBytes []byte, err error) {
	var rawValues []asn1.RawValue
	_ = rawValues
	for _, name := range dnsNames {
		_ = name
		if err3 := isIA5String(name); err3 != nil {
			return nil, err3
		}
		rawValues = moxierun.Push(rawValues, asn1.RawValue{Tag: nameTypeDNS, Class: 2, Bytes: []byte(name)})
	}
	for _, email := range emailAddresses {
		_ = email
		if err2 := isIA5String(email); err2 != nil {
			return nil, err2
		}
		rawValues = moxierun.Push(rawValues, asn1.RawValue{Tag: nameTypeEmail, Class: 2, Bytes: []byte(email)})
	}
	for _, rawIP := range ipAddresses {
		_ = rawIP

		ip := rawIP.To4()
		_ = ip
		if moxierun.BytesEqual(ip, nil) {
			ip = rawIP
		}
		rawValues = moxierun.Push(rawValues, asn1.RawValue{Tag: nameTypeIP, Class: 2, Bytes: ip})
	}
	for _, uri := range uris {
		_ = uri
		uriStr := uri.String()
		_ = uriStr
		if err1 := isIA5String([]byte(uriStr)); err1 != nil {
			return nil, err1
		}
		rawValues = moxierun.Push(rawValues, asn1.RawValue{Tag: nameTypeURI, Class: 2, Bytes: []byte(uriStr)})
	}
	return asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(rawValues)), unsafe.Pointer(&rawValues))
}

func isIA5String(s []byte) (rerr error) {

	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] > 0x7F {
			return fmt.Errorf(moxierun.Lit("x509: %q cannot be encoded as an IA5String"), s)
		}
	}
	return nil
}

func _derLength(n int32) (rb []byte) {
	if n < 0x80 {
		return []byte([]byte{byte(n)})
	}
	var tmp []byte
	_ = tmp
	for n > 0 {
		tmp = moxierun.Push(tmp, byte(n&0xff))
		n >>= 8
	}
	rb = []byte{byte(0x80 | int32(len(tmp)))}
	for i := int32(int32(len(tmp)) - 1); i >= 0; i-- {
		rb = moxierun.Push(rb, tmp[i])
	}
	return []byte(rb)
}

func _derTagged(tag byte, content []byte) (rb []byte) {
	rb = moxierun.Push([]byte{tag}, _derLength(int32(int32(len(content))))...)
	rb = moxierun.Push(rb, content...)
	return []byte(rb)
}

func _derSequence(content []byte) (rb []byte) {
	return []byte(_derTagged(0x30, content))
}

func _ipAndMask(ipNet *net.IPNet) (rb []byte) {
	maskedIP := ipNet.IP.ApplyMask(ipNet.Mask)
	_ = maskedIP
	rb = make([]byte, 0, int32(len(maskedIP))+int32(len(ipNet.Mask)))
	rb = moxierun.Push(rb, []byte(maskedIP)...)
	rb = moxierun.Push(rb, []byte(ipNet.Mask)...)
	return []byte(rb)
}

func _serialiseConstraints(dns [][]byte, ips []*net.IPNet, emails [][]byte, uriDomains [][]byte) (der []byte, rerr error) {
	var body []byte
	_ = body
	for _, name := range dns {
		_ = name
		if rerr = isIA5String(name); rerr != nil {
			return nil, rerr
		}
		body = moxierun.Push(body, _derSequence(_derTagged(0x82, name))...)
	}
	for _, ipNet := range ips {
		_ = ipNet
		body = moxierun.Push(body, _derSequence(_derTagged(0x87, _ipAndMask(ipNet)))...)
	}
	for _, email := range emails {
		_ = email
		if rerr = isIA5String(email); rerr != nil {
			return nil, rerr
		}
		body = moxierun.Push(body, _derSequence(_derTagged(0x81, email))...)
	}
	for _, uriDomain := range uriDomains {
		_ = uriDomain
		if rerr = isIA5String(uriDomain); rerr != nil {
			return nil, rerr
		}
		body = moxierun.Push(body, _derSequence(_derTagged(0x86, uriDomain))...)
	}
	return []byte(_derSequence(body)), nil
}

func buildCertExtensions(template *Certificate, subjectIsEmpty bool, authorityKeyId []byte, subjectKeyId []byte) (ret []pkix.Extension, err error) {
	ret = make([]pkix.Extension, 10)
	var n int32 = 0
	_ = n
	if template.KeyUsage != 0 && !oidInExtensions(_oidExtensionKeyUsage(), template.ExtraExtensions) {
		ret[n], err = marshalKeyUsage(template.KeyUsage)
		if err != nil {
			return nil, err
		}
		n++
	}
	if (int32(len(template.ExtKeyUsage)) > 0 || int32(len(template.UnknownExtKeyUsage)) > 0) && !oidInExtensions(_oidExtensionExtendedKeyUsage(), template.ExtraExtensions) {
		ret[n], err = marshalExtKeyUsage(template.ExtKeyUsage, template.UnknownExtKeyUsage)
		if err != nil {
			return nil, err
		}
		n++
	}
	if template.BasicConstraintsValid && !oidInExtensions(_oidExtensionBasicConstraints(), template.ExtraExtensions) {
		ret[n], err = marshalBasicConstraints(template.IsCA, template.MaxPathLen, template.MaxPathLenZero)
		if err != nil {
			return nil, err
		}
		n++
	}
	if int32(len(subjectKeyId)) > 0 && !oidInExtensions(_oidExtensionSubjectKeyId(), template.ExtraExtensions) {
		ret[n].Id = _oidExtensionSubjectKeyId()
		ret[n].Value, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(subjectKeyId)), unsafe.Pointer(&subjectKeyId))
		if err != nil {
			return ret, err
		}
		n++
	}
	if int32(len(authorityKeyId)) > 0 && !oidInExtensions(_oidExtensionAuthorityKeyId(), template.ExtraExtensions) {
		ret[n].Id = _oidExtensionAuthorityKeyId()
		aki := authKeyId{authorityKeyId}
		_ = aki
		ret[n].Value, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(aki)), unsafe.Pointer(&aki))
		if err != nil {
			return ret, err
		}
		n++
	}
	if (int32(len(template.OCSPServer)) > 0 || int32(len(template.IssuingCertificateURL)) > 0) && !oidInExtensions(_oidExtensionAuthorityInfoAccess(), template.ExtraExtensions) {
		ret[n].Id = _oidExtensionAuthorityInfoAccess()
		var aiaValues []authorityInfoAccess
		_ = aiaValues
		for _, name := range template.OCSPServer {
			_ = name
			aiaValues = moxierun.Push(aiaValues, authorityInfoAccess{Method: _oidAuthorityInfoAccessOcsp(), Location: asn1.RawValue{Tag: 6, Class: 2, Bytes: []byte(name)}})
		}
		for _, name := range template.IssuingCertificateURL {
			_ = name
			aiaValues = moxierun.Push(aiaValues, authorityInfoAccess{Method: _oidAuthorityInfoAccessIssuers(), Location: asn1.RawValue{Tag: 6, Class: 2, Bytes: []byte(name)}})
		}
		ret[n].Value, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(aiaValues)), unsafe.Pointer(&aiaValues))
		if err != nil {
			return ret, err
		}
		n++
	}
	if (int32(len(template.DNSNames)) > 0 || int32(len(template.EmailAddresses)) > 0 || int32(len(template.IPAddresses)) > 0 || int32(len(template.URIs)) > 0) && !oidInExtensions(_oidExtensionSubjectAltName(), template.ExtraExtensions) {
		ret[n].Id = _oidExtensionSubjectAltName()

		ret[n].Critical = subjectIsEmpty
		ret[n].Value, err = marshalSANs(template.DNSNames, template.EmailAddresses, template.IPAddresses, template.URIs)
		if err != nil {
			return ret, err
		}
		n++
	}
	if int32(len(template.Policies)) > 0 && !oidInExtensions(_oidExtensionCertificatePolicies(), template.ExtraExtensions) {
		ret[n], err = marshalCertificatePolicies(template.Policies, template.PolicyIdentifiers)
		if err != nil {
			return nil, err
		}
		n++
	}
	if (int32(len(template.PermittedDNSDomains)) > 0 || int32(len(template.ExcludedDNSDomains)) > 0 || int32(len(template.PermittedIPRanges)) > 0 || int32(len(template.ExcludedIPRanges)) > 0 || int32(len(template.PermittedEmailAddresses)) > 0 || int32(len(template.ExcludedEmailAddresses)) > 0 || int32(len(template.PermittedURIDomains)) > 0 || int32(len(template.ExcludedURIDomains)) > 0) && !oidInExtensions(_oidExtensionNameConstraints(), template.ExtraExtensions) {
		ret[n].Id = _oidExtensionNameConstraints()
		ret[n].Critical = template.PermittedDNSDomainsCritical
		permitted, err2 := _serialiseConstraints(template.PermittedDNSDomains, template.PermittedIPRanges, template.PermittedEmailAddresses, template.PermittedURIDomains)
		_ = permitted
		_ = err2
		if err2 != nil {
			return nil, err2
		}
		excluded, err1 := _serialiseConstraints(template.ExcludedDNSDomains, template.ExcludedIPRanges, template.ExcludedEmailAddresses, template.ExcludedURIDomains)
		_ = excluded
		_ = err1
		if err1 != nil {
			return nil, err1
		}
		var ncBody []byte
		_ = ncBody
		if int32(len(permitted)) > 0 {
			ncBody = moxierun.Push(ncBody, _derTagged(0xa0, permitted)...)
		}
		if int32(len(excluded)) > 0 {
			ncBody = moxierun.Push(ncBody, _derTagged(0xa1, excluded)...)
		}
		ret[n].Value = _derSequence(ncBody)
		n++
	}
	if int32(len(template.CRLDistributionPoints)) > 0 && !oidInExtensions(_oidExtensionCRLDistributionPoints(), template.ExtraExtensions) {
		ret[n].Id = _oidExtensionCRLDistributionPoints()
		var crlDp []distributionPoint
		_ = crlDp
		for _, name := range template.CRLDistributionPoints {
			_ = name
			dp := distributionPoint{DistributionPoint: distributionPointName{FullName: []asn1.RawValue{{Tag: 6, Class: 2, Bytes: []byte(name)}}}}
			_ = dp
			crlDp = moxierun.Push(crlDp, dp)
		}
		ret[n].Value, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(crlDp)), unsafe.Pointer(&crlDp))
		if err != nil {
			return ret, err
		}
		n++
	}

	return moxierun.Clone(moxierun.Push(moxierun.Reslice(ret, int32(0), int32(n)), template.ExtraExtensions...)), nil
}

func marshalKeyUsage(ku KeyUsage) (rextension pkix.Extension, rerr error) {
	ext := pkix.Extension{Id: _oidExtensionKeyUsage(), Critical: true}
	_ = ext
	a := make([]byte, 2)
	_ = a
	a[0] = reverseBitsInAByte(byte(ku))
	a[1] = reverseBitsInAByte(byte(ku >> 8))
	var l int32 = 1
	_ = l
	if a[1] != 0 {
		l = 2
	}
	bitString := moxierun.Reslice(a, int32(0), int32(l))
	_ = bitString
	var err error
	_ = err
	bs := asn1.BitString{Bytes: bitString, BitLength: asn1BitLength(bitString)}
	_ = bs
	ext.Value, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(bs)), unsafe.Pointer(&bs))
	return moxierun.Clone(ext), err
}

func marshalExtKeyUsage(extUsages []ExtKeyUsage, unknownUsages []asn1.ObjectIdentifier) (rextension pkix.Extension, rerr error) {
	ext := pkix.Extension{Id: _oidExtensionExtendedKeyUsage()}
	_ = ext
	oids := make([]asn1.ObjectIdentifier, int32(len(extUsages))+int32(len(unknownUsages)))
	_ = oids
	for __moxie_i, u := range extUsages {
		_ = __moxie_i
		_ = u
		var i int32 = int32(__moxie_i)
		_ = i
		if oid, ok := oidFromExtKeyUsage(u); ok {
			oids[i] = oid
		} else {
			return moxierun.Clone(ext), errors.New(moxierun.Lit("x509: unknown extended key usage"))
		}
	}
	for i := int32(0); i < int32(int32(len(unknownUsages))); i++ {
		oids[int32(len(extUsages))+i] = unknownUsages[i]
	}
	var err error
	_ = err
	ext.Value, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(oids)), unsafe.Pointer(&oids))
	return moxierun.Clone(ext), err
}

func marshalBasicConstraints(isCA bool, maxPathLen int32, maxPathLenZero bool) (rextension pkix.Extension, rerr error) {
	ext := pkix.Extension{Id: _oidExtensionBasicConstraints(), Critical: true}
	_ = ext

	if maxPathLen == 0 && !maxPathLenZero {
		maxPathLen = -1
	}
	var err error
	_ = err
	bc := basicConstraints{isCA, maxPathLen}
	_ = bc
	ext.Value, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(bc)), unsafe.Pointer(&bc))
	return moxierun.Clone(ext), err
}

func marshalCertificatePolicies(policies []OID, policyIdentifiers []asn1.ObjectIdentifier) (rextension pkix.Extension, rerr error) {
	ext := pkix.Extension{Id: _oidExtensionCertificatePolicies()}
	_ = ext
	var body []byte
	_ = body
	for _, v := range policies {
		_ = v
		if int32(len(v.der)) == 0 {
			return moxierun.Clone(ext), errors.New(moxierun.Lit("invalid policy object identifier"))
		}
		body = moxierun.Push(body, _derSequence(_derTagged(0x06, v.der))...)
	}
	ext.Value = _derSequence(body)
	return moxierun.Clone(ext), nil
}

func buildCSRExtensions(template *CertificateRequest) (rextension []pkix.Extension, rerr error) {
	var ret []pkix.Extension
	_ = ret
	if (int32(len(template.DNSNames)) > 0 || int32(len(template.EmailAddresses)) > 0 || int32(len(template.IPAddresses)) > 0 || int32(len(template.URIs)) > 0) && !oidInExtensions(_oidExtensionSubjectAltName(), template.ExtraExtensions) {
		sanBytes, err := marshalSANs(template.DNSNames, template.EmailAddresses, template.IPAddresses, template.URIs)
		_ = sanBytes
		_ = err
		if err != nil {
			return nil, err
		}
		ret = moxierun.Push(ret, pkix.Extension{Id: _oidExtensionSubjectAltName(), Value: sanBytes})
	}
	return moxierun.Clone(moxierun.Push(ret, template.ExtraExtensions...)), nil
}

func marshalRDNSequence(rdn [][]pkix.AttributeTypeAndValue) (rb []byte, rerr error) {
	var err error
	_ = err
	var oidBytes, valueBytes, atvBytes, setBytes []byte
	_ = oidBytes
	_ = valueBytes
	_ = atvBytes
	_ = setBytes
	sets := make([]asn1.RawValue, int32(len(rdn)))
	_ = sets
	for __moxie_i, rdnSet := range rdn {
		_ = __moxie_i
		_ = rdnSet
		var i int32 = int32(__moxie_i)
		_ = i
		atvs := make([]asn1.RawValue, int32(len(rdnSet)))
		_ = atvs
		for __moxie_i, atv := range rdnSet {
			_ = __moxie_i
			_ = atv
			var j int32 = int32(__moxie_i)
			_ = j
			oidBytes, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(atv.Type)), unsafe.Pointer(&atv.Type))
			if err != nil {
				return nil, err
			}
			valueBytes, err = asn1.MarshalWithParams(moxierun.TypeDesc(reflect.TypeOf(atv.Value)), unsafe.Pointer(&atv.Value), moxierun.Lit("string"))
			if err != nil {
				return nil, err
			}
			fields := make([]asn1.RawValue, 2)
			_ = fields
			fields[0] = asn1.RawValue{FullBytes: oidBytes}
			fields[1] = asn1.RawValue{FullBytes: valueBytes}
			atvBytes, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(fields)), unsafe.Pointer(&fields))
			if err != nil {
				return nil, err
			}
			atvs[j] = asn1.RawValue{FullBytes: atvBytes}
		}
		setBytes, err = asn1.MarshalWithParams(moxierun.TypeDesc(reflect.TypeOf(atvs)), unsafe.Pointer(&atvs), moxierun.Lit("set"))
		if err != nil {
			return nil, err
		}
		sets[i] = asn1.RawValue{FullBytes: setBytes}
	}
	return asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(sets)), unsafe.Pointer(&sets))
}

func subjectBytes(cert *Certificate) (rb []byte, rerr error) {
	if int32(len(cert.RawSubject)) > 0 {
		return []byte(cert.RawSubject), nil
	}
	rdn := cert.Subject.ToRDNSequence()
	_ = rdn
	return marshalRDNSequence(rdn)
}

func signingParamsForKey(key crypto.Signer, sigAlgo SignatureAlgorithm) (rsignatureAlgorithm SignatureAlgorithm, ralgorithmIdentifier pkix.AlgorithmIdentifier, rerr error) {
	var ai pkix.AlgorithmIdentifier
	_ = ai
	var pubType PublicKeyAlgorithm
	_ = pubType
	var defaultAlgo SignatureAlgorithm
	_ = defaultAlgo
	switch pub := key.Public().(type) {
	case *rsa.PublicKey:
		pubType = RSA
		defaultAlgo = SHA256WithRSA
	case *ecdsa.PublicKey:
		pubType = ECDSA
		switch pub.Curve {
		case elliptic.P224(), elliptic.P256():
			defaultAlgo = ECDSAWithSHA256
		case elliptic.P384():
			defaultAlgo = ECDSAWithSHA384
		case elliptic.P521():
			defaultAlgo = ECDSAWithSHA512
		default:
			return 0, moxierun.Clone(ai), errors.New(moxierun.Lit("x509: unsupported elliptic curve"))
		}
	case *ed25519.PublicKey:
		pubType = Ed25519
		defaultAlgo = PureEd25519
	default:
		return 0, moxierun.Clone(ai), errors.New(moxierun.Lit("x509: only RSA, ECDSA and Ed25519 keys supported"))
	}
	if sigAlgo == 0 {
		sigAlgo = defaultAlgo
	}
	for _, details := range _signatureAlgorithmDetails() {
		_ = details
		if details.algo == sigAlgo {
			if details.pubKeyAlgo != pubType {
				return 0, moxierun.Clone(ai), errors.New(moxierun.Lit("x509: requested SignatureAlgorithm does not match private key type"))
			}
			if details.hash == crypto.MD5 {
				return 0, moxierun.Clone(ai), errors.New(moxierun.Lit("x509: signing with MD5 is not supported"))
			}
			return sigAlgo, moxierun.Clone(pkix.AlgorithmIdentifier{Algorithm: details.oid, Parameters: details.params}), nil
		}
	}
	return 0, moxierun.Clone(ai), errors.New(moxierun.Lit("x509: unknown SignatureAlgorithm"))
}

func signTBS(tbs []byte, key crypto.Signer, sigAlg SignatureAlgorithm, rand io.Reader) (rb []byte, rerr error) {
	hashFunc := sigAlg.hashFunc()
	_ = hashFunc
	var signerOpts crypto.SignerOpts = &hashFunc
	_ = signerOpts
	if sigAlg.isRSAPSS() {
		signerOpts = &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: hashFunc}
	}
	signature, err2 := crypto.SignMessage(key, rand, tbs, signerOpts)
	_ = signature
	_ = err2
	if err2 != nil {
		return nil, err2
	}

	if err1 := checkSignature(sigAlg, tbs, signature, key.Public(), true); err1 != nil {
		return nil, fmt.Errorf(moxierun.Lit("x509: signature returned by signer is invalid: %w"), err1)
	}
	return []byte(signature), nil
}

var emptyASN1Subject = moxierun.Lit("\x30\x00")

func CreateCertificate(rand io.Reader, template *Certificate, parent *Certificate, pub crypto.PublicKey, priv crypto.PrivateKey) (rb []byte, rerr error) {
	key, ok2 := priv.(crypto.Signer)
	_ = key
	_ = ok2
	if !ok2 {
		return nil, errors.New(moxierun.Lit("x509: certificate private key does not implement crypto.Signer"))
	}
	serialNumber := template.SerialNumber
	_ = serialNumber
	if serialNumber == nil {

		serialBytes := make([]byte, 20)
		_ = serialBytes
		if _, err1 := io.ReadFull(rand, serialBytes); err1 != nil {
			return nil, err1
		}

		serialBytes[0] &= 0b0111_1111
		serialNumber = func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(serialBytes)
		}()
	}

	if serialNumber.Sign() == -1 {
		return nil, errors.New(moxierun.Lit("x509: serial number must be positive"))
	}
	if template.BasicConstraintsValid && template.MaxPathLen < -1 {
		return nil, errors.New(moxierun.Lit("x509: invalid MaxPathLen, must be greater or equal to -1"))
	}
	if template.BasicConstraintsValid && !template.IsCA && template.MaxPathLen != -1 && (template.MaxPathLen != 0 || template.MaxPathLenZero) {
		return nil, errors.New(moxierun.Lit("x509: only CAs are allowed to specify MaxPathLen"))
	}
	signatureAlgorithm, algorithmIdentifier, err8 := signingParamsForKey(key, template.SignatureAlgorithm)
	_ = signatureAlgorithm
	_ = algorithmIdentifier
	_ = err8
	if err8 != nil {
		return nil, err8
	}
	publicKeyBytes, publicKeyAlgorithm, err7 := marshalPublicKey(pub)
	_ = publicKeyBytes
	_ = publicKeyAlgorithm
	_ = err7
	if err7 != nil {
		return nil, err7
	}
	if getPublicKeyAlgorithmFromOID(publicKeyAlgorithm.Algorithm) == UnknownPublicKeyAlgorithm {
		return nil, fmt.Errorf(moxierun.Lit("x509: unsupported public key type: %s"), publicKeyTypeName(pub))
	}
	asn1Issuer, err6 := subjectBytes(parent)
	_ = asn1Issuer
	_ = err6
	if err6 != nil {
		return nil, err6
	}
	asn1Subject, err5 := subjectBytes(template)
	_ = asn1Subject
	_ = err5
	if err5 != nil {
		return nil, err5
	}
	authorityKeyId := template.AuthorityKeyId
	_ = authorityKeyId
	if !bytes.Equal(asn1Issuer, asn1Subject) && int32(len(parent.SubjectKeyId)) > 0 {
		authorityKeyId = parent.SubjectKeyId
	}
	subjectKeyId := template.SubjectKeyId
	_ = subjectKeyId
	if int32(len(subjectKeyId)) == 0 && template.IsCA {

		h := sha256.Sum256(publicKeyBytes)
		_ = h
		subjectKeyId = moxierun.Reslice(h, int32(0), int32(20))
	}

	type privateKey interface {
		Equal(crypto.PublicKey) bool
	}

	if privPub, ok1 := key.Public().(privateKey); !ok1 {
		return nil, errors.New(moxierun.Lit("x509: internal error: supported public key does not implement Equal"))
	} else if parent.PublicKey != nil && !privPub.Equal(parent.PublicKey) {
		return nil, errors.New(moxierun.Lit("x509: provided PrivateKey doesn't match parent's PublicKey"))
	}
	extensions, err4 := buildCertExtensions(template, bytes.Equal(asn1Subject, emptyASN1Subject), authorityKeyId, subjectKeyId)
	_ = extensions
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	encodedPublicKey := asn1.BitString{BitLength: int32(len(publicKeyBytes)) * 8, Bytes: publicKeyBytes}
	_ = encodedPublicKey
	c := tbsCertificate{Version: 2, SerialNumber: serialNumber, SignatureAlgorithm: algorithmIdentifier, Issuer: asn1.RawValue{FullBytes: asn1Issuer}, Validity: validity{template.NotBefore.UTC(), template.NotAfter.UTC()}, Subject: asn1.RawValue{FullBytes: asn1Subject}, PublicKey: publicKeyInfo{asn1.RawContent{}, publicKeyAlgorithm, encodedPublicKey}, Extensions: extensions}
	_ = c
	tbsCertContents, err3 := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(c)), unsafe.Pointer(&c))
	_ = tbsCertContents
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	c.Raw = asn1.RawContent(tbsCertContents)
	signature, err2 := signTBS(tbsCertContents, key, signatureAlgorithm, rand)
	_ = signature
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	certBody := certificate{TBSCertificate: c, SignatureAlgorithm: algorithmIdentifier, SignatureValue: asn1.BitString{Bytes: signature, BitLength: int32(len(signature)) * 8}}
	_ = certBody
	return asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(certBody)), unsafe.Pointer(&certBody))
}

var pemCRLPrefix = moxierun.Lit("-----BEGIN X509 CRL")

var pemType = moxierun.Lit("X509 CRL")

func ParseCRL(crlBytes []byte) (rcertificateList *pkix.CertificateList, rerr error) {
	if bytes.HasPrefix(crlBytes, pemCRLPrefix) {
		block, _ := pem.Decode(crlBytes)
		_ = block
		if block != nil && moxierun.BytesEqual(block.Type, pemType) {
			crlBytes = block.Bytes
		}
	}
	return ParseDERCRL(crlBytes)
}

func ParseDERCRL(derBytes []byte) (rcertificateList *pkix.CertificateList, rerr error) {
	certList := &pkix.CertificateList{}
	_ = certList
	if rest, err := asn1.Unmarshal(derBytes, moxierun.TypeDesc(reflect.TypeOf(*certList)), unsafe.Pointer(certList)); err != nil {
		return nil, err
	} else if int32(len(rest)) != 0 {
		return nil, errors.New(moxierun.Lit("x509: trailing data after CRL"))
	}
	return certList, nil
}

func (c *Certificate) CreateCRL(rand io.Reader, priv crypto.PrivateKey, revokedCerts []pkix.RevokedCertificate, now time.Time, expiry time.Time) (crlBytes []byte, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).CreateCRL called on nil"))
	}
	key, ok := priv.(crypto.Signer)
	_ = key
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("x509: certificate private key does not implement crypto.Signer"))
	}
	signatureAlgorithm, algorithmIdentifier, err := signingParamsForKey(key, 0)
	_ = signatureAlgorithm
	_ = algorithmIdentifier
	_ = err
	if err != nil {
		return nil, err
	}

	revokedCertsUTC := make([]pkix.RevokedCertificate, int32(len(revokedCerts)))
	_ = revokedCertsUTC
	for __moxie_i, rc := range revokedCerts {
		_ = __moxie_i
		_ = rc
		var i int32 = int32(__moxie_i)
		_ = i
		rc.RevocationTime = rc.RevocationTime.UTC()
		revokedCertsUTC[i] = rc
	}
	tbsCertList := pkix.TBSCertificateList{Version: 1, Signature: algorithmIdentifier, Issuer: c.Subject.ToRDNSequence(), ThisUpdate: now.UTC(), NextUpdate: expiry.UTC(), RevokedCertificates: revokedCertsUTC}
	_ = tbsCertList

	if int32(len(c.SubjectKeyId)) > 0 {
		var aki pkix.Extension
		_ = aki
		aki.Id = _oidExtensionAuthorityKeyId()
		aki2 := authKeyId{Id: c.SubjectKeyId}
		_ = aki2
		aki.Value, err = asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(aki2)), unsafe.Pointer(&aki2))
		if err != nil {
			return nil, err
		}
		tbsCertList.Extensions = moxierun.Push(tbsCertList.Extensions, aki)
	}
	tbsCertListContents, err := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(tbsCertList)), unsafe.Pointer(&tbsCertList))
	_ = tbsCertListContents
	_ = err
	if err != nil {
		return nil, err
	}
	tbsCertList.Raw = asn1.RawContent(tbsCertListContents)
	signature, err := signTBS(tbsCertListContents, key, signatureAlgorithm, rand)
	_ = signature
	_ = err
	if err != nil {
		return nil, err
	}
	cl := pkix.CertificateList{TBSCertList: tbsCertList, SignatureAlgorithm: algorithmIdentifier, SignatureValue: asn1.BitString{Bytes: signature, BitLength: int32(len(signature)) * 8}}
	_ = cl
	return asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(cl)), unsafe.Pointer(&cl))
}

type CertificateRequest struct {
	Raw                      []byte
	RawTBSCertificateRequest []byte
	RawSubjectPublicKeyInfo  []byte
	RawSubject               []byte
	Version                  int32
	Signature                []byte
	SignatureAlgorithm       SignatureAlgorithm
	PublicKeyAlgorithm       PublicKeyAlgorithm
	PublicKey                crypto.PublicKey
	Subject                  pkix.Name
	Attributes               []pkix.AttributeTypeAndValueSET
	Extensions               []pkix.Extension
	ExtraExtensions          []pkix.Extension
	DNSNames                 [][]byte
	EmailAddresses           [][]byte
	IPAddresses              []net.IP
	URIs                     []*url.URL
}

type tbsCertificateRequest struct {
	Raw           asn1.RawContent
	Version       int32
	Subject       asn1.RawValue
	PublicKey     publicKeyInfo
	RawAttributes []asn1.RawValue `asn1:"tag:0"`
}

type certificateRequest struct {
	Raw                asn1.RawContent
	TBSCSR             tbsCertificateRequest
	SignatureAlgorithm pkix.AlgorithmIdentifier
	SignatureValue     asn1.BitString
}

func _oidExtensionRequest() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 14}
}

func newRawAttributes(attributes []pkix.AttributeTypeAndValueSET) (rrawValue []asn1.RawValue, rerr error) {
	var rawAttributes []asn1.RawValue
	_ = rawAttributes
	b, err := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(attributes)), unsafe.Pointer(&attributes))
	_ = b
	_ = err
	if err != nil {
		return nil, err
	}
	rest, err := asn1.Unmarshal(b, moxierun.TypeDesc(reflect.TypeOf(rawAttributes)), unsafe.Pointer(&rawAttributes))
	_ = rest
	_ = err
	if err != nil {
		return nil, err
	}
	if int32(len(rest)) != 0 {
		return nil, errors.New(moxierun.Lit("x509: failed to unmarshal raw CSR Attributes"))
	}
	return moxierun.Clone(rawAttributes), nil
}

func parseRawAttributes(rawAttributes []asn1.RawValue) (rattributeTypeAndValueSET []pkix.AttributeTypeAndValueSET) {
	var attributes []pkix.AttributeTypeAndValueSET
	_ = attributes
	for _, rawAttr := range rawAttributes {
		_ = rawAttr
		var attr pkix.AttributeTypeAndValueSET
		_ = attr
		rest, err := asn1.Unmarshal(rawAttr.FullBytes, moxierun.TypeDesc(reflect.TypeOf(attr)), unsafe.Pointer(&attr))
		_ = rest
		_ = err

		if err == nil && int32(len(rest)) == 0 {
			attributes = moxierun.Push(attributes, attr)
		}
	}
	return attributes
}

func parseCSRExtensions(rawAttributes []asn1.RawValue) (rextension []pkix.Extension, rerr error) {

	type pkcs10Attribute struct {
		Id     asn1.ObjectIdentifier
		Values []asn1.RawValue `asn1:"set"`
	}

	var ret []pkix.Extension
	_ = ret
	requestedExts := map[string]bool{}
	_ = requestedExts
	for _, rawAttr := range rawAttributes {
		_ = rawAttr
		var attr pkcs10Attribute
		_ = attr
		if rest, err := asn1.Unmarshal(rawAttr.FullBytes, moxierun.TypeDesc(reflect.TypeOf(attr)), unsafe.Pointer(&attr)); err != nil || int32(len(rest)) != 0 || int32(len(attr.Values)) == 0 {

			continue
		}
		if !attr.Id.Equal(_oidExtensionRequest()) {
			continue
		}
		var extensions []pkix.Extension
		_ = extensions
		if _, err := asn1.Unmarshal(attr.Values[0].FullBytes, moxierun.TypeDesc(reflect.TypeOf(extensions)), unsafe.Pointer(&extensions)); err != nil {
			return nil, err
		}
		for _, ext := range extensions {
			_ = ext
			oidStr := ext.Id.String()
			_ = oidStr
			if requestedExts[string(oidStr)] {
				return nil, errors.New(moxierun.Lit("x509: certificate request contains duplicate requested extensions"))
			}
			requestedExts[string(oidStr)] = true
		}
		ret = moxierun.Push(ret, extensions...)
	}
	return moxierun.Clone(ret), nil
}

func CreateCertificateRequest(rand io.Reader, template *CertificateRequest, priv crypto.PrivateKey) (csr []byte, err error) {
	key, ok := priv.(crypto.Signer)
	_ = key
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("x509: certificate private key does not implement crypto.Signer"))
	}
	signatureAlgorithm, algorithmIdentifier, err7 := signingParamsForKey(key, template.SignatureAlgorithm)
	_ = signatureAlgorithm
	_ = algorithmIdentifier
	_ = err7
	if err7 != nil {
		return nil, err7
	}
	var publicKeyBytes []byte
	_ = publicKeyBytes
	var publicKeyAlgorithm pkix.AlgorithmIdentifier
	_ = publicKeyAlgorithm
	publicKeyBytes, publicKeyAlgorithm, err7 = marshalPublicKey(key.Public())
	if err7 != nil {
		return nil, err7
	}
	extensions, err6 := buildCSRExtensions(template)
	_ = extensions
	_ = err6
	if err6 != nil {
		return nil, err6
	}

	attributes := make([]pkix.AttributeTypeAndValueSET, 0, int32(len(template.Attributes)))
	_ = attributes
	for _, attr := range template.Attributes {
		_ = attr
		values := make([][]pkix.AttributeTypeAndValue, int32(len(attr.Value)))
		_ = values
		copy(values, attr.Value)
		attributes = moxierun.Push(attributes, pkix.AttributeTypeAndValueSET{Type: attr.Type, Value: values})
	}
	extensionsAppended := false
	_ = extensionsAppended
	if int32(len(extensions)) > 0 {

		for _, atvSet := range attributes {
			_ = atvSet
			if !atvSet.Type.Equal(_oidExtensionRequest()) || int32(len(atvSet.Value)) == 0 {
				continue
			}

			specifiedExtensions := map[string]bool{}
			_ = specifiedExtensions
			for _, atvs := range atvSet.Value {
				_ = atvs
				for _, atv := range atvs {
					_ = atv
					specifiedExtensions[string(atv.Type.String())] = true
				}
			}
			newValue := make([]pkix.AttributeTypeAndValue, 0, int32(len(atvSet.Value[0]))+int32(len(extensions)))
			_ = newValue
			newValue = moxierun.Push(newValue, atvSet.Value[0]...)
			for _, e := range extensions {
				_ = e
				if specifiedExtensions[string(e.Id.String())] {

					continue
				}
				newValue = moxierun.Push(newValue, pkix.AttributeTypeAndValue{Type: e.Id, Value: e.Value})

			}
			atvSet.Value[0] = newValue
			extensionsAppended = true
			break
		}
	}
	rawAttributes, err5 := newRawAttributes(attributes)
	_ = rawAttributes
	_ = err5
	if err5 != nil {
		return nil, err5
	}

	if int32(len(extensions)) > 0 && !extensionsAppended {
		attr := struct {
			Type  asn1.ObjectIdentifier
			Value [][]pkix.Extension `asn1:"set"`
		}{Type: _oidExtensionRequest(), Value: [][]pkix.Extension{extensions}}
		_ = attr
		b, err2 := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(attr)), unsafe.Pointer(&attr))
		_ = b
		_ = err2
		if err2 != nil {
			return nil, errors.New(moxierun.Concat(moxierun.Lit("x509: failed to serialise extensions attribute: "), []byte(err2.Error())))
		}
		var rawValue asn1.RawValue
		_ = rawValue
		if _, err1 := asn1.Unmarshal(b, moxierun.TypeDesc(reflect.TypeOf(rawValue)), unsafe.Pointer(&rawValue)); err1 != nil {
			return nil, err1
		}
		rawAttributes = moxierun.Push(rawAttributes, rawValue)
	}
	asn1Subject := template.RawSubject
	_ = asn1Subject
	if int32(len(asn1Subject)) == 0 {
		rdn := template.Subject.ToRDNSequence()
		_ = rdn
		asn1Subject, err5 = marshalRDNSequence(rdn)
		if err5 != nil {
			return nil, err5
		}
	}
	tbsCSR := tbsCertificateRequest{Version: 0, Subject: asn1.RawValue{FullBytes: asn1Subject}, PublicKey: publicKeyInfo{Algorithm: publicKeyAlgorithm, PublicKey: asn1.BitString{Bytes: publicKeyBytes, BitLength: int32(len(publicKeyBytes)) * 8}}, RawAttributes: rawAttributes}
	_ = tbsCSR

	tbsCSRContents, err4 := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(tbsCSR)), unsafe.Pointer(&tbsCSR))
	_ = tbsCSRContents
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	tbsCSR.Raw = asn1.RawContent(tbsCSRContents)
	signature, err3 := signTBS(tbsCSRContents, key, signatureAlgorithm, rand)
	_ = signature
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	csrBody := certificateRequest{TBSCSR: tbsCSR, SignatureAlgorithm: algorithmIdentifier, SignatureValue: asn1.BitString{Bytes: signature, BitLength: int32(len(signature)) * 8}}
	_ = csrBody
	return asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(csrBody)), unsafe.Pointer(&csrBody))
}

func ParseCertificateRequest(asn1Data []byte) (rcertificateRequest *CertificateRequest, rerr error) {
	var csr certificateRequest
	_ = csr
	rest, err := asn1.Unmarshal(asn1Data, moxierun.TypeDesc(reflect.TypeOf(csr)), unsafe.Pointer(&csr))
	_ = rest
	_ = err
	if err != nil {
		return nil, err
	} else if int32(len(rest)) != 0 {
		return nil, &asn1.SyntaxError{Msg: moxierun.Lit("trailing data")}
	}
	return parseCertificateRequest(&csr)
}

func parseCertificateRequest(in *certificateRequest) (rcertificateRequest *CertificateRequest, rerr error) {
	out := &CertificateRequest{Raw: in.Raw, RawTBSCertificateRequest: in.TBSCSR.Raw, RawSubjectPublicKeyInfo: in.TBSCSR.PublicKey.Raw, RawSubject: in.TBSCSR.Subject.FullBytes, Signature: in.SignatureValue.RightAlign(), SignatureAlgorithm: getSignatureAlgorithmFromAI(in.SignatureAlgorithm), PublicKeyAlgorithm: getPublicKeyAlgorithmFromOID(in.TBSCSR.PublicKey.Algorithm.Algorithm), Version: in.TBSCSR.Version, Attributes: parseRawAttributes(in.TBSCSR.RawAttributes)}
	_ = out
	var err2 error
	_ = err2
	if out.PublicKeyAlgorithm != UnknownPublicKeyAlgorithm {
		out.PublicKey, err2 = parsePublicKey(&in.TBSCSR.PublicKey)
		if err2 != nil {
			return nil, err2
		}
	}
	var subject [][]pkix.AttributeTypeAndValue
	_ = subject
	if rest, err1 := asn1.Unmarshal(in.TBSCSR.Subject.FullBytes, moxierun.TypeDesc(reflect.TypeOf(subject)), unsafe.Pointer(&subject)); err1 != nil {
		return nil, err1
	} else if int32(len(rest)) != 0 {
		return nil, errors.New(moxierun.Lit("x509: trailing data after X.509 Subject"))
	}
	out.Subject.FillFromRDNSequence(&subject)
	if out.Extensions, err2 = parseCSRExtensions(in.TBSCSR.RawAttributes); err2 != nil {
		return nil, err2
	}
	for _, extension := range out.Extensions {
		_ = extension
		switch {
		case extension.Id.Equal(_oidExtensionSubjectAltName()):
			out.DNSNames, out.EmailAddresses, out.IPAddresses, out.URIs, err2 = parseSANExtension(extension.Value)
			if err2 != nil {
				return nil, err2
			}
		}
	}
	return out, nil
}

func (c *CertificateRequest) CheckSignature() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertificateRequest).CheckSignature called on nil"))
	}
	return checkSignature(c.SignatureAlgorithm, c.RawTBSCertificateRequest, c.Signature, c.PublicKey, true)
}

type RevocationListEntry struct {
	Raw             []byte
	SerialNumber    *big.Int
	RevocationTime  time.Time
	ReasonCode      int32
	Extensions      []pkix.Extension
	ExtraExtensions []pkix.Extension
}

type RevocationList struct {
	Raw                       []byte
	RawTBSRevocationList      []byte
	RawIssuer                 []byte
	Issuer                    pkix.Name
	AuthorityKeyId            []byte
	Signature                 []byte
	SignatureAlgorithm        SignatureAlgorithm
	RevokedCertificateEntries []RevocationListEntry
	RevokedCertificates       []pkix.RevokedCertificate
	Number                    *big.Int
	ThisUpdate                time.Time
	NextUpdate                time.Time
	Extensions                []pkix.Extension
	ExtraExtensions           []pkix.Extension
}

type certificateList struct {
	TBSCertList        tbsCertificateList
	SignatureAlgorithm pkix.AlgorithmIdentifier
	SignatureValue     asn1.BitString
}

type tbsCertificateList struct {
	Raw                 asn1.RawContent
	Version             int32 `asn1:"optional,default:0"`
	Signature           pkix.AlgorithmIdentifier
	Issuer              asn1.RawValue
	ThisUpdate          time.Time
	NextUpdate          time.Time                 `asn1:"optional"`
	RevokedCertificates []pkix.RevokedCertificate `asn1:"optional"`
	Extensions          []pkix.Extension          `asn1:"tag:0,optional,explicit"`
}

func CreateRevocationList(rand io.Reader, template *RevocationList, issuer *Certificate, priv crypto.Signer) (rb []byte, rerr error) {
	if template == nil {
		return nil, errors.New(moxierun.Lit("x509: template can not be nil"))
	}
	if issuer == nil {
		return nil, errors.New(moxierun.Lit("x509: issuer can not be nil"))
	}
	if (issuer.KeyUsage & KeyUsageCRLSign) == 0 {
		return nil, errors.New(moxierun.Lit("x509: issuer must have the crlSign key usage bit set"))
	}
	if int32(len(issuer.SubjectKeyId)) == 0 {
		return nil, errors.New(moxierun.Lit("x509: issuer certificate doesn't contain a subject key identifier"))
	}
	if template.NextUpdate.Before(template.ThisUpdate) {
		return nil, errors.New(moxierun.Lit("x509: template.ThisUpdate is after template.NextUpdate"))
	}
	if template.Number == nil {
		return nil, errors.New(moxierun.Lit("x509: template contains nil Number field"))
	}
	signatureAlgorithm, algorithmIdentifier, err7 := signingParamsForKey(priv, template.SignatureAlgorithm)
	_ = signatureAlgorithm
	_ = algorithmIdentifier
	_ = err7
	if err7 != nil {
		return nil, err7
	}
	var revokedCerts []pkix.RevokedCertificate
	_ = revokedCerts

	if int32(len(template.RevokedCertificates)) > 0 && int32(len(template.RevokedCertificateEntries)) == 0 {

		revokedCerts = make([]pkix.RevokedCertificate, int32(len(template.RevokedCertificates)))
		for __moxie_i, rc := range template.RevokedCertificates {
			_ = __moxie_i
			_ = rc
			var i int32 = int32(__moxie_i)
			_ = i
			rc.RevocationTime = rc.RevocationTime.UTC()
			revokedCerts[i] = rc
		}
	} else {

		revokedCerts = make([]pkix.RevokedCertificate, int32(len(template.RevokedCertificateEntries)))
		for __moxie_i, rce := range template.RevokedCertificateEntries {
			_ = __moxie_i
			_ = rce
			var i int32 = int32(__moxie_i)
			_ = i
			if rce.SerialNumber == nil {
				return nil, errors.New(moxierun.Lit("x509: template contains entry with nil SerialNumber field"))
			}
			if rce.RevocationTime.IsZero() {
				return nil, errors.New(moxierun.Lit("x509: template contains entry with zero RevocationTime field"))
			}
			rc := pkix.RevokedCertificate{SerialNumber: rce.SerialNumber, RevocationTime: rce.RevocationTime.UTC()}
			_ = rc

			exts := make([]pkix.Extension, 0, int32(len(rce.ExtraExtensions)))
			_ = exts
			for _, ext := range rce.ExtraExtensions {
				_ = ext
				if ext.Id.Equal(_oidExtensionReasonCode()) {
					return nil, errors.New(moxierun.Lit("x509: template contains entry with ReasonCode ExtraExtension; use ReasonCode field instead"))
				}
				exts = moxierun.Push(exts, ext)
			}

			if rce.ReasonCode != 0 {
				en := asn1.Enumerated(rce.ReasonCode)
				_ = en
				reasonBytes, err1 := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(en)), unsafe.Pointer(&en))
				_ = reasonBytes
				_ = err1
				if err1 != nil {
					return nil, err1
				}
				exts = moxierun.Push(exts, pkix.Extension{Id: _oidExtensionReasonCode(), Value: reasonBytes})
			}
			if int32(len(exts)) > 0 {
				rc.Extensions = exts
			}
			revokedCerts[i] = rc
		}
	}
	akiBody := authKeyId{Id: issuer.SubjectKeyId}
	_ = akiBody
	aki, err6 := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(akiBody)), unsafe.Pointer(&akiBody))
	_ = aki
	_ = err6
	if err6 != nil {
		return nil, err6
	}
	if numBytes := template.Number.Bytes(); int32(len(numBytes)) > 20 || (int32(len(numBytes)) == 20 && numBytes[0]&0x80 != 0) {
		return nil, errors.New(moxierun.Lit("x509: CRL number exceeds 20 octets"))
	}
	crlNum, err5 := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(template.Number)), unsafe.Pointer(&template.Number))
	_ = crlNum
	_ = err5
	if err5 != nil {
		return nil, err5
	}

	issuerSubject, err4 := subjectBytes(issuer)
	_ = issuerSubject
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	tbsCertList := tbsCertificateList{Version: 1, Signature: algorithmIdentifier, Issuer: asn1.RawValue{FullBytes: issuerSubject}, ThisUpdate: template.ThisUpdate.UTC(), NextUpdate: template.NextUpdate.UTC(), Extensions: []pkix.Extension{{Id: _oidExtensionAuthorityKeyId(), Value: aki}, {Id: _oidExtensionCRLNumber(), Value: crlNum}}}
	_ = tbsCertList

	if int32(len(revokedCerts)) > 0 {
		tbsCertList.RevokedCertificates = revokedCerts
	}
	if int32(len(template.ExtraExtensions)) > 0 {
		tbsCertList.Extensions = moxierun.Push(tbsCertList.Extensions, template.ExtraExtensions...)
	}
	tbsCertListContents, err3 := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(tbsCertList)), unsafe.Pointer(&tbsCertList))
	_ = tbsCertListContents
	_ = err3
	if err3 != nil {
		return nil, err3
	}

	tbsCertList.Raw = asn1.RawContent(tbsCertListContents)
	signature, err2 := signTBS(tbsCertListContents, priv, signatureAlgorithm, rand)
	_ = signature
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	clBody := certificateList{TBSCertList: tbsCertList, SignatureAlgorithm: algorithmIdentifier, SignatureValue: asn1.BitString{Bytes: signature, BitLength: int32(len(signature)) * 8}}
	_ = clBody
	return asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(clBody)), unsafe.Pointer(&clBody))
}

func (rl *RevocationList) CheckSignatureFrom(parent *Certificate) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*RevocationList).CheckSignatureFrom called on nil"))
	}
	if parent.Version == 3 && !parent.BasicConstraintsValid || parent.BasicConstraintsValid && !parent.IsCA {
		return &ConstraintViolationError{}
	}
	if parent.KeyUsage != 0 && parent.KeyUsage&KeyUsageCRLSign == 0 {
		return &ConstraintViolationError{}
	}
	if parent.PublicKeyAlgorithm == UnknownPublicKeyAlgorithm {
		return ErrUnsupportedAlgorithm
	}
	return parent.CheckSignature(rl.SignatureAlgorithm, rl.RawTBSRevocationList, rl.Signature)
}

func publicKeyTypeName(k crypto.PublicKey) (n []byte) {
	switch k.(type) {
	case *rsa.PublicKey:
		return moxierun.Lit("rsa.PublicKey")
	case *ecdsa.PublicKey:
		return moxierun.Lit("ecdsa.PublicKey")
	case *ed25519.PublicKey:
		return moxierun.Lit("ed25519.PublicKey")
	case *ecdh.PublicKey:
		return moxierun.Lit("ecdh.PublicKey")
	case *dsa.PublicKey:
		return moxierun.Lit("dsa.PublicKey")
	}
	return moxierun.Lit("unknown")
}

var publicKeyAlgoNameTbl [][]byte

func _publicKeyAlgoName() (r [][]byte) { return publicKeyAlgoNameTbl }

//mxtogo:generated stringer
func (v pkixPublicKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certificate) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v tbsCertificate) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dsaAlgorithmParameters) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v validity) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v publicKeyInfo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v authKeyId) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pssParameters) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Certificate) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PolicyMapping) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v basicConstraints) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v policyInformation) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v authorityInfoAccess) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v distributionPoint) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v distributionPointName) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CertificateRequest) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v tbsCertificateRequest) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certificateRequest) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v RevocationListEntry) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v RevocationList) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certificateList) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v tbsCertificateList) String() string {
	return string(moxierun.Render(v))
}
