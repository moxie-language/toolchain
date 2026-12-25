package tls

import (
	"moxieout/bytes"
	"moxieout/context"
	"moxieout/crypto"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/hpke"
	"moxieout/crypto/internal/fips140/tls13"
	"moxieout/crypto/rsa"
	"moxieout/crypto/subtle"
	"moxieout/crypto/tls/internal/fips140tls"
	"moxieout/crypto/x509"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/hash"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/slices"
	"moxieout/time"
)

type clientHandshakeState struct {
	c            *Conn
	ctx          context.Context
	serverHello  *serverHelloMsg
	hello        *clientHelloMsg
	suite        *cipherSuite
	finishedHash finishedHash
	masterSecret []byte
	session      *SessionState
	ticket       []byte
}

func (c *Conn) makeClientHello() (rclientHelloMsg *clientHelloMsg, rkeySharePrivateKeys *keySharePrivateKeys, rechClientContext *echClientContext, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).makeClientHello called on nil"))
	}
	config := c.config
	_ = config
	if int32(len(config.ServerName)) == 0 && !config.InsecureSkipVerify {
		return nil, nil, nil, errors.New(moxierun.Lit("tls: either ServerName or InsecureSkipVerify must be specified in the tls.Config"))
	}
	var nextProtosLength int32 = 0
	_ = nextProtosLength
	for _, proto := range config.NextProtos {
		_ = proto
		if l := int32(int32(len(proto))); l == 0 || l > 255 {
			return nil, nil, nil, errors.New(moxierun.Lit("tls: invalid NextProtos value"))
		} else {
			nextProtosLength += 1 + l
		}
	}
	if nextProtosLength > 0xffff {
		return nil, nil, nil, errors.New(moxierun.Lit("tls: NextProtos values too large"))
	}
	supportedVersions := config.supportedVersions(roleClient)
	_ = supportedVersions
	if int32(len(supportedVersions)) == 0 {
		return nil, nil, nil, errors.New(moxierun.Lit("tls: no supported versions satisfy MinVersion and MaxVersion"))
	}

	maxVersion := supportedVersions[0]
	_ = maxVersion
	minVersion := supportedVersions[int32(len(supportedVersions))-1]
	_ = minVersion
	hello := &clientHelloMsg{vers: maxVersion, compressionMethods: []uint8{compressionNone}, random: make([]byte, 32), extendedMasterSecret: true, ocspStapling: true, scts: true, serverName: hostnameInSNI(config.ServerName), supportedCurves: config.curvePreferences(maxVersion), supportedPoints: []uint8{pointFormatUncompressed}, secureRenegotiationSupported: true, alpnProtocols: config.NextProtos, supportedVersions: supportedVersions}
	_ = hello

	if hello.vers > VersionTLS12 {
		hello.vers = VersionTLS12
	}
	if c.handshakes > 0 {
		hello.secureRenegotiation = c.clientFinished
	}
	hello.cipherSuites = config.cipherSuites(hasAESGCMHardwareSupport())

	if maxVersion < VersionTLS12 {
		hello.cipherSuites = slices.DeleteFunc(hello.cipherSuites, func(id uint16) bool {
			return cipherSuiteByID(id).flags&suiteTLS12 != 0
		})
	}
	_, err5 := io.ReadFull(config.rand(), hello.random)
	_ = err5
	if err5 != nil {
		return nil, nil, nil, errors.New(moxierun.Concat(moxierun.Lit("tls: short read from Rand: "), []byte(err5.Error())))
	}

	if c.quic == nil {
		hello.sessionId = make([]byte, 32)
		if _, err4 := io.ReadFull(config.rand(), hello.sessionId); err4 != nil {
			return nil, nil, nil, errors.New(moxierun.Concat(moxierun.Lit("tls: short read from Rand: "), []byte(err4.Error())))
		}
	}
	if maxVersion >= VersionTLS12 {
		hello.supportedSignatureAlgorithms = supportedSignatureAlgorithms(minVersion)
		hello.supportedSignatureAlgorithmsCert = supportedSignatureAlgorithmsCert()
	}
	var keyShareKeys *keySharePrivateKeys
	_ = keyShareKeys
	if maxVersion >= VersionTLS13 {

		if minVersion >= VersionTLS13 {
			hello.cipherSuites = nil
		}
		if fips140tls.Required() {
			hello.cipherSuites = moxierun.Push(hello.cipherSuites, _allowedCipherSuitesTLS13FIPS()...)
		} else if hasAESGCMHardwareSupport() {
			hello.cipherSuites = moxierun.Push(hello.cipherSuites, _defaultCipherSuitesTLS13()...)
		} else {
			hello.cipherSuites = moxierun.Push(hello.cipherSuites, _defaultCipherSuitesTLS13NoAES()...)
		}
		if int32(len(hello.supportedCurves)) == 0 {
			return nil, nil, nil, errors.New(moxierun.Lit("tls: no supported elliptic curves for ECDHE"))
		}

		curveID := hello.supportedCurves[0]
		_ = curveID
		ke, err3 := keyExchangeForCurveID(curveID)
		_ = ke
		_ = err3
		if err3 != nil {
			return nil, nil, nil, errors.New(moxierun.Lit("tls: CurvePreferences includes unsupported curve"))
		}
		keyShareKeys, hello.keyShares, err3 = ke.keyShares(config.rand())
		if err3 != nil {
			return nil, nil, nil, err3
		}

		if int32(len(hello.keyShares)) == 2 && !slices.Contains(hello.supportedCurves, hello.keyShares[1].group) {
			hello.keyShares = moxierun.Resize(hello.keyShares, 1)
		}
	}
	if c.quic != nil {
		p, err2 := c.quicGetTransportParameters()
		_ = p
		_ = err2
		if err2 != nil {
			return nil, nil, nil, err2
		}
		if moxierun.BytesEqual(p, nil) {
			p = []byte{}
		}
		hello.quicTransportParameters = p
	}
	var ech *echClientContext
	_ = ech
	if !moxierun.BytesEqual(c.config.EncryptedClientHelloConfigList, nil) {
		if c.config.MinVersion != 0 && c.config.MinVersion < VersionTLS13 {
			return nil, nil, nil, errors.New(moxierun.Lit("tls: MinVersion must be >= VersionTLS13 if EncryptedClientHelloConfigList is populated"))
		}
		if c.config.MaxVersion != 0 && c.config.MaxVersion <= VersionTLS12 {
			return nil, nil, nil, errors.New(moxierun.Lit("tls: MaxVersion must be >= VersionTLS13 if EncryptedClientHelloConfigList is populated"))
		}
		echConfigs, err1 := parseECHConfigList(c.config.EncryptedClientHelloConfigList)
		_ = echConfigs
		_ = err1
		if err1 != nil {
			return nil, nil, nil, err1
		}
		echConfig1, echPK, kdf, aead1 := pickECHConfig(echConfigs)
		_ = echConfig1
		_ = echPK
		_ = kdf
		_ = aead1
		if echConfig1 == nil {
			return nil, nil, nil, errors.New(moxierun.Lit("tls: EncryptedClientHelloConfigList contains no valid configs"))
		}
		ech = &echClientContext{config: echConfig1, kdfID: kdf.ID(), aeadID: aead1.ID()}
		hello.encryptedClientHello = []byte{1}

		hello.supportedPoints = nil
		hello.ticketSupported = false
		hello.secureRenegotiationSupported = false
		hello.extendedMasterSecret = false
		info := moxierun.Push(moxierun.Lit("tls ech\x00"), ech.config.raw...)
		_ = info
		ech.encapsulatedKey, ech.hpkeContext, err1 = hpke.NewSender(echPK, kdf, aead1, info)
		if err1 != nil {
			return nil, nil, nil, err1
		}
	}
	return hello, keyShareKeys, ech, nil
}

type echClientContext struct {
	config          *echConfig
	hpkeContext     *hpke.Sender
	encapsulatedKey []byte
	innerHello      *clientHelloMsg
	innerTranscript hash.Hash
	kdfID           uint16
	aeadID          uint16
	echRejected     bool
	retryConfigs    []byte
}

type dropSessionCb struct {
	c   *Conn
	err *error
}

func (d *dropSessionCb) run() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*dropSessionCb).run called on nil"))
	}

	if *d.err != nil {
		if cacheKey := d.c.clientSessionCacheKey(); int32(len(cacheKey)) != 0 {
			d.c.config.ClientSessionCache.Put(cacheKey, nil)
		}
	}
}

func (c *Conn) clientHandshake(ctx context.Context) (err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).clientHandshake called on nil"))
	}
	if c.config == nil {
		c.config = defaultConfig()
	}

	c.didResume = false
	c.curveID = 0
	hello, keyShareKeys, ech, err7 := c.makeClientHello()
	_ = hello
	_ = keyShareKeys
	_ = ech
	_ = err7
	if err7 != nil {
		return err7
	}
	session, earlySecret, binderKey, err6 := c.loadSession(hello)
	_ = session
	_ = earlySecret
	_ = binderKey
	_ = err6
	if err6 != nil {
		return err6
	}
	if session != nil {
		cb := &dropSessionCb{c: c, err: &err}
		_ = cb
		defer cb.run()
	}
	if ech != nil {

		ech.innerHello = hello.clone()

		hello.serverName = []byte(ech.config.PublicName)

		hello.random = make([]byte, 32)
		_, err6 = io.ReadFull(c.config.rand(), hello.random)
		if err6 != nil {
			return errors.New(moxierun.Concat(moxierun.Lit("tls: short read from Rand: "), []byte(err6.Error())))
		}

		if err2 := computeAndUpdateOuterECHExtension(hello, ech.innerHello, ech, true); err2 != nil {
			return err2
		}
	}
	c.serverName = hello.serverName
	if _, err5 := c.writeHandshakeRecord(hello, nil); err5 != nil {
		return err5
	}
	if hello.earlyData {
		suite := cipherSuiteTLS13ByID(session.cipherSuite)
		_ = suite
		transcript := suite.hashNew()
		_ = transcript
		transcriptHello := hello
		_ = transcriptHello
		if ech != nil {
			transcriptHello = ech.innerHello
		}
		if err1 := transcriptMsg(transcriptHello, transcript); err1 != nil {
			return err1
		}
		earlyTrafficSecret := earlySecret.ClientEarlyTrafficSecret(transcript)
		_ = earlyTrafficSecret
		c.quicSetWriteSecret(QUICEncryptionLevelEarly, suite.id, earlyTrafficSecret)
	}

	msg, err4 := c.readHandshake(nil)
	_ = msg
	_ = err4
	if err4 != nil {
		return err4
	}
	serverHello, ok := msg.(*serverHelloMsg)
	_ = serverHello
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(serverHello, msg)
	}
	if err3 := c.pickTLSVersion(serverHello); err3 != nil {
		return err3
	}

	maxVers := c.config.maxSupportedVersion(roleClient)
	_ = maxVers
	tls12Downgrade := moxierun.BytesEqual([]byte(moxierun.Reslice(serverHello.random, int32(24), int32(len(serverHello.random)))), downgradeCanaryTLS12)
	_ = tls12Downgrade
	tls11Downgrade := moxierun.BytesEqual([]byte(moxierun.Reslice(serverHello.random, int32(24), int32(len(serverHello.random)))), downgradeCanaryTLS11)
	_ = tls11Downgrade
	if maxVers == VersionTLS13 && c.vers <= VersionTLS12 && (tls12Downgrade || tls11Downgrade) || maxVers == VersionTLS12 && c.vers <= VersionTLS11 && tls11Downgrade {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: downgrade attempt detected, possibly due to a MitM attack or a broken middlebox"))
	}
	if c.vers == VersionTLS13 {
		hs1 := &clientHandshakeStateTLS13{c: c, ctx: ctx, serverHello: serverHello, hello: hello, keyShareKeys: keyShareKeys, session: session, earlySecret: earlySecret, binderKey: binderKey, echContext: ech}
		_ = hs1
		return hs1.handshake()
	}
	hs2 := &clientHandshakeState{c: c, ctx: ctx, serverHello: serverHello, hello: hello, session: session}
	_ = hs2
	return hs2.handshake()
}

func (c *Conn) loadSession(hello *clientHelloMsg) (session *SessionState, earlySecret *tls13.EarlySecret, binderKey []byte, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).loadSession called on nil"))
	}
	if c.config.SessionTicketsDisabled || c.config.ClientSessionCache == nil {
		return nil, nil, nil, nil
	}
	echInner := bytes.Equal(hello.encryptedClientHello, []byte{1})
	_ = echInner

	hello.ticketSupported = true && !echInner
	if hello.supportedVersions[0] == VersionTLS13 {

		hello.pskModes = []uint8{pskModeDHE}
	}

	if c.handshakes != 0 {
		return nil, nil, nil, nil
	}

	cacheKey := c.clientSessionCacheKey()
	_ = cacheKey
	if int32(len(cacheKey)) == 0 {
		return nil, nil, nil, nil
	}
	cs, ok := c.config.ClientSessionCache.Get(cacheKey)
	_ = cs
	_ = ok
	if !ok || cs == nil {
		return nil, nil, nil, nil
	}
	session = cs.session

	versOk := false
	_ = versOk
	for _, v := range hello.supportedVersions {
		_ = v
		if v == session.version {
			versOk = true
			break
		}
	}
	if !versOk {
		return nil, nil, nil, nil
	}
	if func() bool {
		__moxie_recv := c.config.time()
		_ = __moxie_recv
		return __moxie_recv.After(session.peerCertificates[0].NotAfter)
	}() {

		c.config.ClientSessionCache.Put(cacheKey, nil)
		return nil, nil, nil, nil
	}
	if !c.config.InsecureSkipVerify {
		if int32(len(session.verifiedChains)) == 0 {

			return nil, nil, nil, nil
		}
		if err1 := session.peerCertificates[0].VerifyHostname(c.config.ServerName); err1 != nil {

			return nil, nil, nil, nil
		}
		opts := x509.VerifyOptions{CurrentTime: c.config.time(), Roots: c.config.RootCAs, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
		_ = opts
		if !anyValidVerifiedChain(session.verifiedChains, opts) {

			c.config.ClientSessionCache.Put(cacheKey, nil)
			return nil, nil, nil, nil
		}
	}
	if session.version != VersionTLS13 {

		if mutualCipherSuite(hello.cipherSuites, session.cipherSuite) == nil {
			return nil, nil, nil, nil
		}

		if !session.extMasterSecret && fips140tls.Required() {
			return nil, nil, nil, nil
		}
		hello.sessionTicket = session.ticket
		return session, earlySecret, binderKey, err
	}

	if func() bool {
		__moxie_recv := c.config.time()
		_ = __moxie_recv
		return __moxie_recv.After(time.Unix(int64(session.useBy), 0))
	}() {
		c.config.ClientSessionCache.Put(cacheKey, nil)
		return nil, nil, nil, nil
	}

	cipherSuite1 := cipherSuiteTLS13ByID(session.cipherSuite)
	_ = cipherSuite1
	if cipherSuite1 == nil {
		return nil, nil, nil, nil
	}
	cipherSuiteOk := false
	_ = cipherSuiteOk
	var offeredSuite *cipherSuiteTLS13
	_ = offeredSuite
	for _, offeredID := range hello.cipherSuites {
		_ = offeredID
		offeredSuite = cipherSuiteTLS13ByID(offeredID)
		if offeredSuite != nil && offeredSuite.hash == cipherSuite1.hash {
			cipherSuiteOk = true
			break
		}
	}
	if !cipherSuiteOk {
		return nil, nil, nil, nil
	}
	if c.quic != nil {
		if c.quic.enableSessionEvents {
			c.quicResumeSession(session)
		}

		if session.EarlyData && mutualCipherSuiteTLS13(hello.cipherSuites, session.cipherSuite) != nil {
			for _, alpn := range hello.alpnProtocols {
				_ = alpn
				if moxierun.BytesEqual(alpn, session.alpnProtocol) {
					hello.earlyData = true
					break
				}
			}
		}
	}

	ticketAge := func() time.Duration {
		__moxie_recv := c.config.time()
		_ = __moxie_recv
		return __moxie_recv.Sub(time.Unix(int64(session.createdAt), 0))
	}()
	_ = ticketAge
	identity := pskIdentity{label: session.ticket, obfuscatedTicketAge: uint32(ticketAge/time.Millisecond) + session.ageAdd}
	_ = identity
	hello.pskIdentities = []pskIdentity{identity}
	hello.pskBinders = [][]byte{make([]byte, crypto.HashSize(cipherSuite1.hash))}

	earlySecret = tls13.NewEarlySecret(cipherSuite1.hashNew, session.secret)
	binderKey = earlySecret.ResumptionBinderKey()
	transcript := cipherSuite1.hashNew()
	_ = transcript
	if err2 := computeAndUpdatePSK(hello, binderKey, transcript, cipherSuite1); err2 != nil {
		return nil, nil, nil, err2
	}
	return session, earlySecret, binderKey, err
}

func (c *Conn) pickTLSVersion(serverHello *serverHelloMsg) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).pickTLSVersion called on nil"))
	}
	peerVersion := serverHello.vers
	_ = peerVersion
	if serverHello.supportedVersion != 0 {
		peerVersion = serverHello.supportedVersion
	}
	vers, ok := c.config.mutualVersion(roleClient, []uint16{peerVersion})
	_ = vers
	_ = ok
	if !ok {
		c.sendAlert(alertProtocolVersion)
		return fmt.Errorf(moxierun.Lit("tls: server selected unsupported protocol version %x"), peerVersion)
	}
	c.vers = vers
	c.haveVers = true
	c.in.version = vers
	c.out.version = vers
	return nil
}

func (hs *clientHandshakeState) handshake() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).handshake called on nil"))
	}
	c := hs.c
	_ = c

	if hs.session == nil && !moxierun.BytesEqual(hs.hello.sessionId, nil) && bytes.Equal(hs.hello.sessionId, hs.serverHello.sessionId) {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server echoed TLS 1.3 compatibility session ID in TLS 1.2"))
	}
	isResume, err16 := hs.processServerHello()
	_ = isResume
	_ = err16
	if err16 != nil {
		return err16
	}
	hs.finishedHash = newFinishedHash(c.vers, hs.suite)

	if isResume || (int32(len(c.config.Certificates)) == 0 && c.config.GetClientCertificate == nil) {
		hs.finishedHash.discardHandshakeBuffer()
	}
	if err15 := transcriptMsg(hs.hello, &hs.finishedHash); err15 != nil {
		return err15
	}
	if err14 := transcriptMsg(hs.serverHello, &hs.finishedHash); err14 != nil {
		return err14
	}
	c.buffering = true
	c.didResume = isResume
	if isResume {
		if err12 := hs.establishKeys(); err12 != nil {
			return err12
		}
		if err11 := hs.readSessionTicket(); err11 != nil {
			return err11
		}
		if err10 := hs.readFinished(c.serverFinished); err10 != nil {
			return err10
		}
		c.clientFinishedIsFirst = false

		if c.config.VerifyConnection != nil {
			if err1 := c.config.VerifyConnection(c.connectionStateLocked()); err1 != nil {
				c.sendAlert(alertBadCertificate)
				return err1
			}
		}
		if err9 := hs.sendFinished(c.clientFinished); err9 != nil {
			return err9
		}
		if _, err8 := c.flush(); err8 != nil {
			return err8
		}
	} else {
		if err7 := hs.doFullHandshake(); err7 != nil {
			return err7
		}
		if err6 := hs.establishKeys(); err6 != nil {
			return err6
		}
		if err5 := hs.sendFinished(c.clientFinished); err5 != nil {
			return err5
		}
		if _, err4 := c.flush(); err4 != nil {
			return err4
		}
		c.clientFinishedIsFirst = true
		if err3 := hs.readSessionTicket(); err3 != nil {
			return err3
		}
		if err2 := hs.readFinished(c.serverFinished); err2 != nil {
			return err2
		}
	}
	if err13 := hs.saveSessionTicket(); err13 != nil {
		return err13
	}
	c.setEKMFromMasterSecret(c.vers, hs.suite, hs.masterSecret, hs.hello.random, hs.serverHello.random)
	c.isHandshakeComplete = true
	return nil
}

func (hs *clientHandshakeState) pickCipherSuite() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).pickCipherSuite called on nil"))
	}
	if hs.suite = mutualCipherSuite(hs.hello.cipherSuites, hs.serverHello.cipherSuite); hs.suite == nil {
		hs.c.sendAlert(alertHandshakeFailure)
		return errors.New(moxierun.Lit("tls: server chose an unconfigured cipher suite"))
	}
	hs.c.cipherSuite = hs.suite.id
	return nil
}

func (hs *clientHandshakeState) doFullHandshake() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).doFullHandshake called on nil"))
	}
	c := hs.c
	_ = c
	msg, err10 := c.readHandshake(&hs.finishedHash)
	_ = msg
	_ = err10
	if err10 != nil {
		return err10
	}
	certMsg1, ok7 := msg.(*certificateMsg)
	_ = certMsg1
	_ = ok7
	if !ok7 || int32(len(certMsg1.certificates)) == 0 {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(certMsg1, msg)
	}
	msg, err10 = c.readHandshake(&hs.finishedHash)
	if err10 != nil {
		return err10
	}
	cs, ok6 := msg.(*certificateStatusMsg)
	_ = cs
	_ = ok6
	if ok6 {

		if !hs.serverHello.ocspStapling {

			c.sendAlert(alertUnexpectedMessage)
			return errors.New(moxierun.Lit("tls: received unexpected CertificateStatus message"))
		}
		c.ocspResponse = cs.response
		msg, err10 = c.readHandshake(&hs.finishedHash)
		if err10 != nil {
			return err10
		}
	}
	if c.handshakes == 0 {

		if err7 := c.verifyServerCertificate(certMsg1.certificates); err7 != nil {
			return err7
		}
	} else {

		if !bytes.Equal(c.peerCertificates[0].Raw, certMsg1.certificates[0]) {
			c.sendAlert(alertBadCertificate)
			return errors.New(moxierun.Lit("tls: server's identity changed during renegotiation"))
		}
	}
	keyAgreement2 := hs.suite.ka(c.vers)
	_ = keyAgreement2
	skx, ok5 := msg.(*serverKeyExchangeMsg)
	_ = skx
	_ = ok5
	if ok5 {
		err10 = keyAgreement2.processServerKeyExchange(c.config, hs.hello, hs.serverHello, c.peerCertificates[0], skx)
		if err10 != nil {
			c.sendAlert(alertIllegalParameter)
			return err10
		}
		if keyAgreement1, ok2 := keyAgreement2.(*ecdheKeyAgreement); ok2 {
			c.curveID = keyAgreement1.curveID
			c.peerSigAlg = keyAgreement1.signatureAlgorithm
		}
		msg, err10 = c.readHandshake(&hs.finishedHash)
		if err10 != nil {
			return err10
		}
	}
	var chainToSend *Certificate
	_ = chainToSend
	var certRequested bool
	_ = certRequested
	certReq, ok4 := msg.(*certificateRequestMsg)
	_ = certReq
	_ = ok4
	if ok4 {
		certRequested = true
		cri := certificateRequestInfoFromMsg(hs.ctx, c.vers, certReq)
		_ = cri
		if chainToSend, err10 = c.getClientCertificate(cri); err10 != nil {
			c.sendAlert(alertInternalError)
			return err10
		}
		msg, err10 = c.readHandshake(&hs.finishedHash)
		if err10 != nil {
			return err10
		}
	}
	shd, ok3 := msg.(*serverHelloDoneMsg)
	_ = shd
	_ = ok3
	if !ok3 {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(shd, msg)
	}

	if certRequested {
		certMsg1 = &certificateMsg{}
		certMsg1.certificates = chainToSend.Certificate
		if _, err6 := hs.c.writeHandshakeRecord(certMsg1, &hs.finishedHash); err6 != nil {
			return err6
		}
	}
	preMasterSecret, ckx, err9 := keyAgreement2.generateClientKeyExchange(c.config, hs.hello, c.peerCertificates[0])
	_ = preMasterSecret
	_ = ckx
	_ = err9
	if err9 != nil {
		c.sendAlert(alertInternalError)
		return err9
	}
	if ckx != nil {
		if _, err5 := hs.c.writeHandshakeRecord(ckx, &hs.finishedHash); err5 != nil {
			return err5
		}
	}
	if hs.serverHello.extendedMasterSecret {
		c.extMasterSecret = true
		hs.masterSecret = extMasterFromPreMasterSecret(c.vers, hs.suite, preMasterSecret, hs.finishedHash.Sum())
	} else {
		if fips140tls.Required() {
			c.sendAlert(alertHandshakeFailure)
			return errors.New(moxierun.Lit("tls: FIPS 140-3 requires the use of Extended Master Secret"))
		}
		hs.masterSecret = masterFromPreMasterSecret(c.vers, hs.suite, preMasterSecret, hs.hello.random, hs.serverHello.random)
	}
	if err8 := c.config.writeKeyLog(keyLogLabelTLS12, hs.hello.random, hs.masterSecret); err8 != nil {
		c.sendAlert(alertInternalError)
		return errors.New(moxierun.Concat(moxierun.Lit("tls: failed to write to key log: "), []byte(err8.Error())))
	}
	if chainToSend != nil && int32(len(chainToSend.Certificate)) > 0 {
		certVerify := &certificateVerifyMsg{}
		_ = certVerify
		key, ok1 := chainToSend.PrivateKey.(crypto.Signer)
		_ = key
		_ = ok1
		if !ok1 {
			c.sendAlert(alertInternalError)
			return fmt.Errorf(moxierun.Lit("tls: client certificate private key of type %s does not implement crypto.Signer"), privateKeyName(chainToSend.PrivateKey))
		}
		if c.vers >= VersionTLS12 {
			signatureAlgorithm, err3 := selectSignatureScheme(c.vers, chainToSend, certReq.supportedSignatureAlgorithms)
			_ = signatureAlgorithm
			_ = err3
			if err3 != nil {
				c.sendAlert(alertHandshakeFailure)
				return err3
			}
			sigType, sigHash, err2 := typeAndHashFromSignatureScheme(signatureAlgorithm)
			_ = sigType
			_ = sigHash
			_ = err2
			if err2 != nil {
				return c.sendAlert(alertInternalError)
			}
			certVerify.hasSignatureAlgorithm = true
			certVerify.signatureAlgorithm = signatureAlgorithm
			if moxierun.BytesEqual(hs.finishedHash.buffer, nil) {
				c.sendAlert(alertInternalError)
				return errors.New(moxierun.Lit("tls: internal error: did not keep handshake transcript for TLS 1.2"))
			}
			signOpts := crypto.SignerOpts(&sigHash)
			_ = signOpts
			if sigType == signatureRSAPSS {
				signOpts = &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: sigHash}
			}
			certVerify.signature, err2 = crypto.SignMessage(key, c.config.rand(), hs.finishedHash.buffer, signOpts)
			if err2 != nil {
				c.sendAlert(alertInternalError)
				return err2
			}
		} else {
			sigType, sigHash, err1 := legacyTypeAndHashFromPublicKey(key.Public())
			_ = sigType
			_ = sigHash
			_ = err1
			if err1 != nil {
				c.sendAlert(alertIllegalParameter)
				return err1
			}
			signed := hs.finishedHash.hashForClientCertificate(sigType)
			_ = signed
			certVerify.signature, err1 = key.Sign(c.config.rand(), signed, &sigHash)
			if err1 != nil {
				c.sendAlert(alertInternalError)
				return err1
			}
		}
		if _, err4 := hs.c.writeHandshakeRecord(certVerify, &hs.finishedHash); err4 != nil {
			return err4
		}
	}
	hs.finishedHash.discardHandshakeBuffer()
	return nil
}

func (hs *clientHandshakeState) establishKeys() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).establishKeys called on nil"))
	}
	c := hs.c
	_ = c
	clientMAC, serverMAC, clientKey, serverKey, clientIV, serverIV := keysFromMasterSecret(c.vers, hs.suite, hs.masterSecret, hs.hello.random, hs.serverHello.random, hs.suite.macLen, hs.suite.keyLen, hs.suite.ivLen)
	_ = clientMAC
	_ = serverMAC
	_ = clientKey
	_ = serverKey
	_ = clientIV
	_ = serverIV
	c.out.prepareCipherSpec(c.vers, hs.suite, clientKey, clientIV, clientMAC, false)
	c.in.prepareCipherSpec(c.vers, hs.suite, serverKey, serverIV, serverMAC, true)
	return nil
}

func (hs *clientHandshakeState) serverResumedSession() (rok bool) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).serverResumedSession called on nil"))
	}

	return hs.session != nil && !moxierun.BytesEqual(hs.hello.sessionId, nil) && bytes.Equal(hs.serverHello.sessionId, hs.hello.sessionId)
}

func (hs *clientHandshakeState) processServerHello() (rok bool, rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).processServerHello called on nil"))
	}
	c := hs.c
	_ = c
	if err := hs.pickCipherSuite(); err != nil {
		return false, err
	}
	if hs.serverHello.compressionMethod != compressionNone {
		c.sendAlert(alertIllegalParameter)
		return false, errors.New(moxierun.Lit("tls: server selected unsupported compression format"))
	}
	supportsPointFormat := false
	_ = supportsPointFormat
	offeredNonCompressedFormat := false
	_ = offeredNonCompressedFormat
	for _, format := range hs.serverHello.supportedPoints {
		_ = format
		if format == pointFormatUncompressed {
			supportsPointFormat = true
		} else {
			offeredNonCompressedFormat = true
		}
	}
	if !supportsPointFormat && offeredNonCompressedFormat {
		return false, errors.New(moxierun.Lit("tls: server offered only incompatible point formats"))
	}
	if c.handshakes == 0 && hs.serverHello.secureRenegotiationSupported {
		c.secureRenegotiation = true
		if int32(len(hs.serverHello.secureRenegotiation)) != 0 {
			c.sendAlert(alertHandshakeFailure)
			return false, errors.New(moxierun.Lit("tls: initial handshake had non-empty renegotiation extension"))
		}
	}
	if c.handshakes > 0 && c.secureRenegotiation {
		expectedSecureRenegotiation := make([]byte, 24)
		_ = expectedSecureRenegotiation
		copy(expectedSecureRenegotiation, c.clientFinished)
		mxutil.CopyAt(expectedSecureRenegotiation, 12, c.serverFinished)
		if !bytes.Equal(hs.serverHello.secureRenegotiation, expectedSecureRenegotiation) {
			c.sendAlert(alertHandshakeFailure)
			return false, errors.New(moxierun.Lit("tls: incorrect renegotiation extension contents"))
		}
	}
	if err := checkALPN(hs.hello.alpnProtocols, hs.serverHello.alpnProtocol, false); err != nil {
		c.sendAlert(alertUnsupportedExtension)
		return false, err
	}
	c.clientProtocol = hs.serverHello.alpnProtocol
	c.scts = hs.serverHello.scts
	if !hs.serverResumedSession() {
		return false, nil
	}
	if hs.session.version != c.vers {
		c.sendAlert(alertHandshakeFailure)
		return false, errors.New(moxierun.Lit("tls: server resumed a session with a different version"))
	}
	if hs.session.cipherSuite != hs.suite.id {
		c.sendAlert(alertHandshakeFailure)
		return false, errors.New(moxierun.Lit("tls: server resumed a session with a different cipher suite"))
	}

	if hs.session.extMasterSecret != hs.serverHello.extendedMasterSecret {
		c.sendAlert(alertHandshakeFailure)
		return false, errors.New(moxierun.Lit("tls: server resumed a session with a different EMS extension"))
	}

	hs.masterSecret = hs.session.secret
	c.extMasterSecret = hs.session.extMasterSecret
	c.peerCertificates = hs.session.peerCertificates
	c.verifiedChains = hs.session.verifiedChains
	c.ocspResponse = hs.session.ocspResponse

	if int32(len(c.scts)) == 0 && int32(len(hs.session.scts)) != 0 {
		c.scts = hs.session.scts
	}
	c.curveID = hs.session.curveID
	return true, nil
}

func checkALPN(clientProtos [][]byte, serverProto []byte, quic bool) (rerr error) {
	if int32(len(serverProto)) == 0 {
		if quic && int32(len(clientProtos)) > 0 {

			return errors.New(moxierun.Lit("tls: server did not select an ALPN protocol"))
		}
		return nil
	}
	if int32(len(clientProtos)) == 0 {
		return errors.New(moxierun.Lit("tls: server advertised unrequested ALPN extension"))
	}
	for _, proto := range clientProtos {
		_ = proto
		if moxierun.BytesEqual(proto, serverProto) {
			return nil
		}
	}
	return errors.New(moxierun.Lit("tls: server selected unadvertised ALPN protocol"))
}

func (hs *clientHandshakeState) readFinished(out []byte) (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).readFinished called on nil"))
	}
	c := hs.c
	_ = c
	if err3 := c.readChangeCipherSpec(); err3 != nil {
		return err3
	}

	msg, err2 := c.readHandshake(nil)
	_ = msg
	_ = err2
	if err2 != nil {
		return err2
	}
	serverFinished, ok := msg.(*finishedMsg)
	_ = serverFinished
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(serverFinished, msg)
	}
	verify := hs.finishedHash.serverSum(hs.masterSecret)
	_ = verify
	if int32(len(verify)) != int32(len(serverFinished.verifyData)) || subtle.ConstantTimeCompare(verify, serverFinished.verifyData) != 1 {
		c.sendAlert(alertHandshakeFailure)
		return errors.New(moxierun.Lit("tls: server's Finished message was incorrect"))
	}
	if err1 := transcriptMsg(serverFinished, &hs.finishedHash); err1 != nil {
		return err1
	}
	copy(out, verify)
	return nil
}

func (hs *clientHandshakeState) readSessionTicket() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).readSessionTicket called on nil"))
	}
	if !hs.serverHello.ticketSupported {
		return nil
	}
	c := hs.c
	_ = c
	if !hs.hello.ticketSupported {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server sent unrequested session ticket"))
	}
	msg, err := c.readHandshake(&hs.finishedHash)
	_ = msg
	_ = err
	if err != nil {
		return err
	}
	sessionTicketMsg, ok := msg.(*newSessionTicketMsg)
	_ = sessionTicketMsg
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(sessionTicketMsg, msg)
	}
	hs.ticket = sessionTicketMsg.ticket
	return nil
}

func (hs *clientHandshakeState) saveSessionTicket() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).saveSessionTicket called on nil"))
	}
	if moxierun.BytesEqual(hs.ticket, nil) {
		return nil
	}
	c := hs.c
	_ = c
	cacheKey := c.clientSessionCacheKey()
	_ = cacheKey
	if int32(len(cacheKey)) == 0 {
		return nil
	}
	session := c.sessionState()
	_ = session
	session.secret = hs.masterSecret
	session.ticket = hs.ticket
	cs := &ClientSessionState{session: session}
	_ = cs
	c.config.ClientSessionCache.Put(cacheKey, cs)
	return nil
}

func (hs *clientHandshakeState) sendFinished(out []byte) (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeState).sendFinished called on nil"))
	}
	c := hs.c
	_ = c
	if err := c.writeChangeCipherRecord(); err != nil {
		return err
	}
	finished := &finishedMsg{}
	_ = finished
	finished.verifyData = hs.finishedHash.clientSum(hs.masterSecret)
	if _, err := hs.c.writeHandshakeRecord(finished, &hs.finishedHash); err != nil {
		return err
	}
	copy(out, finished.verifyData)
	return nil
}

var defaultMaxRSAKeySize int32 = 8192

func checkKeySize(n int32) (maxSize int32, ok bool) {
	return defaultMaxRSAKeySize, n <= defaultMaxRSAKeySize
}

func (c *Conn) verifyServerCertificate(certificates [][]byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).verifyServerCertificate called on nil"))
	}
	certs := make([]*x509.Certificate, int32(len(certificates)))
	_ = certs
	var loopCert *x509.Certificate
	_ = loopCert
	var loopErr error
	_ = loopErr
	var n, max1 int32
	_ = n
	_ = max1
	var ok bool
	_ = ok
	for __moxie_i, asn1Data := range certificates {
		_ = __moxie_i
		_ = asn1Data
		var i int32 = int32(__moxie_i)
		_ = i
		loopCert, loopErr = func() (*x509.Certificate, error) {
			__moxie_recv := _globalCertCache()
			_ = __moxie_recv
			return __moxie_recv.newCert(asn1Data)
		}()
		if loopErr != nil {
			c.sendAlert(alertDecodeError)
			return errors.New(moxierun.Concat(moxierun.Lit("tls: failed to parse certificate from server: "), []byte(loopErr.Error())))
		}
		if loopCert.PublicKeyAlgorithm == x509.RSA {
			n = loopCert.PublicKey.(*rsa.PublicKey).N.BitLen()
			if max1, ok = checkKeySize(n); !ok {
				c.sendAlert(alertBadCertificate)
				return fmt.Errorf(moxierun.Lit("tls: server sent certificate containing RSA key larger than %d bits"), max1)
			}
		}
		certs[i] = loopCert
	}
	echRejected := !moxierun.BytesEqual(c.config.EncryptedClientHelloConfigList, nil) && !c.echAccepted
	_ = echRejected
	if echRejected {
		if c.config.EncryptedClientHelloRejectionVerify != nil {
			if err := c.config.EncryptedClientHelloRejectionVerify(c.connectionStateLocked()); err != nil {
				c.sendAlert(alertBadCertificate)
				return err
			}
		} else {
			opts := x509.VerifyOptions{Roots: c.config.RootCAs, CurrentTime: c.config.time(), DNSName: c.serverName, Intermediates: x509.NewCertPool()}
			_ = opts
			for _, cert := range moxierun.Reslice(certs, int32(1), int32(len(certs))) {
				_ = cert
				opts.Intermediates.AddCert(cert)
			}
			chains, err := certs[0].Verify(opts)
			_ = chains
			_ = err
			if err != nil {
				c.sendAlert(alertBadCertificate)
				return &CertificateVerificationError{UnverifiedCertificates: certs, Err: err}
			}
			c.verifiedChains, err = fipsAllowedChains(chains)
			if err != nil {
				c.sendAlert(alertBadCertificate)
				return &CertificateVerificationError{UnverifiedCertificates: certs, Err: err}
			}
		}
	} else if !c.config.InsecureSkipVerify {
		opts := x509.VerifyOptions{Roots: c.config.RootCAs, CurrentTime: c.config.time(), DNSName: c.config.ServerName, Intermediates: x509.NewCertPool()}
		_ = opts
		for _, cert := range moxierun.Reslice(certs, int32(1), int32(len(certs))) {
			_ = cert
			opts.Intermediates.AddCert(cert)
		}
		chains, err := certs[0].Verify(opts)
		_ = chains
		_ = err
		if err != nil {
			c.sendAlert(alertBadCertificate)
			return &CertificateVerificationError{UnverifiedCertificates: certs, Err: err}
		}
		c.verifiedChains, err = fipsAllowedChains(chains)
		if err != nil {
			c.sendAlert(alertBadCertificate)
			return &CertificateVerificationError{UnverifiedCertificates: certs, Err: err}
		}
	}
	switch certs[0].PublicKey.(type) {
	case *rsa.PublicKey, *ecdsa.PublicKey, *ed25519.PublicKey:
		break
	default:
		c.sendAlert(alertUnsupportedCertificate)
		return fmt.Errorf(moxierun.Lit("tls: server's certificate contains an unsupported type of public key: %s"), publicKeyName(certs[0].PublicKey))
	}
	c.peerCertificates = certs
	if c.config.VerifyPeerCertificate != nil && !echRejected {
		if err := c.config.VerifyPeerCertificate(certificates, c.verifiedChains); err != nil {
			c.sendAlert(alertBadCertificate)
			return err
		}
	}
	if c.config.VerifyConnection != nil && !echRejected {
		if err := c.config.VerifyConnection(c.connectionStateLocked()); err != nil {
			c.sendAlert(alertBadCertificate)
			return err
		}
	}
	return nil
}

func certificateRequestInfoFromMsg(ctx context.Context, vers uint16, certReq *certificateRequestMsg) (rcertificateRequestInfo *CertificateRequestInfo) {
	cri := &CertificateRequestInfo{AcceptableCAs: certReq.certificateAuthorities, Version: vers, ctx: ctx}
	_ = cri
	var rsaAvail, ecAvail bool
	_ = rsaAvail
	_ = ecAvail
	for _, certType := range certReq.certificateTypes {
		_ = certType
		switch certType {
		case byte(certTypeRSASign):
			rsaAvail = true
		case byte(certTypeECDSASign):
			ecAvail = true
		}
	}
	if !certReq.hasSignatureAlgorithm {

		switch {
		case rsaAvail && ecAvail:
			cri.SignatureSchemes = []SignatureScheme{ECDSAWithP256AndSHA256, ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512, PKCS1WithSHA256, PKCS1WithSHA384, PKCS1WithSHA512, PKCS1WithSHA1}
		case rsaAvail:
			cri.SignatureSchemes = []SignatureScheme{PKCS1WithSHA256, PKCS1WithSHA384, PKCS1WithSHA512, PKCS1WithSHA1}
		case ecAvail:
			cri.SignatureSchemes = []SignatureScheme{ECDSAWithP256AndSHA256, ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512}
		}
		return cri
	}

	cri.SignatureSchemes = make([]SignatureScheme, 0, int32(len(certReq.supportedSignatureAlgorithms)))
	for _, sigScheme := range certReq.supportedSignatureAlgorithms {
		_ = sigScheme
		sigType, _, err := typeAndHashFromSignatureScheme(sigScheme)
		_ = sigType
		_ = err
		if err != nil {
			continue
		}
		switch sigType {
		case signatureECDSA, signatureEd25519:
			if ecAvail {
				cri.SignatureSchemes = moxierun.Push(cri.SignatureSchemes, sigScheme)
			}
		case signatureRSAPSS, signaturePKCS1v15:
			if rsaAvail {
				cri.SignatureSchemes = moxierun.Push(cri.SignatureSchemes, sigScheme)
			}
		}
	}
	return cri
}

func (c *Conn) getClientCertificate(cri *CertificateRequestInfo) (rcertificate *Certificate, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).getClientCertificate called on nil"))
	}
	if c.config.GetClientCertificate != nil {
		return c.config.GetClientCertificate(cri)
	}
	for _, chain := range c.config.Certificates {
		_ = chain
		if err := cri.SupportsCertificate(&chain); err != nil {
			continue
		}
		return &chain, nil
	}

	return &Certificate{}, nil
}

func (c *Conn) clientSessionCacheKey() (rb []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).clientSessionCacheKey called on nil"))
	}
	if int32(len(c.config.ServerName)) > 0 {
		return []byte(c.config.ServerName)
	}
	if c.conn != nil {
		return []byte(c.conn.RemoteAddr().String())
	}
	return moxierun.Lit("")
}

func hostnameInSNI(name []byte) (rb []byte) {
	host := name
	_ = host
	if int32(len(host)) > 0 && host[0] == '[' && host[int32(len(host))-1] == ']' {
		host = moxierun.Reslice(host, int32(1), int32(int32(len(host))-1))
	}
	if i := bytes.LastIndex(host, moxierun.Lit("%")); i > 0 {
		host = moxierun.Resize(host, i)
	}
	if !moxierun.BytesEqual(net.ParseIP(host), nil) {
		return moxierun.Lit("")
	}
	for int32(len(name)) > 0 && name[int32(len(name))-1] == '.' {
		name = moxierun.Resize(name, int32(len(name))-1)
	}
	return []byte(name)
}

func computeAndUpdatePSK(m *clientHelloMsg, binderKey []byte, transcript hash.Hash, suite *cipherSuiteTLS13) (rerr error) {
	helloBytes, err := m.marshalWithoutBinders()
	_ = helloBytes
	_ = err
	if err != nil {
		return err
	}
	transcript.Write(helloBytes)
	pskBinders := [][]byte{suite.finishedHash(binderKey, transcript)}
	_ = pskBinders
	return m.updateBinders(pskBinders)
}

//mxtogo:generated stringer
func (v clientHandshakeState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v echClientContext) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dropSessionCb) String() string {
	return string(moxierun.Render(v))
}
