package tls

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

type AlertError uint8

func (e AlertError) Error() (rs string) {
	a := alert(e)
	_ = a
	return string(a.String())
}

func (e AlertError) String() (rs string) { return string(e.Error()) }

type alert uint8

var alertLevelWarning int32 = 1

var alertLevelError int32 = 2

var alertCloseNotify alert = 0

var alertUnexpectedMessage alert = 10

var alertBadRecordMAC alert = 20

var alertDecryptionFailed alert = 21

var alertRecordOverflow alert = 22

var alertDecompressionFailure alert = 30

var alertHandshakeFailure alert = 40

var alertBadCertificate alert = 42

var alertUnsupportedCertificate alert = 43

var alertCertificateRevoked alert = 44

var alertCertificateExpired alert = 45

var alertCertificateUnknown alert = 46

var alertIllegalParameter alert = 47

var alertUnknownCA alert = 48

var alertAccessDenied alert = 49

var alertDecodeError alert = 50

var alertDecryptError alert = 51

var alertExportRestriction alert = 60

var alertProtocolVersion alert = 70

var alertInsufficientSecurity alert = 71

var alertInternalError alert = 80

var alertInappropriateFallback alert = 86

var alertUserCanceled alert = 90

var alertNoRenegotiation alert = 100

var alertMissingExtension alert = 109

var alertUnsupportedExtension alert = 110

var alertCertificateUnobtainable alert = 111

var alertUnrecognizedName alert = 112

var alertBadCertificateStatusResponse alert = 113

var alertBadCertificateHashValue alert = 114

var alertUnknownPSKIdentity alert = 115

var alertCertificateRequired alert = 116

var alertNoApplicationProtocol alert = 120

var alertECHRequired alert = 121

func _alertText() (rm map[alert][]byte) {
	return map[alert][]byte{0: moxierun.Lit("close notify"), 10: moxierun.Lit("unexpected message"), 20: moxierun.Lit("bad record MAC"), 21: moxierun.Lit("decryption failed"), 22: moxierun.Lit("record overflow"), 30: moxierun.Lit("decompression failure"), 40: moxierun.Lit("handshake failure"), 42: moxierun.Lit("bad certificate"), 43: moxierun.Lit("unsupported certificate"), 44: moxierun.Lit("revoked certificate"), 45: moxierun.Lit("expired certificate"), 46: moxierun.Lit("unknown certificate"), 47: moxierun.Lit("illegal parameter"), 48: moxierun.Lit("unknown certificate authority"), 49: moxierun.Lit("access denied"), 50: moxierun.Lit("error decoding message"), 51: moxierun.Lit("error decrypting message"), 60: moxierun.Lit("export restriction"), 70: moxierun.Lit("protocol version not supported"), 71: moxierun.Lit("insufficient security level"), 80: moxierun.Lit("internal error"), 86: moxierun.Lit("inappropriate fallback"), 90: moxierun.Lit("user canceled"), 100: moxierun.Lit("no renegotiation"), 109: moxierun.Lit("missing extension"), 110: moxierun.Lit("unsupported extension"), 111: moxierun.Lit("certificate unobtainable"), 112: moxierun.Lit("unrecognized name"), 113: moxierun.Lit("bad certificate status response"), 114: moxierun.Lit("bad certificate hash value"), 115: moxierun.Lit("unknown PSK identity"), 116: moxierun.Lit("certificate required"), 120: moxierun.Lit("no application protocol"), 121: moxierun.Lit("encrypted client hello required")}
}

func (e alert) String() (rs string) {
	s, ok := _alertText()[e]
	_ = s
	_ = ok
	if ok {
		return string(moxierun.Concat(moxierun.Lit("tls: "), []byte(s)))
	}
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("tls: alert("), []byte(strconv.Itoa(int32(e))), moxierun.Lit(")")}))
}

func (e alert) Error() (rs string) { return string(e.String()) }
