package app

import "moxieout/moxierun"

func CreateFullscreenCanvas() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func CreateWebGLContext() (out int32) {
	moxierun.Fatal(moxierun.Lit("app: not wasm"))
	panic("moxie: unreachable")
}

func GetDevicePixelRatio() (out float32) {
	moxierun.Fatal(moxierun.Lit("app: not wasm"))
	panic("moxie: unreachable")
}

func GetCanvasCSSSize(w *int32, h *int32) { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func SetCanvasBacking(w int32, h int32) { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func RequestRAF() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func SetCursor(s []byte) { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func SetTitle(s []byte) { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func SetFullscreen(full bool) { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func RegisterPointerEvents() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func RegisterKeyEvents() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func RegisterResizeEvents() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func RegisterTextEvents() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func FocusTextArea() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func BlurTextArea() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func RegisterContextLossEvents() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func WriteClipboard(s []byte) { moxierun.Fatal(moxierun.Lit("app: not wasm")) }

func ReadClipboard() { moxierun.Fatal(moxierun.Lit("app: not wasm")) }
