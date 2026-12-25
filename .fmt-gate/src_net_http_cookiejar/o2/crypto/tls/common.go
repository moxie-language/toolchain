package tls

import (
	"moxieout/bytes"
	"moxieout/context"
	"moxieout/crypto"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/elliptic"
	"moxieout/crypto/rand"
	"moxieout/crypto/rsa"
	"moxieout/crypto/sha512"
	"moxieout/crypto/tls/internal/fips140tls"
	"moxieout/crypto/x509"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/slices"
	"moxieout/time"
)

var VersionTLS10 uint16 = 0x0301

var VersionTLS11 uint16 = 0x0302

var VersionTLS12 uint16 = 0x0303

var VersionTLS13 uint16 = 0x0304

var VersionSSL30 uint16 = 0x0300

func VersionName(version uint16) (rb []byte) {
	switch version {
	case VersionSSL30:
		return moxierun.Lit("SSLv3")
	case VersionTLS10:
		return moxierun.Lit("TLS 1.0")
	case VersionTLS11:
		return moxierun.Lit("TLS 1.1")
	case VersionTLS12:
		return moxierun.Lit("TLS 1.2")
	case VersionTLS13:
		return moxierun.Lit("TLS 1.3")
	default:
		return []byte(fmt.Sprintf(moxierun.Lit("0x%04X"), version))
	}
	panic("moxie: unreachable")
}

var maxPlaintext int32 = 16384

var maxCiphertext int32 = 16384 + 2048

var maxCiphertextTLS13 int32 = 16384 + 256

var recordHeaderLen int32 = 5

var maxHandshake int32 = 65536

var maxHandshakeCertificateMsg int32 = 262144

var maxUselessRecords int32 = 16

type recordType uint8

var recordTypeChangeCipherSpec recordType = 20

var recordTypeAlert recordType = 21

var recordTypeHandshake recordType = 22

var recordTypeApplicationData recordType = 23

var typeHelloRequest uint8 = 0

var typeClientHello uint8 = 1

var typeServerHello uint8 = 2

var typeNewSessionTicket uint8 = 4

var typeEndOfEarlyData uint8 = 5

var typeEncryptedExtensions uint8 = 8

var typeCertificate uint8 = 11

var typeServerKeyExchange uint8 = 12

var typeCertificateRequest uint8 = 13

var typeServerHelloDone uint8 = 14

var typeCertificateVerify uint8 = 15

var typeClientKeyExchange uint8 = 16

var typeFinished uint8 = 20

var typeCertificateStatus uint8 = 22

var typeKeyUpdate uint8 = 24

var typeMessageHash uint8 = 254

var compressionNone uint8 = 0

var extensionServerName uint16 = 0

var extensionStatusRequest uint16 = 5

var extensionSupportedCurves uint16 = 10

var extensionSupportedPoints uint16 = 11

var extensionSignatureAlgorithms uint16 = 13

var extensionALPN uint16 = 16

var extensionSCT uint16 = 18

var extensionExtendedMasterSecret uint16 = 23

var extensionSessionTicket uint16 = 35

var extensionPreSharedKey uint16 = 41

var extensionEarlyData uint16 = 42

var extensionSupportedVersions uint16 = 43

var extensionCookie uint16 = 44

var extensionPSKModes uint16 = 45

var extensionCertificateAuthorities uint16 = 47

var extensionSignatureAlgorithmsCert uint16 = 50

var extensionKeyShare uint16 = 51

var extensionQUICTransportParameters uint16 = 57

var extensionRenegotiationInfo uint16 = 0xff01

var extensionECHOuterExtensions uint16 = 0xfd00

var extensionEncryptedClientHello uint16 = 0xfe0d

var scsvRenegotiation uint16 = 0x00ff

type CurveID uint16

var CurveP256 CurveID = 23

var CurveP384 CurveID = 24

var CurveP521 CurveID = 25

var X25519 CurveID = 29

var X25519MLKEM768 CurveID = 4588

var SecP256r1MLKEM768 CurveID = 4587

var SecP384r1MLKEM1024 CurveID = 4589

func isTLS13OnlyKeyExchange(curve CurveID) (rok bool) {
	switch curve {
	case X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024:
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}

func isPQKeyExchange(curve CurveID) (rok bool) {
	switch curve {
	case X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024:
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}

type keyShare struct {
	group CurveID
	data  []byte
}

var pskModePlain uint8 = 0

var pskModeDHE uint8 = 1

type pskIdentity struct {
	label               []byte
	obfuscatedTicketAge uint32
}

var pointFormatUncompressed uint8 = 0

var statusTypeOCSP uint8 = 1

var certTypeRSASign int32 = 1

var certTypeECDSASign int32 = 64

const (
	signaturePKCS1v15 uint8 = 0 + 225
	signatureRSAPSS         = uint8(1 + 225)
	signatureECDSA          = uint8(2 + 225)
	signatureEd25519        = uint8(3 + 225)
)

var directSigning crypto.Hash = 0

func _helloRetryRequestRandom() (rb []byte) {

	return []byte([]byte{0xCF, 0x21, 0xAD, 0x74, 0xE5, 0x9A, 0x61, 0x11, 0xBE, 0x1D, 0x8C, 0x02, 0x1E, 0x65, 0xB8, 0x91, 0xC2, 0xA2, 0x11, 0x16, 0x7A, 0xBB, 0x8C, 0x5E, 0x07, 0x9E, 0x09, 0xE2, 0xC8, 0xA8, 0x33, 0x9C})
}

var downgradeCanaryTLS12 = moxierun.Lit("DOWNGRD\x01")

var downgradeCanaryTLS11 = moxierun.Lit("DOWNGRD\x00")

var testingOnlyForceDowngradeCanary = false

type ConnectionState struct {
	Version                           uint16
	HandshakeComplete                 bool
	DidResume                         bool
	CipherSuite                       uint16
	CurveID                           CurveID
	NegotiatedProtocol                []byte
	NegotiatedProtocolIsMutual        bool
	ServerName                        []byte
	PeerCertificates                  []*x509.Certificate
	VerifiedChains                    [][]*x509.Certificate
	SignedCertificateTimestamps       [][]byte
	OCSPResponse                      []byte
	TLSUnique                         []byte
	ECHAccepted                       bool
	HelloRetryRequest                 bool
	ekm                               ekmFunc
	testingOnlyPeerSignatureAlgorithm SignatureScheme
}

func (cs *ConnectionState) ExportKeyingMaterial(label []byte, ctxInfo []byte, length int32) (rb []byte, rerr error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ConnectionState).ExportKeyingMaterial called on nil"))
	}
	return cs.ekm.ekm(label, ctxInfo, length)
}

type ClientAuthType int32

const (
	NoClientCert ClientAuthType = 0

	RequestClientCert = ClientAuthType(1)

	RequireAnyClientCert = ClientAuthType(2)

	VerifyClientCertIfGiven = ClientAuthType(3)

	RequireAndVerifyClientCert = ClientAuthType(4)
)

func requiresClientCert(c ClientAuthType) (rok bool) {
	switch c {
	case RequireAnyClientCert, RequireAndVerifyClientCert:
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}

type ClientSessionCache interface {
	Get(sessionKey []byte) (session *ClientSessionState, ok bool)
	Put(sessionKey []byte, cs *ClientSessionState)
}

//go:generate stringer -linecomment -type=SignatureScheme,CurveID,ClientAuthType -output=common_string.go

type SignatureScheme uint16

var PKCS1WithSHA256 SignatureScheme = 0x0401

var PKCS1WithSHA384 SignatureScheme = 0x0501

var PKCS1WithSHA512 SignatureScheme = 0x0601

var PSSWithSHA256 SignatureScheme = 0x0804

var PSSWithSHA384 SignatureScheme = 0x0805

var PSSWithSHA512 SignatureScheme = 0x0806

var ECDSAWithP256AndSHA256 SignatureScheme = 0x0403

var ECDSAWithP384AndSHA384 SignatureScheme = 0x0503

var ECDSAWithP521AndSHA512 SignatureScheme = 0x0603

var Ed25519 SignatureScheme = 0x0807

var PKCS1WithSHA1 SignatureScheme = 0x0201

var ECDSAWithSHA1 SignatureScheme = 0x0203

type ClientHelloInfo struct {
	CipherSuites      []uint16
	ServerName        []byte
	SupportedCurves   []CurveID
	SupportedPoints   []uint8
	SignatureSchemes  []SignatureScheme
	SupportedProtos   [][]byte
	SupportedVersions []uint16
	Extensions        []uint16
	Conn              net.Conn
	HelloRetryRequest bool
	config            *Config
	ctx               context.Context
}

func (c *ClientHelloInfo) Context() (rcontext context.Context) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ClientHelloInfo).Context called on nil"))
	}
	return c.ctx
}

type CertificateRequestInfo struct {
	AcceptableCAs    [][]byte
	SignatureSchemes []SignatureScheme
	Version          uint16
	ctx              context.Context
}

func (c *CertificateRequestInfo) Context() (rcontext context.Context) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*CertificateRequestInfo).Context called on nil"))
	}
	return c.ctx
}

type RenegotiationSupport int32

const (
	RenegotiateNever RenegotiationSupport = 0

	RenegotiateOnceAsClient = RenegotiationSupport(1)

	RenegotiateFreelyAsClient = RenegotiationSupport(2)
)

type Config struct {
	Rand                                io.Reader
	Time                                func() time.Time
	Certificates                        []Certificate
	NameToCertificate                   map[string]*Certificate
	GetCertificate                      func(*ClientHelloInfo) (*Certificate, error)
	GetClientCertificate                func(*CertificateRequestInfo) (*Certificate, error)
	GetConfigForClient                  func(*ClientHelloInfo) (*Config, error)
	VerifyPeerCertificate               func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error
	VerifyConnection                    func(ConnectionState) error
	RootCAs                             *x509.CertPool
	NextProtos                          [][]byte
	ServerName                          []byte
	ClientAuth                          ClientAuthType
	ClientCAs                           *x509.CertPool
	InsecureSkipVerify                  bool
	CipherSuites                        []uint16
	PreferServerCipherSuites            bool
	SessionTicketsDisabled              bool
	SessionTicketKey                    []byte
	ClientSessionCache                  ClientSessionCache
	UnwrapSession                       func(identity []byte, cs ConnectionState) (*SessionState, error)
	WrapSession                         func(ConnectionState, *SessionState) ([]byte, error)
	MinVersion                          uint16
	MaxVersion                          uint16
	CurvePreferences                    []CurveID
	DynamicRecordSizingDisabled         bool
	Renegotiation                       RenegotiationSupport
	KeyLogWriter                        io.Writer
	EncryptedClientHelloConfigList      []byte
	EncryptedClientHelloRejectionVerify func(ConnectionState) error
	GetEncryptedClientHelloKeys         func(*ClientHelloInfo) ([]EncryptedClientHelloKey, error)
	EncryptedClientHelloKeys            []EncryptedClientHelloKey
	sessionTicketKeys                   []ticketKey
	autoSessionTicketKeys               []ticketKey
}

type EncryptedClientHelloKey struct {
	Config      []byte
	PrivateKey  []byte
	SendAsRetry bool
}

var ticketKeyLifetime = 7 * 24 * time.Hour

var ticketKeyRotation = 24 * time.Hour

type ticketKey struct {
	aesKey  []byte
	hmacKey []byte
	created time.Time
}

func (c *Config) ticketKeyFromBytes(b []byte) (key ticketKey) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).ticketKeyFromBytes called on nil"))
	}
	hashed := sha512.Sum512(b)
	_ = hashed

	var legacyTicketKeyNameLen int32 = 16
	_ = legacyTicketKeyNameLen
	key.aesKey = make([]byte, 16)
	key.hmacKey = make([]byte, 16)
	mxutil.CopyFrom(key.aesKey, hashed, legacyTicketKeyNameLen)
	mxutil.CopyFrom(key.hmacKey, hashed, legacyTicketKeyNameLen+int32(len(key.aesKey)))
	key.created = c.time()
	return key
}

var maxSessionTicketLifetime = 7 * 24 * time.Hour

func (c *Config) Clone() (rconfig *Config) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).Clone called on nil"))
	}
	if c == nil {
		return nil
	}
	return &Config{Rand: c.Rand, Time: c.Time, Certificates: c.Certificates, NameToCertificate: c.NameToCertificate, GetCertificate: c.GetCertificate, GetClientCertificate: c.GetClientCertificate, GetConfigForClient: c.GetConfigForClient, GetEncryptedClientHelloKeys: c.GetEncryptedClientHelloKeys, VerifyPeerCertificate: c.VerifyPeerCertificate, VerifyConnection: c.VerifyConnection, RootCAs: c.RootCAs, NextProtos: c.NextProtos, ServerName: c.ServerName, ClientAuth: c.ClientAuth, ClientCAs: c.ClientCAs, InsecureSkipVerify: c.InsecureSkipVerify, CipherSuites: c.CipherSuites, PreferServerCipherSuites: c.PreferServerCipherSuites, SessionTicketsDisabled: c.SessionTicketsDisabled, SessionTicketKey: c.SessionTicketKey, ClientSessionCache: c.ClientSessionCache, UnwrapSession: c.UnwrapSession, WrapSession: c.WrapSession, MinVersion: c.MinVersion, MaxVersion: c.MaxVersion, CurvePreferences: c.CurvePreferences, DynamicRecordSizingDisabled: c.DynamicRecordSizingDisabled, Renegotiation: c.Renegotiation, KeyLogWriter: c.KeyLogWriter, EncryptedClientHelloConfigList: c.EncryptedClientHelloConfigList, EncryptedClientHelloRejectionVerify: c.EncryptedClientHelloRejectionVerify, EncryptedClientHelloKeys: c.EncryptedClientHelloKeys, sessionTicketKeys: c.sessionTicketKeys, autoSessionTicketKeys: c.autoSessionTicketKeys}
}

func _deprecatedSessionTicketKey() (rb []byte) { return moxierun.Lit("DEPRECATED") }

func (c *Config) initLegacySessionTicketKeyRLocked() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).initLegacySessionTicketKeyRLocked called on nil"))
	}

	depKey := _deprecatedSessionTicketKey()
	_ = depKey
	if int32(len(c.SessionTicketKey)) != 0 && (bytes.HasPrefix(c.SessionTicketKey, depKey) || int32(len(c.sessionTicketKeys)) > 0) {
		return
	}
	if int32(len(c.SessionTicketKey)) == 0 {
		c.SessionTicketKey = make([]byte, 32)
		if _, err := io.ReadFull(c.rand(), c.SessionTicketKey); err != nil {
			moxierun.Fatal(fmt.Sprintf(moxierun.Lit("tls: unable to generate random session ticket key: %v"), err))
		}

		copy(c.SessionTicketKey, depKey)
	} else if !bytes.HasPrefix(c.SessionTicketKey, depKey) && int32(len(c.sessionTicketKeys)) == 0 {
		c.sessionTicketKeys = []ticketKey{c.ticketKeyFromBytes(c.SessionTicketKey)}
	}
}

func (c *Config) ticketKeys(configForClient *Config) (rticketKey []ticketKey) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).ticketKeys called on nil"))
	}

	if configForClient != nil {
		if configForClient.SessionTicketsDisabled {
			return nil
		}
		configForClient.initLegacySessionTicketKeyRLocked()
		if int32(len(configForClient.sessionTicketKeys)) != 0 {
			return configForClient.sessionTicketKeys
		}
	}
	if c.SessionTicketsDisabled {
		return nil
	}
	c.initLegacySessionTicketKeyRLocked()
	if int32(len(c.sessionTicketKeys)) != 0 {
		return c.sessionTicketKeys
	}

	if int32(len(c.autoSessionTicketKeys)) > 0 && func() time.Duration {
		__moxie_recv := c.time()
		_ = __moxie_recv
		return __moxie_recv.Sub(c.autoSessionTicketKeys[0].created)
	}() < ticketKeyRotation {
		return c.autoSessionTicketKeys
	}

	if int32(len(c.autoSessionTicketKeys)) == 0 || func() time.Duration {
		__moxie_recv := c.time()
		_ = __moxie_recv
		return __moxie_recv.Sub(c.autoSessionTicketKeys[0].created)
	}() >= ticketKeyRotation {
		newKey := make([]byte, 32)
		_ = newKey
		if _, err := io.ReadFull(c.rand(), newKey); err != nil {
			moxierun.Fatal(fmt.Sprintf(moxierun.Lit("unable to generate random session ticket key: %v"), err))
		}
		valid := make([]ticketKey, 0, int32(len(c.autoSessionTicketKeys))+1)
		_ = valid
		valid = moxierun.Push(valid, c.ticketKeyFromBytes(newKey))
		for _, k := range c.autoSessionTicketKeys {
			_ = k

			if func() time.Duration {
				__moxie_recv := c.time()
				_ = __moxie_recv
				return __moxie_recv.Sub(k.created)
			}() < ticketKeyLifetime {
				valid = moxierun.Push(valid, k)
			}
		}
		c.autoSessionTicketKeys = valid
	}
	return c.autoSessionTicketKeys
}

func (c *Config) SetSessionTicketKeys(keys [][]byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).SetSessionTicketKeys called on nil"))
	}
	if int32(len(keys)) == 0 {
		moxierun.Fatal(moxierun.Lit("tls: keys must have at least one key"))
	}
	newKeys := make([]ticketKey, int32(len(keys)))
	_ = newKeys
	for __moxie_i, b := range keys {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		newKeys[i] = c.ticketKeyFromBytes(b)
	}
	c.sessionTicketKeys = newKeys
}

func (c *Config) rand() (rreader io.Reader) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).rand called on nil"))
	}
	r := c.Rand
	_ = r
	if r == nil {
		return rand.Reader()
	}
	return r
}

func (c *Config) time() (rtime time.Time) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).time called on nil"))
	}
	t := c.Time
	_ = t
	if t == nil {
		t = time.Now
	}
	return t()
}

func (c *Config) cipherSuites(aesGCMPreferred bool) (ruint16 []uint16) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).cipherSuites called on nil"))
	}
	var cipherSuites []uint16
	_ = cipherSuites
	if c.CipherSuites == nil {
		cipherSuites = defaultCipherSuites(aesGCMPreferred)
	} else {
		cipherSuites = supportedCipherSuites(aesGCMPreferred)
		var allowed []uint16
		_ = allowed
		for _, id := range cipherSuites {
			_ = id
			if slices.Contains(c.CipherSuites, id) {
				allowed = moxierun.Push(allowed, id)
			}
		}
		cipherSuites = allowed
	}
	if fips140tls.Required() {
		cipherSuites = slices.DeleteFunc(cipherSuites, func(id uint16) bool {
			return !slices.Contains(_allowedCipherSuitesFIPS(), id)
		})
	}
	return cipherSuites
}

func (c *Config) supportedCipherSuites() (ruint16 []uint16) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).supportedCipherSuites called on nil"))
	}
	return c.cipherSuites(false)
}

var _supportedVersionsListTable = []uint16{VersionTLS13, VersionTLS12, VersionTLS11, VersionTLS10}

func _supportedVersionsList() (ruint16 []uint16) {
	return _supportedVersionsListTable
}

var roleClient = true

var roleServer = false

func (c *Config) supportedVersions(isClient bool) (ruint16 []uint16) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).supportedVersions called on nil"))
	}
	svl := _supportedVersionsList()
	_ = svl
	versions := make([]uint16, 0, int32(len(svl)))
	_ = versions
	for _, v := range svl {
		_ = v
		if fips140tls.Required() && !slices.Contains(_allowedSupportedVersionsFIPS(), v) {
			continue
		}
		if (c == nil || c.MinVersion == 0) && v < VersionTLS12 {
			continue
		}
		if isClient && !moxierun.BytesEqual(c.EncryptedClientHelloConfigList, nil) && v < VersionTLS13 {
			continue
		}
		if c != nil && c.MinVersion != 0 && v < c.MinVersion {
			continue
		}
		if c != nil && c.MaxVersion != 0 && v > c.MaxVersion {
			continue
		}
		versions = moxierun.Push(versions, v)
	}
	return versions
}

func (c *Config) maxSupportedVersion(isClient bool) (rn uint16) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).maxSupportedVersion called on nil"))
	}
	supportedVersions := c.supportedVersions(isClient)
	_ = supportedVersions
	if int32(len(supportedVersions)) == 0 {
		return 0
	}
	return supportedVersions[0]
}

func supportedVersionsFromMax(maxVersion uint16) (ruint16 []uint16) {
	svl := _supportedVersionsList()
	_ = svl
	versions := make([]uint16, 0, int32(len(svl)))
	_ = versions
	for _, v := range svl {
		_ = v
		if v > maxVersion {
			continue
		}
		versions = moxierun.Push(versions, v)
	}
	return versions
}

func (c *Config) curvePreferences(version uint16) (rcurveID []CurveID) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).curvePreferences called on nil"))
	}
	curvePreferences := defaultCurvePreferences()
	_ = curvePreferences
	if fips140tls.Required() {
		curvePreferences = slices.DeleteFunc(curvePreferences, func(x CurveID) bool {
			return !slices.Contains(_allowedCurvePreferencesFIPS(), x)
		})
	}
	if c != nil && int32(len(c.CurvePreferences)) != 0 {
		var chosen []CurveID
		_ = chosen
		for _, x := range curvePreferences {
			_ = x
			if slices.Contains(c.CurvePreferences, x) {
				chosen = moxierun.Push(chosen, x)
			}
		}
		curvePreferences = chosen
	}
	if version < VersionTLS13 {
		curvePreferences = slices.DeleteFunc(curvePreferences, isTLS13OnlyKeyExchange)
	}
	return curvePreferences
}

func (c *Config) supportsCurve(version uint16, curve CurveID) (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).supportsCurve called on nil"))
	}
	return slices.Contains(c.curvePreferences(version), curve)
}

func (c *Config) mutualVersion(isClient bool, peerVersions []uint16) (rn uint16, rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).mutualVersion called on nil"))
	}
	supportedVersions := c.supportedVersions(isClient)
	_ = supportedVersions
	for _, v := range supportedVersions {
		_ = v
		if slices.Contains(peerVersions, v) {
			return v, true
		}
	}
	return 0, false
}

var errNoCertificates error

func (c *Config) getCertificate(clientHello *ClientHelloInfo) (rcertificate *Certificate, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).getCertificate called on nil"))
	}
	if c.GetCertificate != nil && (int32(len(c.Certificates)) == 0 || int32(len(clientHello.ServerName)) > 0) {
		cert, err := c.GetCertificate(clientHello)
		_ = cert
		_ = err
		if cert != nil || err != nil {
			return cert, err
		}
	}
	if int32(len(c.Certificates)) == 0 {
		return nil, errNoCertificates
	}
	if int32(len(c.Certificates)) == 1 {

		return &c.Certificates[0], nil
	}
	if c.NameToCertificate != nil {
		name := bytes.ToLower(clientHello.ServerName)
		_ = name
		if cert, ok := c.NameToCertificate[string(name)]; ok {
			return cert, nil
		}
		if int32(len(name)) > 0 {
			labels := bytes.Split(name, moxierun.Lit("."))
			_ = labels
			labels[0] = moxierun.Lit("*")
			wildcardName := bytes.Join(labels, moxierun.Lit("."))
			_ = wildcardName
			if cert, ok := c.NameToCertificate[string(wildcardName)]; ok {
				return cert, nil
			}
		}
	}
	for _, cert := range c.Certificates {
		_ = cert
		if err := clientHello.SupportsCertificate(&cert); err == nil {
			return &cert, nil
		}
	}

	return &c.Certificates[0], nil
}

type rsaFallbackFilter struct {
	vers uint16
}

func (f *rsaFallbackFilter) cipherSuiteOk(c *cipherSuite) (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*rsaFallbackFilter).cipherSuiteOk called on nil"))
	}
	if c.flags&suiteECDHE != 0 {
		return false
	}
	if f.vers < VersionTLS12 && c.flags&suiteTLS12 != 0 {
		return false
	}
	return true
}

type certCipherFilter struct {
	vers             uint16
	ecdsaCipherSuite bool
}

func (f *certCipherFilter) cipherSuiteOk(c *cipherSuite) (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certCipherFilter).cipherSuiteOk called on nil"))
	}
	if c.flags&suiteECDHE == 0 {
		return false
	}
	if c.flags&suiteECSign != 0 {
		if !f.ecdsaCipherSuite {
			return false
		}
	} else {
		if f.ecdsaCipherSuite {
			return false
		}
	}
	if f.vers < VersionTLS12 && c.flags&suiteTLS12 != 0 {
		return false
	}
	return true
}

func supportsRSAFallback(unsupported error, vers uint16, c *Certificate, chi *ClientHelloInfo, config *Config) (rerr error) {

	if vers == VersionTLS13 {
		return unsupported
	}

	if priv, ok2 := c.PrivateKey.(crypto.Decrypter); ok2 {
		if _, ok1 := priv.Public().(*rsa.PublicKey); !ok1 {
			return unsupported
		}
	} else {
		return unsupported
	}

	rsaCipherSuite := selectCipherSuite(chi.CipherSuites, config.supportedCipherSuites(), &rsaFallbackFilter{vers: vers})
	_ = rsaCipherSuite
	if rsaCipherSuite == nil {
		return unsupported
	}
	return nil
}

func (chi *ClientHelloInfo) SupportsCertificate(c *Certificate) (rerr error) {
	if chi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ClientHelloInfo).SupportsCertificate called on nil"))
	}

	config := chi.config
	_ = config
	if config == nil {
		config = &Config{}
	}
	vers, ok4 := config.mutualVersion(roleServer, chi.SupportedVersions)
	_ = vers
	_ = ok4
	if !ok4 {
		return errors.New(moxierun.Lit("no mutually supported protocol versions"))
	}

	if int32(len(chi.ServerName)) != 0 {
		x509Cert, err3 := c.leaf()
		_ = x509Cert
		_ = err3
		if err3 != nil {
			return fmt.Errorf(moxierun.Lit("failed to parse certificate: %w"), err3)
		}
		if err2 := x509Cert.VerifyHostname(chi.ServerName); err2 != nil {
			return fmt.Errorf(moxierun.Lit("certificate is not valid for requested server name: %w"), err2)
		}
	}

	if int32(len(chi.SignatureSchemes)) > 0 {
		if _, err1 := selectSignatureScheme(vers, c, chi.SignatureSchemes); err1 != nil {
			return supportsRSAFallback(err1, vers, c, chi, config)
		}
	}

	if vers == VersionTLS13 {
		return nil
	}

	ecdheSupported, err4 := supportsECDHE(config, vers, chi.SupportedCurves, chi.SupportedPoints)
	_ = ecdheSupported
	_ = err4
	if err4 != nil {
		return err4
	}
	if !ecdheSupported {
		return supportsRSAFallback(errors.New(moxierun.Lit("client doesn't support ECDHE, can only use legacy RSA key exchange")), vers, c, chi, config)
	}
	var ecdsaCipherSuite bool
	_ = ecdsaCipherSuite
	if priv, ok3 := c.PrivateKey.(crypto.Signer); ok3 {
		switch pub := priv.Public().(type) {
		case *ecdsa.PublicKey:
			var curve CurveID
			switch pub.Curve {
			case elliptic.P256():
				curve = CurveP256
			case elliptic.P384():
				curve = CurveP384
			case elliptic.P521():
				curve = CurveP521
			default:
				return supportsRSAFallback(unsupportedCertificateError(c), vers, c, chi, config)
			}
			var curveOk bool
			for _, c1 := range chi.SupportedCurves {
				_ = c1
				if c1 == curve && config.supportsCurve(vers, c1) {
					curveOk = true
					break
				}
			}
			if !curveOk {
				return errors.New(moxierun.Lit("client doesn't support certificate curve"))
			}
			ecdsaCipherSuite = true
		case *ed25519.PublicKey:
			if vers < VersionTLS12 || int32(len(chi.SignatureSchemes)) == 0 {
				return errors.New(moxierun.Lit("connection doesn't support Ed25519"))
			}
			ecdsaCipherSuite = true
		case *rsa.PublicKey:
		default:
			return supportsRSAFallback(unsupportedCertificateError(c), vers, c, chi, config)
		}
	} else {
		return supportsRSAFallback(unsupportedCertificateError(c), vers, c, chi, config)
	}

	cipherSuite1 := selectCipherSuite(chi.CipherSuites, config.supportedCipherSuites(), &certCipherFilter{vers: vers, ecdsaCipherSuite: ecdsaCipherSuite})
	_ = cipherSuite1
	if cipherSuite1 == nil {
		return supportsRSAFallback(errors.New(moxierun.Lit("client doesn't support any cipher suites compatible with the certificate")), vers, c, chi, config)
	}
	return nil
}

func (cri *CertificateRequestInfo) SupportsCertificate(c *Certificate) (rerr error) {
	if cri == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*CertificateRequestInfo).SupportsCertificate called on nil"))
	}
	if _, err2 := selectSignatureScheme(cri.Version, c, cri.SignatureSchemes); err2 != nil {
		return err2
	}
	if int32(len(cri.AcceptableCAs)) == 0 {
		return nil
	}
	for __moxie_i, cert := range c.Certificate {
		_ = __moxie_i
		_ = cert
		var j int32 = int32(__moxie_i)
		_ = j
		x509Cert := c.Leaf
		_ = x509Cert

		if j != 0 || x509Cert == nil {
			var err1 error
			_ = err1
			if x509Cert, err1 = x509.ParseCertificate(cert); err1 != nil {
				return fmt.Errorf(moxierun.Lit("failed to parse certificate #%d in the chain: %w"), j, err1)
			}
		}
		for _, ca := range cri.AcceptableCAs {
			_ = ca
			if bytes.Equal(x509Cert.RawIssuer, ca) {
				return nil
			}
		}
	}
	return errors.New(moxierun.Lit("chain is not signed by an acceptable CA"))
}

func certDNSNames(cert *Certificate) (names [][]byte, ok bool) {
	x509Cert, err := cert.leaf()
	_ = x509Cert
	_ = err
	if err != nil {
		return nil, false
	}
	if int32(len(x509Cert.Subject.CommonName)) != 0 && int32(len(x509Cert.DNSNames)) == 0 {
		names = moxierun.Push(names, []byte(x509Cert.Subject.CommonName))
	}
	for _, san := range x509Cert.DNSNames {
		_ = san
		names = moxierun.Push(names, san)
	}
	return moxierun.Clone(names), true
}

func (c *Config) BuildNameToCertificate() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).BuildNameToCertificate called on nil"))
	}
	c.NameToCertificate = map[string]*Certificate{}
	var names [][]byte
	_ = names
	var ok bool
	_ = ok
	var i, j int32
	_ = i
	_ = j
	for i = 0; i < int32(int32(len(c.Certificates))); i++ {
		names, ok = certDNSNames(&c.Certificates[i])
		if !ok {
			continue
		}
		for j = 0; j < int32(int32(len(names))); j++ {
			c.NameToCertificate[string(names[j])] = &c.Certificates[i]
		}
	}
}

var keyLogLabelTLS12 = moxierun.Lit("CLIENT_RANDOM")

var keyLogLabelClientHandshake = moxierun.Lit("CLIENT_HANDSHAKE_TRAFFIC_SECRET")

var keyLogLabelServerHandshake = moxierun.Lit("SERVER_HANDSHAKE_TRAFFIC_SECRET")

var keyLogLabelClientTraffic = moxierun.Lit("CLIENT_TRAFFIC_SECRET_0")

var keyLogLabelServerTraffic = moxierun.Lit("SERVER_TRAFFIC_SECRET_0")

func (c *Config) writeKeyLog(label []byte, clientRandom []byte, secret []byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).writeKeyLog called on nil"))
	}
	if c.KeyLogWriter == nil {
		return nil
	}
	logLine := fmt.Appendf(nil, moxierun.Lit("%s %x %x\n"), label, clientRandom, secret)
	_ = logLine
	_, err := c.KeyLogWriter.Write(logLine)
	_ = err
	return err
}

type Certificate struct {
	Certificate                  [][]byte
	PrivateKey                   crypto.PrivateKey
	SupportedSignatureAlgorithms []SignatureScheme
	OCSPStaple                   []byte
	SignedCertificateTimestamps  [][]byte
	Leaf                         *x509.Certificate
}

func (c *Certificate) leaf() (rcertificate *x509.Certificate, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Certificate).leaf called on nil"))
	}
	if c.Leaf != nil {
		return c.Leaf, nil
	}
	return x509.ParseCertificate(c.Certificate[0])
}

type handshakeMessage interface {
	marshal() ([]byte, error)
	unmarshal([]byte) bool
}

type handshakeMessageWithOriginalBytes interface {
	handshakeMessage
	originalBytes() []byte
}

type lruSessionCache struct {
	m        map[string]*lruSessionCacheEntry
	head     *lruSessionCacheEntry
	tail     *lruSessionCacheEntry
	capacity int32
}

type lruSessionCacheEntry struct {
	sessionKey []byte
	state      *ClientSessionState
	prev       *lruSessionCacheEntry
	next       *lruSessionCacheEntry
}

func (c *lruSessionCache) linkFront(e *lruSessionCacheEntry) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*lruSessionCache).linkFront called on nil"))
	}
	e.prev = nil
	e.next = c.head
	if c.head != nil {
		c.head.prev = e
	}
	c.head = e
	if c.tail == nil {
		c.tail = e
	}
}

func (c *lruSessionCache) unlink(e *lruSessionCacheEntry) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*lruSessionCache).unlink called on nil"))
	}
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		c.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		c.tail = e.prev
	}
	e.prev = nil
	e.next = nil
}

func (c *lruSessionCache) moveToFront(e *lruSessionCacheEntry) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*lruSessionCache).moveToFront called on nil"))
	}
	if c.head == e {
		return
	}
	c.unlink(e)
	c.linkFront(e)
}

func NewLRUClientSessionCache(capacity int32) (rclientSessionCache ClientSessionCache) {
	var defaultSessionCacheCapacity int32 = 64
	_ = defaultSessionCacheCapacity
	if capacity < 1 {
		capacity = defaultSessionCacheCapacity
	}
	return &lruSessionCache{m: map[string]*lruSessionCacheEntry{}, capacity: capacity}
}

func (c *lruSessionCache) Put(sessionKey []byte, cs *ClientSessionState) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*lruSessionCache).Put called on nil"))
	}
	if entry3, ok := c.m[string(sessionKey)]; ok {
		if cs == nil {
			c.unlink(entry3)
			delete(c.m, string(sessionKey))
		} else {
			entry3.state = cs
			c.moveToFront(entry3)
		}
		return
	}
	if int32(len(c.m)) < c.capacity {
		entry1 := &lruSessionCacheEntry{sessionKey: sessionKey, state: cs}
		_ = entry1
		c.m[string(sessionKey)] = entry1
		c.linkFront(entry1)
		return
	}

	entry2 := c.tail
	_ = entry2
	delete(c.m, string(entry2.sessionKey))
	entry2.sessionKey = sessionKey
	entry2.state = cs
	c.moveToFront(entry2)
	c.m[string(sessionKey)] = entry2
}

func (c *lruSessionCache) Get(sessionKey []byte) (rclientSessionState *ClientSessionState, rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*lruSessionCache).Get called on nil"))
	}
	if entry, ok := c.m[string(sessionKey)]; ok {
		c.moveToFront(entry)
		return entry.state, true
	}
	return nil, false
}

func defaultConfig() (rconfig *Config) { return &Config{} }

func unexpectedMessageError(wanted handshakeMessage, got handshakeMessage) (rerr error) {
	return fmt.Errorf(moxierun.Lit("tls: received unexpected handshake message of type %s when waiting for %s"), handshakeMessageName(got), handshakeMessageName(wanted))
}

func supportedSignatureAlgorithms(minVers uint16) (rsignatureScheme []SignatureScheme) {
	sigAlgs := defaultSupportedSignatureAlgorithms()
	_ = sigAlgs
	filtered := make([]SignatureScheme, int32(len(sigAlgs)))
	_ = filtered
	n := int32(0)
	_ = n
	for _, s := range sigAlgs {
		_ = s
		if !isDisabledSignatureAlgorithm(minVers, s, false) {
			filtered[n] = s
			n++
		}
	}
	return moxierun.Reslice(filtered, int32(0), int32(n))
}

func isDisabledSignatureAlgorithm(version uint16, s SignatureScheme, isCert bool) (rok bool) {
	if fips140tls.Required() && !slices.Contains(_allowedSignatureAlgorithmsFIPS(), s) {
		return true
	}

	if isCert {
		return false
	}

	if version > VersionTLS12 {
		sigType, sigHash, _ := typeAndHashFromSignatureScheme(s)
		_ = sigType
		_ = sigHash
		if sigType == signaturePKCS1v15 || sigHash == crypto.SHA1 {
			return true
		}
	} else {
		_, sigHash, _ := typeAndHashFromSignatureScheme(s)
		_ = sigHash
		if sigHash == crypto.SHA1 {
			return true
		}
	}
	return false
}

func supportedSignatureAlgorithmsCert() (rsignatureScheme []SignatureScheme) {
	sigAlgs := defaultSupportedSignatureAlgorithms()
	_ = sigAlgs
	return slices.DeleteFunc(sigAlgs, func(s SignatureScheme) bool {
		return isDisabledSignatureAlgorithm(0, s, true)
	})
}

func isSupportedSignatureAlgorithm(sigAlg SignatureScheme, sigs []SignatureScheme) (rok bool) {
	return slices.Contains(sigs, sigAlg)
}

type CertificateVerificationError struct {
	UnverifiedCertificates []*x509.Certificate
	Err                    error
}

func (e CertificateVerificationError) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("tls: failed to verify certificate: %s"), e.Err))
}

func (e CertificateVerificationError) String() (rs string) { return string(e.Error()) }

func (e *CertificateVerificationError) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*CertificateVerificationError).Unwrap called on nil"))
	}
	return e.Err
}

func fipsAllowedChains(chains [][]*x509.Certificate) (rcertificate [][]*x509.Certificate, rerr error) {
	if !fips140tls.Required() {
		return moxierun.Clone(chains), nil
	}
	permittedChains := make([][]*x509.Certificate, 0, int32(len(chains)))
	_ = permittedChains
	for _, chain := range chains {
		_ = chain
		if fipsAllowChain(chain) {
			permittedChains = moxierun.Push(permittedChains, chain)
		}
	}
	if int32(len(permittedChains)) == 0 {
		return nil, errors.New(moxierun.Lit("tls: no FIPS compatible certificate chains found"))
	}
	return moxierun.Clone(permittedChains), nil
}

func fipsAllowChain(chain []*x509.Certificate) (rok bool) {
	if int32(len(chain)) == 0 {
		return false
	}
	for _, cert := range chain {
		_ = cert
		if !isCertificateAllowedFIPS(cert) {
			return false
		}
	}
	return true
}

func anyValidVerifiedChain(verifiedChains [][]*x509.Certificate, opts x509.VerifyOptions) (rok bool) {
	for _, chain := range verifiedChains {
		_ = chain
		if int32(len(chain)) == 0 {
			continue
		}
		expired := false
		_ = expired
		for _, cert := range chain {
			_ = cert
			if opts.CurrentTime.Before(cert.NotBefore) || opts.CurrentTime.After(cert.NotAfter) {
				expired = true
				break
			}
		}
		if expired {
			continue
		}

		root := chain[int32(len(chain))-1]
		_ = root
		if _, err := root.Verify(opts); err == nil {
			return true
		}
	}
	return false
}

func (v keyShare) String() string {
	return string(moxierun.Render(v))
}

func (v pskIdentity) String() string {
	return string(moxierun.Render(v))
}

func (v ConnectionState) String() string {
	return string(moxierun.Render(v))
}

func (v ClientHelloInfo) String() string {
	return string(moxierun.Render(v))
}

func (v CertificateRequestInfo) String() string {
	return string(moxierun.Render(v))
}

func (v Config) String() string {
	return string(moxierun.Render(v))
}

func (v EncryptedClientHelloKey) String() string {
	return string(moxierun.Render(v))
}

func (v ticketKey) String() string {
	return string(moxierun.Render(v))
}

func (v rsaFallbackFilter) String() string {
	return string(moxierun.Render(v))
}

func (v certCipherFilter) String() string {
	return string(moxierun.Render(v))
}

func (v Certificate) String() string {
	return string(moxierun.Render(v))
}

func (v lruSessionCache) String() string {
	return string(moxierun.Render(v))
}

func (v lruSessionCacheEntry) String() string {
	return string(moxierun.Render(v))
}
