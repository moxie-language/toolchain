package sysrand

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/time"
)

var firstUse bool

func warnBlocked() {
	moxierun.Println(moxierun.Lit("crypto/rand: blocked for 60 seconds waiting to read random data from the kernel"))
}

func fatal(msg []byte) { moxierun.Fatal(msg) }

func initFirstUse() (first bool) {
	if firstUse {
		return false
	}
	firstUse = true
	return true
}

func Read(b []byte) {
	if initFirstUse() {

		t := time.AfterFunc(time.Minute, warnBlocked)
		_ = t
		defer t.Stop()
	}
	if err := read(b); err != nil {
		fatal(moxierun.Concat(moxierun.Lit("crypto/rand: failed to read random data (see https://go.dev/issue/66821): "), []byte(err.Error())))
		moxierun.Fatal(moxierun.Lit("unreachable"))
	}
}

var urandomDone bool

var urandomFile *os.File

var urandomErr error

func initUrandom() (uerr error) {
	if urandomDone {
		return urandomErr
	}
	urandomFile, urandomErr = os.Open(moxierun.Lit("/dev/urandom"))
	urandomDone = true
	return urandomErr
}

func urandomRead(b []byte) (uerr error) {
	err := initUrandom()
	_ = err
	if err != nil {
		return err
	}

	_, uerr = io.ReadFullIntoN(urandomFile, b, 0, int32(int32(len(b))))
	return uerr
}
