//go:build !js

package moxierun

import gosyscall "syscall"

// Syscall6 is the raw syscall the Moxie runtime reaches through its assembly
// file. The emitted program runs on Go, so the Go runtime's own syscall entry
// is the same call.
func Syscall6(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr) {
	r1, r2, e := gosyscall.Syscall6(num, a1, a2, a3, a4, a5, a6)
	return r1, r2, uintptr(e)
}
