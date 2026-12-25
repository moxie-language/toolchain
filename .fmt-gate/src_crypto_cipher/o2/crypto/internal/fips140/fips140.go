package fips140

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/runtime"
)

var Enabled = false

var debug = false

func Supported() (err error) {

	if asanEnabled {
		return errors.New(moxierun.Lit("FIPS 140-3 mode is incompatible with ASAN"))
	}

	switch {
	case moxierun.BytesEqual([]byte(runtime.GOARCH), moxierun.Lit("wasm")):
		var msg []byte
		msg = moxierun.Push(msg, moxierun.Lit("FIPS 140-3 mode is not supported on ")...)
		msg = moxierun.Push(msg, runtime.GOOS...)
		msg = moxierun.Push(msg, '-')
		msg = moxierun.Push(msg, runtime.GOARCH...)
		return errors.New([]byte(msg))
	}
	return nil
}

func Name() (name []byte) { return moxierun.Lit("Go Cryptographic Module") }

func Version() (version []byte) {

	return moxierun.Lit("latest")
}
