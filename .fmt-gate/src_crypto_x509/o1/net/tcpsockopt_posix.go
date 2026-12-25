package net

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
	"unsafe"
)

func setNoDelay(fd *netFD, noDelay bool) (rerr error) {
	err := fd.pfd.SetsockoptInt(syscall.IPPROTO_TCP, syscall.TCP_NODELAY, boolint(noDelay))
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}
