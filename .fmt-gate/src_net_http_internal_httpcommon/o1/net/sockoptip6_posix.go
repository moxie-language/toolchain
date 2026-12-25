package net

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
	"unsafe"
)

func setIPv6MulticastInterface(fd *netFD, ifi *Interface) (rerr error) {
	var v int32
	_ = v
	if ifi != nil {
		v = ifi.Index
	}
	err := fd.pfd.SetsockoptInt(syscall.IPPROTO_IPV6, syscall.IPV6_MULTICAST_IF, v)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}

func setIPv6MulticastLoopback(fd *netFD, v bool) (rerr error) {
	err := fd.pfd.SetsockoptInt(syscall.IPPROTO_IPV6, syscall.IPV6_MULTICAST_LOOP, boolint(v))
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}

func joinIPv6Group(fd *netFD, ifi *Interface, ip IP) (rerr error) {
	mreq := &syscall.IPv6Mreq{}
	_ = mreq
	mreq.Multiaddr.Set(ip)
	if ifi != nil {
		mreq.Interface = uint32(ifi.Index)
	}
	err := fd.pfd.SetsockoptIPv6Mreq(syscall.IPPROTO_IPV6, syscall.IPV6_JOIN_GROUP, mreq)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}
