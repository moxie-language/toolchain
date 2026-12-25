package tls

import (
	"moxieout/crypto"
	"moxieout/crypto/ecdh"
	"moxieout/crypto/md5"
	"moxieout/crypto/rsa"
	"moxieout/crypto/sha1"
	"moxieout/crypto/x509"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/slices"
)

type keyAgreement interface {
	generateServerKeyExchange(*Config, *Certificate, *clientHelloMsg, *serverHelloMsg) (*serverKeyExchangeMsg, error)
	processClientKeyExchange(*Config, *Certificate, *clientKeyExchangeMsg, uint16) ([]byte, error)
	processServerKeyExchange(*Config, *clientHelloMsg, *serverHelloMsg, *x509.Certificate, *serverKeyExchangeMsg) error
	generateClientKeyExchange(*Config, *clientHelloMsg, *x509.Certificate) ([]byte, *clientKeyExchangeMsg, error)
}

var errClientKeyExchange error

var errServerKeyExchange error

type rsaKeyAgreement struct {
}

func (ka rsaKeyAgreement) generateServerKeyExchange(config *Config, cert *Certificate, clientHello *clientHelloMsg, hello *serverHelloMsg) (rserverKeyExchangeMsg *serverKeyExchangeMsg, rerr error) {
	return nil, nil
}

func (ka rsaKeyAgreement) processClientKeyExchange(config *Config, cert *Certificate, ckx *clientKeyExchangeMsg, version uint16) (rb []byte, rerr error) {
	if int32(len(ckx.ciphertext)) < 2 {
		return nil, errClientKeyExchange
	}
	ciphertextLen := int32(ckx.ciphertext[0])<<8 | int32(ckx.ciphertext[1])
	_ = ciphertextLen
	if ciphertextLen != int32(len(ckx.ciphertext))-2 {
		return nil, errClientKeyExchange
	}
	ciphertext := moxierun.Reslice(ckx.ciphertext, int32(2), int32(len(ckx.ciphertext)))
	_ = ciphertext
	priv, ok := cert.PrivateKey.(crypto.Decrypter)
	_ = priv
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("tls: certificate private key does not implement crypto.Decrypter"))
	}

	preMasterSecret, err := priv.Decrypt(config.rand(), ciphertext, &rsa.PKCS1v15DecryptOptions{SessionKeyLen: 48})
	_ = preMasterSecret
	_ = err
	if err != nil {
		return nil, err
	}

	return []byte(preMasterSecret), nil
}

func (ka rsaKeyAgreement) processServerKeyExchange(config *Config, clientHello *clientHelloMsg, serverHello *serverHelloMsg, cert *x509.Certificate, skx *serverKeyExchangeMsg) (rerr error) {
	return errors.New(moxierun.Lit("tls: unexpected ServerKeyExchange"))
}

func (ka rsaKeyAgreement) generateClientKeyExchange(config *Config, clientHello *clientHelloMsg, cert *x509.Certificate) (rb []byte, rclientKeyExchangeMsg *clientKeyExchangeMsg, rerr error) {
	preMasterSecret := make([]byte, 48)
	_ = preMasterSecret
	preMasterSecret[0] = byte(clientHello.vers >> 8)
	preMasterSecret[1] = byte(clientHello.vers)

	randBytes := make([]byte, 46)
	_ = randBytes
	if _, rerr2 := io.ReadFull(config.rand(), randBytes); rerr2 != nil {
		return nil, nil, rerr2
	}
	for i := int32(0); i < 46; i++ {
		preMasterSecret[i+2] = randBytes[i]
	}
	rsaKey, ok := cert.PublicKey.(*rsa.PublicKey)
	_ = rsaKey
	_ = ok
	if !ok {
		return nil, nil, errors.New(moxierun.Lit("tls: server certificate contains incorrect key type for selected ciphersuite"))
	}
	encrypted, err := rsa.EncryptPKCS1v15(config.rand(), rsaKey, preMasterSecret)
	_ = encrypted
	_ = err
	if err != nil {
		return nil, nil, err
	}
	ckx := &clientKeyExchangeMsg{}
	_ = ckx
	ckx.ciphertext = make([]byte, int32(len(encrypted))+2)
	ckx.ciphertext[0] = byte(int32(len(encrypted)) >> 8)
	ckx.ciphertext[1] = byte(int32(len(encrypted)))
	mxutil.CopyAt(ckx.ciphertext, 2, encrypted)
	return []byte(preMasterSecret), ckx, nil
}

func sha1Hash(parts [][]byte) (rb []byte) {
	hsha1 := sha1.New()
	_ = hsha1
	for _, slice := range parts {
		_ = slice
		hsha1.Write(slice)
	}
	return []byte(hsha1.Sum(nil))
}

func md5SHA1Hash(parts [][]byte) (rb []byte) {
	md5sha1 := make([]byte, md5.Size+sha1.Size)
	_ = md5sha1
	hmd5 := md5.New()
	_ = hmd5
	for _, slice := range parts {
		_ = slice
		hmd5.Write(slice)
	}
	copy(md5sha1, hmd5.Sum(nil))
	mxutil.CopyAt(md5sha1, md5.Size, sha1Hash(parts))
	return []byte(md5sha1)
}

func hashForServerKeyExchange(sigType uint8, parts ...[]byte) (rb []byte) {
	if sigType == signatureECDSA {
		return []byte(sha1Hash(parts))
	}
	return []byte(md5SHA1Hash(parts))
}

type ecdheKeyAgreement struct {
	version            uint16
	isRSA              bool
	ckx                *clientKeyExchangeMsg
	preMasterSecret    []byte
	curveID            CurveID
	signatureAlgorithm SignatureScheme
	key                *ecdh.PrivateKey
}

func (ka *ecdheKeyAgreement) generateServerKeyExchange(config *Config, cert *Certificate, clientHello *clientHelloMsg, hello *serverHelloMsg) (rserverKeyExchangeMsg *serverKeyExchangeMsg, rerr error) {
	if ka == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ecdheKeyAgreement).generateServerKeyExchange called on nil"))
	}
	for _, c := range clientHello.supportedCurves {
		_ = c
		if config.supportsCurve(ka.version, c) {
			ka.curveID = c
			break
		}
	}
	if ka.curveID == 0 {
		return nil, errors.New(moxierun.Lit("tls: no supported elliptic curves offered"))
	}
	if _, ok2 := curveForCurveID(ka.curveID); !ok2 {
		return nil, errors.New(moxierun.Lit("tls: CurvePreferences includes unsupported curve"))
	}
	key, err3 := generateECDHEKey(config.rand(), ka.curveID)
	_ = key
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	ka.key = key

	ecdhePublic := func() []byte {
		__moxie_recv := key.PublicKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()
	_ = ecdhePublic
	serverECDHEParams := make([]byte, 1+2+1+int32(len(ecdhePublic)))
	_ = serverECDHEParams
	serverECDHEParams[0] = 3
	serverECDHEParams[1] = byte(ka.curveID >> 8)
	serverECDHEParams[2] = byte(ka.curveID)
	serverECDHEParams[3] = byte(int32(len(ecdhePublic)))
	mxutil.CopyAt(serverECDHEParams, 4, ecdhePublic)
	priv, ok1 := cert.PrivateKey.(crypto.Signer)
	_ = priv
	_ = ok1
	if !ok1 {
		return nil, fmt.Errorf(moxierun.Lit("tls: certificate private key of type %s does not implement crypto.Signer"), privateKeyName(cert.PrivateKey))
	}
	var sig []byte
	_ = sig
	if ka.version >= VersionTLS12 {
		ka.signatureAlgorithm, err3 = selectSignatureScheme(ka.version, cert, clientHello.supportedSignatureAlgorithms)
		if err3 != nil {
			return nil, err3
		}
		sigType, sigHash, err2 := typeAndHashFromSignatureScheme(ka.signatureAlgorithm)
		_ = sigType
		_ = sigHash
		_ = err2
		if err2 != nil {
			return nil, err2
		}
		signed := slices.Concat(clientHello.random, hello.random, serverECDHEParams)
		_ = signed
		if (sigType == signaturePKCS1v15 || sigType == signatureRSAPSS) != ka.isRSA {
			return nil, errors.New(moxierun.Lit("tls: certificate cannot be used with the selected cipher suite"))
		}
		signOpts := crypto.SignerOpts(&sigHash)
		_ = signOpts
		if sigType == signatureRSAPSS {
			signOpts = &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: sigHash}
		}
		sig, err2 = crypto.SignMessage(priv, config.rand(), signed, signOpts)
		if err2 != nil {
			return nil, errors.New(moxierun.Concat(moxierun.Lit("tls: failed to sign ECDHE parameters: "), []byte(err2.Error())))
		}
	} else {
		sigType, sigHash, err1 := legacyTypeAndHashFromPublicKey(priv.Public())
		_ = sigType
		_ = sigHash
		_ = err1
		if err1 != nil {
			return nil, err1
		}
		signed := hashForServerKeyExchange(sigType, clientHello.random, hello.random, serverECDHEParams)
		_ = signed
		if (sigType == signaturePKCS1v15) != ka.isRSA {
			return nil, errors.New(moxierun.Lit("tls: certificate cannot be used with the selected cipher suite"))
		}
		sig, err1 = priv.Sign(config.rand(), signed, &sigHash)
		if err1 != nil {
			return nil, errors.New(moxierun.Concat(moxierun.Lit("tls: failed to sign ECDHE parameters: "), []byte(err1.Error())))
		}
	}
	skx := &serverKeyExchangeMsg{}
	_ = skx
	var sigAndHashLen int32 = 0
	_ = sigAndHashLen
	if ka.version >= VersionTLS12 {
		sigAndHashLen = 2
	}
	skx.key = make([]byte, int32(len(serverECDHEParams))+sigAndHashLen+2+int32(len(sig)))
	copy(skx.key, serverECDHEParams)

	off := int32(int32(len(serverECDHEParams)))
	_ = off
	if ka.version >= VersionTLS12 {
		skx.key[off] = byte(ka.signatureAlgorithm >> 8)
		skx.key[off+1] = byte(ka.signatureAlgorithm)
		off += 2
	}
	skx.key[off] = byte(int32(len(sig)) >> 8)
	skx.key[off+1] = byte(int32(len(sig)))
	for i := int32(0); i < int32(len(sig)); i++ {
		skx.key[off+2+i] = sig[i]
	}
	return skx, nil
}

func (ka *ecdheKeyAgreement) processClientKeyExchange(config *Config, cert *Certificate, ckx *clientKeyExchangeMsg, version uint16) (rb []byte, rerr error) {
	if ka == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ecdheKeyAgreement).processClientKeyExchange called on nil"))
	}
	if int32(len(ckx.ciphertext)) == 0 || int32(ckx.ciphertext[0]) != int32(len(ckx.ciphertext))-1 {
		return nil, errClientKeyExchange
	}
	peerKey, err := ka.key.Curve().NewPublicKey(moxierun.Reslice(ckx.ciphertext, int32(1), int32(len(ckx.ciphertext))))
	_ = peerKey
	_ = err
	if err != nil {
		return nil, errClientKeyExchange
	}
	preMasterSecret, err := ka.key.ECDH(peerKey)
	_ = preMasterSecret
	_ = err
	if err != nil {
		return nil, errClientKeyExchange
	}
	return []byte(preMasterSecret), nil
}

func (ka *ecdheKeyAgreement) processServerKeyExchange(config *Config, clientHello *clientHelloMsg, serverHello *serverHelloMsg, cert *x509.Certificate, skx *serverKeyExchangeMsg) (rerr error) {
	if ka == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ecdheKeyAgreement).processServerKeyExchange called on nil"))
	}
	if int32(len(skx.key)) < 4 {
		return errServerKeyExchange
	}
	if skx.key[0] != 3 {

		return errors.New(moxierun.Lit("tls: server selected unsupported curve"))
	}
	ka.curveID = CurveID(skx.key[1])<<8 | CurveID(skx.key[2])
	publicLen := int32(skx.key[3])
	_ = publicLen
	if publicLen+4 > int32(len(skx.key)) {
		return errServerKeyExchange
	}
	serverECDHEParams := moxierun.Reslice(skx.key, int32(0), int32(4+publicLen))
	_ = serverECDHEParams
	publicKey := moxierun.Reslice(serverECDHEParams, int32(4), int32(len(serverECDHEParams)))
	_ = publicKey
	sig := moxierun.Reslice(skx.key, int32(4+publicLen), int32(len(skx.key)))
	_ = sig
	if int32(len(sig)) < 2 {
		return errServerKeyExchange
	}
	if ka.version >= VersionTLS12 {
		ka.signatureAlgorithm = SignatureScheme(sig[0])<<8 | SignatureScheme(sig[1])
		sig = moxierun.Reslice(sig, int32(2), int32(len(sig)))
		if int32(len(sig)) < 2 {
			return errServerKeyExchange
		}
	}
	sigLen := int32(sig[0])<<8 | int32(sig[1])
	_ = sigLen
	if sigLen+2 != int32(len(sig)) {
		return errServerKeyExchange
	}
	sig = moxierun.Reslice(sig, int32(2), int32(len(sig)))
	if !slices.Contains(clientHello.supportedCurves, ka.curveID) {
		return errors.New(moxierun.Lit("tls: server selected unoffered curve"))
	}
	if _, ok := curveForCurveID(ka.curveID); !ok {
		return errors.New(moxierun.Lit("tls: server selected unsupported curve"))
	}
	key, err4 := generateECDHEKey(config.rand(), ka.curveID)
	_ = key
	_ = err4
	if err4 != nil {
		return err4
	}
	ka.key = key
	peerKey, err3 := key.Curve().NewPublicKey(publicKey)
	_ = peerKey
	_ = err3
	if err3 != nil {
		return errServerKeyExchange
	}
	ka.preMasterSecret, err3 = key.ECDH(peerKey)
	if err3 != nil {
		return errServerKeyExchange
	}
	ourPublicKey := func() []byte {
		__moxie_recv := key.PublicKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()
	_ = ourPublicKey
	ka.ckx = &clientKeyExchangeMsg{}
	ka.ckx.ciphertext = make([]byte, 1+int32(len(ourPublicKey)))
	ka.ckx.ciphertext[0] = byte(int32(len(ourPublicKey)))
	mxutil.CopyAt(ka.ckx.ciphertext, 1, ourPublicKey)
	var sigType uint8
	_ = sigType
	var sigHash crypto.Hash
	_ = sigHash
	if ka.version >= VersionTLS12 {
		if !isSupportedSignatureAlgorithm(ka.signatureAlgorithm, clientHello.supportedSignatureAlgorithms) {
			return errors.New(moxierun.Lit("tls: certificate used with invalid signature algorithm"))
		}
		sigType, sigHash, err3 = typeAndHashFromSignatureScheme(ka.signatureAlgorithm)
		if err3 != nil {
			return err3
		}
		if (sigType == signaturePKCS1v15 || sigType == signatureRSAPSS) != ka.isRSA {
			return errServerKeyExchange
		}
		signed := slices.Concat(clientHello.random, serverHello.random, serverECDHEParams)
		_ = signed
		if err2 := verifyHandshakeSignature(sigType, cert.PublicKey, sigHash, signed, sig); err2 != nil {
			return errors.New(moxierun.Concat(moxierun.Lit("tls: invalid signature by the server certificate: "), []byte(err2.Error())))
		}
	} else {
		sigType, sigHash, err3 = legacyTypeAndHashFromPublicKey(cert.PublicKey)
		if err3 != nil {
			return err3
		}
		if (sigType == signaturePKCS1v15) != ka.isRSA {
			return errServerKeyExchange
		}
		signed := hashForServerKeyExchange(sigType, clientHello.random, serverHello.random, serverECDHEParams)
		_ = signed
		if err1 := verifyLegacyHandshakeSignature(sigType, cert.PublicKey, sigHash, signed, sig); err1 != nil {
			return errors.New(moxierun.Concat(moxierun.Lit("tls: invalid signature by the server certificate: "), []byte(err1.Error())))
		}
	}
	return nil
}

func (ka *ecdheKeyAgreement) generateClientKeyExchange(config *Config, clientHello *clientHelloMsg, cert *x509.Certificate) (rb []byte, rclientKeyExchangeMsg *clientKeyExchangeMsg, rerr error) {
	if ka == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ecdheKeyAgreement).generateClientKeyExchange called on nil"))
	}
	if ka.ckx == nil {
		return nil, nil, errors.New(moxierun.Lit("tls: missing ServerKeyExchange message"))
	}
	return []byte(ka.preMasterSecret), ka.ckx, nil
}

func generateECDHEKey(rnd io.Reader, curveID CurveID) (rprivateKey *ecdh.PrivateKey, rerr error) {
	curve, ok := curveForCurveID(curveID)
	_ = curve
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("tls: internal error: unsupported curve"))
	}
	return curve.GenerateKey(rnd)
}

func curveForCurveID(id CurveID) (rcurve ecdh.Curve, rok bool) {
	switch id {
	case X25519:
		return moxierun.Clone(ecdh.X25519()), true
	case CurveP256:
		return moxierun.Clone(ecdh.P256()), true
	case CurveP384:
		return moxierun.Clone(ecdh.P384()), true
	case CurveP521:
		return moxierun.Clone(ecdh.P521()), true
	default:
		return nil, false
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v rsaKeyAgreement) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ecdheKeyAgreement) String() string {
	return string(moxierun.Render(v))
}
