//go:build js && wasm

package moxierun

import "syscall/js"

// EntryArg is the entry the worker bootstrap selected. The page sets
// __moxieEntry before it runs the instance.
func EntryArg() string {
	v := js.Global().Get("__moxieEntry")
	if v.IsUndefined() || v.IsNull() {
		return ""
	}
	return v.String()
}
