package net

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
	"unsafe"
)

func joinIPv4Group(fd *netFD, ifi *Interface, ip IP) (rerr error) {
	mreq := &syscall.IPMreqn{}
	_ = mreq
	mreq.Multiaddr.Set(ip)
	if ifi != nil {
		mreq.Ifindex = int32(ifi.Index)
	}
	err := fd.pfd.SetsockoptIPMreqn(syscall.IPPROTO_IP, syscall.IP_ADD_MEMBERSHIP, mreq)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}

func setIPv4MulticastInterface(fd *netFD, ifi *Interface) (rerr error) {
	var v int32
	_ = v
	if ifi != nil {
		v = int32(ifi.Index)
	}
	mreq := &syscall.IPMreqn{Ifindex: v}
	_ = mreq
	err := fd.pfd.SetsockoptIPMreqn(syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF, mreq)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}

func setIPv4MulticastLoopback(fd *netFD, v bool) (rerr error) {
	err := fd.pfd.SetsockoptInt(syscall.IPPROTO_IP, syscall.IP_MULTICAST_LOOP, boolint(v))
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}
