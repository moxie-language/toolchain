package tls

import (
	"moxieout/moxierun"
	"moxieout/slices"
)

var defaultCurvePreferencesTable = []CurveID{X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024, X25519, CurveP256, CurveP384, CurveP521}

func defaultCurvePreferences() (rcurveID []CurveID) {
	return defaultCurvePreferencesTable
}

func defaultSupportedSignatureAlgorithms() (rsignatureScheme []SignatureScheme) {
	return []SignatureScheme{PSSWithSHA256, ECDSAWithP256AndSHA256, Ed25519, PSSWithSHA384, PSSWithSHA512, PKCS1WithSHA256, PKCS1WithSHA384, PKCS1WithSHA512, ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512, PKCS1WithSHA1, ECDSAWithSHA1}
}

func supportedCipherSuites(aesGCMPreferred bool) (ruint16 []uint16) {
	if aesGCMPreferred {
		return slices.Clone(_cipherSuitesPreferenceOrder())
	} else {
		return slices.Clone(_cipherSuitesPreferenceOrderNoAES())
	}
	panic("moxie: unreachable")
}

func defaultCipherSuites(aesGCMPreferred bool) (ruint16 []uint16) {
	cipherSuites := supportedCipherSuites(aesGCMPreferred)
	_ = cipherSuites
	disabled := _disabledCipherSuites()
	_ = disabled
	rsaKex := _rsaKexCiphers()
	_ = rsaKex
	tdes := _tdesCiphers()
	_ = tdes

	filtered := make([]uint16, int32(len(cipherSuites)))
	_ = filtered
	n := int32(0)
	_ = n
	for _, cs := range cipherSuites {
		_ = cs
		if !(disabled[cs] || rsaKex[cs] || tdes[cs]) {
			filtered[n] = cs
			n++
		}
	}
	return moxierun.Reslice(filtered, int32(0), int32(n))
}

func _defaultCipherSuitesTLS13() (ruint16 []uint16) {
	return []uint16{TLS_AES_128_GCM_SHA256, TLS_AES_256_GCM_SHA384, TLS_CHACHA20_POLY1305_SHA256}
}

func _defaultCipherSuitesTLS13NoAES() (ruint16 []uint16) {
	return []uint16{TLS_CHACHA20_POLY1305_SHA256, TLS_AES_128_GCM_SHA256, TLS_AES_256_GCM_SHA384}
}
