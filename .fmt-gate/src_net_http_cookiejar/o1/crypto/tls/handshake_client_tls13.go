package tls

import (
	"moxieout/bytes"
	"moxieout/context"
	"moxieout/crypto"
	"moxieout/crypto/hkdf"
	"moxieout/crypto/hmac"
	"moxieout/crypto/internal/fips140/tls13"
	"moxieout/crypto/rsa"
	"moxieout/crypto/subtle"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/moxierun"
	"moxieout/slices"
	"moxieout/time"
)

type clientHandshakeStateTLS13 struct {
	c             *Conn
	ctx           context.Context
	serverHello   *serverHelloMsg
	hello         *clientHelloMsg
	keyShareKeys  *keySharePrivateKeys
	session       *SessionState
	earlySecret   *tls13.EarlySecret
	binderKey     []byte
	certReq       *certificateRequestMsgTLS13
	usingPSK      bool
	sentDummyCCS  bool
	suite         *cipherSuiteTLS13
	transcript    hash.Hash
	masterSecret  *tls13.MasterSecret
	trafficSecret []byte
	echContext    *echClientContext
}

func (hs *clientHandshakeStateTLS13) handshake() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).handshake called on nil"))
	}
	c := hs.c
	_ = c

	if c.handshakes > 0 {
		c.sendAlert(alertProtocolVersion)
		return errors.New(moxierun.Lit("tls: server selected TLS 1.3 in a renegotiation"))
	}

	if hs.keyShareKeys == nil || hs.keyShareKeys.ecdhe == nil || int32(len(hs.hello.keyShares)) == 0 {
		return c.sendAlert(alertInternalError)
	}
	if err16 := hs.checkServerHelloOrHRR(); err16 != nil {
		return err16
	}
	hs.transcript = hs.suite.hashNew()
	if err15 := transcriptMsg(hs.hello, hs.transcript); err15 != nil {
		return err15
	}
	if hs.echContext != nil {
		hs.echContext.innerTranscript = hs.suite.hashNew()
		if err4 := transcriptMsg(hs.echContext.innerHello, hs.echContext.innerTranscript); err4 != nil {
			return err4
		}
	}
	if bytes.Equal(hs.serverHello.random, _helloRetryRequestRandom()) {
		if err3 := hs.sendDummyChangeCipherSpec(); err3 != nil {
			return err3
		}
		if err2 := hs.processHelloRetryRequest(); err2 != nil {
			return err2
		}
	}
	if hs.echContext != nil {
		confTranscript := cloneHash(hs.echContext.innerTranscript, hs.suite.hash)
		_ = confTranscript
		confTranscript.Write(moxierun.Reslice(hs.serverHello.original, int32(0), int32(30)))
		confTranscript.Write(make([]byte, 8))
		confTranscript.Write(moxierun.Reslice(hs.serverHello.original, int32(38), int32(len(hs.serverHello.original))))
		h := hs.suite.hashNew
		_ = h
		prk, err1 := hkdf.Extract(h, hs.echContext.innerHello.random, nil)
		_ = prk
		_ = err1
		if err1 != nil {
			c.sendAlert(alertInternalError)
			return err1
		}
		acceptConfirmation := tls13.ExpandLabel(h, prk, moxierun.Lit("ech accept confirmation"), confTranscript.Sum(nil), 8)
		_ = acceptConfirmation
		if subtle.ConstantTimeCompare(acceptConfirmation, moxierun.Reslice(hs.serverHello.random, int32(int32(len(hs.serverHello.random))-8), int32(len(hs.serverHello.random)))) == 1 {
			hs.hello = hs.echContext.innerHello
			c.serverName = c.config.ServerName
			hs.transcript = hs.echContext.innerTranscript
			c.echAccepted = true
			if !moxierun.BytesEqual(hs.serverHello.encryptedClientHello, nil) {
				c.sendAlert(alertUnsupportedExtension)
				return errors.New(moxierun.Lit("tls: unexpected encrypted client hello extension in server hello despite ECH being accepted"))
			}
			if int32(len(hs.hello.serverName)) == 0 && hs.serverHello.serverNameAck {
				c.sendAlert(alertUnsupportedExtension)
				return errors.New(moxierun.Lit("tls: unexpected server_name extension in server hello"))
			}
		} else {
			hs.echContext.echRejected = true
		}
	}
	if err14 := transcriptMsg(hs.serverHello, hs.transcript); err14 != nil {
		return err14
	}
	c.buffering = true
	if err13 := hs.processServerHello(); err13 != nil {
		return err13
	}
	if err12 := hs.sendDummyChangeCipherSpec(); err12 != nil {
		return err12
	}
	if err11 := hs.establishHandshakeKeys(); err11 != nil {
		return err11
	}
	if err10 := hs.readServerParameters(); err10 != nil {
		return err10
	}
	if err9 := hs.readServerCertificate(); err9 != nil {
		return err9
	}
	if err8 := hs.readServerFinished(); err8 != nil {
		return err8
	}
	if err7 := hs.sendClientCertificate(); err7 != nil {
		return err7
	}
	if err6 := hs.sendClientFinished(); err6 != nil {
		return err6
	}
	if _, err5 := c.flush(); err5 != nil {
		return err5
	}
	if hs.echContext != nil && hs.echContext.echRejected {
		c.sendAlert(alertECHRequired)
		return &ECHRejectionError{hs.echContext.retryConfigs}
	}
	c.isHandshakeComplete = true
	return nil
}

func (hs *clientHandshakeStateTLS13) checkServerHelloOrHRR() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).checkServerHelloOrHRR called on nil"))
	}
	c := hs.c
	_ = c
	if hs.serverHello.supportedVersion == 0 {
		c.sendAlert(alertMissingExtension)
		return errors.New(moxierun.Lit("tls: server selected TLS 1.3 using the legacy version field"))
	}
	if hs.serverHello.supportedVersion != VersionTLS13 {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server selected an invalid version after a HelloRetryRequest"))
	}
	if hs.serverHello.vers != VersionTLS12 {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server sent an incorrect legacy version"))
	}
	if hs.serverHello.ocspStapling || hs.serverHello.ticketSupported || hs.serverHello.extendedMasterSecret || hs.serverHello.secureRenegotiationSupported || int32(len(hs.serverHello.secureRenegotiation)) != 0 || int32(len(hs.serverHello.alpnProtocol)) != 0 || int32(len(hs.serverHello.scts)) != 0 {
		c.sendAlert(alertUnsupportedExtension)
		return errors.New(moxierun.Lit("tls: server sent a ServerHello extension forbidden in TLS 1.3"))
	}
	if !bytes.Equal(hs.hello.sessionId, hs.serverHello.sessionId) {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server did not echo the legacy session ID"))
	}
	if hs.serverHello.compressionMethod != compressionNone {
		c.sendAlert(alertDecodeError)
		return errors.New(moxierun.Lit("tls: server sent non-zero legacy TLS compression method"))
	}
	selectedSuite := mutualCipherSuiteTLS13(hs.hello.cipherSuites, hs.serverHello.cipherSuite)
	_ = selectedSuite
	if hs.suite != nil && selectedSuite != hs.suite {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server changed cipher suite after a HelloRetryRequest"))
	}
	if selectedSuite == nil {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server chose an unconfigured cipher suite"))
	}
	hs.suite = selectedSuite
	c.cipherSuite = hs.suite.id
	return nil
}

func (hs *clientHandshakeStateTLS13) sendDummyChangeCipherSpec() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).sendDummyChangeCipherSpec called on nil"))
	}
	if hs.c.quic != nil {
		return nil
	}
	if hs.sentDummyCCS {
		return nil
	}
	hs.sentDummyCCS = true
	return hs.c.writeChangeCipherRecord()
}

func (hs *clientHandshakeStateTLS13) processHelloRetryRequest() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).processHelloRetryRequest called on nil"))
	}
	c := hs.c
	_ = c

	chHash := hs.transcript.Sum(nil)
	_ = chHash
	hs.transcript.Reset()
	hs.transcript.Write([]byte{typeMessageHash, 0, 0, uint8(int32(len(chHash)))})
	hs.transcript.Write(chHash)
	if err11 := transcriptMsg(hs.serverHello, hs.transcript); err11 != nil {
		return err11
	}
	var isInnerHello bool
	_ = isInnerHello
	hello := hs.hello
	_ = hello
	if hs.echContext != nil {
		chHash = hs.echContext.innerTranscript.Sum(nil)
		hs.echContext.innerTranscript.Reset()
		hs.echContext.innerTranscript.Write([]byte{typeMessageHash, 0, 0, uint8(int32(len(chHash)))})
		hs.echContext.innerTranscript.Write(chHash)
		if !moxierun.BytesEqual(hs.serverHello.encryptedClientHello, nil) {
			if int32(len(hs.serverHello.encryptedClientHello)) != 8 {
				hs.c.sendAlert(alertDecodeError)
				return errors.New(moxierun.Lit("tls: malformed encrypted client hello extension"))
			}
			confTranscript := cloneHash(hs.echContext.innerTranscript, hs.suite.hash)
			_ = confTranscript
			hrrHello := make([]byte, int32(len(hs.serverHello.original)))
			_ = hrrHello
			copy(hrrHello, hs.serverHello.original)
			hrrHello = bytes.Replace(hrrHello, hs.serverHello.encryptedClientHello, make([]byte, 8), 1)
			confTranscript.Write(hrrHello)
			h := hs.suite.hashNew
			_ = h
			prk, err3 := hkdf.Extract(h, hs.echContext.innerHello.random, nil)
			_ = prk
			_ = err3
			if err3 != nil {
				c.sendAlert(alertInternalError)
				return err3
			}
			acceptConfirmation := tls13.ExpandLabel(h, prk, moxierun.Lit("hrr ech accept confirmation"), confTranscript.Sum(nil), 8)
			_ = acceptConfirmation
			if subtle.ConstantTimeCompare(acceptConfirmation, hs.serverHello.encryptedClientHello) == 1 {
				hello = hs.echContext.innerHello
				c.serverName = c.config.ServerName
				isInnerHello = true
				c.echAccepted = true
			}
		}
		if err7 := transcriptMsg(hs.serverHello, hs.echContext.innerTranscript); err7 != nil {
			return err7
		}
	} else if !moxierun.BytesEqual(hs.serverHello.encryptedClientHello, nil) {

		c.sendAlert(alertUnsupportedExtension)
		return errors.New(moxierun.Lit("tls: unexpected encrypted client hello extension in serverHello"))
	}

	if hs.serverHello.selectedGroup == 0 && moxierun.BytesEqual(hs.serverHello.cookie, nil) {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server sent an unnecessary HelloRetryRequest message"))
	}
	if !moxierun.BytesEqual(hs.serverHello.cookie, nil) {
		hello.cookie = hs.serverHello.cookie
	}
	if hs.serverHello.serverShare.group != 0 {
		c.sendAlert(alertDecodeError)
		return errors.New(moxierun.Lit("tls: received malformed key_share extension"))
	}

	if curveID := hs.serverHello.selectedGroup; curveID != 0 {
		if !slices.Contains(hello.supportedCurves, curveID) {
			c.sendAlert(alertIllegalParameter)
			return errors.New(moxierun.Lit("tls: server selected unsupported group"))
		}
		keyShareFound := false
		_ = keyShareFound
		for _, ks := range hs.hello.keyShares {
			_ = ks
			if ks.group == curveID {
				keyShareFound = true
				break
			}
		}
		if keyShareFound {
			c.sendAlert(alertIllegalParameter)
			return errors.New(moxierun.Lit("tls: server sent an unnecessary HelloRetryRequest key_share"))
		}
		ke, err6 := keyExchangeForCurveID(curveID)
		_ = ke
		_ = err6
		if err6 != nil {
			c.sendAlert(alertInternalError)
			return errors.New(moxierun.Lit("tls: CurvePreferences includes unsupported curve"))
		}
		hs.keyShareKeys, hello.keyShares, err6 = ke.keyShares(c.config.rand())
		if err6 != nil {
			c.sendAlert(alertInternalError)
			return err6
		}

		hello.keyShares = moxierun.Resize(hello.keyShares, 1)
	}
	if int32(len(hello.pskIdentities)) > 0 {
		pskSuite := cipherSuiteTLS13ByID(hs.session.cipherSuite)
		_ = pskSuite
		if pskSuite == nil {
			return c.sendAlert(alertInternalError)
		}
		if pskSuite.hash == hs.suite.hash {

			ticketAge := func() time.Duration {
				__moxie_recv := c.config.time()
				_ = __moxie_recv
				return __moxie_recv.Sub(time.Unix(int64(hs.session.createdAt), 0))
			}()
			_ = ticketAge
			hello.pskIdentities[0].obfuscatedTicketAge = uint32(ticketAge/time.Millisecond) + hs.session.ageAdd
			transcript := hs.suite.hashNew()
			_ = transcript
			transcript.Write([]byte{typeMessageHash, 0, 0, uint8(int32(len(chHash)))})
			transcript.Write(chHash)
			if err2 := transcriptMsg(hs.serverHello, transcript); err2 != nil {
				return err2
			}
			if err1 := computeAndUpdatePSK(hello, hs.binderKey, transcript, hs.suite); err1 != nil {
				return err1
			}
		} else {

			hello.pskIdentities = nil
			hello.pskBinders = nil
		}
	}
	if hello.earlyData {
		hello.earlyData = false
		c.quicRejectedEarlyData()
	}
	if isInnerHello {

		hs.hello.keyShares = hello.keyShares
		hs.echContext.innerHello = hello
		if err5 := transcriptMsg(hs.echContext.innerHello, hs.echContext.innerTranscript); err5 != nil {
			return err5
		}
		if err4 := computeAndUpdateOuterECHExtension(hs.hello, hs.echContext.innerHello, hs.echContext, false); err4 != nil {
			return err4
		}
	} else {
		hs.hello = hello
	}
	if _, err10 := hs.c.writeHandshakeRecord(hs.hello, hs.transcript); err10 != nil {
		return err10
	}

	msg, err9 := c.readHandshake(nil)
	_ = msg
	_ = err9
	if err9 != nil {
		return err9
	}
	serverHello, ok := msg.(*serverHelloMsg)
	_ = serverHello
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(serverHello, msg)
	}
	hs.serverHello = serverHello
	if err8 := hs.checkServerHelloOrHRR(); err8 != nil {
		return err8
	}
	c.didHRR = true
	return nil
}

func (hs *clientHandshakeStateTLS13) processServerHello() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).processServerHello called on nil"))
	}
	c := hs.c
	_ = c
	if bytes.Equal(hs.serverHello.random, _helloRetryRequestRandom()) {
		c.sendAlert(alertUnexpectedMessage)
		return errors.New(moxierun.Lit("tls: server sent two HelloRetryRequest messages"))
	}
	if int32(len(hs.serverHello.cookie)) != 0 {
		c.sendAlert(alertUnsupportedExtension)
		return errors.New(moxierun.Lit("tls: server sent a cookie in a normal ServerHello"))
	}
	if hs.serverHello.selectedGroup != 0 {
		c.sendAlert(alertDecodeError)
		return errors.New(moxierun.Lit("tls: malformed key_share extension"))
	}
	if hs.serverHello.serverShare.group == 0 {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server did not send a key share"))
	}
	keyShareFound1 := false
	_ = keyShareFound1
	for _, ks := range hs.hello.keyShares {
		_ = ks
		if ks.group == hs.serverHello.serverShare.group {
			keyShareFound1 = true
			break
		}
	}
	if !keyShareFound1 {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server selected unsupported group"))
	}
	if !hs.serverHello.selectedIdentityPresent {
		return nil
	}
	if int32(hs.serverHello.selectedIdentity) >= int32(len(hs.hello.pskIdentities)) {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server selected an invalid PSK"))
	}
	if int32(len(hs.hello.pskIdentities)) != 1 || hs.session == nil {
		return c.sendAlert(alertInternalError)
	}
	pskSuite := cipherSuiteTLS13ByID(hs.session.cipherSuite)
	_ = pskSuite
	if pskSuite == nil {
		return c.sendAlert(alertInternalError)
	}
	if pskSuite.hash != hs.suite.hash {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: server selected an invalid PSK and cipher suite pair"))
	}
	hs.usingPSK = true
	c.didResume = true
	c.peerCertificates = hs.session.peerCertificates
	c.verifiedChains = hs.session.verifiedChains
	c.ocspResponse = hs.session.ocspResponse
	c.scts = hs.session.scts
	return nil
}

func (hs *clientHandshakeStateTLS13) establishHandshakeKeys() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).establishHandshakeKeys called on nil"))
	}
	c := hs.c
	_ = c
	ke, err4 := keyExchangeForCurveID(hs.serverHello.serverShare.group)
	_ = ke
	_ = err4
	if err4 != nil {
		c.sendAlert(alertInternalError)
		return err4
	}
	sharedKey, err3 := ke.clientSharedSecret(hs.keyShareKeys, hs.serverHello.serverShare.data)
	_ = sharedKey
	_ = err3
	if err3 != nil {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: invalid server key share"))
	}
	c.curveID = hs.serverHello.serverShare.group
	earlySecret := hs.earlySecret
	_ = earlySecret
	if !hs.usingPSK {
		earlySecret = tls13.NewEarlySecret(hs.suite.hashNew, nil)
	}
	handshakeSecret := earlySecret.HandshakeSecret(sharedKey)
	_ = handshakeSecret
	clientSecret := handshakeSecret.ClientHandshakeTrafficSecret(hs.transcript)
	_ = clientSecret
	c.setWriteTrafficSecret(hs.suite, QUICEncryptionLevelHandshake, clientSecret)
	serverSecret := handshakeSecret.ServerHandshakeTrafficSecret(hs.transcript)
	_ = serverSecret
	if err2 := c.setReadTrafficSecret(hs.suite, QUICEncryptionLevelHandshake, serverSecret); err2 != nil {
		return err2
	}
	if c.quic != nil {
		c.quicSetWriteSecret(QUICEncryptionLevelHandshake, hs.suite.id, clientSecret)
		if err1 := c.quicSetReadSecret(QUICEncryptionLevelHandshake, hs.suite.id, serverSecret); err1 != nil {
			return err1
		}
	}
	err3 = c.config.writeKeyLog(keyLogLabelClientHandshake, hs.hello.random, clientSecret)
	if err3 != nil {
		c.sendAlert(alertInternalError)
		return err3
	}
	err3 = c.config.writeKeyLog(keyLogLabelServerHandshake, hs.hello.random, serverSecret)
	if err3 != nil {
		c.sendAlert(alertInternalError)
		return err3
	}
	hs.masterSecret = handshakeSecret.MasterSecret()
	return nil
}

func (hs *clientHandshakeStateTLS13) readServerParameters() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).readServerParameters called on nil"))
	}
	c := hs.c
	_ = c
	msg, err2 := c.readHandshake(hs.transcript)
	_ = msg
	_ = err2
	if err2 != nil {
		return err2
	}
	encryptedExtensions, ok := msg.(*encryptedExtensionsMsg)
	_ = encryptedExtensions
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(encryptedExtensions, msg)
	}
	if err1 := checkALPN(hs.hello.alpnProtocols, encryptedExtensions.alpnProtocol, c.quic != nil); err1 != nil {

		c.sendAlert(alertNoApplicationProtocol)
		return err1
	}
	c.clientProtocol = encryptedExtensions.alpnProtocol
	if c.quic != nil {
		if moxierun.BytesEqual(encryptedExtensions.quicTransportParameters, nil) {

			c.sendAlert(alertMissingExtension)
			return errors.New(moxierun.Lit("tls: server did not send a quic_transport_parameters extension"))
		}
		c.quicSetTransportParameters(encryptedExtensions.quicTransportParameters)
	} else {
		if !moxierun.BytesEqual(encryptedExtensions.quicTransportParameters, nil) {
			c.sendAlert(alertUnsupportedExtension)
			return errors.New(moxierun.Lit("tls: server sent an unexpected quic_transport_parameters extension"))
		}
	}
	if !hs.hello.earlyData && encryptedExtensions.earlyData {
		c.sendAlert(alertUnsupportedExtension)
		return errors.New(moxierun.Lit("tls: server sent an unexpected early_data extension"))
	}
	if hs.hello.earlyData && !encryptedExtensions.earlyData {
		c.quicRejectedEarlyData()
	}
	if encryptedExtensions.earlyData {
		if hs.session.cipherSuite != c.cipherSuite {
			c.sendAlert(alertHandshakeFailure)
			return errors.New(moxierun.Lit("tls: server accepted 0-RTT with the wrong cipher suite"))
		}
		if !moxierun.BytesEqual(hs.session.alpnProtocol, c.clientProtocol) {
			c.sendAlert(alertHandshakeFailure)
			return errors.New(moxierun.Lit("tls: server accepted 0-RTT with the wrong ALPN"))
		}
	}
	if hs.echContext != nil {
		if hs.echContext.echRejected {
			hs.echContext.retryConfigs = encryptedExtensions.echRetryConfigs
		} else if !moxierun.BytesEqual(encryptedExtensions.echRetryConfigs, nil) {
			c.sendAlert(alertUnsupportedExtension)
			return errors.New(moxierun.Lit("tls: server sent encrypted client hello retry configs after accepting encrypted client hello"))
		}
	}
	return nil
}

func (hs *clientHandshakeStateTLS13) readServerCertificate() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).readServerCertificate called on nil"))
	}
	c := hs.c
	_ = c

	if hs.usingPSK {

		if c.config.VerifyConnection != nil {
			if err1 := c.config.VerifyConnection(c.connectionStateLocked()); err1 != nil {
				c.sendAlert(alertBadCertificate)
				return err1
			}
		}
		return nil
	}
	msg, err6 := c.readHandshake(hs.transcript)
	_ = msg
	_ = err6
	if err6 != nil {
		return err6
	}
	certReq, ok := msg.(*certificateRequestMsgTLS13)
	_ = certReq
	_ = ok
	if ok {
		hs.certReq = certReq
		msg, err6 = c.readHandshake(hs.transcript)
		if err6 != nil {
			return err6
		}
	}
	certMsg, ok := msg.(*certificateMsgTLS13)
	_ = certMsg
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(certMsg, msg)
	}
	if int32(len(certMsg.certificate.Certificate)) == 0 {
		c.sendAlert(alertDecodeError)
		return errors.New(moxierun.Lit("tls: received empty certificates message"))
	}
	c.scts = certMsg.certificate.SignedCertificateTimestamps
	c.ocspResponse = certMsg.certificate.OCSPStaple
	if err5 := c.verifyServerCertificate(certMsg.certificate.Certificate); err5 != nil {
		return err5
	}

	msg, err6 = c.readHandshake(nil)
	if err6 != nil {
		return err6
	}
	certVerify, ok := msg.(*certificateVerifyMsg)
	_ = certVerify
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(certVerify, msg)
	}

	if !isSupportedSignatureAlgorithm(certVerify.signatureAlgorithm, supportedSignatureAlgorithms(c.vers)) || !isSupportedSignatureAlgorithm(certVerify.signatureAlgorithm, signatureSchemesForPublicKey(c.vers, c.peerCertificates[0].PublicKey)) {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: certificate used with invalid signature algorithm"))
	}
	sigType, sigHash, err4 := typeAndHashFromSignatureScheme(certVerify.signatureAlgorithm)
	_ = sigType
	_ = sigHash
	_ = err4
	if err4 != nil {
		return c.sendAlert(alertInternalError)
	}
	if sigType == signaturePKCS1v15 || sigHash == crypto.SHA1 {
		return c.sendAlert(alertInternalError)
	}
	signed := signedMessage(serverSignatureContext, hs.transcript)
	_ = signed
	if err3 := verifyHandshakeSignature(sigType, c.peerCertificates[0].PublicKey, sigHash, signed, certVerify.signature); err3 != nil {
		c.sendAlert(alertDecryptError)
		return errors.New(moxierun.Concat(moxierun.Lit("tls: invalid signature by the server certificate: "), []byte(err3.Error())))
	}
	c.peerSigAlg = certVerify.signatureAlgorithm
	if err2 := transcriptMsg(certVerify, hs.transcript); err2 != nil {
		return err2
	}
	return nil
}

func (hs *clientHandshakeStateTLS13) readServerFinished() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).readServerFinished called on nil"))
	}
	c := hs.c
	_ = c

	msg, err3 := c.readHandshake(nil)
	_ = msg
	_ = err3
	if err3 != nil {
		return err3
	}
	finished, ok := msg.(*finishedMsg)
	_ = finished
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(finished, msg)
	}
	expectedMAC := hs.suite.finishedHash(c.in.trafficSecret, hs.transcript)
	_ = expectedMAC
	if !hmac.Equal(expectedMAC, finished.verifyData) {
		c.sendAlert(alertDecryptError)
		return errors.New(moxierun.Lit("tls: invalid server finished hash"))
	}
	if err2 := transcriptMsg(finished, hs.transcript); err2 != nil {
		return err2
	}

	hs.trafficSecret = hs.masterSecret.ClientApplicationTrafficSecret(hs.transcript)
	serverSecret := hs.masterSecret.ServerApplicationTrafficSecret(hs.transcript)
	_ = serverSecret
	if err1 := c.setReadTrafficSecret(hs.suite, QUICEncryptionLevelApplication, serverSecret); err1 != nil {
		return err1
	}
	err3 = c.config.writeKeyLog(keyLogLabelClientTraffic, hs.hello.random, hs.trafficSecret)
	if err3 != nil {
		c.sendAlert(alertInternalError)
		return err3
	}
	err3 = c.config.writeKeyLog(keyLogLabelServerTraffic, hs.hello.random, serverSecret)
	if err3 != nil {
		c.sendAlert(alertInternalError)
		return err3
	}
	c.setEKM13(hs.masterSecret, hs.transcript)
	return nil
}

func (hs *clientHandshakeStateTLS13) sendClientCertificate() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).sendClientCertificate called on nil"))
	}
	c := hs.c
	_ = c
	if hs.certReq == nil {
		return nil
	}
	if hs.echContext != nil && hs.echContext.echRejected {
		if _, err1 := hs.c.writeHandshakeRecord(&certificateMsgTLS13{}, hs.transcript); err1 != nil {
			return err1
		}
		return nil
	}
	cert, err6 := c.getClientCertificate(&CertificateRequestInfo{AcceptableCAs: hs.certReq.certificateAuthorities, SignatureSchemes: hs.certReq.supportedSignatureAlgorithms, Version: c.vers, ctx: hs.ctx})
	_ = cert
	_ = err6
	if err6 != nil {
		return err6
	}
	certMsg := &certificateMsgTLS13{}
	_ = certMsg
	certMsg.certificate = *cert
	certMsg.scts = hs.certReq.scts && int32(len(cert.SignedCertificateTimestamps)) > 0
	certMsg.ocspStapling = hs.certReq.ocspStapling && int32(len(cert.OCSPStaple)) > 0
	if _, err5 := hs.c.writeHandshakeRecord(certMsg, hs.transcript); err5 != nil {
		return err5
	}

	if int32(len(cert.Certificate)) == 0 {
		return nil
	}
	certVerifyMsg := &certificateVerifyMsg{}
	_ = certVerifyMsg
	certVerifyMsg.hasSignatureAlgorithm = true
	certVerifyMsg.signatureAlgorithm, err6 = selectSignatureScheme(c.vers, cert, hs.certReq.supportedSignatureAlgorithms)
	if err6 != nil {

		c.sendAlert(alertHandshakeFailure)
		return err6
	}
	sigType, sigHash, err4 := typeAndHashFromSignatureScheme(certVerifyMsg.signatureAlgorithm)
	_ = sigType
	_ = sigHash
	_ = err4
	if err4 != nil {
		return c.sendAlert(alertInternalError)
	}
	signed := signedMessage(clientSignatureContext, hs.transcript)
	_ = signed
	signOpts := crypto.SignerOpts(&sigHash)
	_ = signOpts
	if sigType == signatureRSAPSS {
		signOpts = &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: sigHash}
	}
	sig, err3 := crypto.SignMessage(cert.PrivateKey.(crypto.Signer), c.config.rand(), signed, signOpts)
	_ = sig
	_ = err3
	if err3 != nil {
		c.sendAlert(alertInternalError)
		return errors.New(moxierun.Concat(moxierun.Lit("tls: failed to sign handshake: "), []byte(err3.Error())))
	}
	certVerifyMsg.signature = sig
	if _, err2 := hs.c.writeHandshakeRecord(certVerifyMsg, hs.transcript); err2 != nil {
		return err2
	}
	return nil
}

func (hs *clientHandshakeStateTLS13) sendClientFinished() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHandshakeStateTLS13).sendClientFinished called on nil"))
	}
	c := hs.c
	_ = c
	finished := &finishedMsg{verifyData: hs.suite.finishedHash(c.out.trafficSecret, hs.transcript)}
	_ = finished
	if _, err := hs.c.writeHandshakeRecord(finished, hs.transcript); err != nil {
		return err
	}
	c.setWriteTrafficSecret(hs.suite, QUICEncryptionLevelApplication, hs.trafficSecret)
	if !c.config.SessionTicketsDisabled && c.config.ClientSessionCache != nil {
		c.resumptionSecret = hs.masterSecret.ResumptionMasterSecret(hs.transcript)
	}
	if c.quic != nil {
		c.quicSetWriteSecret(QUICEncryptionLevelApplication, hs.suite.id, hs.trafficSecret)
	}
	return nil
}

func (c *Conn) handleNewSessionTicket(msg *newSessionTicketMsgTLS13) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).handleNewSessionTicket called on nil"))
	}
	if !c.isClient {
		c.sendAlert(alertUnexpectedMessage)
		return errors.New(moxierun.Lit("tls: received new session ticket from a client"))
	}
	if c.config.SessionTicketsDisabled || c.config.ClientSessionCache == nil {
		return nil
	}

	if msg.lifetime == 0 {
		return nil
	}
	lifetime := time.Duration(msg.lifetime) * time.Second
	_ = lifetime
	if lifetime > maxSessionTicketLifetime {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: received a session ticket with invalid lifetime"))
	}
	if int32(len(msg.label)) == 0 {
		c.sendAlert(alertDecodeError)
		return errors.New(moxierun.Lit("tls: received a session ticket with empty opaque ticket label"))
	}

	if c.quic != nil && msg.maxEarlyData != 0 && msg.maxEarlyData != 0xffffffff {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: invalid early data for QUIC connection"))
	}
	cipherSuite1 := cipherSuiteTLS13ByID(c.cipherSuite)
	_ = cipherSuite1
	if cipherSuite1 == nil || moxierun.BytesEqual(c.resumptionSecret, nil) {
		return c.sendAlert(alertInternalError)
	}
	psk := tls13.ExpandLabel(cipherSuite1.hashNew, c.resumptionSecret, moxierun.Lit("resumption"), msg.nonce, crypto.HashSize(cipherSuite1.hash))
	_ = psk
	session := c.sessionState()
	_ = session
	session.secret = psk
	session.useBy = uint64(func() int64 {
		__moxie_recv := func() time.Time {
			__moxie_recv := c.config.time()
			return __moxie_recv.Add(lifetime)
		}()
		_ = __moxie_recv
		return __moxie_recv.Unix()
	}())
	session.ageAdd = msg.ageAdd
	session.EarlyData = c.quic != nil && msg.maxEarlyData == 0xffffffff
	session.ticket = msg.label
	if c.quic != nil && c.quic.enableSessionEvents {
		c.quicStoreSession(session)
		return nil
	}
	cs := &ClientSessionState{session: session}
	_ = cs
	if cacheKey := c.clientSessionCacheKey(); int32(len(cacheKey)) != 0 {
		c.config.ClientSessionCache.Put(cacheKey, cs)
	}
	return nil
}

//mxtogo:generated stringer
func (v clientHandshakeStateTLS13) String() string {
	return string(moxierun.Render(v))
}
