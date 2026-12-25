package tls

import (
	"moxieout/bytes"
	"moxieout/crypto"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/elliptic"
	"moxieout/crypto/rsa"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/hash"
	"moxieout/io"
	"moxieout/moxierun"
)

func verifyHandshakeSignature(sigType uint8, pubkey crypto.PublicKey, hashFunc crypto.Hash, signed []byte, sig []byte) (rerr error) {
	if hashFunc != directSigning {
		h := crypto.HashNew(hashFunc)
		_ = h
		h.Write(signed)
		signed = h.Sum(nil)
	}
	switch sigType {
	case signatureECDSA:
		pubKey, ok := pubkey.(*ecdsa.PublicKey)
		if !ok {
			return fmt.Errorf(moxierun.Lit("expected an ECDSA public key, got %s"), publicKeyName(pubkey))
		}
		if !ecdsa.VerifyASN1(pubKey, signed, sig) {
			return errors.New(moxierun.Lit("ECDSA verification failure"))
		}
	case signatureEd25519:
		pubKey, ok := moxierun.AssertOK[ed25519.PublicKey](pubkey)
		if !ok {
			return fmt.Errorf(moxierun.Lit("expected an Ed25519 public key, got %s"), publicKeyName(pubkey))
		}
		if !ed25519.Verify(pubKey, signed, sig) {
			return errors.New(moxierun.Lit("Ed25519 verification failure"))
		}
	case signaturePKCS1v15:
		pubKey, ok := pubkey.(*rsa.PublicKey)
		if !ok {
			return fmt.Errorf(moxierun.Lit("expected an RSA public key, got %s"), publicKeyName(pubkey))
		}
		if err := rsa.VerifyPKCS1v15(pubKey, hashFunc, signed, sig); err != nil {
			return err
		}
	case signatureRSAPSS:
		pubKey, ok := pubkey.(*rsa.PublicKey)
		if !ok {
			return fmt.Errorf(moxierun.Lit("expected an RSA public key, got %s"), publicKeyName(pubkey))
		}
		signOpts := &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash}
		if err := rsa.VerifyPSS(pubKey, hashFunc, signed, sig, signOpts); err != nil {
			return err
		}
	default:
		return errors.New(moxierun.Lit("internal error: unknown signature type"))
	}
	return nil
}

func verifyLegacyHandshakeSignature(sigType uint8, pubkey crypto.PublicKey, hashFunc crypto.Hash, hashed []byte, sig []byte) (rerr error) {
	switch sigType {
	case signatureECDSA:
		pubKey, ok := pubkey.(*ecdsa.PublicKey)
		if !ok {
			return fmt.Errorf(moxierun.Lit("expected an ECDSA public key, got %s"), publicKeyName(pubkey))
		}
		if !ecdsa.VerifyASN1(pubKey, hashed, sig) {
			return errors.New(moxierun.Lit("ECDSA verification failure"))
		}
	case signaturePKCS1v15:
		pubKey, ok := pubkey.(*rsa.PublicKey)
		if !ok {
			return fmt.Errorf(moxierun.Lit("expected an RSA public key, got %s"), publicKeyName(pubkey))
		}
		if err := rsa.VerifyPKCS1v15(pubKey, hashFunc, hashed, sig); err != nil {
			return err
		}
	default:
		return errors.New(moxierun.Lit("internal error: unknown signature type"))
	}
	return nil
}

var serverSignatureContext = moxierun.Lit("TLS 1.3, server CertificateVerify\x00")

var clientSignatureContext = moxierun.Lit("TLS 1.3, client CertificateVerify\x00")

func _signaturePadding() (rb []byte) {
	return []byte([]byte{0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20, 0x20})
}

func signedMessage(ctxInfo []byte, transcript hash.Hash) (rb []byte) {
	b := bytes.NewBuffer(make([]byte, 0, 64+int32(len(serverSignatureContext))+64))
	_ = b
	b.Write(_signaturePadding())
	io.WriteString(b, ctxInfo)
	b.Write(transcript.Sum(nil))
	return []byte(b.Bytes())
}

func typeAndHashFromSignatureScheme(signatureAlgorithm SignatureScheme) (sigType uint8, h crypto.Hash, err error) {
	switch signatureAlgorithm {
	case PKCS1WithSHA1, PKCS1WithSHA256, PKCS1WithSHA384, PKCS1WithSHA512:
		sigType = signaturePKCS1v15
	case PSSWithSHA256, PSSWithSHA384, PSSWithSHA512:
		sigType = signatureRSAPSS
	case ECDSAWithSHA1, ECDSAWithP256AndSHA256, ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512:
		sigType = signatureECDSA
	case Ed25519:
		sigType = signatureEd25519
	default:
		return 0, 0, fmt.Errorf(moxierun.Lit("unsupported signature algorithm: %v"), signatureAlgorithm)
	}
	switch signatureAlgorithm {
	case PKCS1WithSHA1, ECDSAWithSHA1:
		h = crypto.SHA1
	case PKCS1WithSHA256, PSSWithSHA256, ECDSAWithP256AndSHA256:
		h = crypto.SHA256
	case PKCS1WithSHA384, PSSWithSHA384, ECDSAWithP384AndSHA384:
		h = crypto.SHA384
	case PKCS1WithSHA512, PSSWithSHA512, ECDSAWithP521AndSHA512:
		h = crypto.SHA512
	case Ed25519:
		h = directSigning
	default:
		return 0, 0, fmt.Errorf(moxierun.Lit("unsupported signature algorithm: %v"), signatureAlgorithm)
	}
	return sigType, h, nil
}

func legacyTypeAndHashFromPublicKey(pub crypto.PublicKey) (sigType uint8, h crypto.Hash, err error) {
	switch pub.(type) {
	case *rsa.PublicKey:
		return signaturePKCS1v15, crypto.MD5SHA1, nil
	case *ecdsa.PublicKey:
		return signatureECDSA, crypto.SHA1, nil
	case *ed25519.PublicKey:

		return 0, 0, fmt.Errorf(moxierun.Lit("tls: Ed25519 public keys are not supported before TLS 1.2"))
	default:
		return 0, 0, fmt.Errorf(moxierun.Lit("tls: unsupported public key: %s"), publicKeyName(pub))
	}
	panic("moxie: unreachable")
}

func _rsaSignatureSchemes() (rint32 []struct {
	scheme          SignatureScheme
	minModulusBytes int32
}) {
	return []struct {
		scheme          SignatureScheme
		minModulusBytes int32
	}{{PSSWithSHA256, crypto.HashSize(crypto.SHA256)*2 + 2}, {PSSWithSHA384, crypto.HashSize(crypto.SHA384)*2 + 2}, {PSSWithSHA512, crypto.HashSize(crypto.SHA512)*2 + 2}, {PKCS1WithSHA256, 19 + crypto.HashSize(crypto.SHA256) + 11}, {PKCS1WithSHA384, 19 + crypto.HashSize(crypto.SHA384) + 11}, {PKCS1WithSHA512, 19 + crypto.HashSize(crypto.SHA512) + 11}, {PKCS1WithSHA1, 15 + crypto.HashSize(crypto.SHA1) + 11}}

}

func signatureSchemesForPublicKey(version uint16, pub crypto.PublicKey) (rsignatureScheme []SignatureScheme) {
	switch k := pub.(type) {
	case *ecdsa.PublicKey:
		if version < VersionTLS13 {

			return []SignatureScheme{ECDSAWithP256AndSHA256, ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512, ECDSAWithSHA1}
		}
		switch k.Curve {
		case elliptic.P256():
			return []SignatureScheme{ECDSAWithP256AndSHA256}
		case elliptic.P384():
			return []SignatureScheme{ECDSAWithP384AndSHA384}
		case elliptic.P521():
			return []SignatureScheme{ECDSAWithP521AndSHA512}
		default:
			return nil
		}
	case *rsa.PublicKey:
		size := k.Size()
		rsaSigSchemes := _rsaSignatureSchemes()
		sigAlgs := make([]SignatureScheme, 0, int32(len(rsaSigSchemes)))
		for _, candidate := range rsaSigSchemes {
			_ = candidate
			if size >= candidate.minModulusBytes {
				sigAlgs = moxierun.Push(sigAlgs, candidate.scheme)
			}
		}
		return sigAlgs
	case *ed25519.PublicKey:
		return []SignatureScheme{Ed25519}
	default:
		return nil
	}
	panic("moxie: unreachable")
}

func selectSignatureScheme(vers uint16, c *Certificate, peerAlgs []SignatureScheme) (rsignatureScheme SignatureScheme, rerr error) {
	priv, ok := c.PrivateKey.(crypto.Signer)
	_ = priv
	_ = ok
	if !ok {
		return 0, unsupportedCertificateError(c)
	}
	supportedAlgs := signatureSchemesForPublicKey(vers, priv.Public())
	_ = supportedAlgs
	if c.SupportedSignatureAlgorithms != nil {
		allowed := make([]SignatureScheme, int32(len(supportedAlgs)))
		_ = allowed
		n := int32(0)
		_ = n
		for _, sigAlg := range supportedAlgs {
			_ = sigAlg
			if isSupportedSignatureAlgorithm(sigAlg, c.SupportedSignatureAlgorithms) {
				allowed[n] = sigAlg
				n++
			}
		}
		supportedAlgs = moxierun.Reslice(allowed, int32(0), int32(n))
	}

	stillAllowed := make([]SignatureScheme, int32(len(supportedAlgs)))
	_ = stillAllowed
	n2 := int32(0)
	_ = n2
	for _, sigAlg := range supportedAlgs {
		_ = sigAlg
		if !isDisabledSignatureAlgorithm(vers, sigAlg, false) {
			stillAllowed[n2] = sigAlg
			n2++
		}
	}
	supportedAlgs = moxierun.Reslice(stillAllowed, int32(0), int32(n2))
	if int32(len(supportedAlgs)) == 0 {
		return 0, unsupportedCertificateError(c)
	}
	if int32(len(peerAlgs)) == 0 && vers == VersionTLS12 {

		return 0, errors.New(moxierun.Lit("tls: missing signature_algorithms from TLS 1.2 peer"))
	}

	for _, preferredAlg := range peerAlgs {
		_ = preferredAlg
		if isSupportedSignatureAlgorithm(preferredAlg, supportedAlgs) {
			return preferredAlg, nil
		}
	}
	return 0, errors.New(moxierun.Lit("tls: peer doesn't support any of the certificate's signature algorithms"))
}

func unsupportedCertificateError(cert *Certificate) (rerr error) {
	switch cert.PrivateKey.(type) {
	case *rsa.PrivateKey, *ecdsa.PrivateKey:
		return fmt.Errorf(moxierun.Lit("tls: unsupported certificate: private key is %s, expected *%s"), privateKeyName(cert.PrivateKey), privateKeyName(cert.PrivateKey))
	case *ed25519.PrivateKey:
		return fmt.Errorf(moxierun.Lit("tls: unsupported certificate: private key is *ed25519.PrivateKey, expected ed25519.PrivateKey"))
	}
	signer, ok := cert.PrivateKey.(crypto.Signer)
	_ = signer
	_ = ok
	if !ok {
		return fmt.Errorf(moxierun.Lit("tls: certificate private key (%s) does not implement crypto.Signer"), privateKeyName(cert.PrivateKey))
	}
	switch pub := signer.Public().(type) {
	case *ecdsa.PublicKey:
		switch pub.Curve {
		case elliptic.P256():
		case elliptic.P384():
		case elliptic.P521():
		default:
			return fmt.Errorf(moxierun.Lit("tls: unsupported certificate curve (%s)"), pub.Curve.Params().Name)
		}
	case *rsa.PublicKey:
		return fmt.Errorf(moxierun.Lit("tls: certificate RSA key size too small for supported signature algorithms"))
	case *ed25519.PublicKey:
	default:
		return fmt.Errorf(moxierun.Lit("tls: unsupported certificate key (%s)"), publicKeyName(pub))
	}
	if cert.SupportedSignatureAlgorithms != nil {
		return fmt.Errorf(moxierun.Lit("tls: peer doesn't support the certificate custom signature algorithms"))
	}
	return fmt.Errorf(moxierun.Lit("tls: internal error: unsupported key (%s)"), privateKeyName(cert.PrivateKey))
}
