package sysrand

// The Moxie runtime fills this from the platform bridge; the emitted program
// runs on a Go runtime, so the Go standard library is the entropy source. It
// works on every target, including js/wasm.
import (
	gocrand "crypto/rand"
)

func Read(b []byte) {
	if _, err := gocrand.Read(b); err != nil {
		panic("sysrand: " + err.Error())
	}
}
