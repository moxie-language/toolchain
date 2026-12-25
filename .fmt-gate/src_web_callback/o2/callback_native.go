package callback

import "moxieout/moxierun"

func Register0(fn func()) (n int32) { moxierun.Fatal(nativeStub); panic("moxie: unreachable") }

func Register0Once(fn func()) (n int32) { moxierun.Fatal(nativeStub); panic("moxie: unreachable") }

func RegisterS(fn func([]byte)) (n int32) { moxierun.Fatal(nativeStub); panic("moxie: unreachable") }

func RegisterSOnce(fn func([]byte)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterB(fn func(bool)) (n int32) { moxierun.Fatal(nativeStub); panic("moxie: unreachable") }

func RegisterBOnce(fn func(bool)) (n int32) { moxierun.Fatal(nativeStub); panic("moxie: unreachable") }

func RegisterI(fn func(int32)) (n int32) { moxierun.Fatal(nativeStub); panic("moxie: unreachable") }

func RegisterIOnce(fn func(int32)) (n int32) { moxierun.Fatal(nativeStub); panic("moxie: unreachable") }

func RegisterIS(fn func(int32, []byte)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterISOnce(fn func(int32, []byte)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterIIS(fn func(int32, int32, []byte)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterIISOnce(fn func(int32, int32, []byte)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterSS(fn func([]byte, []byte)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterSSOnce(fn func([]byte, []byte)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func Register6I(fn func(int32, int32, int32, int32, int32, int32)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func Register6IOnce(fn func(int32, int32, int32, int32, int32, int32)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterII(fn func(int32, int32)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterIIOnce(fn func(int32, int32)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterIII(fn func(int32, int32, int32)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterIIIOnce(fn func(int32, int32, int32)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterBytes(fn func([]byte)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func RegisterBytesOnce(fn func([]byte)) (n int32) {
	moxierun.Fatal(nativeStub)
	panic("moxie: unreachable")
}

func Release(id int32) { moxierun.Fatal(nativeStub) }

var nativeStub = moxierun.Lit("callback: the browser callback registry is wasm-only")
