//go:build !tinygo

package moxierun

import "runtime/debug"

func init() {
	// Moxie has no collector, and this emulation cannot tolerate one: arena
	// memory is a Go byte slice, so every pointer a Moxie value holds inside one
	// is invisible to the Go collector. An object reachable only from arena
	// memory therefore looks unreachable and is freed while the program still
	// holds it - measured as "found bad pointer in Go heap" and a fault at 0x0
	// while an 80 KB parse tree was being printed. Storage is released by arena
	// release, which the Go collector knows nothing about either way.
	//
	// The tag keeps this out of the TinyGo build: TinyGo's collector is
	// conservative over the heap and does not free arena-backed storage, so it
	// does not have the same failure, and linking runtime/debug pushed its
	// linker past the build's memory budget.
	debug.SetGCPercent(-1)
}
