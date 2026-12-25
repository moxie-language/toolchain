package tls

import (
	"moxieout/crypto"
	"moxieout/crypto/aes"
	"moxieout/crypto/cipher"
	"moxieout/crypto/des"
	"moxieout/crypto/hmac"
	fipsaes "moxieout/crypto/internal/fips140/aes"
	"moxieout/crypto/internal/fips140/aes/gcm"
	"moxieout/crypto/rc4"
	"moxieout/crypto/sha1"
	"moxieout/crypto/sha256"
	"moxieout/crypto/sha512"
	"moxieout/fmt"
	"moxieout/hash"
	"moxieout/internal/cpu"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/runtime"

	"moxieout/x/crypto/chacha20poly1305"
)

type CipherSuite struct {
	ID                uint16
	Name              []byte
	SupportedVersions []uint16
	Insecure          bool
}

func _supportedUpToTLS12() (ruint16 []uint16) {
	return []uint16{VersionTLS10, VersionTLS11, VersionTLS12}
}

func _supportedOnlyTLS12() (ruint16 []uint16) { return []uint16{VersionTLS12} }

func _supportedOnlyTLS13() (ruint16 []uint16) { return []uint16{VersionTLS13} }

func CipherSuites() (rcipherSuite []*CipherSuite) {
	return []*CipherSuite{{TLS_AES_128_GCM_SHA256, moxierun.Lit("TLS_AES_128_GCM_SHA256"), _supportedOnlyTLS13(), false}, {TLS_AES_256_GCM_SHA384, moxierun.Lit("TLS_AES_256_GCM_SHA384"), _supportedOnlyTLS13(), false}, {TLS_CHACHA20_POLY1305_SHA256, moxierun.Lit("TLS_CHACHA20_POLY1305_SHA256"), _supportedOnlyTLS13(), false}, {TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA, moxierun.Lit("TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA"), _supportedUpToTLS12(), false}, {TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA, moxierun.Lit("TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA"), _supportedUpToTLS12(), false}, {TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA, moxierun.Lit("TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA"), _supportedUpToTLS12(), false}, {TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA, moxierun.Lit("TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA"), _supportedUpToTLS12(), false}, {TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, moxierun.Lit("TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256"), _supportedOnlyTLS12(), false}, {TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384, moxierun.Lit("TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384"), _supportedOnlyTLS12(), false}, {TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, moxierun.Lit("TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256"), _supportedOnlyTLS12(), false}, {TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384, moxierun.Lit("TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384"), _supportedOnlyTLS12(), false}, {TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256, moxierun.Lit("TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256"), _supportedOnlyTLS12(), false}, {TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256, moxierun.Lit("TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256"), _supportedOnlyTLS12(), false}}
}

func InsecureCipherSuites() (rcipherSuite []*CipherSuite) {

	return []*CipherSuite{{TLS_RSA_WITH_RC4_128_SHA, moxierun.Lit("TLS_RSA_WITH_RC4_128_SHA"), _supportedUpToTLS12(), true}, {TLS_RSA_WITH_3DES_EDE_CBC_SHA, moxierun.Lit("TLS_RSA_WITH_3DES_EDE_CBC_SHA"), _supportedUpToTLS12(), true}, {TLS_RSA_WITH_AES_128_CBC_SHA, moxierun.Lit("TLS_RSA_WITH_AES_128_CBC_SHA"), _supportedUpToTLS12(), true}, {TLS_RSA_WITH_AES_256_CBC_SHA, moxierun.Lit("TLS_RSA_WITH_AES_256_CBC_SHA"), _supportedUpToTLS12(), true}, {TLS_RSA_WITH_AES_128_CBC_SHA256, moxierun.Lit("TLS_RSA_WITH_AES_128_CBC_SHA256"), _supportedOnlyTLS12(), true}, {TLS_RSA_WITH_AES_128_GCM_SHA256, moxierun.Lit("TLS_RSA_WITH_AES_128_GCM_SHA256"), _supportedOnlyTLS12(), true}, {TLS_RSA_WITH_AES_256_GCM_SHA384, moxierun.Lit("TLS_RSA_WITH_AES_256_GCM_SHA384"), _supportedOnlyTLS12(), true}, {TLS_ECDHE_ECDSA_WITH_RC4_128_SHA, moxierun.Lit("TLS_ECDHE_ECDSA_WITH_RC4_128_SHA"), _supportedUpToTLS12(), true}, {TLS_ECDHE_RSA_WITH_RC4_128_SHA, moxierun.Lit("TLS_ECDHE_RSA_WITH_RC4_128_SHA"), _supportedUpToTLS12(), true}, {TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA, moxierun.Lit("TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA"), _supportedUpToTLS12(), true}, {TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256, moxierun.Lit("TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256"), _supportedOnlyTLS12(), true}, {TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256, moxierun.Lit("TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256"), _supportedOnlyTLS12(), true}}
}

func CipherSuiteName(id uint16) (rb []byte) {
	for _, c := range CipherSuites() {
		_ = c
		if c.ID == id {
			return []byte(c.Name)
		}
	}
	for _, c := range InsecureCipherSuites() {
		_ = c
		if c.ID == id {
			return []byte(c.Name)
		}
	}
	return []byte(fmt.Sprintf(moxierun.Lit("0x%04X"), id))
}

const (
	suiteECDHE = 1 << 0

	suiteECSign = 1 << 1

	suiteTLS12 = 1 << 2

	suiteSHA384 = 1 << 3
)

type cipherSuite struct {
	id     uint16
	keyLen int32
	macLen int32
	ivLen  int32
	ka     func(version uint16) keyAgreement
	flags  int32
	cipher func(key []byte, iv []byte, isRead bool) recordCipher
	mac    func(key []byte) hash.Hash
	aead   func(key []byte, fixedNonce []byte) aead
}

func _cipherSuites() (rcipherSuite []*cipherSuite) {

	return []*cipherSuite{{TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256, 32, 0, 12, ecdheRSAKA, suiteECDHE | suiteTLS12, nil, nil, aeadChaCha20Poly1305}, {TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256, 32, 0, 12, ecdheECDSAKA, suiteECDHE | suiteECSign | suiteTLS12, nil, nil, aeadChaCha20Poly1305}, {TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, 16, 0, 4, ecdheRSAKA, suiteECDHE | suiteTLS12, nil, nil, aeadAESGCM}, {TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, 16, 0, 4, ecdheECDSAKA, suiteECDHE | suiteECSign | suiteTLS12, nil, nil, aeadAESGCM}, {TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384, 32, 0, 4, ecdheRSAKA, suiteECDHE | suiteTLS12 | suiteSHA384, nil, nil, aeadAESGCM}, {TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384, 32, 0, 4, ecdheECDSAKA, suiteECDHE | suiteECSign | suiteTLS12 | suiteSHA384, nil, nil, aeadAESGCM}, {TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256, 16, 32, 16, ecdheRSAKA, suiteECDHE | suiteTLS12, cipherAES, macSHA256, nil}, {TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA, 16, 20, 16, ecdheRSAKA, suiteECDHE, cipherAES, macSHA1, nil}, {TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256, 16, 32, 16, ecdheECDSAKA, suiteECDHE | suiteECSign | suiteTLS12, cipherAES, macSHA256, nil}, {TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA, 16, 20, 16, ecdheECDSAKA, suiteECDHE | suiteECSign, cipherAES, macSHA1, nil}, {TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA, 32, 20, 16, ecdheRSAKA, suiteECDHE, cipherAES, macSHA1, nil}, {TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA, 32, 20, 16, ecdheECDSAKA, suiteECDHE | suiteECSign, cipherAES, macSHA1, nil}, {TLS_RSA_WITH_AES_128_GCM_SHA256, 16, 0, 4, rsaKA, suiteTLS12, nil, nil, aeadAESGCM}, {TLS_RSA_WITH_AES_256_GCM_SHA384, 32, 0, 4, rsaKA, suiteTLS12 | suiteSHA384, nil, nil, aeadAESGCM}, {TLS_RSA_WITH_AES_128_CBC_SHA256, 16, 32, 16, rsaKA, suiteTLS12, cipherAES, macSHA256, nil}, {TLS_RSA_WITH_AES_128_CBC_SHA, 16, 20, 16, rsaKA, 0, cipherAES, macSHA1, nil}, {TLS_RSA_WITH_AES_256_CBC_SHA, 32, 20, 16, rsaKA, 0, cipherAES, macSHA1, nil}, {TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA, 24, 20, 8, ecdheRSAKA, suiteECDHE, cipher3DES, macSHA1, nil}, {TLS_RSA_WITH_3DES_EDE_CBC_SHA, 24, 20, 8, rsaKA, 0, cipher3DES, macSHA1, nil}, {TLS_RSA_WITH_RC4_128_SHA, 16, 20, 0, rsaKA, 0, cipherRC4, macSHA1, nil}, {TLS_ECDHE_RSA_WITH_RC4_128_SHA, 16, 20, 0, ecdheRSAKA, suiteECDHE, cipherRC4, macSHA1, nil}, {TLS_ECDHE_ECDSA_WITH_RC4_128_SHA, 16, 20, 0, ecdheECDSAKA, suiteECDHE | suiteECSign, cipherRC4, macSHA1, nil}}
}

type cipherSuiteFilter interface {
	cipherSuiteOk(c *cipherSuite) (rok bool)
}

func selectCipherSuite(ids []uint16, supportedIDs []uint16, filter cipherSuiteFilter) (rcipherSuite *cipherSuite) {
	for _, id := range ids {
		_ = id
		candidate := cipherSuiteByID(id)
		_ = candidate
		if candidate == nil || !filter.cipherSuiteOk(candidate) {
			continue
		}
		for _, suppID := range supportedIDs {
			_ = suppID
			if id == suppID {
				return candidate
			}
		}
	}
	return nil
}

type cipherSuiteTLS13 struct {
	id      uint16
	keyLen  int32
	aead    func(key []byte, fixedNonce []byte) aead
	hash    crypto.Hash
	hashNew func() hash.Hash
}

func _cipherSuitesTLS13() (rcipherSuiteTLS13 []*cipherSuiteTLS13) {
	return []*cipherSuiteTLS13{{TLS_AES_128_GCM_SHA256, 16, aeadAESGCMTLS13, crypto.SHA256, sha256.New}, {TLS_CHACHA20_POLY1305_SHA256, 32, aeadChaCha20Poly1305, crypto.SHA256, sha256.New}, {TLS_AES_256_GCM_SHA384, 32, aeadAESGCMTLS13, crypto.SHA384, sha512.New384}}
}

var _cipherSuitesPreferenceOrderTable = []uint16{TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384, TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384, TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256, TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256, TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA, TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA, TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA, TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA, TLS_RSA_WITH_AES_128_GCM_SHA256, TLS_RSA_WITH_AES_256_GCM_SHA384, TLS_RSA_WITH_AES_128_CBC_SHA, TLS_RSA_WITH_AES_256_CBC_SHA, TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA, TLS_RSA_WITH_3DES_EDE_CBC_SHA, TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256, TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256, TLS_RSA_WITH_AES_128_CBC_SHA256, TLS_ECDHE_ECDSA_WITH_RC4_128_SHA, TLS_ECDHE_RSA_WITH_RC4_128_SHA, TLS_RSA_WITH_RC4_128_SHA}

func _cipherSuitesPreferenceOrder() (ruint16 []uint16) {
	return _cipherSuitesPreferenceOrderTable
}

var _cipherSuitesPreferenceOrderNoAESTable = []uint16{TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256, TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256, TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384, TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384, TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA, TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA, TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA, TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA, TLS_RSA_WITH_AES_128_GCM_SHA256, TLS_RSA_WITH_AES_256_GCM_SHA384, TLS_RSA_WITH_AES_128_CBC_SHA, TLS_RSA_WITH_AES_256_CBC_SHA, TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA, TLS_RSA_WITH_3DES_EDE_CBC_SHA, TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256, TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256, TLS_RSA_WITH_AES_128_CBC_SHA256, TLS_ECDHE_ECDSA_WITH_RC4_128_SHA, TLS_ECDHE_RSA_WITH_RC4_128_SHA, TLS_RSA_WITH_RC4_128_SHA}

func _cipherSuitesPreferenceOrderNoAES() (ruint16 []uint16) {
	return _cipherSuitesPreferenceOrderNoAESTable
}

func _disabledCipherSuites() (rm map[uint16]bool) {
	return map[uint16]bool{0xc023: true,

		0xc027: true, 0x003c: true,

		0xc007: true,

		0xc011: true, 0x0005: true}

}

func _rsaKexCiphers() (rm map[uint16]bool) {
	return map[uint16]bool{0x0005: true,

		0x000a: true,

		0x002f: true,

		0x0035: true,

		0x003c: true,

		0x009c: true,

		0x009d: true}
}

func _tdesCiphers() (rm map[uint16]bool) {
	return map[uint16]bool{0xc012: true, 0x000a: true}
}

func hasGCMAsmAMD64() (rok bool) {
	return cpu.X86.HasAES && cpu.X86.HasPCLMULQDQ && cpu.X86.HasSSE41 && cpu.X86.HasSSSE3
}

func hasGCMAsmARM64() (rok bool) {
	return cpu.ARM64.HasAES && cpu.ARM64.HasPMULL
}

func hasGCMAsmS390X() (rok bool) {
	return cpu.S390X.HasAES && cpu.S390X.HasAESCTR && cpu.S390X.HasGHASH
}

func hasGCMAsmPPC64() (rok bool) {
	return moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("ppc64")) || moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("ppc64le"))
}

func hasAESGCMHardwareSupport() (rok bool) {
	return hasGCMAsmAMD64() || hasGCMAsmARM64() || hasGCMAsmS390X() || hasGCMAsmPPC64()
}

func _aesgcmCiphers() (rm map[uint16]bool) {
	return map[uint16]bool{0xc02f: true,

		0xc030: true, 0xc02b: true,

		0xc02c: true,

		0x1301: true,

		0x1302: true}

}

func isAESGCMPreferred(ciphers []uint16) (rok bool) {
	if !hasAESGCMHardwareSupport() {
		return false
	}
	aesgcm := _aesgcmCiphers()
	_ = aesgcm
	for _, cID := range ciphers {
		_ = cID
		if c := cipherSuiteByID(cID); c != nil {
			return aesgcm[cID]
		}
		if c := cipherSuiteTLS13ByID(cID); c != nil {
			return aesgcm[cID]
		}
	}
	return false
}

func cipherRC4(key []byte, iv []byte, isRead bool) (rrecordCipher recordCipher) {
	c, _ := rc4.NewCipher(key)
	_ = c
	return &streamCipher{s: c}
}

func cipher3DES(key []byte, iv []byte, isRead bool) (rrecordCipher recordCipher) {
	block, _ := des.NewTripleDESCipher(key)
	_ = block
	if isRead {
		mode, ok := cipher.NewCBCDecrypter(block, iv).(cbcMode)
		_ = mode
		_ = ok
		if !ok {
			return nil
		}
		return &cbcCipher{b: mode}
	}
	mode2, ok2 := cipher.NewCBCEncrypter(block, iv).(cbcMode)
	_ = mode2
	_ = ok2
	if !ok2 {
		return nil
	}
	return &cbcCipher{b: mode2}
}

func cipherAES(key []byte, iv []byte, isRead bool) (rrecordCipher recordCipher) {
	block, _ := aes.NewCipher(key)
	_ = block
	if isRead {
		mode, ok := cipher.NewCBCDecrypter(block, iv).(cbcMode)
		_ = mode
		_ = ok
		if !ok {
			return nil
		}
		return &cbcCipher{b: mode}
	}
	mode2, ok2 := cipher.NewCBCEncrypter(block, iv).(cbcMode)
	_ = mode2
	_ = ok2
	if !ok2 {
		return nil
	}
	return &cbcCipher{b: mode2}
}

func macSHA1(key []byte) (rhash hash.Hash) {
	return hmac.New(newConstantTimeSHA1, key)
}

func macSHA256(key []byte) (rhash hash.Hash) {
	return hmac.New(sha256.New, key)
}

type aead interface {
	cipher.AEAD
	explicitNonceLen() int32
}

var aeadNonceLength int32 = 12

var noncePrefixLength int32 = 4

type prefixNonceAEAD struct {
	nonce []byte
	aead  cipher.AEAD
}

func (f *prefixNonceAEAD) NonceSize() (rn int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*prefixNonceAEAD).NonceSize called on nil"))
	}
	return aeadNonceLength - noncePrefixLength
}

func (f *prefixNonceAEAD) Overhead() (rn int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*prefixNonceAEAD).Overhead called on nil"))
	}
	return f.aead.Overhead()
}

func (f *prefixNonceAEAD) explicitNonceLen() (rn int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*prefixNonceAEAD).explicitNonceLen called on nil"))
	}
	return f.NonceSize()
}

func (f *prefixNonceAEAD) Seal(out []byte, nonce []byte, plaintext []byte, additionalData []byte) (rb []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*prefixNonceAEAD).Seal called on nil"))
	}
	mxutil.CopyAt(f.nonce, 4, nonce)
	return []byte(f.aead.Seal(out, moxierun.Reslice(f.nonce, int32(0), int32(len(f.nonce))), plaintext, additionalData))
}

func (f *prefixNonceAEAD) Open(out []byte, nonce []byte, ciphertext []byte, additionalData []byte) (rb []byte, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*prefixNonceAEAD).Open called on nil"))
	}
	mxutil.CopyAt(f.nonce, 4, nonce)
	return f.aead.Open(out, moxierun.Reslice(f.nonce, int32(0), int32(len(f.nonce))), ciphertext, additionalData)
}

type xorNonceAEAD struct {
	nonceMask []byte
	aead      cipher.AEAD
}

func (f *xorNonceAEAD) NonceSize() (rn int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*xorNonceAEAD).NonceSize called on nil"))
	}
	return 8
}

func (f *xorNonceAEAD) Overhead() (rn int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*xorNonceAEAD).Overhead called on nil"))
	}
	return f.aead.Overhead()
}

func (f *xorNonceAEAD) explicitNonceLen() (rn int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*xorNonceAEAD).explicitNonceLen called on nil"))
	}
	return 0
}

func (f *xorNonceAEAD) Seal(out []byte, nonce []byte, plaintext []byte, additionalData []byte) (rb []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*xorNonceAEAD).Seal called on nil"))
	}
	for __moxie_i, b := range nonce {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		f.nonceMask[4+i] ^= b
	}
	result := f.aead.Seal(out, moxierun.Reslice(f.nonceMask, int32(0), int32(len(f.nonceMask))), plaintext, additionalData)
	_ = result
	for __moxie_i, b := range nonce {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		f.nonceMask[4+i] ^= b
	}
	return []byte(result)
}

func (f *xorNonceAEAD) Open(out []byte, nonce []byte, ciphertext []byte, additionalData []byte) (rb []byte, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*xorNonceAEAD).Open called on nil"))
	}
	for __moxie_i, b := range nonce {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		f.nonceMask[4+i] ^= b
	}
	result, err := f.aead.Open(out, moxierun.Reslice(f.nonceMask, int32(0), int32(len(f.nonceMask))), ciphertext, additionalData)
	_ = result
	_ = err
	for __moxie_i, b := range nonce {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		f.nonceMask[4+i] ^= b
	}
	return []byte(result), err
}

func aeadAESGCM(key []byte, noncePrefix []byte) (raead aead) {
	if int32(len(noncePrefix)) != noncePrefixLength {
		moxierun.Fatal(moxierun.Lit("tls: internal error: wrong nonce length"))
	}
	aes1, err := aes.NewCipher(key)
	_ = aes1
	_ = err
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	var aead1 cipher.AEAD
	_ = aead1
	aead1, err = gcm.NewGCMForTLS12(aes1.(*fipsaes.Block))
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	ret := &prefixNonceAEAD{aead: aead1, nonce: make([]byte, aeadNonceLength)}
	_ = ret
	copy(ret.nonce, noncePrefix)
	return ret
}

func aeadAESGCMTLS13(key []byte, nonceMask []byte) (raead aead) {
	if int32(len(nonceMask)) != aeadNonceLength {
		moxierun.Fatal(moxierun.Lit("tls: internal error: wrong nonce length"))
	}
	aes1, err := aes.NewCipher(key)
	_ = aes1
	_ = err
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	var aead1 cipher.AEAD
	_ = aead1
	aead1, err = gcm.NewGCMForTLS13(aes1.(*fipsaes.Block))
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	ret := &xorNonceAEAD{aead: aead1, nonceMask: make([]byte, aeadNonceLength)}
	_ = ret
	copy(ret.nonceMask, nonceMask)
	return ret
}

func aeadChaCha20Poly1305(key []byte, nonceMask []byte) (raead aead) {
	if int32(len(nonceMask)) != aeadNonceLength {
		moxierun.Fatal(moxierun.Lit("tls: internal error: wrong nonce length"))
	}
	aead1, err := chacha20poly1305.New(key)
	_ = aead1
	_ = err
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	ret := &xorNonceAEAD{aead: aead1, nonceMask: make([]byte, aeadNonceLength)}
	_ = ret
	copy(ret.nonceMask, nonceMask)
	return ret
}

type constantTimeHash interface {
	hash.Hash
	ConstantTimeSum(b []byte) []byte
}

type cthWrapper struct {
	h constantTimeHash
}

func (c *cthWrapper) Size() (rn int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*cthWrapper).Size called on nil"))
	}
	return c.h.Size()
}

func (c *cthWrapper) BlockSize() (rn int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*cthWrapper).BlockSize called on nil"))
	}
	return c.h.BlockSize()
}

func (c *cthWrapper) Reset() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*cthWrapper).Reset called on nil"))
	}
	c.h.Reset()
}

func (c *cthWrapper) Write(p []byte) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*cthWrapper).Write called on nil"))
	}
	return c.h.Write(p)
}

func (c *cthWrapper) Sum(b []byte) (rb []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*cthWrapper).Sum called on nil"))
	}
	return []byte(c.h.ConstantTimeSum(b))
}

func newConstantTimeSHA1() (rhash hash.Hash) {
	return &cthWrapper{sha1.New().(constantTimeHash)}
}

func tls10MAC(h hash.Hash, out []byte, seq []byte, header []byte, data []byte, extra []byte) (rb []byte) {
	h.Reset()
	h.Write(seq)
	h.Write(header)
	h.Write(data)
	res := h.Sum(out)
	_ = res
	if !moxierun.BytesEqual(extra, nil) {
		h.Write(extra)
	}
	return []byte(res)
}

func rsaKA(version uint16) (rkeyAgreement keyAgreement) {
	return &rsaKeyAgreement{}
}

func ecdheECDSAKA(version uint16) (rkeyAgreement keyAgreement) {
	return &ecdheKeyAgreement{isRSA: false, version: version}
}

func ecdheRSAKA(version uint16) (rkeyAgreement keyAgreement) {
	return &ecdheKeyAgreement{isRSA: true, version: version}
}

func mutualCipherSuite(have []uint16, want uint16) (rcipherSuite *cipherSuite) {
	for _, id := range have {
		_ = id
		if id == want {
			return cipherSuiteByID(id)
		}
	}
	return nil
}

func cipherSuiteByID(id uint16) (rcipherSuite *cipherSuite) {
	for _, cipherSuite1 := range _cipherSuites() {
		_ = cipherSuite1
		if cipherSuite1.id == id {
			return cipherSuite1
		}
	}
	return nil
}

func mutualCipherSuiteTLS13(have []uint16, want uint16) (rcipherSuiteTLS13 *cipherSuiteTLS13) {
	for _, id := range have {
		_ = id
		if id == want {
			return cipherSuiteTLS13ByID(id)
		}
	}
	return nil
}

func cipherSuiteTLS13ByID(id uint16) (rcipherSuiteTLS13 *cipherSuiteTLS13) {
	for _, cipherSuite1 := range _cipherSuitesTLS13() {
		_ = cipherSuite1
		if cipherSuite1.id == id {
			return cipherSuite1
		}
	}
	return nil
}

var TLS_RSA_WITH_RC4_128_SHA uint16 = 0x0005

var TLS_RSA_WITH_3DES_EDE_CBC_SHA uint16 = 0x000a

var TLS_RSA_WITH_AES_128_CBC_SHA uint16 = 0x002f

var TLS_RSA_WITH_AES_256_CBC_SHA uint16 = 0x0035

var TLS_RSA_WITH_AES_128_CBC_SHA256 uint16 = 0x003c

var TLS_RSA_WITH_AES_128_GCM_SHA256 uint16 = 0x009c

var TLS_RSA_WITH_AES_256_GCM_SHA384 uint16 = 0x009d

var TLS_ECDHE_ECDSA_WITH_RC4_128_SHA uint16 = 0xc007

var TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA uint16 = 0xc009

var TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA uint16 = 0xc00a

var TLS_ECDHE_RSA_WITH_RC4_128_SHA uint16 = 0xc011

var TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA uint16 = 0xc012

var TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA uint16 = 0xc013

var TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA uint16 = 0xc014

var TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256 uint16 = 0xc023

var TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256 uint16 = 0xc027

var TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256 uint16 = 0xc02f

var TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256 uint16 = 0xc02b

var TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384 uint16 = 0xc030

var TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384 uint16 = 0xc02c

var TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256 uint16 = 0xcca8

var TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256 uint16 = 0xcca9

var TLS_AES_128_GCM_SHA256 uint16 = 0x1301

var TLS_AES_256_GCM_SHA384 uint16 = 0x1302

var TLS_CHACHA20_POLY1305_SHA256 uint16 = 0x1303

var TLS_FALLBACK_SCSV uint16 = 0x5600

var TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305 = TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256

var TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305 = TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256

//mxtogo:generated stringer
func (v CipherSuite) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cipherSuite) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cipherSuiteTLS13) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v prefixNonceAEAD) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v xorNonceAEAD) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cthWrapper) String() string {
	return string(moxierun.Render(v))
}
