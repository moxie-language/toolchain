package tls

import (
	"moxieout/crypto"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/rsa"
	"moxieout/moxierun"
	"moxieout/strconv"
)

func publicKeyName(k crypto.PublicKey) (n []byte) {
	switch k.(type) {
	case *rsa.PublicKey:
		return moxierun.Lit("*rsa.PublicKey")
	case *ecdsa.PublicKey:
		return moxierun.Lit("*ecdsa.PublicKey")
	case *ed25519.PublicKey:
		return moxierun.Lit("ed25519.PublicKey")
	}
	return moxierun.Lit("unknown")
}

func privateKeyName(k crypto.PrivateKey) (n []byte) {
	switch k.(type) {
	case *rsa.PrivateKey:
		return moxierun.Lit("*rsa.PrivateKey")
	case *ecdsa.PrivateKey:
		return moxierun.Lit("*ecdsa.PrivateKey")
	case *ed25519.PrivateKey:
		return moxierun.Lit("ed25519.PrivateKey")
	}
	return moxierun.Lit("unknown")
}

func handshakeMessageName(m handshakeMessage) (n []byte) {
	switch m.(type) {
	case *clientHelloMsg:
		return moxierun.Lit("clientHelloMsg")
	case *serverHelloMsg:
		return moxierun.Lit("serverHelloMsg")
	case *encryptedExtensionsMsg:
		return moxierun.Lit("encryptedExtensionsMsg")
	case *endOfEarlyDataMsg:
		return moxierun.Lit("endOfEarlyDataMsg")
	case *keyUpdateMsg:
		return moxierun.Lit("keyUpdateMsg")
	case *newSessionTicketMsgTLS13:
		return moxierun.Lit("newSessionTicketMsgTLS13")
	case *certificateRequestMsgTLS13:
		return moxierun.Lit("certificateRequestMsgTLS13")
	case *certificateMsg:
		return moxierun.Lit("certificateMsg")
	case *certificateMsgTLS13:
		return moxierun.Lit("certificateMsgTLS13")
	case *serverKeyExchangeMsg:
		return moxierun.Lit("serverKeyExchangeMsg")
	case *certificateStatusMsg:
		return moxierun.Lit("certificateStatusMsg")
	case *serverHelloDoneMsg:
		return moxierun.Lit("serverHelloDoneMsg")
	case *clientKeyExchangeMsg:
		return moxierun.Lit("clientKeyExchangeMsg")
	case *finishedMsg:
		return moxierun.Lit("finishedMsg")
	case *certificateRequestMsg:
		return moxierun.Lit("certificateRequestMsg")
	case *certificateVerifyMsg:
		return moxierun.Lit("certificateVerifyMsg")
	case *newSessionTicketMsg:
		return moxierun.Lit("newSessionTicketMsg")
	case *helloRequestMsg:
		return moxierun.Lit("helloRequestMsg")
	}
	return moxierun.Lit("unknown")
}

func uint16sText(v []uint16) (s []byte) {
	for __moxie_i, x := range v {
		_ = __moxie_i
		_ = x
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.Concat([]byte(s), []byte(strconv.FormatUint(uint64(x), 16)))
	}
	return []byte(s)
}

func byteSlicesText(v [][]byte) (s []byte) {
	for __moxie_i, x := range v {
		_ = __moxie_i
		_ = x
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit("\""), []byte(x), moxierun.Lit("\"")})
	}
	return []byte(s)
}
