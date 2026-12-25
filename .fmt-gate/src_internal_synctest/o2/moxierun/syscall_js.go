//go:build js && wasm

package moxierun

// Syscall6 has no meaning in a browser: there is no kernel to call. It reports
// ENOSYS so a caller takes its error path instead of reading a zero result.
func Syscall6(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr) {
	return 0, 0, 38
}
