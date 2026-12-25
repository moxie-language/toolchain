package text

import "moxieout/moxierun"

func Measure(font []byte, size float32, text []byte, wPtr *int32, hPtr *int32) {
	moxierun.Fatal(moxierun.Lit("text: not wasm"))
}

func Render(font []byte, size float32, text []byte, maxW int32, data []byte) (out int32) {
	moxierun.Fatal(moxierun.Lit("text: not wasm"))
	panic("moxie: unreachable")
}
