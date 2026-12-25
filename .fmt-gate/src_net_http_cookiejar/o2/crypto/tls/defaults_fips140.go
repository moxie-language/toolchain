package tls

import (
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/elliptic"
	"moxieout/crypto/rsa"
	"moxieout/crypto/x509"
)

func _allowedSupportedVersionsFIPS() (ruint16 []uint16) {
	return []uint16{VersionTLS12, VersionTLS13}
}

func _allowedCurvePreferencesFIPS() (rcurveID []CurveID) {
	return []CurveID{X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024, CurveP256, CurveP384, CurveP521}
}

func _allowedSignatureAlgorithmsFIPS() (rsignatureScheme []SignatureScheme) {
	return []SignatureScheme{PSSWithSHA256, ECDSAWithP256AndSHA256, Ed25519, PSSWithSHA384, PSSWithSHA512, PKCS1WithSHA256, PKCS1WithSHA384, PKCS1WithSHA512, ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512}
}

func _allowedCipherSuitesFIPS() (ruint16 []uint16) {
	return []uint16{TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384, TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384, TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256, TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256}
}

func _allowedCipherSuitesTLS13FIPS() (ruint16 []uint16) {
	return []uint16{TLS_AES_128_GCM_SHA256, TLS_AES_256_GCM_SHA384}
}

func isCertificateAllowedFIPS(c *x509.Certificate) (rok bool) {
	switch k := c.PublicKey.(type) {
	case *rsa.PublicKey:
		return k.N.BitLen() >= 2048
	case *ecdsa.PublicKey:
		return k.Curve == elliptic.P256() || k.Curve == elliptic.P384() || k.Curve == elliptic.P521()
	case *ed25519.PublicKey:
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}
