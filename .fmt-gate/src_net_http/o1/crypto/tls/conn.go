package tls

import (
	"moxieout/bytes"
	"moxieout/context"
	"moxieout/crypto/cipher"
	"moxieout/crypto/subtle"
	"moxieout/crypto/x509"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/hash"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/time"
)

type Conn struct {
	conn                  net.Conn
	isClient              bool
	handshakeFn           func(*Conn, context.Context) error
	quic                  *quicState
	isHandshakeComplete   bool
	handshakeErr          error
	vers                  uint16
	haveVers              bool
	config                *Config
	handshakes            int32
	extMasterSecret       bool
	didResume             bool
	didHRR                bool
	cipherSuite           uint16
	curveID               CurveID
	peerSigAlg            SignatureScheme
	ocspResponse          []byte
	scts                  [][]byte
	peerCertificates      []*x509.Certificate
	verifiedChains        [][]*x509.Certificate
	serverName            []byte
	secureRenegotiation   bool
	ekm                   ekmFunc
	resumptionSecret      []byte
	echAccepted           bool
	ticketKeys            []ticketKey
	clientFinishedIsFirst bool
	closeNotifyErr        error
	closeNotifySent       bool
	clientFinished        []byte
	serverFinished        []byte
	clientProtocol        []byte
	in                    halfConn
	out                   halfConn
	rawInput              bytes.Buffer
	input                 bytes.Reader
	hand                  bytes.Buffer
	buffering             bool
	sendBuf               []byte
	bytesSent             int64
	packetsSent           int64
	retryCount            int32
	activeCall            int32
	tmp                   []byte
}

func (c *Conn) LocalAddr() (raddr net.Addr) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).LocalAddr called on nil"))
	}
	return c.conn.LocalAddr()
}

func (c *Conn) RemoteAddr() (raddr net.Addr) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).RemoteAddr called on nil"))
	}
	return c.conn.RemoteAddr()
}

func (c *Conn) SetDeadline(t time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).SetDeadline called on nil"))
	}
	return c.conn.SetDeadline(t)
}

func (c *Conn) SetReadDeadline(t time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).SetReadDeadline called on nil"))
	}
	return c.conn.SetReadDeadline(t)
}

func (c *Conn) SetWriteDeadline(t time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).SetWriteDeadline called on nil"))
	}
	return c.conn.SetWriteDeadline(t)
}

func (c *Conn) NetConn() (rconn net.Conn) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).NetConn called on nil"))
	}
	return c.conn
}

func recordMacScratch() (b []byte) { return make([]byte, 0, 13) }

type halfConn struct {
	err           error
	version       uint16
	cipher        recordCipher
	mac           hash.Hash
	seq           []byte
	nextCipher    recordCipher
	nextMac       hash.Hash
	level         QUICEncryptionLevel
	trafficSecret []byte
}

type permanentError struct {
	err net.Error
}

func (e permanentError) Error() (rs string) { return string(e.err.Error()) }

func (e permanentError) String() (rs string) { return string(e.Error()) }

func (e *permanentError) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*permanentError).Unwrap called on nil"))
	}
	return e.err
}

func (e *permanentError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*permanentError).Timeout called on nil"))
	}
	return e.err.Timeout()
}

func (e *permanentError) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*permanentError).Temporary called on nil"))
	}
	return false
}

func (hc *halfConn) setErrorLocked(err error) (rerr error) {
	if hc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*halfConn).setErrorLocked called on nil"))
	}
	if e, ok := err.(net.Error); ok {
		hc.err = &permanentError{err: e}
	} else {
		hc.err = err
	}
	return hc.err
}

func (hc *halfConn) prepareCipherSpec(version uint16, suite *cipherSuite, key []byte, iv []byte, macKey []byte, isRead bool) {
	if hc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*halfConn).prepareCipherSpec called on nil"))
	}
	hc.version = version
	if suite.aead != nil {
		hc.nextCipher = &aeadCipher{a: suite.aead(key, iv)}
		hc.nextMac = nil
		return
	}
	hc.nextCipher = suite.cipher(key, iv, isRead)
	hc.nextMac = suite.mac(macKey)
}

func (hc *halfConn) changeCipherSpec() (rerr error) {
	if hc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*halfConn).changeCipherSpec called on nil"))
	}
	if hc.nextCipher == nil || hc.version == VersionTLS13 {
		return func() error {
			__moxie_iface := alertInternalError
			return &__moxie_iface
		}()
	}
	hc.cipher = hc.nextCipher
	hc.mac = hc.nextMac
	hc.nextCipher = nil
	hc.nextMac = nil
	clear(hc.seq)
	return nil
}

func (hc *halfConn) setTrafficSecret(suite *cipherSuiteTLS13, level QUICEncryptionLevel, secret []byte) {
	if hc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*halfConn).setTrafficSecret called on nil"))
	}
	hc.trafficSecret = secret
	hc.level = level
	key, iv := suite.trafficKey(secret)
	_ = key
	_ = iv
	hc.cipher = &aeadCipher{a: suite.aead(key, iv)}
	clear(hc.seq)
}

func (hc *halfConn) incSeq() {
	if hc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*halfConn).incSeq called on nil"))
	}
	for i := int32(7); i >= 0; i-- {
		hc.seq[i]++
		if hc.seq[i] != 0 {
			return
		}
	}
	moxierun.Fatal(moxierun.Lit("TLS: sequence number wraparound"))
}

func (hc *halfConn) explicitNonceLen() (rn int32) {
	if hc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*halfConn).explicitNonceLen called on nil"))
	}
	if hc.cipher == nil {
		return 0
	}
	switch c := hc.cipher.(type) {
	case *streamCipher:
		return 0
	case *aeadCipher:
		return c.a.explicitNonceLen()
	case *cbcCipher:

		if hc.version >= VersionTLS11 {
			return c.b.BlockSize()
		}
		return 0
	default:
		moxierun.Fatal(moxierun.Lit("unknown cipher type"))
	}
	panic("moxie: unreachable")
}

func extractPadding(payload []byte) (toRemove int32, good byte) {
	if int32(len(payload)) < 1 {
		return 0, 0
	}
	paddingLen := payload[int32(len(payload))-1]
	_ = paddingLen
	t2 := uint32(int32(len(payload))-1) - uint32(paddingLen)
	_ = t2

	good = byte(int32(^t2) >> 31)
	var toCheck int32 = 256
	_ = toCheck

	if toCheck > int32(len(payload)) {
		toCheck = int32(len(payload))
	}
	for i := int32(0); i < toCheck; i++ {
		t1 := uint32(paddingLen) - uint32(i)
		_ = t1

		mask := byte(int32(^t1) >> 31)
		_ = mask
		b := payload[int32(len(payload))-1-i]
		_ = b
		good &^= mask&paddingLen ^ mask&b
	}

	good &= good << 4
	good &= good << 2
	good &= good << 1
	good = uint8(int8(good) >> 7)

	paddingLen &= good
	toRemove = int32(paddingLen) + 1
	return toRemove, good
}

func roundUp(a int32, b int32) (rn int32) { return a + (b-a%b)%b }

type recordCipher interface {
	isRecordCipher()
}

type streamCipher struct {
	s cipher.Stream
}

func (c *streamCipher) isRecordCipher() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*streamCipher).isRecordCipher called on nil"))
	}
}

type aeadCipher struct {
	a aead
}

func (c *aeadCipher) isRecordCipher() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*aeadCipher).isRecordCipher called on nil"))
	}
}

type cbcCipher struct {
	b cbcMode
}

func (c *cbcCipher) isRecordCipher() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*cbcCipher).isRecordCipher called on nil"))
	}
}

type cbcMode interface {
	cipher.BlockMode
	SetIV([]byte)
}

func (hc *halfConn) decrypt(record []byte) (rb []byte, rrecordType recordType, rerr error) {
	if hc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*halfConn).decrypt called on nil"))
	}
	var plaintext []byte
	_ = plaintext
	typ := recordType(record[0])
	_ = typ
	payload := moxierun.Reslice(record, int32(recordHeaderLen), int32(len(record)))
	_ = payload

	if hc.version == VersionTLS13 && typ == recordTypeChangeCipherSpec {
		return []byte(payload), typ, nil
	}
	paddingGood := byte(255)
	_ = paddingGood
	var paddingLen int32 = 0
	_ = paddingLen
	explicitNonceLen := hc.explicitNonceLen()
	_ = explicitNonceLen
	if hc.cipher != nil {
		switch c := hc.cipher.(type) {
		case *streamCipher:
			c.s.XORKeyStream(payload, payload)
		case *aeadCipher:
			if int32(len(payload)) < explicitNonceLen {
				return nil, 0, func() error {
					__moxie_iface := alertBadRecordMAC
					return &__moxie_iface
				}()
			}
			nonce := moxierun.Reslice(payload, int32(0), int32(explicitNonceLen))
			if int32(len(nonce)) == 0 {
				nonce = hc.seq
			}

			if explicitNonceLen > 0 {
				payload = moxierun.Reslice(payload, int32(explicitNonceLen), int32(len(payload)))
			}
			var additionalData []byte
			if hc.version == VersionTLS13 {
				additionalData = moxierun.Reslice(record, int32(0), int32(recordHeaderLen))
			} else {
				additionalData = moxierun.Push(recordMacScratch(), hc.seq...)
				additionalData = moxierun.Push(additionalData, moxierun.Reslice(record, int32(0), int32(3))...)
				var n int32 = int32(len(payload)) - c.a.Overhead()
				_ = n
				additionalData = moxierun.Push(additionalData, byte(n>>8), byte(n))
			}
			var err error
			plaintext, err = c.a.Open(moxierun.Resize(payload, 0), nonce, payload, additionalData)
			if err != nil {
				return nil, 0, func() error {
					__moxie_iface := alertBadRecordMAC
					return &__moxie_iface
				}()
			}
		case *cbcCipher:
			blockSize := c.b.BlockSize()
			minPayload := explicitNonceLen + roundUp(hc.mac.Size()+1, blockSize)
			if int32(len(payload))%blockSize != 0 || int32(len(payload)) < minPayload {
				return nil, 0, func() error {
					__moxie_iface := alertBadRecordMAC
					return &__moxie_iface
				}()
			}
			if explicitNonceLen > 0 {
				c.b.SetIV(moxierun.Reslice(payload, int32(0), int32(explicitNonceLen)))
				payload = moxierun.Reslice(payload, int32(explicitNonceLen), int32(len(payload)))
			}
			c.b.CryptBlocks(payload, payload)

			paddingLen, paddingGood = extractPadding(payload)
		default:
			moxierun.Fatal(moxierun.Lit("unknown cipher type"))
		}
		if hc.version == VersionTLS13 {
			if typ != recordTypeApplicationData {
				return nil, 0, func() error {
					__moxie_iface := alertUnexpectedMessage
					return &__moxie_iface
				}()
			}
			if int32(len(plaintext)) > maxPlaintext+1 {
				return nil, 0, func() error {
					__moxie_iface := alertRecordOverflow
					return &__moxie_iface
				}()
			}

			for i := int32(int32(len(plaintext)) - 1); i >= 0; i-- {
				if plaintext[i] != 0 {
					typ = recordType(plaintext[i])
					plaintext = moxierun.Resize(plaintext, i)
					break
				}
				if i == 0 {
					return nil, 0, func() error {
						__moxie_iface := alertUnexpectedMessage
						return &__moxie_iface
					}()
				}
			}
		}
	} else {
		plaintext = payload
	}
	if hc.mac != nil {
		macSize := hc.mac.Size()
		_ = macSize
		if int32(len(payload)) < macSize {
			return nil, 0, func() error {
				__moxie_iface := alertBadRecordMAC
				return &__moxie_iface
			}()
		}
		var n int32 = int32(len(payload)) - macSize - paddingLen
		_ = n
		n = subtle.ConstantTimeSelect(int32(uint32(n)>>31), 0, n)
		record[3] = byte(n >> 8)
		record[4] = byte(n)
		remoteMAC := moxierun.Reslice(payload, int32(n), int32(n+macSize))
		_ = remoteMAC
		localMAC := tls10MAC(hc.mac, recordMacScratch(), hc.seq, moxierun.Reslice(record, int32(0), int32(recordHeaderLen)), moxierun.Reslice(payload, int32(0), int32(n)), moxierun.Reslice(payload, int32(n+macSize), int32(len(payload))))
		_ = localMAC

		macAndPaddingGood := subtle.ConstantTimeCompare(localMAC, remoteMAC) & int32(paddingGood)
		_ = macAndPaddingGood
		if macAndPaddingGood != 1 {
			return nil, 0, func() error {
				__moxie_iface := alertBadRecordMAC
				return &__moxie_iface
			}()
		}
		plaintext = moxierun.Reslice(payload, int32(0), int32(n))
	}
	hc.incSeq()
	return []byte(plaintext), typ, nil
}

func sliceForAppend(in []byte, n int32) (head []byte, tailOff int32) {
	var total int32 = int32(len(in)) + n
	_ = total
	if int32(cap(in)) >= total {
		head = moxierun.Resize(in, total)
	} else {
		head = make([]byte, total)
		copy(head, in)
	}
	return []byte(head), int32(len(in))
}

func (hc *halfConn) encrypt(record []byte, payload []byte, rnd io.Reader) (rb []byte, rerr error) {
	if hc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*halfConn).encrypt called on nil"))
	}
	if hc.cipher == nil {
		return []byte(moxierun.Push(record, payload...)), nil
	}
	explicitNonceLen := hc.explicitNonceLen()
	_ = explicitNonceLen
	nonceOff := int32(0)
	_ = nonceOff
	if explicitNonceLen > 0 {
		record, nonceOff = sliceForAppend(record, explicitNonceLen)
		if _, isCBC := hc.cipher.(*cbcCipher); !isCBC && explicitNonceLen < 16 {

			mxutil.CopyAt(record, nonceOff, hc.seq)
		} else {
			if _, err := io.ReadFullIntoN(rnd, record, nonceOff, explicitNonceLen); err != nil {
				return nil, err
			}
		}
	}
	switch c := hc.cipher.(type) {
	case *streamCipher:
		mac := tls10MAC(hc.mac, recordMacScratch(), hc.seq, moxierun.Reslice(record, int32(0), int32(recordHeaderLen)), payload, nil)

		ct := make([]byte, int32(len(payload))+int32(len(mac)))
		c.s.XORKeyStream(moxierun.Resize(ct, int32(len(payload))), payload)
		c.s.XORKeyStream(moxierun.Reslice(ct, int32(int32(len(payload))), int32(len(ct))), mac)
		record = moxierun.Push(record, ct...)
	case *aeadCipher:
		nonce := hc.seq
		if explicitNonceLen > 0 {
			nonce = moxierun.Reslice(record, int32(nonceOff), int32(nonceOff+explicitNonceLen))
		}
		if hc.version == VersionTLS13 {
			record = moxierun.Push(record, payload...)

			record = moxierun.Push(record, record[0])
			record[0] = byte(recordTypeApplicationData)
			var n1 int32 = int32(len(payload)) + 1 + c.a.Overhead()
			_ = n1
			record[3] = byte(n1 >> 8)
			record[4] = byte(n1)
			record = c.a.Seal(moxierun.Reslice(record, int32(0), int32(recordHeaderLen)), nonce, moxierun.Reslice(record, int32(recordHeaderLen), int32(len(record))), moxierun.Reslice(record, int32(0), int32(recordHeaderLen)))
		} else {
			additionalData := moxierun.Push(recordMacScratch(), hc.seq...)
			_ = additionalData
			additionalData = moxierun.Push(additionalData, moxierun.Reslice(record, int32(0), int32(recordHeaderLen))...)
			record = c.a.Seal(record, nonce, payload, additionalData)
		}
	case *cbcCipher:
		mac := tls10MAC(hc.mac, recordMacScratch(), hc.seq, moxierun.Reslice(record, int32(0), int32(recordHeaderLen)), payload, nil)
		blockSize := c.b.BlockSize()
		var plaintextLen int32 = int32(len(payload)) + int32(len(mac))
		paddingLen := blockSize - plaintextLen%blockSize
		block := make([]byte, plaintextLen+paddingLen)
		mxutil.CopyAt(block, 0, payload)
		mxutil.CopyAt(block, int32(len(payload)), mac)
		for i := int32(plaintextLen); i < int32(len(block)); i++ {
			block[i] = byte(paddingLen - 1)
		}
		if explicitNonceLen > 0 {
			c.b.SetIV(moxierun.Reslice(record, int32(nonceOff), int32(nonceOff+explicitNonceLen)))
		}
		c.b.CryptBlocks(block, block)
		record = moxierun.Push(record, block...)
	default:
		moxierun.Fatal(moxierun.Lit("unknown cipher type"))
	}
	var n2 int32 = int32(len(record)) - recordHeaderLen
	_ = n2
	record[3] = byte(n2 >> 8)
	record[4] = byte(n2)
	hc.incSeq()
	return []byte(record), nil
}

type RecordHeaderError struct {
	Msg          []byte
	RecordHeader []byte
	Conn         net.Conn
}

func (e RecordHeaderError) Error() (rs string) {
	return string(moxierun.Concat(moxierun.Lit("tls: "), []byte(e.Msg)))
}

func (e RecordHeaderError) String() (rs string) { return string(e.Error()) }

func (c *Conn) newRecordHeaderError(conn net.Conn, msg []byte) (err *RecordHeaderError) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).newRecordHeaderError called on nil"))
	}
	err = &RecordHeaderError{}
	err.Msg = msg
	err.Conn = conn
	err.RecordHeader = make([]byte, 5)
	copy(err.RecordHeader, c.rawInput.Bytes())
	return err
}

func (c *Conn) readRecord() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).readRecord called on nil"))
	}
	return c.readRecordOrCCS(false)
}

func (c *Conn) readChangeCipherSpec() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).readChangeCipherSpec called on nil"))
	}
	return c.readRecordOrCCS(true)
}

func (c *Conn) readRecordOrCCS(expectChangeCipherSpec bool) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).readRecordOrCCS called on nil"))
	}
	if c.in.err != nil {
		return c.in.err
	}
	handshakeComplete := c.isHandshakeComplete
	_ = handshakeComplete

	if c.input.Len() != 0 {
		return c.in.setErrorLocked(errors.New(moxierun.Lit("tls: internal error: attempted to read record with pending application data")))
	}
	c.input.Reset(nil)
	if c.quic != nil {
		return c.in.setErrorLocked(errors.New(moxierun.Lit("tls: internal error: attempted to read record with QUIC transport")))
	}

	if err4 := c.readFromUntil(c.conn, recordHeaderLen); err4 != nil {

		if err4 == io.ErrUnexpectedEOF && c.rawInput.Len() == 0 {
			err4 = io.EOF
		}
		if e, ok := err4.(net.Error); !ok || !e.Temporary() {
			c.in.setErrorLocked(err4)
		}
		return err4
	}
	hdr := moxierun.Reslice(c.rawInput.Bytes(), int32(0), int32(recordHeaderLen))
	_ = hdr
	typ := recordType(hdr[0])
	_ = typ

	if !handshakeComplete && typ == 0x80 {
		c.sendAlert(alertProtocolVersion)
		return c.in.setErrorLocked(c.newRecordHeaderError(nil, moxierun.Lit("unsupported SSLv2 handshake received")))
	}
	vers := uint16(hdr[1])<<8 | uint16(hdr[2])
	_ = vers
	expectedVers := c.vers
	_ = expectedVers
	if expectedVers == VersionTLS13 {

		expectedVers = VersionTLS12
	}
	n := int32(hdr[3])<<8 | int32(hdr[4])
	_ = n
	if c.haveVers && vers != expectedVers {
		c.sendAlert(alertProtocolVersion)
		msg := fmt.Sprintf(moxierun.Lit("received record with version %x when expecting version %x"), vers, expectedVers)
		_ = msg
		return c.in.setErrorLocked(c.newRecordHeaderError(nil, msg))
	}
	if !c.haveVers {

		if (typ != recordTypeAlert && typ != recordTypeHandshake) || vers >= 0x1000 {
			return c.in.setErrorLocked(c.newRecordHeaderError(c.conn, moxierun.Lit("first record does not look like a TLS handshake")))
		}
	}
	if c.vers == VersionTLS13 && n > maxCiphertextTLS13 || n > maxCiphertext {
		c.sendAlert(alertRecordOverflow)
		msg := fmt.Sprintf(moxierun.Lit("oversized record received with length %d"), n)
		_ = msg
		return c.in.setErrorLocked(c.newRecordHeaderError(nil, msg))
	}
	if err3 := c.readFromUntil(c.conn, recordHeaderLen+n); err3 != nil {
		if e, ok := err3.(net.Error); !ok || !e.Temporary() {
			c.in.setErrorLocked(err3)
		}
		return err3
	}

	record := c.rawInput.Next(recordHeaderLen + n)
	_ = record
	data, typ, err2 := c.in.decrypt(record)
	_ = data
	_ = typ
	_ = err2
	if err2 != nil {
		return c.in.setErrorLocked(c.sendAlert(moxierun.Assert[alert](err2)))
	}
	if int32(len(data)) > maxPlaintext {
		return c.in.setErrorLocked(c.sendAlert(alertRecordOverflow))
	}

	if c.in.cipher == nil && typ == recordTypeApplicationData {
		return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
	}
	if typ != recordTypeAlert && typ != recordTypeChangeCipherSpec && int32(len(data)) > 0 {

		c.retryCount = 0
	}

	if c.vers == VersionTLS13 && typ != recordTypeHandshake && c.hand.Len() > 0 {
		return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
	}
	switch typ {
	default:
		return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
	case recordTypeAlert:
		if c.quic != nil {
			return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
		}
		if int32(len(data)) != 2 {
			return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
		}
		if alert(data[1]) == alertCloseNotify {
			return c.in.setErrorLocked(io.EOF)
		}
		if c.vers == VersionTLS13 {

			if alert(data[1]) == alertUserCanceled {

				return c.retryReadRecord(expectChangeCipherSpec)
			}
			return c.in.setErrorLocked(&net.OpError{Op: moxierun.Lit("remote error"), Err: alert(data[1])})
		}
		switch data[0] {
		case byte(alertLevelWarning):

			return c.retryReadRecord(expectChangeCipherSpec)
		case byte(alertLevelError):
			return c.in.setErrorLocked(&net.OpError{Op: moxierun.Lit("remote error"), Err: alert(data[1])})
		default:
			return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
		}
	case recordTypeChangeCipherSpec:
		if int32(len(data)) != 1 || data[0] != 1 {
			return c.in.setErrorLocked(c.sendAlert(alertDecodeError))
		}

		if c.hand.Len() > 0 {
			return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
		}

		if c.vers == VersionTLS13 {
			return c.retryReadRecord(expectChangeCipherSpec)
		}
		if !expectChangeCipherSpec {
			return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
		}
		if err1 := c.in.changeCipherSpec(); err1 != nil {
			return c.in.setErrorLocked(c.sendAlert(moxierun.Assert[alert](err1)))
		}
	case recordTypeApplicationData:
		if !handshakeComplete || expectChangeCipherSpec {
			return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
		}

		if int32(len(data)) == 0 {
			return c.retryReadRecord(expectChangeCipherSpec)
		}

		c.input.Reset(data)
	case recordTypeHandshake:
		if int32(len(data)) == 0 || expectChangeCipherSpec {
			return c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
		}
		c.hand.Write(data)
	}
	return nil
}

func (c *Conn) retryReadRecord(expectChangeCipherSpec bool) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).retryReadRecord called on nil"))
	}
	c.retryCount++
	if c.retryCount > maxUselessRecords {
		c.sendAlert(alertUnexpectedMessage)
		return c.in.setErrorLocked(errors.New(moxierun.Lit("tls: too many ignored records")))
	}
	return c.readRecordOrCCS(expectChangeCipherSpec)
}

type atLeastReader struct {
	R io.Reader
	N int64
}

func (r *atLeastReader) Read(p []byte) (rn int32, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*atLeastReader).Read called on nil"))
	}
	if r.N <= 0 {
		return 0, io.EOF
	}
	n, err := r.R.Read(p)
	_ = n
	_ = err
	r.N -= int64(n)
	if r.N > 0 && err == io.EOF {
		return n, io.ErrUnexpectedEOF
	}
	if r.N <= 0 && err == nil {
		return n, io.EOF
	}
	return n, err
}

func (c *Conn) readFromUntil(r io.Reader, n int32) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).readFromUntil called on nil"))
	}
	if c.rawInput.Len() >= n {
		return nil
	}
	needs := n - c.rawInput.Len()
	_ = needs

	c.rawInput.Grow(needs + bytes.MinRead)
	_, err := c.rawInput.ReadFrom(&atLeastReader{r, int64(needs)})
	_ = err
	return err
}

func (c *Conn) sendAlertLocked(err alert) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).sendAlertLocked called on nil"))
	}
	if c.quic != nil {
		return c.out.setErrorLocked(&net.OpError{Op: moxierun.Lit("local error"), Err: err})
	}
	switch err {
	case alertNoRenegotiation, alertCloseNotify:
		c.tmp[0] = byte(alertLevelWarning)
	default:
		c.tmp[0] = byte(alertLevelError)
	}
	c.tmp[1] = byte(err)
	_, writeErr := c.writeRecordLocked(recordTypeAlert, moxierun.Reslice(c.tmp, int32(0), int32(2)))
	_ = writeErr
	if err == alertCloseNotify {

		return writeErr
	}
	return c.out.setErrorLocked(&net.OpError{Op: moxierun.Lit("local error"), Err: err})
}

func (c *Conn) sendAlert(err alert) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).sendAlert called on nil"))
	}
	return c.sendAlertLocked(err)
}

var tcpMSSEstimate int32 = 1208

var recordSizeBoostThreshold int64 = 128 * 1024

func (c *Conn) maxPayloadSizeForWrite(typ recordType) (rn int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).maxPayloadSizeForWrite called on nil"))
	}
	if c.config.DynamicRecordSizingDisabled || typ != recordTypeApplicationData {
		return maxPlaintext
	}
	if c.bytesSent >= recordSizeBoostThreshold {
		return maxPlaintext
	}
	var payloadBytes int32 = tcpMSSEstimate - recordHeaderLen - c.out.explicitNonceLen()
	_ = payloadBytes
	if c.out.cipher != nil {

		switch ciph := c.out.cipher.(type) {
		case *streamCipher:
			payloadBytes -= c.out.mac.Size()
		case *aeadCipher:
			payloadBytes -= ciph.a.Overhead()
		case *cbcCipher:
			blockSize := ciph.b.BlockSize()

			payloadBytes = (payloadBytes & ^(blockSize - 1)) - 1

			payloadBytes -= c.out.mac.Size()
		default:
			moxierun.Fatal(moxierun.Lit("unknown cipher type"))
		}
	}
	if c.vers == VersionTLS13 {
		payloadBytes--
	}

	pkt := c.packetsSent
	_ = pkt
	c.packetsSent++
	if pkt > 1000 {
		return maxPlaintext
	}
	var n int32 = payloadBytes * int32(pkt+1)
	_ = n
	if n > maxPlaintext {
		n = maxPlaintext
	}
	return n
}

func (c *Conn) write(data []byte) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).write called on nil"))
	}
	if c.buffering {
		c.sendBuf = moxierun.Push(c.sendBuf, data...)
		return int32(len(data)), nil
	}
	n, err := c.conn.Write(data)
	_ = n
	_ = err
	c.bytesSent += int64(n)
	return n, err
}

func (c *Conn) flush() (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).flush called on nil"))
	}
	if int32(len(c.sendBuf)) == 0 {
		return 0, nil
	}
	n, err := c.conn.Write(c.sendBuf)
	_ = n
	_ = err
	c.bytesSent += int64(n)
	c.sendBuf = nil
	c.buffering = false
	return n, err
}

func (c *Conn) writeRecordLocked(typ recordType, data []byte) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).writeRecordLocked called on nil"))
	}
	if c.quic != nil {
		if typ != recordTypeHandshake {
			return 0, errors.New(moxierun.Lit("tls: internal error: sending non-handshake message to QUIC transport"))
		}
		c.quicWriteCryptoData(c.out.level, data)
		if !c.buffering {
			if _, err1 := c.flush(); err1 != nil {
				return 0, err1
			}
		}
		return int32(len(data)), nil
	}
	outBuf := make([]byte, 0)
	_ = outBuf

	var n int32
	_ = n
	var m int32
	_ = m
	var maxPayload int32
	_ = maxPayload
	var err4 error
	_ = err4
	var err3 error
	_ = err3
	var vers uint16
	_ = vers
	for int32(len(data)) > 0 {
		m = int32(len(data))
		maxPayload = c.maxPayloadSizeForWrite(typ)
		if m > maxPayload {
			m = maxPayload
		}
		outBuf, _ = sliceForAppend(moxierun.Resize(outBuf, 0), recordHeaderLen)
		outBuf[0] = byte(typ)
		vers = c.vers
		if vers == 0 {

			vers = VersionTLS10
		} else if vers == VersionTLS13 {

			vers = VersionTLS12
		}
		outBuf[1] = byte(vers >> 8)
		outBuf[2] = byte(vers)
		outBuf[3] = byte(m >> 8)
		outBuf[4] = byte(m)
		outBuf, err4 = c.out.encrypt(outBuf, moxierun.Reslice(data, int32(0), int32(m)), c.config.rand())
		if err4 != nil {
			return n, err4
		}
		_, err3 = c.write(outBuf)
		if err3 != nil {
			return n, err3
		}
		n += m
		data = moxierun.Reslice(data, int32(m), int32(len(data)))
	}
	if typ == recordTypeChangeCipherSpec && c.vers != VersionTLS13 {
		if err2 := c.out.changeCipherSpec(); err2 != nil {
			return n, c.sendAlertLocked(moxierun.Assert[alert](err2))
		}
	}
	return n, nil
}

func (c *Conn) writeHandshakeRecord(msg handshakeMessage, transcript transcriptHash) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).writeHandshakeRecord called on nil"))
	}
	data, err := msg.marshal()
	_ = data
	_ = err
	if err != nil {
		return 0, err
	}
	if transcript != nil {
		transcript.Write(data)
	}
	return c.writeRecordLocked(recordTypeHandshake, data)
}

func (c *Conn) writeChangeCipherRecord() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).writeChangeCipherRecord called on nil"))
	}
	_, err := c.writeRecordLocked(recordTypeChangeCipherSpec, []byte{1})
	_ = err
	return err
}

func (c *Conn) readHandshakeBytes(n int32) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).readHandshakeBytes called on nil"))
	}
	if c.quic != nil {
		return c.quicReadHandshakeBytes(n)
	}
	for c.hand.Len() < n {
		if err := c.readRecord(); err != nil {
			return err
		}
	}
	return nil
}

func (c *Conn) readHandshake(transcript transcriptHash) (rhandshakeMessage handshakeMessage, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).readHandshake called on nil"))
	}
	if err := c.readHandshakeBytes(4); err != nil {
		return nil, err
	}
	data := c.hand.Bytes()
	_ = data
	var maxHandshakeSize int32 = maxHandshake
	_ = maxHandshakeSize

	if c.haveVers && data[0] == typeCertificate {

		maxHandshakeSize = maxHandshakeCertificateMsg
	}
	n := int32(data[1])<<16 | int32(data[2])<<8 | int32(data[3])
	_ = n
	if n > maxHandshakeSize {
		c.sendAlertLocked(alertInternalError)
		return nil, c.in.setErrorLocked(fmt.Errorf(moxierun.Lit("tls: handshake message of length %d bytes exceeds maximum of %d bytes"), n, maxHandshakeSize))
	}
	if err := c.readHandshakeBytes(4 + n); err != nil {
		return nil, err
	}
	data = c.hand.Next(4 + n)
	return c.unmarshalHandshakeMessage(data, transcript)
}

func (c *Conn) unmarshalHandshakeMessage(data []byte, transcript transcriptHash) (rhandshakeMessage handshakeMessage, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).unmarshalHandshakeMessage called on nil"))
	}
	var m handshakeMessage
	_ = m
	switch data[0] {
	case typeHelloRequest:
		m = &helloRequestMsg{}
	case typeClientHello:
		m = &clientHelloMsg{}
	case typeServerHello:
		m = &serverHelloMsg{}
	case typeNewSessionTicket:
		if c.vers == VersionTLS13 {
			m = &newSessionTicketMsgTLS13{}
		} else {
			m = &newSessionTicketMsg{}
		}
	case typeCertificate:
		if c.vers == VersionTLS13 {
			m = &certificateMsgTLS13{}
		} else {
			m = &certificateMsg{}
		}
	case typeCertificateRequest:
		if c.vers == VersionTLS13 {
			m = &certificateRequestMsgTLS13{}
		} else {
			m = &certificateRequestMsg{hasSignatureAlgorithm: c.vers >= VersionTLS12}
		}
	case typeCertificateStatus:
		m = &certificateStatusMsg{}
	case typeServerKeyExchange:
		m = &serverKeyExchangeMsg{}
	case typeServerHelloDone:
		m = &serverHelloDoneMsg{}
	case typeClientKeyExchange:
		m = &clientKeyExchangeMsg{}
	case typeCertificateVerify:
		m = &certificateVerifyMsg{hasSignatureAlgorithm: c.vers >= VersionTLS12}
	case typeFinished:
		m = &finishedMsg{}
	case typeEncryptedExtensions:
		m = &encryptedExtensionsMsg{}
	case typeEndOfEarlyData:
		m = &endOfEarlyDataMsg{}
	case typeKeyUpdate:
		m = &keyUpdateMsg{}
	default:
		return nil, c.in.setErrorLocked(c.sendAlert(alertUnexpectedMessage))
	}

	data = moxierun.Push([]byte(nil), data...)
	if !m.unmarshal(data) {
		return nil, c.in.setErrorLocked(c.sendAlert(alertDecodeError))
	}
	if transcript != nil {
		transcript.Write(data)
	}
	return moxierun.Clone(m), nil
}

func (c *Conn) releaseActiveCall() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).releaseActiveCall called on nil"))
	}
	c.activeCall -= 2
}

func (c *Conn) Write(b []byte) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).Write called on nil"))
	}

	x := c.activeCall
	_ = x
	if x&1 != 0 {
		return 0, net.ErrClosed()
	}
	c.activeCall = x + 2
	defer c.releaseActiveCall()
	if err4 := c.Handshake(); err4 != nil {
		return 0, err4
	}
	if err3 := c.out.err; err3 != nil {
		return 0, err3
	}
	if !c.isHandshakeComplete {
		return 0, func() error {
			__moxie_iface := alertInternalError
			return &__moxie_iface
		}()
	}
	if c.closeNotifySent {
		return 0, errShutdown
	}

	var m int32
	_ = m
	if int32(len(b)) > 1 && c.vers == VersionTLS10 {

		if _, ok := c.out.cipher.(*cbcCipher); ok {
			n1, err1 := c.writeRecordLocked(recordTypeApplicationData, moxierun.Reslice(b, int32(0), int32(1)))
			_ = n1
			_ = err1
			if err1 != nil {
				return n1, c.out.setErrorLocked(err1)
			}
			m, b = 1, moxierun.Reslice(b, int32(1), int32(len(b)))
		}
	}
	n2, err2 := c.writeRecordLocked(recordTypeApplicationData, b)
	_ = n2
	_ = err2
	return n2 + m, c.out.setErrorLocked(err2)
}

func (c *Conn) handleRenegotiation() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).handleRenegotiation called on nil"))
	}
	if c.vers == VersionTLS13 {
		return errors.New(moxierun.Lit("tls: internal error: unexpected renegotiation"))
	}
	msg, err := c.readHandshake(nil)
	_ = msg
	_ = err
	if err != nil {
		return err
	}
	helloReq, ok := msg.(*helloRequestMsg)
	_ = helloReq
	_ = ok
	if !ok {
		c.sendAlert(alertUnexpectedMessage)
		return unexpectedMessageError(helloReq, msg)
	}
	if !c.isClient {
		return c.sendAlert(alertNoRenegotiation)
	}
	switch c.config.Renegotiation {
	case RenegotiateNever:
		return c.sendAlert(alertNoRenegotiation)
	case RenegotiateOnceAsClient:
		if c.handshakes > 1 {
			return c.sendAlert(alertNoRenegotiation)
		}
	case RenegotiateFreelyAsClient:

	default:
		c.sendAlert(alertInternalError)
		return errors.New(moxierun.Lit("tls: unknown Renegotiation value"))
	}
	c.isHandshakeComplete = false
	if c.handshakeErr = c.clientHandshake(context.Background()); c.handshakeErr == nil {
		c.handshakes++
	}
	return c.handshakeErr
}

func (c *Conn) handlePostHandshakeMessage() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).handlePostHandshakeMessage called on nil"))
	}
	if c.vers != VersionTLS13 {
		return c.handleRenegotiation()
	}
	msg, err := c.readHandshake(nil)
	_ = msg
	_ = err
	if err != nil {
		return err
	}
	c.retryCount++
	if c.retryCount > maxUselessRecords {
		c.sendAlert(alertUnexpectedMessage)
		return c.in.setErrorLocked(errors.New(moxierun.Lit("tls: too many non-advancing records")))
	}
	switch m := msg.(type) {
	case *newSessionTicketMsgTLS13:
		return c.handleNewSessionTicket(m)
	case *keyUpdateMsg:
		return c.handleKeyUpdate(m)
	}

	c.sendAlert(alertUnexpectedMessage)
	return fmt.Errorf(moxierun.Lit("tls: received unexpected handshake message of type %s"), handshakeMessageName(msg))
}

func (c *Conn) handleKeyUpdate(keyUpdate *keyUpdateMsg) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).handleKeyUpdate called on nil"))
	}
	if c.quic != nil {
		c.sendAlert(alertUnexpectedMessage)
		return c.in.setErrorLocked(errors.New(moxierun.Lit("tls: received unexpected key update message")))
	}
	cipherSuite1 := cipherSuiteTLS13ByID(c.cipherSuite)
	_ = cipherSuite1
	if cipherSuite1 == nil {
		return c.in.setErrorLocked(c.sendAlert(alertInternalError))
	}
	if keyUpdate.updateRequested {
		msg := &keyUpdateMsg{}
		_ = msg
		msgBytes, err := msg.marshal()
		_ = msgBytes
		_ = err
		if err != nil {
			return err
		}
		_, err = c.writeRecordLocked(recordTypeHandshake, msgBytes)
		if err != nil {

			c.out.setErrorLocked(err)
			return nil
		}
		newSecret1 := cipherSuite1.nextTrafficSecret(c.out.trafficSecret)
		_ = newSecret1
		c.setWriteTrafficSecret(cipherSuite1, QUICEncryptionLevelInitial, newSecret1)
	}
	newSecret2 := cipherSuite1.nextTrafficSecret(c.in.trafficSecret)
	_ = newSecret2
	if err := c.setReadTrafficSecret(cipherSuite1, QUICEncryptionLevelInitial, newSecret2); err != nil {
		return err
	}
	return nil
}

func (c *Conn) Read(b []byte) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).Read called on nil"))
	}
	if err := c.Handshake(); err != nil {
		return 0, err
	}
	if int32(len(b)) == 0 {

		return 0, nil
	}
	for c.input.Len() == 0 {
		if err := c.readRecord(); err != nil {
			return 0, err
		}
		for c.hand.Len() > 0 {
			if err := c.handlePostHandshakeMessage(); err != nil {
				return 0, err
			}
		}
	}
	n, _ := c.input.Read(b)
	_ = n

	if n != 0 && c.input.Len() == 0 && c.rawInput.Len() > 0 && recordType(c.rawInput.Bytes()[0]) == recordTypeAlert {
		if err := c.readRecord(); err != nil {
			return n, err
		}
	}
	return n, nil
}

func (c *Conn) Close() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).Close called on nil"))
	}

	x := c.activeCall
	_ = x
	if x&1 != 0 {
		return net.ErrClosed()
	}
	c.activeCall = x | 1
	if x != 0 {

		return c.conn.Close()
	}
	var alertErr error
	_ = alertErr
	if c.isHandshakeComplete {
		if err := c.closeNotify(); err != nil {
			alertErr = fmt.Errorf(moxierun.Lit("tls: failed to send closeNotify alert (but connection was closed anyway): %w"), err)
		}
	}
	if err := c.conn.Close(); err != nil {
		return err
	}
	return alertErr
}

var errEarlyCloseWrite error

func (c *Conn) CloseWrite() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).CloseWrite called on nil"))
	}
	if !c.isHandshakeComplete {
		return errEarlyCloseWrite
	}
	return c.closeNotify()
}

func (c *Conn) closeNotify() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).closeNotify called on nil"))
	}
	if !c.closeNotifySent {

		c.SetWriteDeadline(func() time.Time {
			__moxie_recv := time.Now()
			_ = __moxie_recv
			return __moxie_recv.Add(time.Second * 5)
		}())
		c.closeNotifyErr = c.sendAlertLocked(alertCloseNotify)
		c.closeNotifySent = true

		c.SetWriteDeadline(time.Now())
	}
	return c.closeNotifyErr
}

func (c *Conn) Handshake() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).Handshake called on nil"))
	}
	return c.HandshakeContext(context.Background())
}

func (c *Conn) HandshakeContext(ctx context.Context) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).HandshakeContext called on nil"))
	}

	return c.handshakeContext(ctx)
}

type connCloseCb struct {
	c *Conn
}

func (cb *connCloseCb) Call() {
	if cb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*connCloseCb).Call called on nil"))
	}
	_ = cb.c.conn.Close()
}

type handshakeStopper struct {
	ctx  context.Context
	stop context.StopFunc
	ret  *error
}

func (h *handshakeStopper) done() {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*handshakeStopper).done called on nil"))
	}
	if !h.stop.Stop() {

		*h.ret = h.ctx.Err()
	}
}

func runClientHandshake(c *Conn, ctx context.Context) (rerr error) {
	return c.clientHandshake(ctx)
}

func runServerHandshake(c *Conn, ctx context.Context) (rerr error) {
	return c.serverHandshake(ctx)
}

func (c *Conn) handshakeContext(ctx context.Context) (ret error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).handshakeContext called on nil"))
	}

	if c.isHandshakeComplete {
		return nil
	}
	handshakeCtx, cancel := context.WithCancel(ctx)
	_ = handshakeCtx
	_ = cancel

	defer cancel.Cancel()
	var stopper handshakeStopper
	_ = stopper
	if c.quic != nil {
		c.quic.ctx = handshakeCtx
		c.quic.cancel = cancel
	} else if ctx.Done() != nil {

		stop := context.AfterFunc(ctx, &connCloseCb{c: c})
		_ = stop
		stopper.ctx = ctx
		stopper.stop = stop
		stopper.ret = &ret
		defer stopper.done()
	}
	if err := c.handshakeErr; err != nil {
		return err
	}
	if c.isHandshakeComplete {
		return nil
	}
	c.handshakeErr = c.handshakeFn(c, handshakeCtx)
	if c.handshakeErr == nil {
		c.handshakes++
	} else {

		c.flush()
	}
	if c.handshakeErr == nil && !c.isHandshakeComplete {
		c.handshakeErr = errors.New(moxierun.Lit("tls: internal error: handshake should have had a result"))
	}
	if c.handshakeErr != nil && c.isHandshakeComplete {
		moxierun.Fatal(moxierun.Lit("tls: internal error: handshake returned an error but is marked successful"))
	}
	if c.quic != nil {
		if c.handshakeErr == nil {
			c.quicHandshakeComplete()

			if err := c.quicSetReadSecret(QUICEncryptionLevelApplication, c.cipherSuite, c.in.trafficSecret); err != nil {
				return err
			}
		} else {
			a, ok := moxierun.AssertOK[alert](c.out.err)
			_ = a
			_ = ok
			if !ok {
				a = alertInternalError
			}

			ae := AlertError(a)
			_ = ae
			c.handshakeErr = fmt.Errorf(moxierun.Lit("%w%.0w"), c.handshakeErr, &ae)
		}
		close(c.quic.blockedc)
		close(c.quic.signalc)
	}
	return c.handshakeErr
}

func (c *Conn) ConnectionState() (rconnectionState ConnectionState) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).ConnectionState called on nil"))
	}
	return c.connectionStateLocked()
}

func (c *Conn) connectionStateLocked() (rconnectionState ConnectionState) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).connectionStateLocked called on nil"))
	}
	var state ConnectionState
	_ = state
	state.HandshakeComplete = c.isHandshakeComplete
	state.Version = c.vers
	state.NegotiatedProtocol = c.clientProtocol
	state.DidResume = c.didResume
	state.HelloRetryRequest = c.didHRR
	state.testingOnlyPeerSignatureAlgorithm = c.peerSigAlg
	state.CurveID = c.curveID
	state.NegotiatedProtocolIsMutual = true
	state.ServerName = c.serverName
	state.CipherSuite = c.cipherSuite
	state.PeerCertificates = c.peerCertificates
	state.VerifiedChains = c.verifiedChains
	state.SignedCertificateTimestamps = c.scts
	state.OCSPResponse = c.ocspResponse
	if (!c.didResume || c.extMasterSecret) && c.vers != VersionTLS13 {
		if c.clientFinishedIsFirst {
			state.TLSUnique = c.clientFinished
		} else {
			state.TLSUnique = c.serverFinished
		}
	}
	if c.config.Renegotiation != RenegotiateNever {
		state.ekm = &noEKMRenegotiation{}
	} else if c.vers != VersionTLS13 && !c.extMasterSecret {
		state.ekm = &noEKMNoEMS{}
	} else {
		state.ekm = c.ekm
	}
	state.ECHAccepted = c.echAccepted
	return state
}

func (c *Conn) OCSPResponse() (rb []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).OCSPResponse called on nil"))
	}
	return []byte(c.ocspResponse)
}

func (c *Conn) VerifyHostname(host []byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).VerifyHostname called on nil"))
	}
	if !c.isClient {
		return errors.New(moxierun.Lit("tls: VerifyHostname called on TLS server connection"))
	}
	if !c.isHandshakeComplete {
		return errors.New(moxierun.Lit("tls: handshake has not yet been performed"))
	}
	if int32(len(c.verifiedChains)) == 0 {
		return errors.New(moxierun.Lit("tls: handshake did not verify certificate chain"))
	}
	return c.peerCertificates[0].VerifyHostname(host)
}

func (c *Conn) setReadTrafficSecret(suite *cipherSuiteTLS13, level QUICEncryptionLevel, secret []byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).setReadTrafficSecret called on nil"))
	}

	if c.hand.Len() != 0 {
		c.sendAlert(alertUnexpectedMessage)
		return errors.New(moxierun.Lit("tls: handshake buffer not empty before setting read traffic secret"))
	}
	c.in.setTrafficSecret(suite, level, secret)
	return nil
}

func (c *Conn) setWriteTrafficSecret(suite *cipherSuiteTLS13, level QUICEncryptionLevel, secret []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).setWriteTrafficSecret called on nil"))
	}
	c.out.setTrafficSecret(suite, level, secret)
}

//mxtogo:generated stringer
func (v Conn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v halfConn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v streamCipher) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v aeadCipher) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cbcCipher) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v atLeastReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v connCloseCb) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v handshakeStopper) String() string {
	return string(moxierun.Render(v))
}
