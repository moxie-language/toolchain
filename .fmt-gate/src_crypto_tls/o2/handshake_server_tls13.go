package tls

import (
	"moxieout/bytes"
	"moxieout/context"
	"moxieout/crypto"
	"moxieout/crypto/hkdf"
	"moxieout/crypto/hmac"
	"moxieout/crypto/hpke"
	"moxieout/crypto/internal/fips140/tls13"
	"moxieout/crypto/rsa"
	"moxieout/crypto/tls/internal/fips140tls"
	"moxieout/crypto/x509"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/hash"
	"moxieout/internal/byteorder"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/slices"
	"moxieout/time"
)

var maxClientPSKIdentities int32 = 5

type echServerContext struct {
	hpkeContext *hpke.Recipient
	configID    uint8
	ciphersuite echCipher
	transcript  hash.Hash
	inner       bool
}

type serverHandshakeStateTLS13 struct {
	c               *Conn
	ctx             context.Context
	clientHello     *clientHelloMsg
	hello           *serverHelloMsg
	sentDummyCCS    bool
	usingPSK        bool
	earlyData       bool
	suite           *cipherSuiteTLS13
	cert            *Certificate
	sigAlg          SignatureScheme
	earlySecret     *tls13.EarlySecret
	sharedKey       []byte
	handshakeSecret *tls13.HandshakeSecret
	masterSecret    *tls13.MasterSecret
	trafficSecret   []byte
	transcript      hash.Hash
	clientFinished  []byte
	echContext      *echServerContext
}

func (hs *serverHandshakeStateTLS13) hasKeyShare(group CurveID) (rok bool) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).hasKeyShare called on nil"))
	}
	for _, ks := range hs.clientHello.keyShares {
		_ = ks
		if ks.group == group {
			return true
		}
	}
	return false
}

func (hs *serverHandshakeStateTLS13) handshake() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).handshake called on nil"))
	}
	c := hs.c
	_ = c

	if err9 := hs.processClientHello(); err9 != nil {
		return err9
	}
	if err8 := hs.checkForResumption(); err8 != nil {
		return err8
	}
	if err7 := hs.pickCertificate(); err7 != nil {
		return err7
	}
	c.buffering = true
	if err6 := hs.sendServerParameters(); err6 != nil {
		return err6
	}
	if err5 := hs.sendServerCertificate(); err5 != nil {
		return err5
	}
	if err4 := hs.sendServerFinished(); err4 != nil {
		return err4
	}

	if _, err3 := c.flush(); err3 != nil {
		return err3
	}
	if err2 := hs.readClientCertificate(); err2 != nil {
		return err2
	}
	if err1 := hs.readClientFinished(); err1 != nil {
		return err1
	}
	c.isHandshakeComplete = true
	return nil
}

func (hs *serverHandshakeStateTLS13) processClientHello() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).processClientHello called on nil"))
	}
	c := hs.c
	_ = c
	hs.hello = &serverHelloMsg{}

	hs.hello.vers = VersionTLS12
	hs.hello.supportedVersion = c.vers
	if int32(len(hs.clientHello.supportedVersions)) == 0 {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: client used the legacy version field to negotiate TLS 1.3"))
	}

	for _, id := range hs.clientHello.cipherSuites {
		_ = id
		if id == TLS_FALLBACK_SCSV {

			if c.vers < c.config.maxSupportedVersion(roleServer) {
				c.sendAlert(alertInappropriateFallback)
				return errors.New(moxierun.Lit("tls: client using inappropriate protocol fallback"))
			}
			break
		}
	}
	if int32(len(hs.clientHello.compressionMethods)) != 1 || hs.clientHello.compressionMethods[0] != compressionNone {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: TLS 1.3 client supports illegal compression methods"))
	}
	hs.hello.random = make([]byte, 32)
	if _, err4 := io.ReadFull(c.config.rand(), hs.hello.random); err4 != nil {
		c.sendAlert(alertInternalError)
		return err4
	}
	if int32(len(hs.clientHello.secureRenegotiation)) != 0 {
		c.sendAlert(alertHandshakeFailure)
		return errors.New(moxierun.Lit("tls: initial handshake had non-empty renegotiation extension"))
	}
	if hs.clientHello.earlyData && c.quic != nil {
		if int32(len(hs.clientHello.pskIdentities)) == 0 {
			c.sendAlert(alertIllegalParameter)
			return errors.New(moxierun.Lit("tls: early_data without pre_shared_key"))
		}
	} else if hs.clientHello.earlyData {

		c.sendAlert(alertUnsupportedExtension)
		return errors.New(moxierun.Lit("tls: client sent unexpected early data"))
	}
	hs.hello.sessionId = hs.clientHello.sessionId
	hs.hello.compressionMethod = compressionNone
	preferenceList := _defaultCipherSuitesTLS13()
	_ = preferenceList
	if !hasAESGCMHardwareSupport() || !isAESGCMPreferred(hs.clientHello.cipherSuites) {
		preferenceList = _defaultCipherSuitesTLS13NoAES()
	}
	if fips140tls.Required() {
		preferenceList = _allowedCipherSuitesTLS13FIPS()
	}
	for _, suiteID := range preferenceList {
		_ = suiteID
		hs.suite = mutualCipherSuiteTLS13(hs.clientHello.cipherSuites, suiteID)
		if hs.suite != nil {
			break
		}
	}
	if hs.suite == nil {
		c.sendAlert(alertHandshakeFailure)
		return fmt.Errorf(moxierun.Lit("tls: no cipher suite supported by both client and server; client offered: %s"), uint16sText(hs.clientHello.cipherSuites))
	}
	c.cipherSuite = hs.suite.id
	hs.hello.cipherSuite = hs.suite.id
	hs.transcript = hs.suite.hashNew()

	preferredGroups := c.config.curvePreferences(c.vers)
	_ = preferredGroups
	var supportedGroups []CurveID
	_ = supportedGroups
	for _, group := range preferredGroups {
		_ = group
		if slices.Contains(hs.clientHello.supportedCurves, group) {
			supportedGroups = moxierun.Push(supportedGroups, group)
		}
	}
	preferredGroups = supportedGroups
	if int32(len(preferredGroups)) == 0 {
		c.sendAlert(alertHandshakeFailure)
		return errors.New(moxierun.Lit("tls: no key exchanges supported by both client and server"))
	}

	for i := int32(1); i < int32(len(preferredGroups)); i++ {
		for j := int32(i); j > 0 && hs.hasKeyShare(preferredGroups[j]) && !hs.hasKeyShare(preferredGroups[j-1]); j-- {
			preferredGroups[j], preferredGroups[j-1] = preferredGroups[j-1], preferredGroups[j]
		}
	}

	for i := int32(1); i < int32(len(preferredGroups)); i++ {
		for j := int32(i); j > 0 && isPQKeyExchange(preferredGroups[j]) && !isPQKeyExchange(preferredGroups[j-1]); j-- {
			preferredGroups[j], preferredGroups[j-1] = preferredGroups[j-1], preferredGroups[j]
		}
	}
	selectedGroup := preferredGroups[0]
	_ = selectedGroup
	var clientKeyShare *keyShare
	_ = clientKeyShare
	for _, ks := range hs.clientHello.keyShares {
		_ = ks
		if ks.group == selectedGroup {
			clientKeyShare = &ks
			break
		}
	}
	if clientKeyShare == nil {
		ks, err1 := hs.doHelloRetryRequest(selectedGroup)
		_ = ks
		_ = err1
		if err1 != nil {
			return err1
		}
		clientKeyShare = ks
	}
	c.curveID = selectedGroup
	ke, err3 := keyExchangeForCurveID(selectedGroup)
	_ = ke
	_ = err3
	if err3 != nil {
		c.sendAlert(alertInternalError)
		return errors.New(moxierun.Lit("tls: CurvePreferences includes unsupported curve"))
	}
	hs.sharedKey, hs.hello.serverShare, err3 = ke.serverSharedSecret(c.config.rand(), clientKeyShare.data)
	if err3 != nil {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: invalid client key share"))
	}
	selectedProto, err2 := negotiateALPN(c.config.NextProtos, hs.clientHello.alpnProtocols, c.quic != nil)
	_ = selectedProto
	_ = err2
	if err2 != nil {
		c.sendAlert(alertNoApplicationProtocol)
		return err2
	}
	c.clientProtocol = selectedProto
	if c.quic != nil {

		for _, v := range hs.clientHello.supportedVersions {
			_ = v
			if v < VersionTLS13 {
				c.sendAlert(alertProtocolVersion)
				return errors.New(moxierun.Lit("tls: client offered TLS version older than TLS 1.3"))
			}
		}

		if moxierun.BytesEqual(hs.clientHello.quicTransportParameters, nil) {
			c.sendAlert(alertMissingExtension)
			return errors.New(moxierun.Lit("tls: client did not send a quic_transport_parameters extension"))
		}
		c.quicSetTransportParameters(hs.clientHello.quicTransportParameters)
	} else {
		if !moxierun.BytesEqual(hs.clientHello.quicTransportParameters, nil) {
			c.sendAlert(alertUnsupportedExtension)
			return errors.New(moxierun.Lit("tls: client sent an unexpected quic_transport_parameters extension"))
		}
	}
	c.serverName = hs.clientHello.serverName
	return nil
}

func (hs *serverHandshakeStateTLS13) checkForResumption() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).checkForResumption called on nil"))
	}
	c := hs.c
	_ = c
	if c.config.SessionTicketsDisabled {
		return nil
	}
	modeOK := false
	_ = modeOK
	for _, mode := range hs.clientHello.pskModes {
		_ = mode
		if mode == pskModeDHE {
			modeOK = true
			break
		}
	}
	if !modeOK {
		return nil
	}
	if int32(len(hs.clientHello.pskIdentities)) != int32(len(hs.clientHello.pskBinders)) {
		c.sendAlert(alertIllegalParameter)
		return errors.New(moxierun.Lit("tls: invalid or missing PSK binders"))
	}
	if int32(len(hs.clientHello.pskIdentities)) == 0 {
		return nil
	}
	var sessionState *SessionState
	_ = sessionState
	var err5 error
	_ = err5
	var plaintext []byte
	_ = plaintext
	var err4 error
	_ = err4
	var createdAt time.Time
	_ = createdAt
	var pskSuite *cipherSuiteTLS13
	_ = pskSuite
	var sessionHasClientCerts, needClientCerts bool
	_ = sessionHasClientCerts
	_ = needClientCerts
	var opts x509.VerifyOptions
	_ = opts
	var err3 error
	_ = err3
	var binderKey []byte
	_ = binderKey
	var transcript2 hash.Hash
	_ = transcript2
	var clientHelloBytes []byte
	_ = clientHelloBytes
	var err6 error
	_ = err6
	var pskBinder []byte
	_ = pskBinder
	var transcript1 hash.Hash
	_ = transcript1
	var err2 error
	_ = err2
	var earlyTrafficSecret []byte
	_ = earlyTrafficSecret
	var err1 error
	_ = err1
	for __moxie_i, identity := range hs.clientHello.pskIdentities {
		_ = __moxie_i
		_ = identity
		var i int32 = int32(__moxie_i)
		_ = i
		if i >= maxClientPSKIdentities {
			break
		}
		if c.config.UnwrapSession != nil {
			sessionState, err5 = c.config.UnwrapSession(identity.label, c.connectionStateLocked())
			if err5 != nil {
				return err5
			}
			if sessionState == nil {
				continue
			}
		} else {
			plaintext = c.config.decryptTicket(identity.label, c.ticketKeys)
			if moxierun.BytesEqual(plaintext, nil) {
				continue
			}
			sessionState, err4 = ParseSessionState(plaintext)
			if err4 != nil {
				continue
			}
		}
		if sessionState.version != VersionTLS13 {
			continue
		}
		createdAt = time.Unix(int64(sessionState.createdAt), 0)
		if func() time.Duration {
			__moxie_recv := c.config.time()
			_ = __moxie_recv
			return __moxie_recv.Sub(createdAt)
		}() > maxSessionTicketLifetime {
			continue
		}
		pskSuite = cipherSuiteTLS13ByID(sessionState.cipherSuite)
		if pskSuite == nil || pskSuite.hash != hs.suite.hash {
			continue
		}

		sessionHasClientCerts = int32(len(sessionState.peerCertificates)) != 0
		needClientCerts = requiresClientCert(c.config.ClientAuth)
		if needClientCerts && !sessionHasClientCerts {
			continue
		}
		if sessionHasClientCerts && c.config.ClientAuth == NoClientCert {
			continue
		}
		if sessionHasClientCerts && func() bool {
			__moxie_recv := c.config.time()
			_ = __moxie_recv
			return __moxie_recv.After(sessionState.peerCertificates[0].NotAfter)
		}() {
			continue
		}
		opts = x509.VerifyOptions{CurrentTime: c.config.time(), Roots: c.config.ClientCAs, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
		if sessionHasClientCerts && c.config.ClientAuth >= VerifyClientCertIfGiven && !anyValidVerifiedChain(sessionState.verifiedChains, opts) {
			continue
		}
		if c.quic != nil && c.quic.enableSessionEvents {
			if err3 = c.quicResumeSession(sessionState); err3 != nil {
				return err3
			}
		}
		hs.earlySecret = tls13.NewEarlySecret(hs.suite.hashNew, sessionState.secret)
		binderKey = hs.earlySecret.ResumptionBinderKey()

		transcript2 = cloneHash(hs.transcript, hs.suite.hash)
		if transcript2 == nil {
			c.sendAlert(alertInternalError)
			return errors.New(moxierun.Lit("tls: internal error: failed to clone hash"))
		}
		clientHelloBytes, err6 = hs.clientHello.marshalWithoutBinders()
		if err6 != nil {
			c.sendAlert(alertInternalError)
			return err6
		}
		transcript2.Write(clientHelloBytes)
		pskBinder = hs.suite.finishedHash(binderKey, transcript2)
		if !hmac.Equal(hs.clientHello.pskBinders[i], pskBinder) {
			c.sendAlert(alertDecryptError)
			return errors.New(moxierun.Lit("tls: invalid PSK binder"))
		}
		if c.quic != nil && hs.clientHello.earlyData && i == 0 && sessionState.EarlyData && sessionState.cipherSuite == hs.suite.id && moxierun.BytesEqual(sessionState.alpnProtocol, c.clientProtocol) {
			hs.earlyData = true
			transcript1 = hs.suite.hashNew()
			if err2 = transcriptMsg(hs.clientHello, transcript1); err2 != nil {
				return err2
			}
			earlyTrafficSecret = hs.earlySecret.ClientEarlyTrafficSecret(transcript1)
			if err1 = c.quicSetReadSecret(QUICEncryptionLevelEarly, hs.suite.id, earlyTrafficSecret); err1 != nil {
				return err1
			}
		}
		c.didResume = true
		c.peerCertificates = sessionState.peerCertificates
		c.ocspResponse = sessionState.ocspResponse
		c.scts = sessionState.scts
		c.verifiedChains = sessionState.verifiedChains
		hs.hello.selectedIdentityPresent = true
		hs.hello.selectedIdentity = uint16(i)
		hs.usingPSK = true
		return nil
	}
	return nil
}

func cloneHash(in hash.Hash, h crypto.Hash) (rhash hash.Hash) {
	if cloner, ok3 := in.(hash.Cloner); ok3 {
		if out1, err1 := cloner.Clone(); err1 == nil {
			return out1
		}
	}

	type binaryMarshaler interface {
		MarshalBinary() (data []byte, err error)
		UnmarshalBinary(data []byte) error
	}

	marshaler, ok2 := in.(binaryMarshaler)
	_ = marshaler
	_ = ok2
	if !ok2 {
		return nil
	}
	state, err3 := marshaler.MarshalBinary()
	_ = state
	_ = err3
	if err3 != nil {
		return nil
	}
	out2 := crypto.HashNew(h)
	_ = out2
	unmarshaler, ok1 := out2.(binaryMarshaler)
	_ = unmarshaler
	_ = ok1
	if !ok1 {
		return nil
	}
	if err2 := unmarshaler.UnmarshalBinary(state); err2 != nil {
		return nil
	}
	return out2
}

func (hs *serverHandshakeStateTLS13) pickCertificate() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).pickCertificate called on nil"))
	}
	c := hs.c
	_ = c

	if hs.usingPSK {
		return nil
	}

	if int32(len(hs.clientHello.supportedSignatureAlgorithms)) == 0 {
		return c.sendAlert(alertMissingExtension)
	}
	certificate, err := c.config.getCertificate(clientHelloInfo(hs.ctx, c, hs.clientHello))
	_ = certificate
	_ = err
	if err != nil {
		if err == errNoCertificates {
			c.sendAlert(alertUnrecognizedName)
		} else {
			c.sendAlert(alertInternalError)
		}
		return err
	}
	hs.sigAlg, err = selectSignatureScheme(c.vers, certificate, hs.clientHello.supportedSignatureAlgorithms)
	if err != nil {

		c.sendAlert(alertHandshakeFailure)
		return err
	}
	hs.cert = certificate
	return nil
}

func (hs *serverHandshakeStateTLS13) sendDummyChangeCipherSpec() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).sendDummyChangeCipherSpec called on nil"))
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

func (hs *serverHandshakeStateTLS13) doHelloRetryRequest(selectedGroup CurveID) (rkeyShare *keyShare, rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).doHelloRetryRequest called on nil"))
	}
	c := hs.c
	_ = c

	if c.hand.Len() != 0 {
		c.sendAlert(alertUnexpectedMessage)
		return nil, errors.New(moxierun.Lit("tls: handshake buffer not empty before HelloRetryRequest"))
	}

	if err9 := transcriptMsg(hs.clientHello, hs.transcript); err9 != nil {
		return nil, err9
	}
	chHash := hs.transcript.Sum(nil)
	_ = chHash
	hs.transcript.Reset()
	hs.transcript.Write([]byte{typeMessageHash, 0, 0, uint8(int32(len(chHash)))})
	hs.transcript.Write(chHash)
	helloRetryRequest := &serverHelloMsg{vers: hs.hello.vers, random: _helloRetryRequestRandom(), sessionId: hs.hello.sessionId, cipherSuite: hs.hello.cipherSuite, compressionMethod: hs.hello.compressionMethod, supportedVersion: hs.hello.supportedVersion, selectedGroup: selectedGroup}
	_ = helloRetryRequest
	if hs.echContext != nil {

		helloRetryRequest.encryptedClientHello = make([]byte, 8)
		confTranscript := cloneHash(hs.transcript, hs.suite.hash)
		_ = confTranscript
		if err5 := transcriptMsg(helloRetryRequest, confTranscript); err5 != nil {
			return nil, err5
		}
		h := hs.suite.hashNew
		_ = h
		prf, err4 := hkdf.Extract(h, hs.clientHello.random, nil)
		_ = prf
		_ = err4
		if err4 != nil {
			c.sendAlert(alertInternalError)
			return nil, err4
		}
		acceptConfirmation := tls13.ExpandLabel(h, prf, moxierun.Lit("hrr ech accept confirmation"), confTranscript.Sum(nil), 8)
		_ = acceptConfirmation
		helloRetryRequest.encryptedClientHello = acceptConfirmation
	}
	if _, err8 := hs.c.writeHandshakeRecord(helloRetryRequest, hs.transcript); err8 != nil {
		return nil, err8
	}
	if err7 := hs.sendDummyChangeCipherSpec(); err7 != nil {
		return nil, err7
	}

	msg, err6 := c.readHandshake(nil)
	_ = msg
	_ = err6
	if err6 != nil {
		return nil, err6
	}
	clientHello, ok := msg.(*clientHelloMsg)
	_ = clientHello
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return nil, unexpectedMessageError(clientHello, msg)
	}
	if hs.echContext != nil {
		if int32(len(clientHello.encryptedClientHello)) == 0 {
			c.sendAlert(alertMissingExtension)
			return nil, errors.New(moxierun.Lit("tls: second client hello missing encrypted client hello extension"))
		}
		echType, echCiphersuite, configID, encap, payload, err3 := parseECHExt(clientHello.encryptedClientHello)
		_ = echType
		_ = echCiphersuite
		_ = configID
		_ = encap
		_ = payload
		_ = err3
		if err3 != nil {
			c.sendAlert(alertDecodeError)
			return nil, errors.New(moxierun.Lit("tls: client sent invalid encrypted client hello extension"))
		}
		if echType == outerECHExt && hs.echContext.inner || echType == innerECHExt && !hs.echContext.inner {
			c.sendAlert(alertDecodeError)
			return nil, errors.New(moxierun.Lit("tls: unexpected switch in encrypted client hello extension type"))
		}
		if echType == outerECHExt {
			if echCiphersuite != hs.echContext.ciphersuite || configID != hs.echContext.configID || int32(len(encap)) != 0 {
				c.sendAlert(alertIllegalParameter)
				return nil, errors.New(moxierun.Lit("tls: second client hello encrypted client hello extension does not match"))
			}
			encodedInner, err2 := decryptECHPayload(hs.echContext.hpkeContext, clientHello.original, payload)
			_ = encodedInner
			_ = err2
			if err2 != nil {
				c.sendAlert(alertDecryptError)
				return nil, errors.New(moxierun.Lit("tls: failed to decrypt second client hello encrypted client hello extension payload"))
			}
			echInner, err1 := decodeInnerClientHello(clientHello, encodedInner)
			_ = echInner
			_ = err1
			if err1 != nil {
				c.sendAlert(alertIllegalParameter)
				return nil, errors.New(moxierun.Lit("tls: client sent invalid encrypted client hello extension"))
			}
			clientHello = echInner
		}
	}
	if int32(len(clientHello.keyShares)) != 1 {
		c.sendAlert(alertIllegalParameter)
		return nil, errors.New(moxierun.Lit("tls: client didn't send one key share in second ClientHello"))
	}
	ks := &clientHello.keyShares[0]
	_ = ks
	if ks.group != selectedGroup {
		c.sendAlert(alertIllegalParameter)
		return nil, errors.New(moxierun.Lit("tls: client sent unexpected key share in second ClientHello"))
	}
	if clientHello.earlyData {
		c.sendAlert(alertIllegalParameter)
		return nil, errors.New(moxierun.Lit("tls: client indicated early data in second ClientHello"))
	}
	if illegalClientHelloChange(clientHello, hs.clientHello) {
		c.sendAlert(alertIllegalParameter)
		return nil, errors.New(moxierun.Lit("tls: client illegally modified second ClientHello"))
	}
	c.didHRR = true
	hs.clientHello = clientHello
	return ks, nil
}

func illegalClientHelloChange(ch *clientHelloMsg, ch1 *clientHelloMsg) (rok bool) {
	if int32(len(ch.supportedVersions)) != int32(len(ch1.supportedVersions)) || int32(len(ch.cipherSuites)) != int32(len(ch1.cipherSuites)) || int32(len(ch.supportedCurves)) != int32(len(ch1.supportedCurves)) || int32(len(ch.supportedSignatureAlgorithms)) != int32(len(ch1.supportedSignatureAlgorithms)) || int32(len(ch.supportedSignatureAlgorithmsCert)) != int32(len(ch1.supportedSignatureAlgorithmsCert)) || int32(len(ch.alpnProtocols)) != int32(len(ch1.alpnProtocols)) {
		return true
	}
	for __moxie_i := range ch.supportedVersions {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if ch.supportedVersions[i] != ch1.supportedVersions[i] {
			return true
		}
	}
	for __moxie_i := range ch.cipherSuites {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if ch.cipherSuites[i] != ch1.cipherSuites[i] {
			return true
		}
	}
	for __moxie_i := range ch.supportedCurves {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if ch.supportedCurves[i] != ch1.supportedCurves[i] {
			return true
		}
	}
	for __moxie_i := range ch.supportedSignatureAlgorithms {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if ch.supportedSignatureAlgorithms[i] != ch1.supportedSignatureAlgorithms[i] {
			return true
		}
	}
	for __moxie_i := range ch.supportedSignatureAlgorithmsCert {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if ch.supportedSignatureAlgorithmsCert[i] != ch1.supportedSignatureAlgorithmsCert[i] {
			return true
		}
	}
	for __moxie_i := range ch.alpnProtocols {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if !moxierun.BytesEqual(ch.alpnProtocols[i], ch1.alpnProtocols[i]) {
			return true
		}
	}
	return ch.vers != ch1.vers || !bytes.Equal(ch.random, ch1.random) || !bytes.Equal(ch.sessionId, ch1.sessionId) || !bytes.Equal(ch.compressionMethods, ch1.compressionMethods) || !moxierun.BytesEqual(ch.serverName, ch1.serverName) || ch.ocspStapling != ch1.ocspStapling || !bytes.Equal(ch.supportedPoints, ch1.supportedPoints) || ch.ticketSupported != ch1.ticketSupported || !bytes.Equal(ch.sessionTicket, ch1.sessionTicket) || ch.secureRenegotiationSupported != ch1.secureRenegotiationSupported || !bytes.Equal(ch.secureRenegotiation, ch1.secureRenegotiation) || ch.scts != ch1.scts || !bytes.Equal(ch.cookie, ch1.cookie) || !bytes.Equal(ch.pskModes, ch1.pskModes)
}

func (hs *serverHandshakeStateTLS13) sendServerParameters() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).sendServerParameters called on nil"))
	}
	c := hs.c
	_ = c
	if hs.echContext != nil {
		mxutil.CopyAt(hs.hello.random, 32-8, make([]byte, 8))
		echTranscript := cloneHash(hs.transcript, hs.suite.hash)
		_ = echTranscript
		echTranscript.Write(hs.clientHello.original)
		if err4 := transcriptMsg(hs.hello, echTranscript); err4 != nil {
			return err4
		}

		h := hs.suite.hashNew
		_ = h
		prk, err3 := hkdf.Extract(h, hs.clientHello.random, nil)
		_ = prk
		_ = err3
		if err3 != nil {
			c.sendAlert(alertInternalError)
			return err3
		}
		acceptConfirmation := tls13.ExpandLabel(h, prk, moxierun.Lit("ech accept confirmation"), echTranscript.Sum(nil), 8)
		_ = acceptConfirmation
		mxutil.CopyAt(hs.hello.random, 32-8, acceptConfirmation)
	}
	if err10 := transcriptMsg(hs.clientHello, hs.transcript); err10 != nil {
		return err10
	}
	if _, err9 := hs.c.writeHandshakeRecord(hs.hello, hs.transcript); err9 != nil {
		return err9
	}
	if err8 := hs.sendDummyChangeCipherSpec(); err8 != nil {
		return err8
	}
	earlySecret := hs.earlySecret
	_ = earlySecret
	if earlySecret == nil {
		earlySecret = tls13.NewEarlySecret(hs.suite.hashNew, nil)
	}
	hs.handshakeSecret = earlySecret.HandshakeSecret(hs.sharedKey)
	serverSecret := hs.handshakeSecret.ServerHandshakeTrafficSecret(hs.transcript)
	_ = serverSecret
	c.setWriteTrafficSecret(hs.suite, QUICEncryptionLevelHandshake, serverSecret)
	clientSecret := hs.handshakeSecret.ClientHandshakeTrafficSecret(hs.transcript)
	_ = clientSecret
	if err7 := c.setReadTrafficSecret(hs.suite, QUICEncryptionLevelHandshake, clientSecret); err7 != nil {
		return err7
	}
	if c.quic != nil {
		c.quicSetWriteSecret(QUICEncryptionLevelHandshake, hs.suite.id, serverSecret)
		if err2 := c.quicSetReadSecret(QUICEncryptionLevelHandshake, hs.suite.id, clientSecret); err2 != nil {
			return err2
		}
	}
	err6 := c.config.writeKeyLog(keyLogLabelClientHandshake, hs.clientHello.random, clientSecret)
	_ = err6
	if err6 != nil {
		c.sendAlert(alertInternalError)
		return err6
	}
	err6 = c.config.writeKeyLog(keyLogLabelServerHandshake, hs.clientHello.random, serverSecret)
	if err6 != nil {
		c.sendAlert(alertInternalError)
		return err6
	}
	encryptedExtensions := &encryptedExtensionsMsg{}
	_ = encryptedExtensions
	encryptedExtensions.alpnProtocol = c.clientProtocol
	if c.quic != nil {
		p, err1 := c.quicGetTransportParameters()
		_ = p
		_ = err1
		if err1 != nil {
			return err1
		}
		encryptedExtensions.quicTransportParameters = p
		encryptedExtensions.earlyData = hs.earlyData
	}
	if !hs.c.didResume && int32(len(hs.clientHello.serverName)) != 0 {
		encryptedExtensions.serverNameAck = true
	}

	echKeys := hs.c.config.EncryptedClientHelloKeys
	_ = echKeys
	if hs.c.config.GetEncryptedClientHelloKeys != nil {
		echKeys, err6 = hs.c.config.GetEncryptedClientHelloKeys(clientHelloInfo(hs.ctx, c, hs.clientHello))
		if err6 != nil {
			c.sendAlert(alertInternalError)
			return err6
		}
	}
	if int32(len(echKeys)) > 0 && int32(len(hs.clientHello.encryptedClientHello)) > 0 && hs.echContext == nil {
		encryptedExtensions.echRetryConfigs, err6 = buildRetryConfigList(echKeys)
		if err6 != nil {
			c.sendAlert(alertInternalError)
			return err6
		}
	}
	if _, err5 := hs.c.writeHandshakeRecord(encryptedExtensions, hs.transcript); err5 != nil {
		return err5
	}
	return nil
}

func (hs *serverHandshakeStateTLS13) requestClientCert() (rok bool) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).requestClientCert called on nil"))
	}
	return hs.c.config.ClientAuth >= RequestClientCert && !hs.usingPSK
}

func (hs *serverHandshakeStateTLS13) sendServerCertificate() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).sendServerCertificate called on nil"))
	}
	c := hs.c
	_ = c

	if hs.usingPSK {
		return nil
	}
	if hs.requestClientCert() {

		certReq := &certificateRequestMsgTLS13{}
		_ = certReq
		certReq.ocspStapling = true
		certReq.scts = true
		certReq.supportedSignatureAlgorithms = supportedSignatureAlgorithms(c.vers)
		certReq.supportedSignatureAlgorithmsCert = supportedSignatureAlgorithmsCert()
		if c.config.ClientCAs != nil {
			certReq.certificateAuthorities = c.config.ClientCAs.Subjects()
		}
		if _, err1 := hs.c.writeHandshakeRecord(certReq, hs.transcript); err1 != nil {
			return err1
		}
	}
	certMsg := &certificateMsgTLS13{}
	_ = certMsg
	certMsg.certificate = *hs.cert
	certMsg.scts = hs.clientHello.scts && int32(len(hs.cert.SignedCertificateTimestamps)) > 0
	certMsg.ocspStapling = hs.clientHello.ocspStapling && int32(len(hs.cert.OCSPStaple)) > 0
	if _, err5 := hs.c.writeHandshakeRecord(certMsg, hs.transcript); err5 != nil {
		return err5
	}
	certVerifyMsg := &certificateVerifyMsg{}
	_ = certVerifyMsg
	certVerifyMsg.hasSignatureAlgorithm = true
	certVerifyMsg.signatureAlgorithm = hs.sigAlg
	sigType, sigHash, err4 := typeAndHashFromSignatureScheme(hs.sigAlg)
	_ = sigType
	_ = sigHash
	_ = err4
	if err4 != nil {
		return c.sendAlert(alertInternalError)
	}
	signed := signedMessage(serverSignatureContext, hs.transcript)
	_ = signed
	signOpts := crypto.SignerOpts(&sigHash)
	_ = signOpts
	if sigType == signatureRSAPSS {
		signOpts = &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: sigHash}
	}
	sig, err3 := crypto.SignMessage(hs.cert.PrivateKey.(crypto.Signer), c.config.rand(), signed, signOpts)
	_ = sig
	_ = err3
	if err3 != nil {
		public := hs.cert.PrivateKey.(crypto.Signer).Public()
		_ = public
		if rsaKey, ok := public.(*rsa.PublicKey); ok && sigType == signatureRSAPSS && rsaKey.N.BitLen()/8 < crypto.HashSize(sigHash)*2+2 {

			c.sendAlert(alertHandshakeFailure)
		} else {
			c.sendAlert(alertInternalError)
		}
		return errors.New(moxierun.Concat(moxierun.Lit("tls: failed to sign handshake: "), []byte(err3.Error())))
	}
	certVerifyMsg.signature = sig
	if _, err2 := hs.c.writeHandshakeRecord(certVerifyMsg, hs.transcript); err2 != nil {
		return err2
	}
	return nil
}

func (hs *serverHandshakeStateTLS13) sendServerFinished() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).sendServerFinished called on nil"))
	}
	c := hs.c
	_ = c
	finished := &finishedMsg{verifyData: hs.suite.finishedHash(c.out.trafficSecret, hs.transcript)}
	_ = finished
	if _, err3 := hs.c.writeHandshakeRecord(finished, hs.transcript); err3 != nil {
		return err3
	}

	hs.masterSecret = hs.handshakeSecret.MasterSecret()
	hs.trafficSecret = hs.masterSecret.ClientApplicationTrafficSecret(hs.transcript)
	serverSecret := hs.masterSecret.ServerApplicationTrafficSecret(hs.transcript)
	_ = serverSecret
	c.setWriteTrafficSecret(hs.suite, QUICEncryptionLevelApplication, serverSecret)
	if c.quic != nil {
		c.quicSetWriteSecret(QUICEncryptionLevelApplication, hs.suite.id, serverSecret)
	}
	err2 := c.config.writeKeyLog(keyLogLabelClientTraffic, hs.clientHello.random, hs.trafficSecret)
	_ = err2
	if err2 != nil {
		c.sendAlert(alertInternalError)
		return err2
	}
	err2 = c.config.writeKeyLog(keyLogLabelServerTraffic, hs.clientHello.random, serverSecret)
	if err2 != nil {
		c.sendAlert(alertInternalError)
		return err2
	}
	c.setEKM13(hs.masterSecret, hs.transcript)

	if !hs.requestClientCert() {
		if err1 := hs.sendSessionTickets(); err1 != nil {
			return err1
		}
	}
	return nil
}

func (hs *serverHandshakeStateTLS13) shouldSendSessionTickets() (rok bool) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).shouldSendSessionTickets called on nil"))
	}
	if hs.c.config.SessionTicketsDisabled {
		return false
	}

	if hs.c.quic != nil {
		return false
	}

	return slices.Contains(hs.clientHello.pskModes, pskModeDHE)
}

func (hs *serverHandshakeStateTLS13) sendSessionTickets() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).sendSessionTickets called on nil"))
	}
	c := hs.c
	_ = c
	hs.clientFinished = hs.suite.finishedHash(c.in.trafficSecret, hs.transcript)
	finishedMsg1 := &finishedMsg{verifyData: hs.clientFinished}
	_ = finishedMsg1
	if err := transcriptMsg(finishedMsg1, hs.transcript); err != nil {
		return err
	}
	c.resumptionSecret = hs.masterSecret.ResumptionMasterSecret(hs.transcript)
	if !hs.shouldSendSessionTickets() {
		return nil
	}
	return c.sendSessionTicket(false, nil)
}

func (c *Conn) sendSessionTicket(earlyData bool, extra [][]byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).sendSessionTicket called on nil"))
	}
	suite := cipherSuiteTLS13ByID(c.cipherSuite)
	_ = suite
	if suite == nil {
		return errors.New(moxierun.Lit("tls: internal error: unknown cipher suite"))
	}

	psk := tls13.ExpandLabel(suite.hashNew, c.resumptionSecret, moxierun.Lit("resumption"), nil, crypto.HashSize(suite.hash))
	_ = psk
	m := &newSessionTicketMsgTLS13{}
	_ = m
	state := c.sessionState()
	_ = state
	state.secret = psk
	state.EarlyData = earlyData
	state.Extra = extra
	if c.config.WrapSession != nil {
		var err error
		_ = err
		m.label, err = c.config.WrapSession(c.connectionStateLocked(), state)
		if err != nil {
			return err
		}
	} else {
		stateBytes, err := state.Bytes()
		_ = stateBytes
		_ = err
		if err != nil {
			c.sendAlert(alertInternalError)
			return err
		}
		m.label, err = c.config.encryptTicket(stateBytes, c.ticketKeys)
		if err != nil {
			return err
		}
	}
	m.lifetime = uint32(maxSessionTicketLifetime / time.Second)

	ageAdd := make([]byte, 4)
	_ = ageAdd
	if _, err := c.config.rand().Read(ageAdd); err != nil {
		return err
	}
	m.ageAdd = byteorder.LEUint32(ageAdd)
	if earlyData {

		m.maxEarlyData = 0xffffffff
	}
	if _, err := c.writeHandshakeRecord(m, nil); err != nil {
		return err
	}
	return nil
}

func (hs *serverHandshakeStateTLS13) readClientCertificate() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).readClientCertificate called on nil"))
	}
	c := hs.c
	_ = c
	if !hs.requestClientCert() {

		if c.config.VerifyConnection != nil {
			if err1 := c.config.VerifyConnection(c.connectionStateLocked()); err1 != nil {
				c.sendAlert(alertBadCertificate)
				return err1
			}
		}
		return nil
	}

	msg, err8 := c.readHandshake(hs.transcript)
	_ = msg
	_ = err8
	if err8 != nil {
		return err8
	}
	certMsg, ok2 := msg.(*certificateMsgTLS13)
	_ = certMsg
	_ = ok2
	if !ok2 {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(certMsg, msg)
	}
	if err7 := c.processCertsFromClient(certMsg.certificate); err7 != nil {
		return err7
	}
	if c.config.VerifyConnection != nil {
		if err5 := c.config.VerifyConnection(c.connectionStateLocked()); err5 != nil {
			c.sendAlert(alertBadCertificate)
			return err5
		}
	}
	if int32(len(certMsg.certificate.Certificate)) != 0 {

		msg, err8 = c.readHandshake(nil)
		if err8 != nil {
			return err8
		}
		certVerify, ok1 := msg.(*certificateVerifyMsg)
		_ = certVerify
		_ = ok1
		if !ok1 {
			c.sendAlert(alertUnexpectedMessage)
			return unexpectedMessageError(certVerify, msg)
		}

		if !isSupportedSignatureAlgorithm(certVerify.signatureAlgorithm, supportedSignatureAlgorithms(c.vers)) || !isSupportedSignatureAlgorithm(certVerify.signatureAlgorithm, signatureSchemesForPublicKey(c.vers, c.peerCertificates[0].PublicKey)) {
			c.sendAlert(alertIllegalParameter)
			return errors.New(moxierun.Lit("tls: client certificate used with invalid signature algorithm"))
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
		signed := signedMessage(clientSignatureContext, hs.transcript)
		_ = signed
		if err3 := verifyHandshakeSignature(sigType, c.peerCertificates[0].PublicKey, sigHash, signed, certVerify.signature); err3 != nil {
			c.sendAlert(alertDecryptError)
			return errors.New(moxierun.Concat(moxierun.Lit("tls: invalid signature by the client certificate: "), []byte(err3.Error())))
		}
		c.peerSigAlg = certVerify.signatureAlgorithm
		if err2 := transcriptMsg(certVerify, hs.transcript); err2 != nil {
			return err2
		}
	}

	if err6 := hs.sendSessionTickets(); err6 != nil {
		return err6
	}
	return nil
}

func (hs *serverHandshakeStateTLS13) readClientFinished() (rerr error) {
	if hs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHandshakeStateTLS13).readClientFinished called on nil"))
	}
	c := hs.c
	_ = c

	msg, err2 := c.readHandshake(nil)
	_ = msg
	_ = err2
	if err2 != nil {
		return err2
	}
	finished, ok := msg.(*finishedMsg)
	_ = finished
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(finished, msg)
	}
	if !hmac.Equal(hs.clientFinished, finished.verifyData) {
		c.sendAlert(alertDecryptError)
		return errors.New(moxierun.Lit("tls: invalid client finished hash"))
	}
	if err1 := c.setReadTrafficSecret(hs.suite, QUICEncryptionLevelApplication, hs.trafficSecret); err1 != nil {
		return err1
	}
	return nil
}

//mxtogo:generated stringer
func (v echServerContext) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v serverHandshakeStateTLS13) String() string {
	return string(moxierun.Render(v))
}
