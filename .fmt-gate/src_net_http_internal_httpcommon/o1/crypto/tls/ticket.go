package tls

import (
	"moxieout/crypto/aes"
	"moxieout/crypto/cipher"
	"moxieout/crypto/hmac"
	"moxieout/crypto/sha256"
	"moxieout/crypto/subtle"
	"moxieout/crypto/x509"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"

	"moxieout/x/crypto/cryptobyte"
)

type SessionState struct {
	Extra            [][]byte
	EarlyData        bool
	version          uint16
	isClient         bool
	cipherSuite      uint16
	createdAt        uint64
	secret           []byte
	extMasterSecret  bool
	peerCertificates []*x509.Certificate
	ocspResponse     []byte
	scts             [][]byte
	verifiedChains   [][]*x509.Certificate
	alpnProtocol     []byte
	useBy            uint64
	ageAdd           uint32
	ticket           []byte
	curveID          CurveID
}

func (s *SessionState) Bytes() (rb []byte, rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*SessionState).Bytes called on nil"))
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint16(s.version)
	if s.isClient {
		b.AddUint8(2)
	} else {
		b.AddUint8(1)
	}
	b.AddUint16(s.cipherSuite)
	addUint64(&b, s.createdAt)
	b.BeginUint8LengthPrefixed()
	b.AddBytes(s.secret)
	b.EndLengthPrefixed()
	b.BeginUint24LengthPrefixed()
	for _, extra := range s.Extra {
		_ = extra
		b.BeginUint24LengthPrefixed()
		b.AddBytes(extra)
		b.EndLengthPrefixed()
	}
	b.EndLengthPrefixed()
	if s.extMasterSecret {
		b.AddUint8(1)
	} else {
		b.AddUint8(0)
	}
	if s.EarlyData {
		b.AddUint8(1)
	} else {
		b.AddUint8(0)
	}
	marshalCertificate(&b, Certificate{Certificate: certificatesToBytesSlice(s.peerCertificates), OCSPStaple: s.ocspResponse, SignedCertificateTimestamps: s.scts})
	b.BeginUint24LengthPrefixed()
	for _, chain := range s.verifiedChains {
		_ = chain
		b.BeginUint24LengthPrefixed()
		if int32(len(chain)) == 0 {
			b.SetError(errors.New(moxierun.Lit("tls: internal error: empty verified chain")))
		} else {

			for _, cert := range moxierun.Reslice(chain, int32(1), int32(len(chain))) {
				_ = cert
				b.BeginUint24LengthPrefixed()
				b.AddBytes(cert.Raw)
				b.EndLengthPrefixed()
			}
		}
		b.EndLengthPrefixed()
	}
	b.EndLengthPrefixed()
	if s.EarlyData {
		b.BeginUint8LengthPrefixed()
		b.AddBytes([]byte(s.alpnProtocol))
		b.EndLengthPrefixed()
	}
	if s.version >= VersionTLS13 {
		if s.isClient {
			addUint64(&b, s.useBy)
			b.AddUint32(s.ageAdd)
		}
	} else {
		b.AddUint16(uint16(s.curveID))
	}
	return b.Bytes()
}

func certificatesToBytesSlice(certs []*x509.Certificate) (rbyte [][]byte) {
	s := make([][]byte, 0, int32(len(certs)))
	_ = s
	for _, c := range certs {
		_ = c
		s = moxierun.Push(s, c.Raw)
	}
	return s
}

func ParseSessionState(data []byte) (rsessionState *SessionState, rerr error) {
	ss := &SessionState{}
	_ = ss
	s := cryptobyte.String(data)
	_ = s
	var typ, extMasterSecret, earlyData uint8
	_ = typ
	_ = extMasterSecret
	_ = earlyData
	var cert3 Certificate
	_ = cert3
	var extra cryptobyte.String
	_ = extra
	if !s.ReadUint16(&ss.version) || !s.ReadUint8(&typ) || !s.ReadUint16(&ss.cipherSuite) || !readUint64(&s, &ss.createdAt) || !readUint8LengthPrefixed(&s, &ss.secret) || !s.ReadUint24LengthPrefixed(&extra) || !s.ReadUint8(&extMasterSecret) || !s.ReadUint8(&earlyData) || int32(len(ss.secret)) == 0 || !unmarshalCertificate(&s, &cert3) {
		return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
	}
	for !extra.Empty() {
		var e []byte
		_ = e
		if !readUint24LengthPrefixed(&extra, &e) {
			return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
		}
		ss.Extra = moxierun.Push(ss.Extra, e)
	}
	switch typ {
	case 1:
		ss.isClient = false
	case 2:
		ss.isClient = true
	default:
		return nil, errors.New(moxierun.Lit("tls: unknown session encoding"))
	}
	switch extMasterSecret {
	case 0:
		ss.extMasterSecret = false
	case 1:
		ss.extMasterSecret = true
	default:
		return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
	}
	switch earlyData {
	case 0:
		ss.EarlyData = false
	case 1:
		ss.EarlyData = true
	default:
		return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
	}
	for _, cert2 := range cert3.Certificate {
		_ = cert2
		c, err := func() (*x509.Certificate, error) {
			__moxie_recv := _globalCertCache()
			_ = __moxie_recv
			return __moxie_recv.newCert(cert2)
		}()
		_ = c
		_ = err
		if err != nil {
			return nil, err
		}
		ss.peerCertificates = moxierun.Push(ss.peerCertificates, c)
	}
	if ss.isClient && int32(len(ss.peerCertificates)) == 0 {
		return nil, errors.New(moxierun.Lit("tls: no server certificates in client session"))
	}
	ss.ocspResponse = cert3.OCSPStaple
	ss.scts = cert3.SignedCertificateTimestamps
	var chainList cryptobyte.String
	_ = chainList
	if !s.ReadUint24LengthPrefixed(&chainList) {
		return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
	}
	for !chainList.Empty() {
		var certList cryptobyte.String
		_ = certList
		if !chainList.ReadUint24LengthPrefixed(&certList) {
			return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
		}
		var chain []*x509.Certificate
		_ = chain
		if int32(len(ss.peerCertificates)) == 0 {
			return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
		}
		chain = moxierun.Push(chain, ss.peerCertificates[0])
		for !certList.Empty() {
			var cert1 []byte
			_ = cert1
			if !readUint24LengthPrefixed(&certList, &cert1) {
				return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
			}
			c, err := func() (*x509.Certificate, error) {
				__moxie_recv := _globalCertCache()
				_ = __moxie_recv
				return __moxie_recv.newCert(cert1)
			}()
			_ = c
			_ = err
			if err != nil {
				return nil, err
			}
			chain = moxierun.Push(chain, c)
		}
		ss.verifiedChains = moxierun.Push(ss.verifiedChains, chain)
	}
	if ss.EarlyData {
		var alpn []byte
		_ = alpn
		if !readUint8LengthPrefixed(&s, &alpn) {
			return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
		}
		ss.alpnProtocol = []byte(alpn)
	}
	if ss.version >= VersionTLS13 {
		if ss.isClient {
			if !s.ReadUint64(&ss.useBy) || !s.ReadUint32(&ss.ageAdd) {
				return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
			}
		}
	} else {
		if !s.ReadUint16((*uint16)(&ss.curveID)) {
			return nil, errors.New(moxierun.Lit("tls: invalid session encoding"))
		}
	}
	return ss, nil
}

func (c *Conn) sessionState() (rsessionState *SessionState) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).sessionState called on nil"))
	}
	return &SessionState{version: c.vers, cipherSuite: c.cipherSuite, createdAt: uint64(func() int64 {
		__moxie_recv := c.config.time()
		_ = __moxie_recv
		return __moxie_recv.Unix()
	}()), alpnProtocol: c.clientProtocol, peerCertificates: c.peerCertificates, ocspResponse: c.ocspResponse, scts: c.scts, isClient: c.isClient, extMasterSecret: c.extMasterSecret, verifiedChains: c.verifiedChains, curveID: c.curveID}
}

func (c *Config) EncryptTicket(cs ConnectionState, ss *SessionState) (rb []byte, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).EncryptTicket called on nil"))
	}
	ticketKeys := c.ticketKeys(nil)
	_ = ticketKeys
	stateBytes, err := ss.Bytes()
	_ = stateBytes
	_ = err
	if err != nil {
		return nil, err
	}
	return c.encryptTicket(stateBytes, ticketKeys)
}

func (c *Config) encryptTicket(state []byte, ticketKeys []ticketKey) (rb []byte, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).encryptTicket called on nil"))
	}
	if int32(len(ticketKeys)) == 0 {
		return nil, errors.New(moxierun.Lit("tls: internal error: session ticket keys unavailable"))
	}
	encrypted := make([]byte, aes.BlockSize+int32(len(state))+sha256.Size)
	_ = encrypted
	iv := moxierun.Reslice(encrypted, int32(0), int32(aes.BlockSize))
	_ = iv
	ciphertext := moxierun.Reslice(encrypted, int32(aes.BlockSize), int32(int32(len(encrypted))-sha256.Size))
	_ = ciphertext
	authenticated := moxierun.Reslice(encrypted, int32(0), int32(int32(len(encrypted))-sha256.Size))
	_ = authenticated
	macBytes := moxierun.Reslice(encrypted, int32(int32(len(encrypted))-sha256.Size), int32(len(encrypted)))
	_ = macBytes
	if _, err2 := io.ReadFull(c.rand(), iv); err2 != nil {
		return nil, err2
	}
	key := ticketKeys[0]
	_ = key
	block, err1 := aes.NewCipher(key.aesKey)
	_ = block
	_ = err1
	if err1 != nil {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("tls: failed to create cipher while encrypting ticket: "), []byte(err1.Error())))
	}
	cipher.NewCTR(block, iv).XORKeyStream(ciphertext, state)
	mac := hmac.New(sha256.New, key.hmacKey)
	_ = mac
	mac.Write(authenticated)
	mac.Sum(moxierun.Resize(macBytes, 0))
	return []byte(encrypted), nil
}

func (c *Config) DecryptTicket(identity []byte, cs ConnectionState) (rsessionState *SessionState, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).DecryptTicket called on nil"))
	}
	ticketKeys := c.ticketKeys(nil)
	_ = ticketKeys
	stateBytes := c.decryptTicket(identity, ticketKeys)
	_ = stateBytes
	if moxierun.BytesEqual(stateBytes, nil) {
		return nil, nil
	}
	s, err := ParseSessionState(stateBytes)
	_ = s
	_ = err
	if err != nil {
		return nil, nil
	}
	return s, nil
}

func (c *Config) decryptTicket(encrypted []byte, ticketKeys []ticketKey) (rb []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Config).decryptTicket called on nil"))
	}
	if int32(len(encrypted)) < aes.BlockSize+sha256.Size {
		return nil
	}
	iv := moxierun.Reslice(encrypted, int32(0), int32(aes.BlockSize))
	_ = iv
	ciphertext := moxierun.Reslice(encrypted, int32(aes.BlockSize), int32(int32(len(encrypted))-sha256.Size))
	_ = ciphertext
	authenticated := moxierun.Reslice(encrypted, int32(0), int32(int32(len(encrypted))-sha256.Size))
	_ = authenticated
	macBytes := moxierun.Reslice(encrypted, int32(int32(len(encrypted))-sha256.Size), int32(len(encrypted)))
	_ = macBytes
	for _, key := range ticketKeys {
		_ = key
		mac := hmac.New(sha256.New, key.hmacKey)
		_ = mac
		mac.Write(authenticated)
		expected := mac.Sum(nil)
		_ = expected
		if subtle.ConstantTimeCompare(macBytes, expected) != 1 {
			continue
		}
		block, err := aes.NewCipher(key.aesKey)
		_ = block
		_ = err
		if err != nil {
			return nil
		}
		plaintext := make([]byte, int32(len(ciphertext)))
		_ = plaintext
		cipher.NewCTR(block, iv).XORKeyStream(plaintext, ciphertext)
		return []byte(plaintext)
	}
	return nil
}

type ClientSessionState struct {
	session *SessionState
}

func (cs *ClientSessionState) ResumptionState() (ticket []byte, state *SessionState, err error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ClientSessionState).ResumptionState called on nil"))
	}
	if cs == nil || cs.session == nil {
		return nil, nil, nil
	}
	return []byte(cs.session.ticket), cs.session, nil
}

func NewResumptionState(ticket []byte, state *SessionState) (rclientSessionState *ClientSessionState, rerr error) {
	state.ticket = ticket
	return &ClientSessionState{session: state}, nil
}

//mxtogo:generated stringer
func (v SessionState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ClientSessionState) String() string {
	return string(moxierun.Render(v))
}
