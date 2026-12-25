package net

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
	"moxieout/time"
	"unsafe"
)

func setKeepAliveIdle(fd *netFD, d time.Duration) (rerr error) {
	if d == 0 {
		d = defaultTCPKeepAliveIdle
	} else if d < 0 {
		return nil
	}

	secs := int32(roundDurationUp(d, time.Second))
	_ = secs
	err := fd.pfd.SetsockoptInt(syscall.IPPROTO_TCP, syscall.TCP_KEEPIDLE, secs)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}

func setKeepAliveInterval(fd *netFD, d time.Duration) (rerr error) {
	if d == 0 {
		d = defaultTCPKeepAliveInterval
	} else if d < 0 {
		return nil
	}

	secs := int32(roundDurationUp(d, time.Second))
	_ = secs
	err := fd.pfd.SetsockoptInt(syscall.IPPROTO_TCP, syscall.TCP_KEEPINTVL, secs)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}

func setKeepAliveCount(fd *netFD, n int32) (rerr error) {
	if n == 0 {
		n = defaultTCPKeepAliveCount
	} else if n < 0 {
		return nil
	}
	err := fd.pfd.SetsockoptInt(syscall.IPPROTO_TCP, syscall.TCP_KEEPCNT, n)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}
