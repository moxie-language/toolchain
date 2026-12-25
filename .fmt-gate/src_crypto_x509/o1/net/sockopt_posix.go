package net

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
	"unsafe"
)

func boolint(b bool) (rn int32) {
	if b {
		return 1
	}
	return 0
}

func interfaceToIPv4Addr(ifi *Interface) (riP IP, rerr error) {
	if ifi == nil {
		return moxierun.Clone(IPv4zero()), nil
	}
	ifat, err := ifi.Addrs()
	_ = ifat
	_ = err
	if err != nil {
		return nil, err
	}
	for _, ifa := range ifat {
		_ = ifa
		switch v := ifa.(type) {
		case *IPAddr:
			if !moxierun.BytesEqual(v.IP.To4(), nil) {
				return moxierun.Clone(v.IP), nil
			}
		case *IPNet:
			if !moxierun.BytesEqual(v.IP.To4(), nil) {
				return moxierun.Clone(v.IP), nil
			}
		}
	}
	return nil, errNoSuchInterface
}

func setReadBuffer(fd *netFD, bytes int32) (rerr error) {
	err := fd.pfd.SetsockoptInt(syscall.SOL_SOCKET, syscall.SO_RCVBUF, bytes)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}

func setWriteBuffer(fd *netFD, bytes int32) (rerr error) {
	err := fd.pfd.SetsockoptInt(syscall.SOL_SOCKET, syscall.SO_SNDBUF, bytes)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}

func setKeepAlive(fd *netFD, keepalive bool) (rerr error) {
	err := fd.pfd.SetsockoptInt(syscall.SOL_SOCKET, syscall.SO_KEEPALIVE, boolint(keepalive))
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}

func setLinger(fd *netFD, sec int32) (rerr error) {
	var l syscall.Linger
	_ = l
	if sec >= 0 {
		l.Onoff = 1
		l.Linger = int32(sec)
	} else {
		l.Onoff = 0
		l.Linger = 0
	}
	err := fd.pfd.SetsockoptLinger(syscall.SOL_SOCKET, syscall.SO_LINGER, &l)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("setsockopt"), err)
}
