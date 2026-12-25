package tls

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/slices"

	"moxieout/x/crypto/cryptobyte"
)

func addBytesWithLength(b *cryptobyte.Builder, v []byte, n int32) {
	if int32(int32(len(v))) != n {
		b.SetError(fmt.Errorf(moxierun.Lit("invalid value length: expected %d, got %d"), n, int32(len(v))))
		return
	}
	b.AddBytes(v)
}

func addUint64(b *cryptobyte.Builder, v uint64) {
	b.AddUint32(uint32(v >> 32))
	b.AddUint32(uint32(v))
}

func readUint64(s *cryptobyte.String, out *uint64) (rok bool) {
	var hi, lo uint32
	_ = hi
	_ = lo
	if !s.ReadUint32(&hi) || !s.ReadUint32(&lo) {
		return false
	}
	*out = uint64(hi)<<32 | uint64(lo)
	return true
}

func readUint8LengthPrefixed(s *cryptobyte.String, out *[]byte) (rok bool) {
	return s.ReadUint8LengthPrefixed((*cryptobyte.String)(out))
}

func readUint16LengthPrefixed(s *cryptobyte.String, out *[]byte) (rok bool) {
	return s.ReadUint16LengthPrefixed((*cryptobyte.String)(out))
}

func readUint24LengthPrefixed(s *cryptobyte.String, out *[]byte) (rok bool) {
	return s.ReadUint24LengthPrefixed((*cryptobyte.String)(out))
}

type clientHelloMsg struct {
	original                         []byte
	vers                             uint16
	random                           []byte
	sessionId                        []byte
	cipherSuites                     []uint16
	compressionMethods               []uint8
	serverName                       []byte
	ocspStapling                     bool
	supportedCurves                  []CurveID
	supportedPoints                  []uint8
	ticketSupported                  bool
	sessionTicket                    []uint8
	supportedSignatureAlgorithms     []SignatureScheme
	supportedSignatureAlgorithmsCert []SignatureScheme
	secureRenegotiationSupported     bool
	secureRenegotiation              []byte
	extendedMasterSecret             bool
	alpnProtocols                    [][]byte
	scts                             bool
	supportedVersions                []uint16
	cookie                           []byte
	keyShares                        []keyShare
	earlyData                        bool
	pskModes                         []uint8
	pskIdentities                    []pskIdentity
	pskBinders                       [][]byte
	quicTransportParameters          []byte
	encryptedClientHello             []byte
	extensions                       []uint16
}

func (m *clientHelloMsg) marshalMsg(echInner bool) (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHelloMsg).marshalMsg called on nil"))
	}
	var exts cryptobyte.Builder
	_ = exts
	if int32(len(m.serverName)) > 0 {

		exts.AddUint16(extensionServerName)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint16LengthPrefixed()
		exts.AddUint8(0)
		exts.BeginUint16LengthPrefixed()
		exts.AddBytes([]byte(m.serverName))
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if int32(len(m.supportedPoints)) > 0 && !echInner {

		exts.AddUint16(extensionSupportedPoints)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint8LengthPrefixed()
		exts.AddBytes(m.supportedPoints)
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if m.ticketSupported && !echInner {

		exts.AddUint16(extensionSessionTicket)
		exts.BeginUint16LengthPrefixed()
		exts.AddBytes(m.sessionTicket)
		exts.EndLengthPrefixed()
	}
	if m.secureRenegotiationSupported && !echInner {

		exts.AddUint16(extensionRenegotiationInfo)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint8LengthPrefixed()
		exts.AddBytes(m.secureRenegotiation)
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if m.extendedMasterSecret && !echInner {

		exts.AddUint16(extensionExtendedMasterSecret)
		exts.AddUint16(0)
	}
	if m.scts {

		exts.AddUint16(extensionSCT)
		exts.AddUint16(0)
	}
	if m.earlyData {

		exts.AddUint16(extensionEarlyData)
		exts.AddUint16(0)
	}
	if !moxierun.BytesEqual(m.quicTransportParameters, nil) {

		exts.AddUint16(extensionQUICTransportParameters)
		exts.BeginUint16LengthPrefixed()
		exts.AddBytes(m.quicTransportParameters)
		exts.EndLengthPrefixed()
	}
	if int32(len(m.encryptedClientHello)) > 0 {
		exts.AddUint16(extensionEncryptedClientHello)
		exts.BeginUint16LengthPrefixed()
		exts.AddBytes(m.encryptedClientHello)
		exts.EndLengthPrefixed()
	}

	var echOuterExts []uint16
	_ = echOuterExts
	if m.ocspStapling {

		if echInner {
			echOuterExts = moxierun.Push(echOuterExts, extensionStatusRequest)
		} else {
			exts.AddUint16(extensionStatusRequest)
			exts.BeginUint16LengthPrefixed()
			exts.AddUint8(1)
			exts.AddUint16(0)
			exts.AddUint16(0)
			exts.EndLengthPrefixed()
		}
	}
	if int32(len(m.supportedCurves)) > 0 {

		if echInner {
			echOuterExts = moxierun.Push(echOuterExts, extensionSupportedCurves)
		} else {
			exts.AddUint16(extensionSupportedCurves)
			exts.BeginUint16LengthPrefixed()
			exts.BeginUint16LengthPrefixed()
			for _, curve := range m.supportedCurves {
				_ = curve
				exts.AddUint16(uint16(curve))
			}
			exts.EndLengthPrefixed()
			exts.EndLengthPrefixed()
		}
	}
	if int32(len(m.supportedSignatureAlgorithms)) > 0 {

		if echInner {
			echOuterExts = moxierun.Push(echOuterExts, extensionSignatureAlgorithms)
		} else {
			exts.AddUint16(extensionSignatureAlgorithms)
			exts.BeginUint16LengthPrefixed()
			exts.BeginUint16LengthPrefixed()
			for _, sigAlgo := range m.supportedSignatureAlgorithms {
				_ = sigAlgo
				exts.AddUint16(uint16(sigAlgo))
			}
			exts.EndLengthPrefixed()
			exts.EndLengthPrefixed()
		}
	}
	if int32(len(m.supportedSignatureAlgorithmsCert)) > 0 {

		if echInner {
			echOuterExts = moxierun.Push(echOuterExts, extensionSignatureAlgorithmsCert)
		} else {
			exts.AddUint16(extensionSignatureAlgorithmsCert)
			exts.BeginUint16LengthPrefixed()
			exts.BeginUint16LengthPrefixed()
			for _, sigAlgo := range m.supportedSignatureAlgorithmsCert {
				_ = sigAlgo
				exts.AddUint16(uint16(sigAlgo))
			}
			exts.EndLengthPrefixed()
			exts.EndLengthPrefixed()
		}
	}
	if int32(len(m.alpnProtocols)) > 0 {

		if echInner {
			echOuterExts = moxierun.Push(echOuterExts, extensionALPN)
		} else {
			exts.AddUint16(extensionALPN)
			exts.BeginUint16LengthPrefixed()
			exts.BeginUint16LengthPrefixed()
			for _, proto := range m.alpnProtocols {
				_ = proto
				exts.BeginUint8LengthPrefixed()
				exts.AddBytes([]byte(proto))
				exts.EndLengthPrefixed()
			}
			exts.EndLengthPrefixed()
			exts.EndLengthPrefixed()
		}
	}
	if int32(len(m.supportedVersions)) > 0 {

		if echInner {
			echOuterExts = moxierun.Push(echOuterExts, extensionSupportedVersions)
		} else {
			exts.AddUint16(extensionSupportedVersions)
			exts.BeginUint16LengthPrefixed()
			exts.BeginUint8LengthPrefixed()
			for _, vers := range m.supportedVersions {
				_ = vers
				exts.AddUint16(vers)
			}
			exts.EndLengthPrefixed()
			exts.EndLengthPrefixed()
		}
	}
	if int32(len(m.cookie)) > 0 {

		if echInner {
			echOuterExts = moxierun.Push(echOuterExts, extensionCookie)
		} else {
			exts.AddUint16(extensionCookie)
			exts.BeginUint16LengthPrefixed()
			exts.BeginUint16LengthPrefixed()
			exts.AddBytes(m.cookie)
			exts.EndLengthPrefixed()
			exts.EndLengthPrefixed()
		}
	}
	if int32(len(m.keyShares)) > 0 {

		if echInner {
			echOuterExts = moxierun.Push(echOuterExts, extensionKeyShare)
		} else {
			exts.AddUint16(extensionKeyShare)
			exts.BeginUint16LengthPrefixed()
			exts.BeginUint16LengthPrefixed()
			for _, ks := range m.keyShares {
				_ = ks
				exts.AddUint16(uint16(ks.group))
				exts.BeginUint16LengthPrefixed()
				exts.AddBytes(ks.data)
				exts.EndLengthPrefixed()
			}
			exts.EndLengthPrefixed()
			exts.EndLengthPrefixed()
		}
	}
	if int32(len(m.pskModes)) > 0 {

		if echInner {
			echOuterExts = moxierun.Push(echOuterExts, extensionPSKModes)
		} else {
			exts.AddUint16(extensionPSKModes)
			exts.BeginUint16LengthPrefixed()
			exts.BeginUint8LengthPrefixed()
			exts.AddBytes(m.pskModes)
			exts.EndLengthPrefixed()
			exts.EndLengthPrefixed()
		}
	}
	if int32(len(echOuterExts)) > 0 && echInner {
		exts.AddUint16(extensionECHOuterExtensions)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint8LengthPrefixed()
		for _, e := range echOuterExts {
			_ = e
			exts.AddUint16(e)
		}
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if int32(len(m.pskIdentities)) > 0 {

		exts.AddUint16(extensionPreSharedKey)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint16LengthPrefixed()
		for _, psk := range m.pskIdentities {
			_ = psk
			exts.BeginUint16LengthPrefixed()
			exts.AddBytes(psk.label)
			exts.EndLengthPrefixed()
			exts.AddUint32(psk.obfuscatedTicketAge)
		}
		exts.EndLengthPrefixed()
		exts.BeginUint16LengthPrefixed()
		for _, binder := range m.pskBinders {
			_ = binder
			exts.BeginUint8LengthPrefixed()
			exts.AddBytes(binder)
			exts.EndLengthPrefixed()
		}
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	extBytes, err := exts.Bytes()
	_ = extBytes
	_ = err
	if err != nil {
		return nil, err
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeClientHello)
	b.BeginUint24LengthPrefixed()
	b.AddUint16(m.vers)
	addBytesWithLength(&b, m.random, 32)
	b.BeginUint8LengthPrefixed()
	if !echInner {
		b.AddBytes(m.sessionId)
	}
	b.EndLengthPrefixed()
	b.BeginUint16LengthPrefixed()
	for _, suite := range m.cipherSuites {
		_ = suite
		b.AddUint16(suite)
	}
	b.EndLengthPrefixed()
	b.BeginUint8LengthPrefixed()
	b.AddBytes(m.compressionMethods)
	b.EndLengthPrefixed()
	if int32(len(extBytes)) > 0 {
		b.BeginUint16LengthPrefixed()
		b.AddBytes(extBytes)
		b.EndLengthPrefixed()
	}
	b.EndLengthPrefixed()
	return b.Bytes()
}

func (m *clientHelloMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHelloMsg).marshal called on nil"))
	}
	return m.marshalMsg(false)
}

func (m *clientHelloMsg) marshalWithoutBinders() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHelloMsg).marshalWithoutBinders called on nil"))
	}
	var bindersLen int32 = 2
	_ = bindersLen
	for _, binder := range m.pskBinders {
		_ = binder
		bindersLen += 1
		bindersLen += int32(len(binder))
	}
	var fullMessage []byte
	_ = fullMessage
	if !moxierun.BytesEqual(m.original, nil) {
		fullMessage = m.original
	} else {
		var err error
		_ = err
		fullMessage, err = m.marshal()
		if err != nil {
			return nil, err
		}
	}
	return []byte(moxierun.Reslice(fullMessage, int32(0), int32(int32(len(fullMessage))-bindersLen))), nil
}

func (m *clientHelloMsg) updateBinders(pskBinders [][]byte) (rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHelloMsg).updateBinders called on nil"))
	}
	if int32(len(pskBinders)) != int32(len(m.pskBinders)) {
		return errors.New(moxierun.Lit("tls: internal error: pskBinders length mismatch"))
	}
	for __moxie_i := range m.pskBinders {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if int32(len(pskBinders[i])) != int32(len(m.pskBinders[i])) {
			return errors.New(moxierun.Lit("tls: internal error: pskBinders length mismatch"))
		}
	}
	m.pskBinders = pskBinders
	return nil
}

func (m *clientHelloMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHelloMsg).unmarshal called on nil"))
	}
	*m = clientHelloMsg{original: data}
	s := cryptobyte.String(data)
	_ = s
	if !s.Skip(4) || !s.ReadUint16(&m.vers) || !s.ReadBytes(&m.random, 32) || !readUint8LengthPrefixed(&s, &m.sessionId) {

		return false
	}
	var cipherSuites cryptobyte.String
	_ = cipherSuites
	if !s.ReadUint16LengthPrefixed(&cipherSuites) {
		return false
	}
	m.cipherSuites = []uint16{}
	m.secureRenegotiationSupported = false
	var suite uint16
	_ = suite
	var extension uint16
	_ = extension
	var extData cryptobyte.String
	_ = extData
	var nameList cryptobyte.String
	_ = nameList
	var nameType uint8
	_ = nameType
	var serverName cryptobyte.String
	_ = serverName
	var statusType uint8
	_ = statusType
	var ignored cryptobyte.String
	_ = ignored
	var curves cryptobyte.String
	_ = curves
	var curve uint16
	_ = curve
	var sigAndAlgs cryptobyte.String
	_ = sigAndAlgs
	var sigAndAlg uint16
	_ = sigAndAlg
	var protoList cryptobyte.String
	_ = protoList
	var proto cryptobyte.String
	_ = proto
	var versList cryptobyte.String
	_ = versList
	var vers uint16
	_ = vers
	var clientShares cryptobyte.String
	_ = clientShares
	var ks keyShare
	_ = ks
	var identities cryptobyte.String
	_ = identities
	var psk pskIdentity
	_ = psk
	var binders cryptobyte.String
	_ = binders
	var binder []byte
	_ = binder
	for !cipherSuites.Empty() {
		if !cipherSuites.ReadUint16(&suite) {
			return false
		}
		if suite == scsvRenegotiation {
			m.secureRenegotiationSupported = true
		}
		m.cipherSuites = moxierun.Push(m.cipherSuites, suite)
	}
	if !readUint8LengthPrefixed(&s, &m.compressionMethods) {
		return false
	}
	if s.Empty() {

		return true
	}
	var extensions cryptobyte.String
	_ = extensions
	if !s.ReadUint16LengthPrefixed(&extensions) || !s.Empty() {
		return false
	}
	seenExts := map[uint16]bool{}
	_ = seenExts
	for !extensions.Empty() {
		if !extensions.ReadUint16(&extension) || !extensions.ReadUint16LengthPrefixed(&extData) {
			return false
		}
		if seenExts[extension] {
			return false
		}
		seenExts[extension] = true
		m.extensions = moxierun.Push(m.extensions, extension)
		switch extension {
		case extensionServerName:

			if !extData.ReadUint16LengthPrefixed(&nameList) || nameList.Empty() {
				return false
			}
			for !nameList.Empty() {
				if !nameList.ReadUint8(&nameType) || !nameList.ReadUint16LengthPrefixed(&serverName) || serverName.Empty() {
					return false
				}
				if nameType != 0 {
					continue
				}
				if int32(len(m.serverName)) != 0 {

					return false
				}
				m.serverName = []byte(serverName)

				if bytes.HasSuffix(m.serverName, moxierun.Lit(".")) {
					return false
				}
			}
		case extensionStatusRequest:

			if !extData.ReadUint8(&statusType) || !extData.ReadUint16LengthPrefixed(&ignored) || !extData.ReadUint16LengthPrefixed(&ignored) {
				return false
			}
			m.ocspStapling = statusType == statusTypeOCSP
		case extensionSupportedCurves:

			if !extData.ReadUint16LengthPrefixed(&curves) || curves.Empty() {
				return false
			}
			for !curves.Empty() {
				if !curves.ReadUint16(&curve) {
					return false
				}
				m.supportedCurves = moxierun.Push(m.supportedCurves, CurveID(curve))
			}
		case extensionSupportedPoints:

			if !readUint8LengthPrefixed(&extData, &m.supportedPoints) || int32(len(m.supportedPoints)) == 0 {
				return false
			}
		case extensionSessionTicket:

			m.ticketSupported = true
			extData.ReadBytes(&m.sessionTicket, int32(len(extData)))
		case extensionSignatureAlgorithms:

			if !extData.ReadUint16LengthPrefixed(&sigAndAlgs) || sigAndAlgs.Empty() {
				return false
			}
			for !sigAndAlgs.Empty() {
				if !sigAndAlgs.ReadUint16(&sigAndAlg) {
					return false
				}
				m.supportedSignatureAlgorithms = moxierun.Push(m.supportedSignatureAlgorithms, SignatureScheme(sigAndAlg))
			}
		case extensionSignatureAlgorithmsCert:

			if !extData.ReadUint16LengthPrefixed(&sigAndAlgs) || sigAndAlgs.Empty() {
				return false
			}
			for !sigAndAlgs.Empty() {
				if !sigAndAlgs.ReadUint16(&sigAndAlg) {
					return false
				}
				m.supportedSignatureAlgorithmsCert = moxierun.Push(m.supportedSignatureAlgorithmsCert, SignatureScheme(sigAndAlg))
			}
		case extensionRenegotiationInfo:

			if !readUint8LengthPrefixed(&extData, &m.secureRenegotiation) {
				return false
			}
			m.secureRenegotiationSupported = true
		case extensionExtendedMasterSecret:

			m.extendedMasterSecret = true
		case extensionALPN:

			if !extData.ReadUint16LengthPrefixed(&protoList) || protoList.Empty() {
				return false
			}
			for !protoList.Empty() {
				if !protoList.ReadUint8LengthPrefixed(&proto) || proto.Empty() {
					return false
				}
				m.alpnProtocols = moxierun.Push(m.alpnProtocols, []byte(proto))
			}
		case extensionSCT:

			m.scts = true
		case extensionSupportedVersions:

			if !extData.ReadUint8LengthPrefixed(&versList) || versList.Empty() {
				return false
			}
			for !versList.Empty() {
				if !versList.ReadUint16(&vers) {
					return false
				}
				m.supportedVersions = moxierun.Push(m.supportedVersions, vers)
			}
		case extensionCookie:

			if !readUint16LengthPrefixed(&extData, &m.cookie) || int32(len(m.cookie)) == 0 {
				return false
			}
		case extensionKeyShare:

			if !extData.ReadUint16LengthPrefixed(&clientShares) {
				return false
			}
			for !clientShares.Empty() {
				if !clientShares.ReadUint16((*uint16)(&ks.group)) || !readUint16LengthPrefixed(&clientShares, &ks.data) || int32(len(ks.data)) == 0 {
					return false
				}
				m.keyShares = moxierun.Push(m.keyShares, ks)
			}
		case extensionEarlyData:

			m.earlyData = true
		case extensionPSKModes:

			if !readUint8LengthPrefixed(&extData, &m.pskModes) {
				return false
			}
		case extensionQUICTransportParameters:
			m.quicTransportParameters = make([]byte, int32(len(extData)))
			if !extData.CopyBytes(m.quicTransportParameters) {
				return false
			}
		case extensionPreSharedKey:

			if !extensions.Empty() {
				return false
			}
			if !extData.ReadUint16LengthPrefixed(&identities) || identities.Empty() {
				return false
			}
			for !identities.Empty() {
				if !readUint16LengthPrefixed(&identities, &psk.label) || !identities.ReadUint32(&psk.obfuscatedTicketAge) || int32(len(psk.label)) == 0 {
					return false
				}
				m.pskIdentities = moxierun.Push(m.pskIdentities, psk)
			}
			if !extData.ReadUint16LengthPrefixed(&binders) || binders.Empty() {
				return false
			}
			for !binders.Empty() {
				if !readUint8LengthPrefixed(&binders, &binder) || int32(len(binder)) == 0 {
					return false
				}
				m.pskBinders = moxierun.Push(m.pskBinders, binder)
			}
		case extensionEncryptedClientHello:
			if !extData.ReadBytes(&m.encryptedClientHello, int32(len(extData))) {
				return false
			}
		default:

			continue
		}
		if !extData.Empty() {
			return false
		}
	}
	return true
}

func (m *clientHelloMsg) originalBytes() (rb []byte) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHelloMsg).originalBytes called on nil"))
	}
	return []byte(m.original)
}

func (m *clientHelloMsg) clone() (rclientHelloMsg *clientHelloMsg) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientHelloMsg).clone called on nil"))
	}
	return &clientHelloMsg{original: slices.Clone(m.original), vers: m.vers, random: slices.Clone(m.random), sessionId: slices.Clone(m.sessionId), cipherSuites: slices.Clone(m.cipherSuites), compressionMethods: slices.Clone(m.compressionMethods), serverName: m.serverName, ocspStapling: m.ocspStapling, supportedCurves: slices.Clone(m.supportedCurves), supportedPoints: slices.Clone(m.supportedPoints), ticketSupported: m.ticketSupported, sessionTicket: slices.Clone(m.sessionTicket), supportedSignatureAlgorithms: slices.Clone(m.supportedSignatureAlgorithms), supportedSignatureAlgorithmsCert: slices.Clone(m.supportedSignatureAlgorithmsCert), secureRenegotiationSupported: m.secureRenegotiationSupported, secureRenegotiation: slices.Clone(m.secureRenegotiation), extendedMasterSecret: m.extendedMasterSecret, alpnProtocols: slices.Clone(m.alpnProtocols), scts: m.scts, supportedVersions: slices.Clone(m.supportedVersions), cookie: slices.Clone(m.cookie), keyShares: slices.Clone(m.keyShares), earlyData: m.earlyData, pskModes: slices.Clone(m.pskModes), pskIdentities: slices.Clone(m.pskIdentities), pskBinders: slices.Clone(m.pskBinders), quicTransportParameters: slices.Clone(m.quicTransportParameters), encryptedClientHello: slices.Clone(m.encryptedClientHello)}
}

type serverHelloMsg struct {
	original                     []byte
	vers                         uint16
	random                       []byte
	sessionId                    []byte
	cipherSuite                  uint16
	compressionMethod            uint8
	ocspStapling                 bool
	ticketSupported              bool
	secureRenegotiationSupported bool
	secureRenegotiation          []byte
	extendedMasterSecret         bool
	alpnProtocol                 []byte
	scts                         [][]byte
	supportedVersion             uint16
	serverShare                  keyShare
	selectedIdentityPresent      bool
	selectedIdentity             uint16
	supportedPoints              []uint8
	encryptedClientHello         []byte
	serverNameAck                bool
	cookie                       []byte
	selectedGroup                CurveID
}

func (m *serverHelloMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHelloMsg).marshal called on nil"))
	}
	var exts cryptobyte.Builder
	_ = exts
	if m.ocspStapling {
		exts.AddUint16(extensionStatusRequest)
		exts.AddUint16(0)
	}
	if m.ticketSupported {
		exts.AddUint16(extensionSessionTicket)
		exts.AddUint16(0)
	}
	if m.secureRenegotiationSupported {
		exts.AddUint16(extensionRenegotiationInfo)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint8LengthPrefixed()
		exts.AddBytes(m.secureRenegotiation)
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if m.extendedMasterSecret {
		exts.AddUint16(extensionExtendedMasterSecret)
		exts.AddUint16(0)
	}
	if int32(len(m.alpnProtocol)) > 0 {
		exts.AddUint16(extensionALPN)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint8LengthPrefixed()
		exts.AddBytes([]byte(m.alpnProtocol))
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if int32(len(m.scts)) > 0 {
		exts.AddUint16(extensionSCT)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint16LengthPrefixed()
		for _, sct := range m.scts {
			_ = sct
			exts.BeginUint16LengthPrefixed()
			exts.AddBytes(sct)
			exts.EndLengthPrefixed()
		}
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if m.supportedVersion != 0 {
		exts.AddUint16(extensionSupportedVersions)
		exts.BeginUint16LengthPrefixed()
		exts.AddUint16(m.supportedVersion)
		exts.EndLengthPrefixed()
	}
	if m.serverShare.group != 0 {
		exts.AddUint16(extensionKeyShare)
		exts.BeginUint16LengthPrefixed()
		exts.AddUint16(uint16(m.serverShare.group))
		exts.BeginUint16LengthPrefixed()
		exts.AddBytes(m.serverShare.data)
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if m.selectedIdentityPresent {
		exts.AddUint16(extensionPreSharedKey)
		exts.BeginUint16LengthPrefixed()
		exts.AddUint16(m.selectedIdentity)
		exts.EndLengthPrefixed()
	}
	if int32(len(m.cookie)) > 0 {
		exts.AddUint16(extensionCookie)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint16LengthPrefixed()
		exts.AddBytes(m.cookie)
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if m.selectedGroup != 0 {
		exts.AddUint16(extensionKeyShare)
		exts.BeginUint16LengthPrefixed()
		exts.AddUint16(uint16(m.selectedGroup))
		exts.EndLengthPrefixed()
	}
	if int32(len(m.supportedPoints)) > 0 {
		exts.AddUint16(extensionSupportedPoints)
		exts.BeginUint16LengthPrefixed()
		exts.BeginUint8LengthPrefixed()
		exts.AddBytes(m.supportedPoints)
		exts.EndLengthPrefixed()
		exts.EndLengthPrefixed()
	}
	if int32(len(m.encryptedClientHello)) > 0 {
		exts.AddUint16(extensionEncryptedClientHello)
		exts.BeginUint16LengthPrefixed()
		exts.AddBytes(m.encryptedClientHello)
		exts.EndLengthPrefixed()
	}
	if m.serverNameAck {
		exts.AddUint16(extensionServerName)
		exts.AddUint16(0)
	}
	extBytes, err := exts.Bytes()
	_ = extBytes
	_ = err
	if err != nil {
		return nil, err
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeServerHello)
	b.BeginUint24LengthPrefixed()
	b.AddUint16(m.vers)
	addBytesWithLength(&b, m.random, 32)
	b.BeginUint8LengthPrefixed()
	b.AddBytes(m.sessionId)
	b.EndLengthPrefixed()
	b.AddUint16(m.cipherSuite)
	b.AddUint8(m.compressionMethod)
	if int32(len(extBytes)) > 0 {
		b.BeginUint16LengthPrefixed()
		b.AddBytes(extBytes)
		b.EndLengthPrefixed()
	}
	b.EndLengthPrefixed()
	return b.Bytes()
}

func (m *serverHelloMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHelloMsg).unmarshal called on nil"))
	}
	*m = serverHelloMsg{original: data}
	s := cryptobyte.String(data)
	_ = s
	if !s.Skip(4) || !s.ReadUint16(&m.vers) || !s.ReadBytes(&m.random, 32) || !readUint8LengthPrefixed(&s, &m.sessionId) || !s.ReadUint16(&m.cipherSuite) || !s.ReadUint8(&m.compressionMethod) {

		return false
	}
	if s.Empty() {

		return true
	}
	var extensions cryptobyte.String
	_ = extensions
	if !s.ReadUint16LengthPrefixed(&extensions) || !s.Empty() {
		return false
	}
	seenExts := map[uint16]bool{}
	_ = seenExts
	var extension uint16
	_ = extension
	var extData cryptobyte.String
	_ = extData
	var protoList cryptobyte.String
	_ = protoList
	var proto cryptobyte.String
	_ = proto
	var sctList cryptobyte.String
	_ = sctList
	var sct []byte
	_ = sct
	for !extensions.Empty() {
		if !extensions.ReadUint16(&extension) || !extensions.ReadUint16LengthPrefixed(&extData) {
			return false
		}
		if seenExts[extension] {
			return false
		}
		seenExts[extension] = true
		switch extension {
		case extensionStatusRequest:
			m.ocspStapling = true
		case extensionSessionTicket:
			m.ticketSupported = true
		case extensionRenegotiationInfo:
			if !readUint8LengthPrefixed(&extData, &m.secureRenegotiation) {
				return false
			}
			m.secureRenegotiationSupported = true
		case extensionExtendedMasterSecret:
			m.extendedMasterSecret = true
		case extensionALPN:
			if !extData.ReadUint16LengthPrefixed(&protoList) || protoList.Empty() {
				return false
			}
			if !protoList.ReadUint8LengthPrefixed(&proto) || proto.Empty() || !protoList.Empty() {
				return false
			}
			m.alpnProtocol = []byte(proto)
		case extensionSCT:
			if !extData.ReadUint16LengthPrefixed(&sctList) || sctList.Empty() {
				return false
			}
			for !sctList.Empty() {
				if !readUint16LengthPrefixed(&sctList, &sct) || int32(len(sct)) == 0 {
					return false
				}
				m.scts = moxierun.Push(m.scts, sct)
			}
		case extensionSupportedVersions:
			if !extData.ReadUint16(&m.supportedVersion) {
				return false
			}
		case extensionCookie:
			if !readUint16LengthPrefixed(&extData, &m.cookie) || int32(len(m.cookie)) == 0 {
				return false
			}
		case extensionKeyShare:

			if int32(len(extData)) == 2 {
				if !extData.ReadUint16((*uint16)(&m.selectedGroup)) {
					return false
				}
			} else {
				if !extData.ReadUint16((*uint16)(&m.serverShare.group)) || !readUint16LengthPrefixed(&extData, &m.serverShare.data) {
					return false
				}
			}
		case extensionPreSharedKey:
			m.selectedIdentityPresent = true
			if !extData.ReadUint16(&m.selectedIdentity) {
				return false
			}
		case extensionSupportedPoints:

			if !readUint8LengthPrefixed(&extData, &m.supportedPoints) || int32(len(m.supportedPoints)) == 0 {
				return false
			}
		case extensionEncryptedClientHello:
			m.encryptedClientHello = make([]byte, int32(len(extData)))
			if !extData.CopyBytes(m.encryptedClientHello) {
				return false
			}
		case extensionServerName:
			if int32(len(extData)) != 0 {
				return false
			}
			m.serverNameAck = true
		default:

			continue
		}
		if !extData.Empty() {
			return false
		}
	}
	return true
}

func (m *serverHelloMsg) originalBytes() (rb []byte) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverHelloMsg).originalBytes called on nil"))
	}
	return []byte(m.original)
}

type encryptedExtensionsMsg struct {
	alpnProtocol            []byte
	quicTransportParameters []byte
	earlyData               bool
	echRetryConfigs         []byte
	serverNameAck           bool
}

func (m *encryptedExtensionsMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*encryptedExtensionsMsg).marshal called on nil"))
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeEncryptedExtensions)
	b.BeginUint24LengthPrefixed()
	b.BeginUint16LengthPrefixed()
	if int32(len(m.alpnProtocol)) > 0 {
		b.AddUint16(extensionALPN)
		b.BeginUint16LengthPrefixed()
		b.BeginUint16LengthPrefixed()
		b.BeginUint8LengthPrefixed()
		b.AddBytes([]byte(m.alpnProtocol))
		b.EndLengthPrefixed()
		b.EndLengthPrefixed()
		b.EndLengthPrefixed()
	}
	if !moxierun.BytesEqual(m.quicTransportParameters, nil) {

		b.AddUint16(extensionQUICTransportParameters)
		b.BeginUint16LengthPrefixed()
		b.AddBytes(m.quicTransportParameters)
		b.EndLengthPrefixed()
	}
	if m.earlyData {

		b.AddUint16(extensionEarlyData)
		b.AddUint16(0)
	}
	if int32(len(m.echRetryConfigs)) > 0 {
		b.AddUint16(extensionEncryptedClientHello)
		b.BeginUint16LengthPrefixed()
		b.AddBytes(m.echRetryConfigs)
		b.EndLengthPrefixed()
	}
	if m.serverNameAck {
		b.AddUint16(extensionServerName)
		b.AddUint16(0)
	}
	b.EndLengthPrefixed()
	b.EndLengthPrefixed()
	return b.Bytes()
}

func (m *encryptedExtensionsMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*encryptedExtensionsMsg).unmarshal called on nil"))
	}
	*m = encryptedExtensionsMsg{}
	s := cryptobyte.String(data)
	_ = s
	var extensions cryptobyte.String
	_ = extensions
	if !s.Skip(4) || !s.ReadUint16LengthPrefixed(&extensions) || !s.Empty() {

		return false
	}
	seenExts := map[uint16]bool{}
	_ = seenExts
	var extension uint16
	_ = extension
	var extData cryptobyte.String
	_ = extData
	var protoList cryptobyte.String
	_ = protoList
	var proto cryptobyte.String
	_ = proto
	for !extensions.Empty() {
		if !extensions.ReadUint16(&extension) || !extensions.ReadUint16LengthPrefixed(&extData) {
			return false
		}
		if seenExts[extension] {
			return false
		}
		seenExts[extension] = true
		switch extension {
		case extensionALPN:
			if !extData.ReadUint16LengthPrefixed(&protoList) || protoList.Empty() {
				return false
			}
			if !protoList.ReadUint8LengthPrefixed(&proto) || proto.Empty() || !protoList.Empty() {
				return false
			}
			m.alpnProtocol = []byte(proto)
		case extensionQUICTransportParameters:
			m.quicTransportParameters = make([]byte, int32(len(extData)))
			if !extData.CopyBytes(m.quicTransportParameters) {
				return false
			}
		case extensionEarlyData:

			m.earlyData = true
		case extensionEncryptedClientHello:
			m.echRetryConfigs = make([]byte, int32(len(extData)))
			if !extData.CopyBytes(m.echRetryConfigs) {
				return false
			}
		case extensionServerName:
			if int32(len(extData)) != 0 {
				return false
			}
			m.serverNameAck = true
		default:

			continue
		}
		if !extData.Empty() {
			return false
		}
	}
	return true
}

type endOfEarlyDataMsg struct {
}

func (m endOfEarlyDataMsg) marshal() (rb []byte, rerr error) {
	x := make([]byte, 4)
	_ = x
	x[0] = typeEndOfEarlyData
	return []byte(x), nil
}

func (m endOfEarlyDataMsg) unmarshal(data []byte) (rok bool) {
	return int32(len(data)) == 4
}

type keyUpdateMsg struct {
	updateRequested bool
}

func (m *keyUpdateMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*keyUpdateMsg).marshal called on nil"))
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeKeyUpdate)
	b.BeginUint24LengthPrefixed()
	if m.updateRequested {
		b.AddUint8(1)
	} else {
		b.AddUint8(0)
	}
	b.EndLengthPrefixed()
	return b.Bytes()
}

func (m *keyUpdateMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*keyUpdateMsg).unmarshal called on nil"))
	}
	s := cryptobyte.String(data)
	_ = s
	var updateRequested uint8
	_ = updateRequested
	if !s.Skip(4) || !s.ReadUint8(&updateRequested) || !s.Empty() {

		return false
	}
	switch updateRequested {
	case 0:
		m.updateRequested = false
	case 1:
		m.updateRequested = true
	default:
		return false
	}
	return true
}

type newSessionTicketMsgTLS13 struct {
	lifetime     uint32
	ageAdd       uint32
	nonce        []byte
	label        []byte
	maxEarlyData uint32
}

func (m *newSessionTicketMsgTLS13) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*newSessionTicketMsgTLS13).marshal called on nil"))
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeNewSessionTicket)
	b.BeginUint24LengthPrefixed()
	b.AddUint32(m.lifetime)
	b.AddUint32(m.ageAdd)
	b.BeginUint8LengthPrefixed()
	b.AddBytes(m.nonce)
	b.EndLengthPrefixed()
	b.BeginUint16LengthPrefixed()
	b.AddBytes(m.label)
	b.EndLengthPrefixed()
	b.BeginUint16LengthPrefixed()
	if m.maxEarlyData > 0 {
		b.AddUint16(extensionEarlyData)
		b.BeginUint16LengthPrefixed()
		b.AddUint32(m.maxEarlyData)
		b.EndLengthPrefixed()
	}
	b.EndLengthPrefixed()
	b.EndLengthPrefixed()
	return b.Bytes()
}

func (m *newSessionTicketMsgTLS13) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*newSessionTicketMsgTLS13).unmarshal called on nil"))
	}
	*m = newSessionTicketMsgTLS13{}
	s := cryptobyte.String(data)
	_ = s
	var extensions cryptobyte.String
	_ = extensions
	if !s.Skip(4) || !s.ReadUint32(&m.lifetime) || !s.ReadUint32(&m.ageAdd) || !readUint8LengthPrefixed(&s, &m.nonce) || !readUint16LengthPrefixed(&s, &m.label) || !s.ReadUint16LengthPrefixed(&extensions) || !s.Empty() {

		return false
	}
	var extension uint16
	_ = extension
	var extData cryptobyte.String
	_ = extData
	for !extensions.Empty() {
		if !extensions.ReadUint16(&extension) || !extensions.ReadUint16LengthPrefixed(&extData) {
			return false
		}
		switch extension {
		case extensionEarlyData:
			if !extData.ReadUint32(&m.maxEarlyData) {
				return false
			}
		default:

			continue
		}
		if !extData.Empty() {
			return false
		}
	}
	return true
}

type certificateRequestMsgTLS13 struct {
	ocspStapling                     bool
	scts                             bool
	supportedSignatureAlgorithms     []SignatureScheme
	supportedSignatureAlgorithmsCert []SignatureScheme
	certificateAuthorities           [][]byte
}

func (m *certificateRequestMsgTLS13) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateRequestMsgTLS13).marshal called on nil"))
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeCertificateRequest)
	b.BeginUint24LengthPrefixed()

	b.AddUint8(0)
	b.BeginUint16LengthPrefixed()
	if m.ocspStapling {
		b.AddUint16(extensionStatusRequest)
		b.AddUint16(0)
	}
	if m.scts {

		b.AddUint16(extensionSCT)
		b.AddUint16(0)
	}
	if int32(len(m.supportedSignatureAlgorithms)) > 0 {
		b.AddUint16(extensionSignatureAlgorithms)
		b.BeginUint16LengthPrefixed()
		b.BeginUint16LengthPrefixed()
		for _, sigAlgo := range m.supportedSignatureAlgorithms {
			_ = sigAlgo
			b.AddUint16(uint16(sigAlgo))
		}
		b.EndLengthPrefixed()
		b.EndLengthPrefixed()
	}
	if int32(len(m.supportedSignatureAlgorithmsCert)) > 0 {
		b.AddUint16(extensionSignatureAlgorithmsCert)
		b.BeginUint16LengthPrefixed()
		b.BeginUint16LengthPrefixed()
		for _, sigAlgo := range m.supportedSignatureAlgorithmsCert {
			_ = sigAlgo
			b.AddUint16(uint16(sigAlgo))
		}
		b.EndLengthPrefixed()
		b.EndLengthPrefixed()
	}
	if int32(len(m.certificateAuthorities)) > 0 {
		b.AddUint16(extensionCertificateAuthorities)
		b.BeginUint16LengthPrefixed()
		b.BeginUint16LengthPrefixed()
		for _, ca := range m.certificateAuthorities {
			_ = ca
			b.BeginUint16LengthPrefixed()
			b.AddBytes(ca)
			b.EndLengthPrefixed()
		}
		b.EndLengthPrefixed()
		b.EndLengthPrefixed()
	}
	b.EndLengthPrefixed()
	b.EndLengthPrefixed()
	return b.Bytes()
}

func (m *certificateRequestMsgTLS13) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateRequestMsgTLS13).unmarshal called on nil"))
	}
	*m = certificateRequestMsgTLS13{}
	s := cryptobyte.String(data)
	_ = s
	var ctxBlob, extensions cryptobyte.String
	_ = ctxBlob
	_ = extensions
	if !s.Skip(4) || !s.ReadUint8LengthPrefixed(&ctxBlob) || !ctxBlob.Empty() || !s.ReadUint16LengthPrefixed(&extensions) || !s.Empty() {

		return false
	}
	var extension uint16
	_ = extension
	var extData cryptobyte.String
	_ = extData
	var sigAndAlgs cryptobyte.String
	_ = sigAndAlgs
	var sigAndAlg uint16
	_ = sigAndAlg
	var auths cryptobyte.String
	_ = auths
	var ca []byte
	_ = ca
	for !extensions.Empty() {
		if !extensions.ReadUint16(&extension) || !extensions.ReadUint16LengthPrefixed(&extData) {
			return false
		}
		switch extension {
		case extensionStatusRequest:
			m.ocspStapling = true
		case extensionSCT:
			m.scts = true
		case extensionSignatureAlgorithms:
			if !extData.ReadUint16LengthPrefixed(&sigAndAlgs) || sigAndAlgs.Empty() {
				return false
			}
			for !sigAndAlgs.Empty() {
				if !sigAndAlgs.ReadUint16(&sigAndAlg) {
					return false
				}
				m.supportedSignatureAlgorithms = moxierun.Push(m.supportedSignatureAlgorithms, SignatureScheme(sigAndAlg))
			}
		case extensionSignatureAlgorithmsCert:
			if !extData.ReadUint16LengthPrefixed(&sigAndAlgs) || sigAndAlgs.Empty() {
				return false
			}
			for !sigAndAlgs.Empty() {
				if !sigAndAlgs.ReadUint16(&sigAndAlg) {
					return false
				}
				m.supportedSignatureAlgorithmsCert = moxierun.Push(m.supportedSignatureAlgorithmsCert, SignatureScheme(sigAndAlg))
			}
		case extensionCertificateAuthorities:
			if !extData.ReadUint16LengthPrefixed(&auths) || auths.Empty() {
				return false
			}
			for !auths.Empty() {
				if !readUint16LengthPrefixed(&auths, &ca) || int32(len(ca)) == 0 {
					return false
				}
				m.certificateAuthorities = moxierun.Push(m.certificateAuthorities, ca)
			}
		default:

			continue
		}
		if !extData.Empty() {
			return false
		}
	}
	return true
}

type certificateMsg struct {
	certificates [][]byte
}

func (m *certificateMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateMsg).marshal called on nil"))
	}
	var i int32
	_ = i
	for _, slice := range m.certificates {
		_ = slice
		i += int32(len(slice))
	}
	var length int32 = 3 + 3*int32(len(m.certificates)) + i
	_ = length
	x := make([]byte, 4+length)
	_ = x
	x[0] = typeCertificate
	x[1] = uint8(length >> 16)
	x[2] = uint8(length >> 8)
	x[3] = uint8(length)
	var certificateOctets int32 = length - 3
	_ = certificateOctets
	x[4] = uint8(certificateOctets >> 16)
	x[5] = uint8(certificateOctets >> 8)
	x[6] = uint8(certificateOctets)

	off := int32(7)
	_ = off
	for _, slice := range m.certificates {
		_ = slice
		x[off+0] = uint8(int32(len(slice)) >> 16)
		x[off+1] = uint8(int32(len(slice)) >> 8)
		x[off+2] = uint8(int32(len(slice)))
		for j := int32(0); j < int32(int32(len(slice))); j++ {
			x[off+3+j] = slice[j]
		}
		off += 3 + int32(int32(len(slice)))
	}
	return []byte(x), nil
}

func (m *certificateMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateMsg).unmarshal called on nil"))
	}
	if int32(len(data)) < 7 {
		return false
	}
	certsLen := uint32(data[4])<<16 | uint32(data[5])<<8 | uint32(data[6])
	_ = certsLen
	if uint32(int32(len(data))) != certsLen+7 {
		return false
	}
	var numCerts int32 = 0
	_ = numCerts
	d := data
	_ = d
	off := int32(7)
	_ = off
	var certLen uint32
	_ = certLen
	for certsLen > 0 {
		if int32(int32(len(d)))-off < 4 {
			return false
		}
		certLen = uint32(d[off+0])<<16 | uint32(d[off+1])<<8 | uint32(d[off+2])
		if uint32(int32(int32(len(d)))-off) < 3+certLen {
			return false
		}
		off += 3 + int32(certLen)
		certsLen -= 3 + certLen
		numCerts++
	}
	m.certificates = make([][]byte, numCerts)
	off = 7
	for i := int32(0); i < numCerts; i++ {
		certLen = uint32(d[off+0])<<16 | uint32(d[off+1])<<8 | uint32(d[off+2])
		m.certificates[i] = moxierun.Reslice(d, int32(off+3), int32(off+3+int32(certLen)))
		off += 3 + int32(certLen)
	}
	return true
}

type certificateMsgTLS13 struct {
	certificate  Certificate
	ocspStapling bool
	scts         bool
}

func (m *certificateMsgTLS13) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateMsgTLS13).marshal called on nil"))
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeCertificate)
	b.BeginUint24LengthPrefixed()
	b.AddUint8(0)
	certificate := m.certificate
	_ = certificate
	if !m.ocspStapling {
		certificate.OCSPStaple = nil
	}
	if !m.scts {
		certificate.SignedCertificateTimestamps = nil
	}
	marshalCertificate(&b, certificate)
	b.EndLengthPrefixed()
	return b.Bytes()
}

func marshalCertificate(b *cryptobyte.Builder, certificate Certificate) {
	b.BeginUint24LengthPrefixed()
	for __moxie_i, cert := range certificate.Certificate {
		_ = __moxie_i
		_ = cert
		var i int32 = int32(__moxie_i)
		_ = i
		b.BeginUint24LengthPrefixed()
		b.AddBytes(cert)
		b.EndLengthPrefixed()
		b.BeginUint16LengthPrefixed()
		if i == 0 {

			if !moxierun.BytesEqual(certificate.OCSPStaple, nil) {
				b.AddUint16(extensionStatusRequest)
				b.BeginUint16LengthPrefixed()
				b.AddUint8(statusTypeOCSP)
				b.BeginUint24LengthPrefixed()
				b.AddBytes(certificate.OCSPStaple)
				b.EndLengthPrefixed()
				b.EndLengthPrefixed()
			}
			if certificate.SignedCertificateTimestamps != nil {
				b.AddUint16(extensionSCT)
				b.BeginUint16LengthPrefixed()
				b.BeginUint16LengthPrefixed()
				for _, sct := range certificate.SignedCertificateTimestamps {
					_ = sct
					b.BeginUint16LengthPrefixed()
					b.AddBytes(sct)
					b.EndLengthPrefixed()
				}
				b.EndLengthPrefixed()
				b.EndLengthPrefixed()
			}
		}
		b.EndLengthPrefixed()
	}
	b.EndLengthPrefixed()
}

func (m *certificateMsgTLS13) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateMsgTLS13).unmarshal called on nil"))
	}
	*m = certificateMsgTLS13{}
	s := cryptobyte.String(data)
	_ = s
	var ctxBlob cryptobyte.String
	_ = ctxBlob
	if !s.Skip(4) || !s.ReadUint8LengthPrefixed(&ctxBlob) || !ctxBlob.Empty() || !unmarshalCertificate(&s, &m.certificate) || !s.Empty() {

		return false
	}
	m.scts = m.certificate.SignedCertificateTimestamps != nil
	m.ocspStapling = !moxierun.BytesEqual(m.certificate.OCSPStaple, nil)
	return true
}

func unmarshalCertificate(s *cryptobyte.String, certificate *Certificate) (rok bool) {
	var certList cryptobyte.String
	_ = certList
	if !s.ReadUint24LengthPrefixed(&certList) {
		return false
	}
	for !certList.Empty() {
		var cert []byte
		_ = cert
		var extensions cryptobyte.String
		_ = extensions
		if !readUint24LengthPrefixed(&certList, &cert) || !certList.ReadUint16LengthPrefixed(&extensions) {
			return false
		}
		certificate.Certificate = moxierun.Push(certificate.Certificate, cert)
		for !extensions.Empty() {
			var extension uint16
			_ = extension
			var extData cryptobyte.String
			_ = extData
			if !extensions.ReadUint16(&extension) || !extensions.ReadUint16LengthPrefixed(&extData) {
				return false
			}
			if int32(len(certificate.Certificate)) > 1 {

				continue
			}
			switch extension {
			case extensionStatusRequest:
				var statusType uint8
				if !extData.ReadUint8(&statusType) || statusType != statusTypeOCSP || !readUint24LengthPrefixed(&extData, &certificate.OCSPStaple) || int32(len(certificate.OCSPStaple)) == 0 {
					return false
				}
			case extensionSCT:
				var sctList cryptobyte.String
				if !extData.ReadUint16LengthPrefixed(&sctList) || sctList.Empty() {
					return false
				}
				for !sctList.Empty() {
					var sct []byte
					_ = sct
					if !readUint16LengthPrefixed(&sctList, &sct) || int32(len(sct)) == 0 {
						return false
					}
					certificate.SignedCertificateTimestamps = moxierun.Push(certificate.SignedCertificateTimestamps, sct)
				}
			default:

				continue
			}
			if !extData.Empty() {
				return false
			}
		}
	}
	return true
}

type serverKeyExchangeMsg struct {
	key []byte
}

func (m *serverKeyExchangeMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverKeyExchangeMsg).marshal called on nil"))
	}
	var length int32 = int32(len(m.key))
	_ = length
	x := make([]byte, length+4)
	_ = x
	x[0] = typeServerKeyExchange
	x[1] = uint8(length >> 16)
	x[2] = uint8(length >> 8)
	x[3] = uint8(length)
	mxutil.CopyAt(x, 4, m.key)
	return []byte(x), nil
}

func (m *serverKeyExchangeMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*serverKeyExchangeMsg).unmarshal called on nil"))
	}
	if int32(len(data)) < 4 {
		return false
	}
	m.key = moxierun.Reslice(data, int32(4), int32(len(data)))
	return true
}

type certificateStatusMsg struct {
	response []byte
}

func (m *certificateStatusMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateStatusMsg).marshal called on nil"))
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeCertificateStatus)
	b.BeginUint24LengthPrefixed()
	b.AddUint8(statusTypeOCSP)
	b.BeginUint24LengthPrefixed()
	b.AddBytes(m.response)
	b.EndLengthPrefixed()
	b.EndLengthPrefixed()
	return b.Bytes()
}

func (m *certificateStatusMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateStatusMsg).unmarshal called on nil"))
	}
	s := cryptobyte.String(data)
	_ = s
	var statusType uint8
	_ = statusType
	if !s.Skip(4) || !s.ReadUint8(&statusType) || statusType != statusTypeOCSP || !readUint24LengthPrefixed(&s, &m.response) || int32(len(m.response)) == 0 || !s.Empty() {

		return false
	}
	return true
}

type serverHelloDoneMsg struct {
}

func (m serverHelloDoneMsg) marshal() (rb []byte, rerr error) {
	x := make([]byte, 4)
	_ = x
	x[0] = typeServerHelloDone
	return []byte(x), nil
}

func (m serverHelloDoneMsg) unmarshal(data []byte) (rok bool) {
	return int32(len(data)) == 4
}

type clientKeyExchangeMsg struct {
	ciphertext []byte
}

func (m *clientKeyExchangeMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientKeyExchangeMsg).marshal called on nil"))
	}
	var length int32 = int32(len(m.ciphertext))
	_ = length
	x := make([]byte, length+4)
	_ = x
	x[0] = typeClientKeyExchange
	x[1] = uint8(length >> 16)
	x[2] = uint8(length >> 8)
	x[3] = uint8(length)
	mxutil.CopyAt(x, 4, m.ciphertext)
	return []byte(x), nil
}

func (m *clientKeyExchangeMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*clientKeyExchangeMsg).unmarshal called on nil"))
	}
	if int32(len(data)) < 4 {
		return false
	}
	l := int32(data[1])<<16 | int32(data[2])<<8 | int32(data[3])
	_ = l
	if l != int32(len(data))-4 {
		return false
	}
	m.ciphertext = moxierun.Reslice(data, int32(4), int32(len(data)))
	return true
}

type finishedMsg struct {
	verifyData []byte
}

func (m *finishedMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*finishedMsg).marshal called on nil"))
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeFinished)
	b.BeginUint24LengthPrefixed()
	b.AddBytes(m.verifyData)
	b.EndLengthPrefixed()
	return b.Bytes()
}

func (m *finishedMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*finishedMsg).unmarshal called on nil"))
	}
	s := cryptobyte.String(data)
	_ = s
	return s.Skip(1) && readUint24LengthPrefixed(&s, &m.verifyData) && s.Empty()
}

type certificateRequestMsg struct {
	hasSignatureAlgorithm        bool
	certificateTypes             []byte
	supportedSignatureAlgorithms []SignatureScheme
	certificateAuthorities       [][]byte
}

func (m *certificateRequestMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateRequestMsg).marshal called on nil"))
	}
	var length int32 = 1 + int32(len(m.certificateTypes)) + 2
	_ = length
	var casLength int32 = 0
	_ = casLength
	for _, ca := range m.certificateAuthorities {
		_ = ca
		casLength += 2 + int32(len(ca))
	}
	length += casLength
	if m.hasSignatureAlgorithm {
		length += 2 + 2*int32(len(m.supportedSignatureAlgorithms))
	}
	x := make([]byte, 4+length)
	_ = x
	x[0] = typeCertificateRequest
	x[1] = uint8(length >> 16)
	x[2] = uint8(length >> 8)
	x[3] = uint8(length)
	x[4] = uint8(int32(len(m.certificateTypes)))

	off := int32(5)
	_ = off
	for j := int32(0); j < int32(int32(len(m.certificateTypes))); j++ {
		x[off+j] = m.certificateTypes[j]
	}
	off += int32(int32(len(m.certificateTypes)))
	if m.hasSignatureAlgorithm {
		var n int32 = int32(len(m.supportedSignatureAlgorithms)) * 2
		_ = n
		x[off+0] = uint8(n >> 8)
		x[off+1] = uint8(n)
		off += 2
		for _, sigAlgo := range m.supportedSignatureAlgorithms {
			_ = sigAlgo
			x[off+0] = uint8(sigAlgo >> 8)
			x[off+1] = uint8(sigAlgo)
			off += 2
		}
	}
	x[off+0] = uint8(casLength >> 8)
	x[off+1] = uint8(casLength)
	off += 2
	for _, ca := range m.certificateAuthorities {
		_ = ca
		x[off+0] = uint8(int32(len(ca)) >> 8)
		x[off+1] = uint8(int32(len(ca)))
		off += 2
		for j := int32(0); j < int32(int32(len(ca))); j++ {
			x[off+j] = ca[j]
		}
		off += int32(int32(len(ca)))
	}
	return []byte(x), nil
}

func (m *certificateRequestMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateRequestMsg).unmarshal called on nil"))
	}
	if int32(len(data)) < 5 {
		return false
	}
	length := uint32(data[1])<<16 | uint32(data[2])<<8 | uint32(data[3])
	_ = length
	if uint32(int32(len(data)))-4 != length {
		return false
	}

	numCertTypes := int32(data[4])
	_ = numCertTypes
	off := int32(5)
	_ = off
	if numCertTypes == 0 || int32(int32(len(data)))-off <= numCertTypes {
		return false
	}
	m.certificateTypes = make([]byte, numCertTypes)
	for j := int32(0); j < numCertTypes; j++ {
		m.certificateTypes[j] = data[off+j]
	}
	off += numCertTypes
	if m.hasSignatureAlgorithm {
		if int32(int32(len(data)))-off < 2 {
			return false
		}
		sigAndHashLen := uint16(data[off])<<8 | uint16(data[off+1])
		_ = sigAndHashLen
		off += 2
		if sigAndHashLen&1 != 0 || sigAndHashLen == 0 {
			return false
		}
		if int32(int32(len(data)))-off < int32(sigAndHashLen) {
			return false
		}
		numSigAlgos := sigAndHashLen / 2
		_ = numSigAlgos
		m.supportedSignatureAlgorithms = make([]SignatureScheme, numSigAlgos)
		for __moxie_i := range m.supportedSignatureAlgorithms {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			m.supportedSignatureAlgorithms[i] = SignatureScheme(data[off])<<8 | SignatureScheme(data[off+1])
			off += 2
		}
	}
	if int32(int32(len(data)))-off < 2 {
		return false
	}
	casLength := uint16(data[off])<<8 | uint16(data[off+1])
	_ = casLength
	off += 2
	if int32(int32(len(data)))-off < int32(casLength) {
		return false
	}
	casOff := off
	_ = casOff
	casEnd := off + int32(casLength)
	_ = casEnd
	off = casEnd
	m.certificateAuthorities = nil
	var caLen uint16
	_ = caLen
	for casOff < casEnd {
		if casEnd-casOff < 2 {
			return false
		}
		caLen = uint16(data[casOff])<<8 | uint16(data[casOff+1])
		casOff += 2
		if casEnd-casOff < int32(caLen) {
			return false
		}
		m.certificateAuthorities = moxierun.Push(m.certificateAuthorities, moxierun.Reslice(data, int32(casOff), int32(casOff+int32(caLen))))
		casOff += int32(caLen)
	}
	return int32(int32(len(data)))-off == 0
}

type certificateVerifyMsg struct {
	hasSignatureAlgorithm bool
	signatureAlgorithm    SignatureScheme
	signature             []byte
}

func (m *certificateVerifyMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateVerifyMsg).marshal called on nil"))
	}
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(typeCertificateVerify)
	b.BeginUint24LengthPrefixed()
	if m.hasSignatureAlgorithm {
		b.AddUint16(uint16(m.signatureAlgorithm))
	}
	b.BeginUint16LengthPrefixed()
	b.AddBytes(m.signature)
	b.EndLengthPrefixed()
	b.EndLengthPrefixed()
	return b.Bytes()
}

func (m *certificateVerifyMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*certificateVerifyMsg).unmarshal called on nil"))
	}
	s := cryptobyte.String(data)
	_ = s
	if !s.Skip(4) {

		return false
	}
	if m.hasSignatureAlgorithm {
		if !s.ReadUint16((*uint16)(&m.signatureAlgorithm)) {
			return false
		}
	}
	return readUint16LengthPrefixed(&s, &m.signature) && s.Empty()
}

type newSessionTicketMsg struct {
	ticket []byte
}

func (m *newSessionTicketMsg) marshal() (rb []byte, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*newSessionTicketMsg).marshal called on nil"))
	}
	var ticketLen int32 = int32(len(m.ticket))
	_ = ticketLen
	var length int32 = 2 + 4 + ticketLen
	_ = length
	x := make([]byte, 4+length)
	_ = x
	x[0] = typeNewSessionTicket
	x[1] = uint8(length >> 16)
	x[2] = uint8(length >> 8)
	x[3] = uint8(length)
	x[8] = uint8(ticketLen >> 8)
	x[9] = uint8(ticketLen)
	mxutil.CopyAt(x, 10, m.ticket)
	return []byte(x), nil
}

func (m *newSessionTicketMsg) unmarshal(data []byte) (rok bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*newSessionTicketMsg).unmarshal called on nil"))
	}
	if int32(len(data)) < 10 {
		return false
	}
	length := uint32(data[1])<<16 | uint32(data[2])<<8 | uint32(data[3])
	_ = length
	if uint32(int32(len(data)))-4 != length {
		return false
	}
	ticketLen := int32(data[8])<<8 + int32(data[9])
	_ = ticketLen
	if int32(len(data))-10 != ticketLen {
		return false
	}
	m.ticket = moxierun.Reslice(data, int32(10), int32(len(data)))
	return true
}

type helloRequestMsg struct {
}

func (*helloRequestMsg) marshal() (rb []byte, rerr error) {
	return []byte([]byte{typeHelloRequest, 0, 0, 0}), nil
}

func (*helloRequestMsg) unmarshal(data []byte) (rok bool) {
	return int32(len(data)) == 4
}

type transcriptHash interface {
	Write([]byte) (int32, error)
}

func transcriptMsg(msg handshakeMessage, h transcriptHash) (rerr error) {
	if msgWithOrig, ok := msg.(handshakeMessageWithOriginalBytes); ok {
		if orig := msgWithOrig.originalBytes(); !moxierun.BytesEqual(orig, nil) {
			h.Write(msgWithOrig.originalBytes())
			return nil
		}
	}
	data, err := msg.marshal()
	_ = data
	_ = err
	if err != nil {
		return err
	}
	h.Write(data)
	return nil
}

//mxtogo:generated stringer
func (v clientHelloMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v serverHelloMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v encryptedExtensionsMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v endOfEarlyDataMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v keyUpdateMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v newSessionTicketMsgTLS13) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certificateRequestMsgTLS13) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certificateMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certificateMsgTLS13) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v serverKeyExchangeMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certificateStatusMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v serverHelloDoneMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v clientKeyExchangeMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v finishedMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certificateRequestMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certificateVerifyMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v newSessionTicketMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v helloRequestMsg) String() string {
	return string(moxierun.Render(v))
}
