package net

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

type sockaddr interface {
	Addr
	family() int32
	isWildcard() bool
	sockaddr(family int32) (syscall.Sockaddr, error)
	toLocal(net []byte) sockaddr
}

func (fd *netFD) addrFunc() (raddr func(syscall.Sockaddr) Addr) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).addrFunc called on nil"))
	}
	switch fd.family {
	case syscall.AF_INET, syscall.AF_INET6:
		switch fd.sotype {
		case syscall.SOCK_STREAM:
			return sockaddrToTCP
		case syscall.SOCK_DGRAM:
			return sockaddrToUDP
		case syscall.SOCK_RAW:
			return sockaddrToIP
		}
	case syscall.AF_UNIX:
		switch fd.sotype {
		case syscall.SOCK_STREAM:
			return sockaddrToUnix
		case syscall.SOCK_DGRAM:
			return sockaddrToUnixgram
		case syscall.SOCK_SEQPACKET:
			return sockaddrToUnixpacket
		}
	}
	return func(syscall.Sockaddr) Addr { return nil }
}
