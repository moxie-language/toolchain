package unix

import (
	"moxieout/syscall"
	"unsafe"
)

func CopyFileRange(rfd int32, roff *int64, wfd int32, woff *int64, nbytes int32, flags int32) (n int32, err error) {
	r1, _, errno := syscall.Syscall6(copyFileRangeTrap, uintptr(rfd), uintptr(unsafe.Pointer(roff)), uintptr(wfd), uintptr(unsafe.Pointer(woff)), uintptr(nbytes), uintptr(flags))
	_ = r1
	_ = errno
	n = int32(r1)
	if errno != 0 {
		err = errno
	}
	return n, err
}
