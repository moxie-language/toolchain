package tls

import (
	"moxieout/context"
	"moxieout/crypto"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/rsa"
	"moxieout/crypto/subtle"
	"moxieout/crypto/tls/internal/fips140tls"
	"moxieout/crypto/x509"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/time"
)

type serverHandshakeState struct {
	c            *Conn
	ctx          context.Context
	clientHello  *clientHelloMsg
	hello        *serverHelloMsg
	suite        *cipherSuite
	ecdheOk      bool
	ecSignOk     bool
	rsaDecryptOk bool
	rsaSignOk    bool
	sessionState *SessionState
	finishedHash finishedHash
	masterSecret []byte
	cert         *Certificate
}

func (c *Conn) serverHandshake(ctx context.Context) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).serverHandshake called on nil"))
	}
	clientHello, ech, err := c.readClientHello(ctx)
	_ = clientHello
	_ = ech
	_ = err
	if err != nil {
		return err
	}
	if c.vers == VersionTLS13 {
		hs1 := serverHandshakeStateTLS13{c: c, ctx: ctx, clientHello: clientHello, echContext: ech}
		_ = hs1
		return hs1.handshake()
	}
	hs2 := serverHandshakeState{c: c, ctx: ctx, clientHello: clientHello}
	_ = hs2
	return hs2.handshake()
}

func (hs *serverHandshakeState) handshake() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).handshake called on nil"))
	}
	c := hs.c
	_ = c
	if err15 := hs.processClientHello(); err15 != nil {
		return err15
	}

	c.buffering = true
	if err14 := hs.checkForResumption(); err14 != nil {
		return err14
	}
	if hs.sessionState != nil {

		if err13 := hs.doResumeHandshake(); err13 != nil {
			return err13
		}
		if err12 := hs.establishKeys(); err12 != nil {
			return err12
		}
		if err11 := hs.sendSessionTicket(); err11 != nil {
			return err11
		}
		if err10 := hs.sendFinished(c.serverFinished); err10 != nil {
			return err10
		}
		if _, err9 := c.flush(); err9 != nil {
			return err9
		}
		c.clientFinishedIsFirst = false
		if err8 := hs.readFinished(nil); err8 != nil {
			return err8
		}
	} else {

		if err7 := hs.pickCipherSuite(); err7 != nil {
			return err7
		}
		if err6 := hs.doFullHandshake(); err6 != nil {
			return err6
		}
		if err5 := hs.establishKeys(); err5 != nil {
			return err5
		}
		if err4 := hs.readFinished(c.clientFinished); err4 != nil {
			return err4
		}
		c.clientFinishedIsFirst = true
		c.buffering = true
		if err3 := hs.sendSessionTicket(); err3 != nil {
			return err3
		}
		if err2 := hs.sendFinished(nil); err2 != nil {
			return err2
		}
		if _, err1 := c.flush(); err1 != nil {
			return err1
		}
	}
	c.setEKMFromMasterSecret(c.vers, hs.suite, hs.masterSecret, hs.clientHello.random, hs.hello.random)
	c.isHandshakeComplete = true
	return nil
}

func (c *Conn) readClientHello(ctx context.Context) (rclientHelloMsg *clientHelloMsg, rechServerContext *echServerContext, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).readClientHello called on nil"))
	}

	msg, err := c.readHandshake(nil)
	_ = msg
	_ = err
	if err != nil {
		return nil, nil, err
	}
	clientHello, ok := msg.(*clientHelloMsg)
	_ = clientHello
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return nil, nil, unexpectedMessageError(clientHello, msg)
	}

	var ech *echServerContext
	_ = ech
	if int32(len(clientHello.encryptedClientHello)) != 0 {
		echKeys := c.config.EncryptedClientHelloKeys
		_ = echKeys
		if c.config.GetEncryptedClientHelloKeys != nil {
			echKeys, err = c.config.GetEncryptedClientHelloKeys(clientHelloInfo(ctx, c, clientHello))
			if err != nil {
				c.sendAlert(alertInternalError)
				return nil, nil, err
			}
		}
		clientHello, ech, err = c.processECHClientHello(clientHello, echKeys)
		if err != nil {
			return nil, nil, err
		}
	}
	var configForClient *Config
	_ = configForClient
	originalConfig := c.config
	_ = originalConfig
	if c.config.GetConfigForClient != nil {
		chi := clientHelloInfo(ctx, c, clientHello)
		_ = chi
		if configForClient, err = c.config.GetConfigForClient(chi); err != nil {
			c.sendAlert(alertInternalError)
			return nil, nil, err
		} else if configForClient != nil {
			c.config = configForClient
		}
	}
	c.ticketKeys = originalConfig.ticketKeys(configForClient)
	clientVersions := clientHello.supportedVersions
	_ = clientVersions
	if clientHello.vers >= VersionTLS13 && int32(len(clientVersions)) == 0 {

		clientVersions = supportedVersionsFromMax(VersionTLS12)
	} else if int32(len(clientVersions)) == 0 {
		clientVersions = supportedVersionsFromMax(clientHello.vers)
	}
	c.vers, ok = c.config.mutualVersion(roleServer, clientVersions)
	if !ok {
		c.sendAlert(alertProtocolVersion)
		return nil, nil, fmt.Errorf(moxierun.Lit("tls: client offered only unsupported versions: %s"), uint16sText(clientVersions))
	}
	c.haveVers = true
	c.in.version = c.vers
	c.out.version = c.vers

	if c.vers != VersionTLS13 && (ech != nil && !ech.inner) {
		c.sendAlert(alertIllegalParameter)
		return nil, nil, errors.New(moxierun.Lit("tls: Encrypted Client Hello cannot be used pre-TLS 1.3"))
	}
	return clientHello, ech, nil
}

func (hs *serverHandshakeState) processClientHello() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).processClientHello called on nil"))
	}
	c := hs.c
	_ = c
	hs.hello = &serverHelloMsg{}
	hs.hello.vers = c.vers
	foundCompression := false
	_ = foundCompression

	for _, compression := range hs.clientHello.compressionMethods {
		_ = compression
		if compression == compressionNone {
			foundCompression = true
			break
		}
	}
	if !foundCompression {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: client does not support uncompressed connections"))
	}
	hs.hello.random = make([]byte, 32)
	serverRandom := hs.hello.random
	_ = serverRandom

	maxVers := c.config.maxSupportedVersion(roleServer)
	_ = maxVers
	if maxVers >= VersionTLS12 && c.vers < maxVers || testingOnlyForceDowngradeCanary {
		if c.vers == VersionTLS12 {
			mxutil.CopyAt(serverRandom, 24, downgradeCanaryTLS12)
		} else {
			mxutil.CopyAt(serverRandom, 24, downgradeCanaryTLS11)
		}
		serverRandom = moxierun.Resize(serverRandom, 24)
	}
	_, err2 := io.ReadFull(c.config.rand(), serverRandom)
	_ = err2
	if err2 != nil {
		c.sendAlert(alertInternalError)
		return err2
	}
	if int32(len(hs.clientHello.secureRenegotiation)) != 0 {
		c.sendAlert(alertHandshakeFailure)
		return errors.New(moxierun.Lit("tls: initial handshake had non-empty renegotiation extension"))
	}
	hs.hello.extendedMasterSecret = hs.clientHello.extendedMasterSecret
	hs.hello.secureRenegotiationSupported = hs.clientHello.secureRenegotiationSupported
	hs.hello.compressionMethod = compressionNone
	if int32(len(hs.clientHello.serverName)) > 0 {
		c.serverName = hs.clientHello.serverName
	}
	selectedProto, err1 := negotiateALPN(c.config.NextProtos, hs.clientHello.alpnProtocols, false)
	_ = selectedProto
	_ = err1
	if err1 != nil {
		c.sendAlert(alertNoApplicationProtocol)
		return err1
	}
	hs.hello.alpnProtocol = selectedProto
	c.clientProtocol = selectedProto
	hs.cert, err1 = c.config.getCertificate(clientHelloInfo(hs.ctx, c, hs.clientHello))
	if err1 != nil {
		if err1 == errNoCertificates {
			c.sendAlert(alertUnrecognizedName)
		} else {
			c.sendAlert(alertInternalError)
		}
		return err1
	}
	if hs.clientHello.scts {
		hs.hello.scts = hs.cert.SignedCertificateTimestamps
	}
	hs.ecdheOk, err1 = supportsECDHE(c.config, c.vers, hs.clientHello.supportedCurves, hs.clientHello.supportedPoints)
	if err1 != nil {
		c.sendAlert(alertMissingExtension)
		return err1
	}
	if hs.ecdheOk && int32(len(hs.clientHello.supportedPoints)) > 0 {

		hs.hello.supportedPoints = []uint8{pointFormatUncompressed}
	}
	if priv, ok := hs.cert.PrivateKey.(crypto.Signer); ok {
		switch priv.Public().(type) {
		case *ecdsa.PublicKey:
			hs.ecSignOk = true
		case *ed25519.PublicKey:
			hs.ecSignOk = true
		case *rsa.PublicKey:
			hs.rsaSignOk = true
		default:
			c.sendAlert(alertInternalError)
			return fmt.Errorf(moxierun.Lit("tls: unsupported signing key type (%s)"), publicKeyName(priv.Public()))
		}
	}
	if priv, ok := hs.cert.PrivateKey.(crypto.Decrypter); ok {
		switch priv.Public().(type) {
		case *rsa.PublicKey:
			hs.rsaDecryptOk = true
		default:
			c.sendAlert(alertInternalError)
			return fmt.Errorf(moxierun.Lit("tls: unsupported decryption key type (%s)"), publicKeyName(priv.Public()))
		}
	}
	return nil
}

func negotiateALPN(serverProtos [][]byte, clientProtos [][]byte, quic bool) (rb []byte, rerr error) {
	if int32(len(serverProtos)) == 0 || int32(len(clientProtos)) == 0 {
		if quic && int32(len(serverProtos)) != 0 {

			return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("tls: client did not request an application protocol"))
		}
		return moxierun.Lit(""), nil
	}
	var http11fallback bool
	_ = http11fallback
	for _, s := range serverProtos {
		_ = s
		for _, c := range clientProtos {
			_ = c
			if moxierun.BytesEqual(s, c) {
				return []byte(s), nil
			}
			if moxierun.BytesEqual(s, moxierun.Lit("h2")) && moxierun.BytesEqual(c, moxierun.Lit("http/1.1")) {
				http11fallback = true
			}
		}
	}

	if http11fallback {
		return moxierun.Lit(""), nil
	}
	return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("tls: client requested unsupported application protocols (%s)"), byteSlicesText(clientProtos))
}

func supportsECDHE(c *Config, version uint16, supportedCurves []CurveID, supportedPoints []uint8) (rok bool, rerr error) {
	supportsCurve := false
	_ = supportsCurve
	for _, curve := range supportedCurves {
		_ = curve
		if c.supportsCurve(version, curve) {
			supportsCurve = true
			break
		}
	}
	supportsPointFormat := false
	_ = supportsPointFormat
	offeredNonCompressedFormat := false
	_ = offeredNonCompressedFormat
	for _, pointFormat := range supportedPoints {
		_ = pointFormat
		if pointFormat == pointFormatUncompressed {
			supportsPointFormat = true
		} else {
			offeredNonCompressedFormat = true
		}
	}

	if int32(len(supportedPoints)) == 0 {
		supportsPointFormat = true
	} else if offeredNonCompressedFormat && !supportsPointFormat {
		return false, errors.New(moxierun.Lit("tls: client offered only incompatible point formats"))
	}
	return supportsCurve && supportsPointFormat, nil
}

func (hs *serverHandshakeState) pickCipherSuite() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).pickCipherSuite called on nil"))
	}
	c := hs.c
	_ = c
	preferenceList := c.config.cipherSuites(isAESGCMPreferred(hs.clientHello.cipherSuites))
	_ = preferenceList
	hs.suite = selectCipherSuite(preferenceList, hs.clientHello.cipherSuites, hs)
	if hs.suite == nil {
		c.sendAlert(alertHandshakeFailure)
		return fmt.Errorf(moxierun.Lit("tls: no cipher suite supported by both client and server; client offered: %s"), uint16sText(hs.clientHello.cipherSuites))
	}
	c.cipherSuite = hs.suite.id
	for _, id := range hs.clientHello.cipherSuites {
		_ = id
		if id == TLS_FALLBACK_SCSV {

			if hs.clientHello.vers < c.config.maxSupportedVersion(roleServer) {
				c.sendAlert(alertInappropriateFallback)
				return errors.New(moxierun.Lit("tls: client using inappropriate protocol fallback"))
			}
			break
		}
	}
	return nil
}

func (hs *serverHandshakeState) cipherSuiteOk(c *cipherSuite) (rok bool) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).cipherSuiteOk called on nil"))
	}
	if c.flags&suiteECDHE != 0 {
		if !hs.ecdheOk {
			return false
		}
		if c.flags&suiteECSign != 0 {
			if !hs.ecSignOk {
				return false
			}
		} else if !hs.rsaSignOk {
			return false
		}
	} else if !hs.rsaDecryptOk {
		return false
	}
	if hs.c.vers < VersionTLS12 && c.flags&suiteTLS12 != 0 {
		return false
	}
	return true
}

func (hs *serverHandshakeState) checkForResumption() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).checkForResumption called on nil"))
	}
	c := hs.c
	_ = c
	if c.config.SessionTicketsDisabled {
		return nil
	}
	var sessionState *SessionState
	_ = sessionState
	if c.config.UnwrapSession != nil {
		ss, err2 := c.config.UnwrapSession(hs.clientHello.sessionTicket, c.connectionStateLocked())
		_ = ss
		_ = err2
		if err2 != nil {
			return err2
		}
		if ss == nil {
			return nil
		}
		sessionState = ss
	} else {
		plaintext := c.config.decryptTicket(hs.clientHello.sessionTicket, c.ticketKeys)
		_ = plaintext
		if moxierun.BytesEqual(plaintext, nil) {
			return nil
		}
		ss, err1 := ParseSessionState(plaintext)
		_ = ss
		_ = err1
		if err1 != nil {
			return nil
		}
		sessionState = ss
	}

	createdAt := time.Unix(int64(sessionState.createdAt), 0)
	_ = createdAt
	if func() time.Duration {
		__moxie_recv := c.config.time()
		_ = __moxie_recv
		return __moxie_recv.Sub(createdAt)
	}() > maxSessionTicketLifetime {
		return nil
	}

	if c.vers != sessionState.version {
		return nil
	}
	cipherSuiteOk := false
	_ = cipherSuiteOk

	for _, id := range hs.clientHello.cipherSuites {
		_ = id
		if id == sessionState.cipherSuite {
			cipherSuiteOk = true
			break
		}
	}
	if !cipherSuiteOk {
		return nil
	}

	suite := selectCipherSuite([]uint16{sessionState.cipherSuite}, c.config.supportedCipherSuites(), hs)
	_ = suite
	if suite == nil {
		return nil
	}
	sessionHasClientCerts := int32(len(sessionState.peerCertificates)) != 0
	_ = sessionHasClientCerts
	needClientCerts := requiresClientCert(c.config.ClientAuth)
	_ = needClientCerts
	if needClientCerts && !sessionHasClientCerts {
		return nil
	}
	if sessionHasClientCerts && c.config.ClientAuth == NoClientCert {
		return nil
	}
	if sessionHasClientCerts && func() bool {
		__moxie_recv := c.config.time()
		_ = __moxie_recv
		return __moxie_recv.After(sessionState.peerCertificates[0].NotAfter)
	}() {
		return nil
	}
	opts := x509.VerifyOptions{CurrentTime: c.config.time(), Roots: c.config.ClientCAs, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	_ = opts
	if sessionHasClientCerts && c.config.ClientAuth >= VerifyClientCertIfGiven && !anyValidVerifiedChain(sessionState.verifiedChains, opts) {
		return nil
	}

	if !sessionState.extMasterSecret && hs.clientHello.extendedMasterSecret {
		return nil
	}
	if sessionState.extMasterSecret && !hs.clientHello.extendedMasterSecret {

		return errors.New(moxierun.Lit("tls: session supported extended_master_secret but client does not"))
	}
	if !sessionState.extMasterSecret && fips140tls.Required() {

		return nil
	}
	c.peerCertificates = sessionState.peerCertificates
	c.ocspResponse = sessionState.ocspResponse
	c.scts = sessionState.scts
	c.verifiedChains = sessionState.verifiedChains
	c.extMasterSecret = sessionState.extMasterSecret
	hs.sessionState = sessionState
	hs.suite = suite
	c.curveID = sessionState.curveID
	c.didResume = true
	return nil
}

func (hs *serverHandshakeState) doResumeHandshake() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).doResumeHandshake called on nil"))
	}
	c := hs.c
	_ = c
	hs.hello.cipherSuite = hs.suite.id
	c.cipherSuite = hs.suite.id

	hs.hello.sessionId = hs.clientHello.sessionId

	hs.hello.ticketSupported = true
	hs.finishedHash = newFinishedHash(c.vers, hs.suite)
	hs.finishedHash.discardHandshakeBuffer()
	if err := transcriptMsg(hs.clientHello, &hs.finishedHash); err != nil {
		return err
	}
	if _, err := hs.c.writeHandshakeRecord(hs.hello, &hs.finishedHash); err != nil {
		return err
	}
	if c.config.VerifyConnection != nil {
		if err := c.config.VerifyConnection(c.connectionStateLocked()); err != nil {
			c.sendAlert(alertBadCertificate)
			return err
		}
	}
	hs.masterSecret = hs.sessionState.secret
	return nil
}

func (hs *serverHandshakeState) doFullHandshake() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).doFullHandshake called on nil"))
	}
	c := hs.c
	_ = c
	if hs.clientHello.ocspStapling && int32(len(hs.cert.OCSPStaple)) > 0 {
		hs.hello.ocspStapling = true
	}
	if int32(len(hs.clientHello.serverName)) != 0 {
		hs.hello.serverNameAck = true
	}
	hs.hello.ticketSupported = hs.clientHello.ticketSupported && !c.config.SessionTicketsDisabled
	hs.hello.cipherSuite = hs.suite.id
	hs.finishedHash = newFinishedHash(hs.c.vers, hs.suite)
	if c.config.ClientAuth == NoClientCert {

		hs.finishedHash.discardHandshakeBuffer()
	}
	if err17 := transcriptMsg(hs.clientHello, &hs.finishedHash); err17 != nil {
		return err17
	}
	if _, err16 := hs.c.writeHandshakeRecord(hs.hello, &hs.finishedHash); err16 != nil {
		return err16
	}
	certMsg2 := &certificateMsg{}
	_ = certMsg2
	certMsg2.certificates = hs.cert.Certificate
	if _, err15 := hs.c.writeHandshakeRecord(certMsg2, &hs.finishedHash); err15 != nil {
		return err15
	}
	if hs.hello.ocspStapling {
		certStatus := &certificateStatusMsg{}
		_ = certStatus
		certStatus.response = hs.cert.OCSPStaple
		if _, err8 := hs.c.writeHandshakeRecord(certStatus, &hs.finishedHash); err8 != nil {
			return err8
		}
	}
	keyAgreement2 := hs.suite.ka(c.vers)
	_ = keyAgreement2
	skx, err14 := keyAgreement2.generateServerKeyExchange(c.config, hs.cert, hs.clientHello, hs.hello)
	_ = skx
	_ = err14
	if err14 != nil {
		c.sendAlert(alertHandshakeFailure)
		return err14
	}
	if skx != nil {
		if keyAgreement1, ok3 := keyAgreement2.(*ecdheKeyAgreement); ok3 {
			c.curveID = keyAgreement1.curveID
			c.peerSigAlg = keyAgreement1.signatureAlgorithm
		}
		if _, err7 := hs.c.writeHandshakeRecord(skx, &hs.finishedHash); err7 != nil {
			return err7
		}
	}
	var certReq *certificateRequestMsg
	_ = certReq
	if c.config.ClientAuth >= RequestClientCert {

		certReq = &certificateRequestMsg{}
		certReq.certificateTypes = []byte{byte(certTypeRSASign), byte(certTypeECDSASign)}
		if c.vers >= VersionTLS12 {
			certReq.hasSignatureAlgorithm = true
			certReq.supportedSignatureAlgorithms = supportedSignatureAlgorithms(c.vers)
		}

		if c.config.ClientCAs != nil {
			certReq.certificateAuthorities = c.config.ClientCAs.Subjects()
		}
		if _, err6 := hs.c.writeHandshakeRecord(certReq, &hs.finishedHash); err6 != nil {
			return err6
		}
	}
	helloDone := &serverHelloDoneMsg{}
	_ = helloDone
	if _, err13 := hs.c.writeHandshakeRecord(helloDone, &hs.finishedHash); err13 != nil {
		return err13
	}
	if _, err12 := c.flush(); err12 != nil {
		return err12
	}
	var pub crypto.PublicKey
	_ = pub
	msg, err11 := c.readHandshake(&hs.finishedHash)
	_ = msg
	_ = err11
	if err11 != nil {
		return err11
	}

	if c.config.ClientAuth >= RequestClientCert {
		certMsg1, ok2 := msg.(*certificateMsg)
		_ = certMsg1
		_ = ok2
		if !ok2 {
			c.sendAlert(alertUnexpectedMessage)
			return unexpectedMessageError(certMsg1, msg)
		}
		if err5 := c.processCertsFromClient(Certificate{Certificate: certMsg1.certificates}); err5 != nil {
			return err5
		}
		if int32(len(certMsg1.certificates)) != 0 {
			pub = c.peerCertificates[0].PublicKey
		}
		msg, err11 = c.readHandshake(&hs.finishedHash)
		if err11 != nil {
			return err11
		}
	}
	if c.config.VerifyConnection != nil {
		if err4 := c.config.VerifyConnection(c.connectionStateLocked()); err4 != nil {
			c.sendAlert(alertBadCertificate)
			return err4
		}
	}

	ckx, ok4 := msg.(*clientKeyExchangeMsg)
	_ = ckx
	_ = ok4
	if !ok4 {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(ckx, msg)
	}
	preMasterSecret, err10 := keyAgreement2.processClientKeyExchange(c.config, hs.cert, ckx, c.vers)
	_ = preMasterSecret
	_ = err10
	if err10 != nil {
		c.sendAlert(alertIllegalParameter)
		return err10
	}
	if hs.hello.extendedMasterSecret {
		c.extMasterSecret = true
		hs.masterSecret = extMasterFromPreMasterSecret(c.vers, hs.suite, preMasterSecret, hs.finishedHash.Sum())
	} else {
		if fips140tls.Required() {
			c.sendAlert(alertHandshakeFailure)
			return errors.New(moxierun.Lit("tls: FIPS 140-3 requires the use of Extended Master Secret"))
		}
		hs.masterSecret = masterFromPreMasterSecret(c.vers, hs.suite, preMasterSecret, hs.clientHello.random, hs.hello.random)
	}
	if err9 := c.config.writeKeyLog(keyLogLabelTLS12, hs.clientHello.random, hs.masterSecret); err9 != nil {
		c.sendAlert(alertInternalError)
		return err9
	}

	if int32(len(c.peerCertificates)) > 0 {

		msg, err10 = c.readHandshake(nil)
		if err10 != nil {
			return err10
		}
		certVerify, ok1 := msg.(*certificateVerifyMsg)
		_ = certVerify
		_ = ok1
		if !ok1 {
			c.sendAlert(alertUnexpectedMessage)
			return unexpectedMessageError(certVerify, msg)
		}
		var sigType uint8
		_ = sigType
		var sigHash crypto.Hash
		_ = sigHash
		if c.vers >= VersionTLS12 {
			if !isSupportedSignatureAlgorithm(certVerify.signatureAlgorithm, certReq.supportedSignatureAlgorithms) {
				c.sendAlert(alertIllegalParameter)
				return errors.New(moxierun.Lit("tls: client certificate used with invalid signature algorithm"))
			}
			sigType, sigHash, err10 = typeAndHashFromSignatureScheme(certVerify.signatureAlgorithm)
			if err10 != nil {
				return c.sendAlert(alertInternalError)
			}
			if moxierun.BytesEqual(hs.finishedHash.buffer, nil) {
				c.sendAlert(alertInternalError)
				return errors.New(moxierun.Lit("tls: internal error: did not keep handshake transcript for TLS 1.2"))
			}
			if err2 := verifyHandshakeSignature(sigType, pub, sigHash, hs.finishedHash.buffer, certVerify.signature); err2 != nil {
				c.sendAlert(alertDecryptError)
				return errors.New(moxierun.Concat(moxierun.Lit("tls: invalid signature by the client certificate: "), []byte(err2.Error())))
			}
		} else {
			sigType, sigHash, err10 = legacyTypeAndHashFromPublicKey(pub)
			if err10 != nil {
				c.sendAlert(alertIllegalParameter)
				return err10
			}
			signed := hs.finishedHash.hashForClientCertificate(sigType)
			_ = signed
			if err1 := verifyLegacyHandshakeSignature(sigType, pub, sigHash, signed, certVerify.signature); err1 != nil {
				c.sendAlert(alertDecryptError)
				return errors.New(moxierun.Concat(moxierun.Lit("tls: invalid signature by the client certificate: "), []byte(err1.Error())))
			}
		}
		c.peerSigAlg = certVerify.signatureAlgorithm
		if err3 := transcriptMsg(certVerify, &hs.finishedHash); err3 != nil {
			return err3
		}
	}
	hs.finishedHash.discardHandshakeBuffer()
	return nil
}

func (hs *serverHandshakeState) establishKeys() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).establishKeys called on nil"))
	}
	c := hs.c
	_ = c
	clientMAC, serverMAC, clientKey, serverKey, clientIV, serverIV := keysFromMasterSecret(c.vers, hs.suite, hs.masterSecret, hs.clientHello.random, hs.hello.random, hs.suite.macLen, hs.suite.keyLen, hs.suite.ivLen)
	_ = clientMAC
	_ = serverMAC
	_ = clientKey
	_ = serverKey
	_ = clientIV
	_ = serverIV
	c.in.prepareCipherSpec(c.vers, hs.suite, clientKey, clientIV, clientMAC, true)
	c.out.prepareCipherSpec(c.vers, hs.suite, serverKey, serverIV, serverMAC, false)
	return nil
}

func (hs *serverHandshakeState) readFinished(out []byte) (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).readFinished called on nil"))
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
	clientFinished, ok := msg.(*finishedMsg)
	_ = clientFinished
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(clientFinished, msg)
	}
	verify := hs.finishedHash.clientSum(hs.masterSecret)
	_ = verify
	if int32(len(verify)) != int32(len(clientFinished.verifyData)) || subtle.ConstantTimeCompare(verify, clientFinished.verifyData) != 1 {
		c.sendAlert(alertHandshakeFailure)
		return errors.New(moxierun.Lit("tls: client's Finished message is incorrect"))
	}
	if err1 := transcriptMsg(clientFinished, &hs.finishedHash); err1 != nil {
		return err1
	}
	copy(out, verify)
	return nil
}

func (hs *serverHandshakeState) sendSessionTicket() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).sendSessionTicket called on nil"))
	}
	if !hs.hello.ticketSupported {
		return nil
	}
	c := hs.c
	_ = c
	m := &newSessionTicketMsg{}
	_ = m
	state := c.sessionState()
	_ = state
	state.secret = hs.masterSecret
	if hs.sessionState != nil {

		state.createdAt = hs.sessionState.createdAt
	}
	if c.config.WrapSession != nil {
		var err error
		_ = err
		m.ticket, err = c.config.WrapSession(c.connectionStateLocked(), state)
		if err != nil {
			return err
		}
	} else {
		stateBytes, err := state.Bytes()
		_ = stateBytes
		_ = err
		if err != nil {
			return err
		}
		m.ticket, err = c.config.encryptTicket(stateBytes, c.ticketKeys)
		if err != nil {
			return err
		}
	}
	if _, err := hs.c.writeHandshakeRecord(m, &hs.finishedHash); err != nil {
		return err
	}
	return nil
}

func (hs *serverHandshakeState) sendFinished(out []byte) (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeState).sendFinished called on nil"))
	}
	c := hs.c
	_ = c
	if err := c.writeChangeCipherRecord(); err != nil {
		return err
	}
	finished := &finishedMsg{}
	_ = finished
	finished.verifyData = hs.finishedHash.serverSum(hs.masterSecret)
	if _, err := hs.c.writeHandshakeRecord(finished, &hs.finishedHash); err != nil {
		return err
	}
	copy(out, finished.verifyData)
	return nil
}

func (c *Conn) processCertsFromClient(certificate Certificate) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).processCertsFromClient called on nil"))
	}
	certificates := certificate.Certificate
	_ = certificates
	certs := make([]*x509.Certificate, int32(len(certificates)))
	_ = certs
	var err3 error
	_ = err3
	var n, max1 int32
	_ = n
	_ = max1
	var ok3 bool
	_ = ok3
	for __moxie_i, asn1Data := range certificates {
		_ = __moxie_i
		_ = asn1Data
		var i int32 = int32(__moxie_i)
		_ = i
		if certs[i], err3 = x509.ParseCertificate(asn1Data); err3 != nil {
			c.sendAlert(alertDecodeError)
			return errors.New(moxierun.Concat(moxierun.Lit("tls: failed to parse client certificate: "), []byte(err3.Error())))
		}
		if certs[i].PublicKeyAlgorithm == x509.RSA {
			n = certs[i].PublicKey.(*rsa.PublicKey).N.BitLen()
			if max1, ok3 = checkKeySize(n); !ok3 {
				c.sendAlert(alertBadCertificate)
				return fmt.Errorf(moxierun.Lit("tls: client sent certificate containing RSA key larger than %d bits"), max1)
			}
		}
	}
	if int32(len(certs)) == 0 && requiresClientCert(c.config.ClientAuth) {
		if c.vers == VersionTLS13 {
			c.sendAlert(alertCertificateRequired)
		} else {
			c.sendAlert(alertHandshakeFailure)
		}
		return errors.New(moxierun.Lit("tls: client didn't provide a certificate"))
	}
	if c.config.ClientAuth >= VerifyClientCertIfGiven && int32(len(certs)) > 0 {
		opts := x509.VerifyOptions{Roots: c.config.ClientCAs, CurrentTime: c.config.time(), Intermediates: x509.NewCertPool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
		_ = opts
		for _, cert := range moxierun.Reslice(certs, int32(1), int32(len(certs))) {
			_ = cert
			opts.Intermediates.AddCert(cert)
		}
		chains, err2 := certs[0].Verify(opts)
		_ = chains
		_ = err2
		if err2 != nil {
			if _, ok2 := err2.(*x509.UnknownAuthorityError); ok2 {
				c.sendAlert(alertUnknownCA)
			} else if ciErr, ok1 := err2.(*x509.CertificateInvalidError); ok1 && ciErr.Reason == x509.Expired {
				c.sendAlert(alertCertificateExpired)
			} else {
				c.sendAlert(alertBadCertificate)
			}
			return &CertificateVerificationError{UnverifiedCertificates: certs, Err: err2}
		}
		c.verifiedChains, err2 = fipsAllowedChains(chains)
		if err2 != nil {
			c.sendAlert(alertBadCertificate)
			return &CertificateVerificationError{UnverifiedCertificates: certs, Err: err2}
		}
	}
	c.peerCertificates = certs
	c.ocspResponse = certificate.OCSPStaple
	c.scts = certificate.SignedCertificateTimestamps
	if int32(len(certs)) > 0 {
		switch certs[0].PublicKey.(type) {
		case *ecdsa.PublicKey, *rsa.PublicKey, *ed25519.PublicKey:
		default:
			c.sendAlert(alertUnsupportedCertificate)
			return fmt.Errorf(moxierun.Lit("tls: client certificate contains an unsupported public key of type %s"), publicKeyName(certs[0].PublicKey))
		}
	}
	if c.config.VerifyPeerCertificate != nil {
		if err1 := c.config.VerifyPeerCertificate(certificates, c.verifiedChains); err1 != nil {
			c.sendAlert(alertBadCertificate)
			return err1
		}
	}
	return nil
}

func clientHelloInfo(ctx context.Context, c *Conn, clientHello *clientHelloMsg) (rclientHelloInfo *ClientHelloInfo) {
	supportedVersions := clientHello.supportedVersions
	_ = supportedVersions
	if int32(len(clientHello.supportedVersions)) == 0 {
		supportedVersions = supportedVersionsFromMax(clientHello.vers)
	}
	return &ClientHelloInfo{CipherSuites: clientHello.cipherSuites, ServerName: clientHello.serverName, SupportedCurves: clientHello.supportedCurves, SupportedPoints: clientHello.supportedPoints, SignatureSchemes: clientHello.supportedSignatureAlgorithms, SupportedProtos: clientHello.alpnProtocols, SupportedVersions: supportedVersions, Extensions: clientHello.extensions, Conn: c.conn, HelloRetryRequest: c.didHRR, config: c.config, ctx: ctx}
}

//mxtogo:generated stringer
func (v serverHandshakeState) String() string {
	return string(moxierun.Render(v))
}
