package fips140

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/moxierun"
)

func fatal([]byte) { moxierun.Fatal(moxierun.Lit("mxtogo: linkname fatal is not implemented")) }

func checkSelfTestName(name []byte) {
	if bytes.ContainsAny(name, moxierun.Lit(",#=:")) {
		var msg []byte
		_ = msg
		msg = moxierun.Push(msg, moxierun.Lit("fips: invalid self-test name: ")...)
		msg = moxierun.Push(msg, name...)
		moxierun.Fatal(msg)
	}
}

func failSelfTest(name []byte, err error) {
	var msg2 []byte
	_ = msg2
	msg2 = moxierun.Push(msg2, moxierun.Lit("FIPS 140-3 self-test failed: ")...)
	msg2 = moxierun.Push(msg2, name...)
	msg2 = moxierun.Push(msg2, moxierun.Lit(": ")...)
	msg2 = moxierun.Push(msg2, []byte(err.Error())...)
	fatal(msg2)
	moxierun.Fatal(moxierun.Lit("unreachable"))
}

func CAST(name []byte, err error) {
	checkSelfTestName(name)
	if !Enabled {
		return
	}
	rerr := err
	_ = rerr
	if false {
		rerr = errors.New(moxierun.Lit("simulated CAST failure"))
	}
	if rerr != nil {
		failSelfTest(name, rerr)
	}
	if debug {
		moxierun.Println(moxierun.Lit("FIPS 140-3 self-test passed:"), name)
	}
}

func PCT(name []byte, err error) {
	checkSelfTestName(name)
	if !Enabled {
		return
	}
	rerr := err
	_ = rerr
	if false {
		rerr = errors.New(moxierun.Lit("simulated PCT failure"))
	}
	if rerr != nil {
		failSelfTest(name, rerr)
	}
	if debug {
		moxierun.Println(moxierun.Lit("FIPS 140-3 PCT passed:"), name)
	}
}
