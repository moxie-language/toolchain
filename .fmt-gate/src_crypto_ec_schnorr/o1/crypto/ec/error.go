package btcec

import (
	"moxieout/crypto/ec/secp256k1"
	"moxieout/moxierun"
)

type Error = secp256k1.Error

type ErrorKind = secp256k1.ErrorKind

func makeError(kind ErrorKind, desc []byte) (out Error) {
	return Error{Err: kind, Description: moxierun.Push([]byte(nil), []byte(desc)...)}
}
